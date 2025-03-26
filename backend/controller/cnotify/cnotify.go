package cnotify

import (
  "fmt"
  "github.com/gin-gonic/gin"
  "github.com/go-xorm/xorm"
  "cmart-service/server/backend/config"
  "cmart-service/server/dao"
  "cmart-service/server/global/backend/errdef"
  "cmart-service/server/global/backend/log"
  "cmart-service/server/global/consts"
  "cmart-service/server/middleware/jwt"
  "cmart-service/server/models"
  "cmart-service/server/models/mcollection"
  "cmart-service/server/models/mnotify"
  "cmart-service/server/models/muser"
  "cmart-service/server/models/umeng"
  "cmart-service/server/tools/tencentCloud"
  umengClient "cmart-service/server/tools/umeng"
  "strings"
  "time"
)

type NotifyModule struct {
  context     *gin.Context
  Engine      *xorm.Session
  user        *muser.UserModel
  notify      *mnotify.NotifyModel
  collection  *mcollection.CollectionModel
}

func New(c *gin.Context) NotifyModule {
  socket := dao.AppEngine.NewSession()
  return NotifyModule{
    context:    c,
    user:       muser.NewUserModel(socket),
    notify:     mnotify.NewNotifyModel(socket),
    collection: mcollection.NewCollectionModel(socket),
    Engine:     socket,
  }
}

// 获取系统推送列表
func (svc *NotifyModule) GetSystemNotifyList(page, size int, sendStatus, sendDefault string) ([]*models.SystemMessage, int64) {
  offset := (page - 1) * size
  list, err := svc.notify.GetSystemNotifyList(offset, size, sendStatus, sendDefault)
  if list == nil || err != nil {
    log.Log.Errorf("notify_trace: get system notify list fail, err:%s", err)
    return []*models.SystemMessage{}, 0
  }

  for _, item := range list {
    if item.SendTime <= int(time.Now().Unix()) {
      item.SendStatus = 0
    }
  }

  total := svc.notify.GetSystemNotifyTotal(sendStatus, sendDefault)

  return list, total
}

// 后台推送通知
func (svc *NotifyModule) PushSystemNotify(param *umeng.SystemNotifyParams) int {
  // 校验消息跳转类型 及 跳转参数
  code := svc.ValidateJumpParam(param.JumpType, param.JumpParam)
  if code != errdef.SUCCESS {
    return code
  }

  var (
    duration, sendStatus int
    policy   interface{}
  )

  now := int(time.Now().Unix())
  if param.SendTm <= 0 {
    // 0 已发送
    sendStatus = 0
    param.SendTm = now
  } else {
    if param.SendTm < now {
      log.Log.Errorf("notify_trace: invalid send time, sendTm:%d, now:%d", param.SendTm, now)
      return errdef.NOTIFY_INVALID_SEND_TM
    }

    duration = param.SendTm - now
    if duration >= 7 * 3600 * 24 {
      log.Log.Error("notify_trace: invalid send time, max: 7 days")
      return errdef.NOTIFY_INVALID_START_TM
    }

    // 1 未发送 （定时发送）
    sendStatus = 1
    // 设置为定时消息
    param.HasTimed = 1
    policy = umengClient.Policy{
      StartTime: time.Now().Add(time.Second * time.Duration(duration)).Format(consts.FORMAT_TM),
      ExpireTime: time.Now().Add(time.Second * time.Duration(duration)+1).Format(consts.FORMAT_TM),
    }
  }

  client := tencentCloud.New(consts.TX_CLOUD_SECRET_ID, consts.TX_CLOUD_SECRET_KEY, consts.TX_API_DOMAIN)
  // 检测推送内容
  isPass, _, err := client.TextModeration(param.Content)
  if !isPass || err != nil {
   log.Log.Errorf("notify_trace: invalid send content, content:%s, err:%s", param.Content, err)
   return errdef.NOTIFY_INVALID_CONTENT
  }

  umodel := umeng.New()
  switch param.SendDefault {
  // 1 全部用户推送
  case 1:
    // android端广播推送
    taskId, err := umodel.PushBroadcastNotifyByAndroid(config.Global.Mode, param.Topic, param.Content, nil, policy)
    if err != nil {
      log.Log.Errorf("notify_trace: push android broadcast notify err:%s", err)
      return errdef.NOTIFY_PUSH_FAIL
    }

    notify := new(models.SystemMessage)
    notify.SendType = 0
    notify.Status = 0
    notify.SendTime = param.SendTm
    notify.ReceiveId = ""
    notify.SystemContent = param.Content
    notify.SystemTopic = param.Topic
    notify.SendDefault = 1
    notify.SendId = jwt.GetUserInfo(svc.context, consts.USER_NAME)
    notify.CreateAt = now
    notify.AndroidTaskId = taskId
    notify.SendStatus = sendStatus
    notify.JumpType = param.JumpType
    notify.JumpParam = param.JumpParam
    notify.HasTimed = param.HasTimed

    // ios端广播推送
    taskId, err = umodel.PushBroadcastNotifyByIos(config.Global.Mode, param.Topic, param.Content, nil, policy)
    if err != nil {
      log.Log.Errorf("notify_trace: push ios broadcast notify err:%s", err)
    }
    notify.IosTaskId = taskId

    affected, err := svc.notify.AddSystemNotify(notify)
    if affected != 1 || err != nil {
      log.Log.Errorf("notify_trace: add system notify err:%s", err)
      return errdef.NOTIFY_PUSH_FAIL
    }

  // 0 指定用户推送
  case 0:
    userIds := strings.Split(param.UserIds, ",")
    if len(userIds) == 0 {
      log.Log.Errorf("notify_trace: invalid userId:%s", param.UserIds)
      return errdef.NOTIFY_INVALID_USER_IDS
    }

    if len(userIds) > 300 {
      log.Log.Errorf("nofity_trace: invalid user count, len:%d", len(param.UserIds))
      return errdef.NOTIFY_INVALID_USER_COUNT
    }

    // 查询用户列表
    list := svc.user.FindUserByUserids(param.UserIds, 0, len(userIds))
    if list == nil {
      log.Log.Errorf("notify_trace: user not found, userIds:%s", param.UserIds)
      return errdef.NOTIFY_USER_NOT_FOUND
    }

    notifyList := make([]*models.SystemMessage, 0)
    for _, user := range list {
      if user.DeviceToken == "" {
        log.Log.Errorf("notify_trace: user device token empty, userId:%s, token:%s", user.UserId, user.DeviceToken)
        continue
      }

      notify := new(models.SystemMessage)
      notify.SendType = 0
      notify.Status = 0
      notify.SendTime = param.SendTm
      notify.ReceiveId = user.UserId
      notify.SystemContent = param.Content
      notify.SystemTopic = param.Topic
      notify.SendDefault = 0
      notify.SendId = jwt.GetUserInfo(svc.context, consts.USER_NAME)
      notify.CreateAt = now
      notify.SendStatus = sendStatus
      notify.JumpType = param.JumpType
      notify.JumpParam = param.JumpParam
      notify.HasTimed = param.HasTimed
      // android端
      if user.DeviceType == int(consts.ANDROID_PLATFORM) {
        if err := umodel.PushUnicastNotify(int32(consts.MSG_TYPE_SYSTEM_NOTIFY), umeng.ANDROID, config.Global.Mode, user.DeviceToken,
          param.Topic, param.Content, "", nil, policy); err != nil {
          log.Log.Errorf("notify_trace: push unicast notify err:%s, userId:%s", err, user.UserId)
        }

        notify.SendPlatform = umeng.ANDROID
      }

      // ios端
      if user.DeviceType == int(consts.IOS_PLATFORM) {
        if err := umodel.PushUnicastNotify(int32(consts.MSG_TYPE_SYSTEM_NOTIFY), umeng.IOS, config.Global.Mode, user.DeviceToken,
          param.Topic, param.Content,"", nil, policy); err != nil {
          log.Log.Errorf("notify_trace: push unicast notify err:%s, userId:%s", err, user.UserId)
        }

        notify.SendPlatform = umeng.IOS
      }

      notifyList = append(notifyList, notify)
    }

    if len(notifyList) == 0 {
      return errdef.NOTIFY_PUSH_FAIL
    }

    affected, err := svc.notify.AddMultiSystemNotify(notifyList)
    if int(affected) != len(userIds) || err != nil {
      log.Log.Errorf("notify_trace: add multi system notify err:%s, affected:%d, len:%d", err, affected, len(userIds))
      return errdef.NOTIFY_PUSH_FAIL
    }
  }

  svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
  svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("添加系统消息【%s】", param.Topic))
  return errdef.SUCCESS
}

// 校验消息跳转参数 jumpType: -1 无需跳转 0 h5  1 app内跳转主题详情 2 app内跳转商品详情 3 app内跳转发售日历
func (svc *NotifyModule) ValidateJumpParam(jumpType int, jumpParam string) int {
  if jumpType == -1 || jumpType == 0 || jumpType == 3 {
    return errdef.SUCCESS
  }

  switch jumpType {
  case 1:
    series, err := svc.collection.GetSeriesById(jumpParam)
    if err != nil {
      log.Log.Errorf("notify_trace: get series by id fail, jumpParam:%s, err:%s", jumpParam, err)
      return errdef.COLLECTION_SERIES_FAIL
    }

    if series == nil {
      log.Log.Errorf("notify_trace: series not exists, jumpParam:%s, err:%s", jumpParam, err)
      return errdef.COLLECTION_SERIES_NOT_EXISTS
    }

    if series.Status != 0 {
      log.Log.Errorf("notify_trace: series not put shelf, seriesId:%s", series.Id)
      return errdef.COLLECTION_SERIES_NOT_PUT_SHELF
    }

  case 2:
    collection, err := svc.collection.GetCollectionByItemId(jumpParam)
    if err != nil {
      log.Log.Errorf("notify_trace: get collection by itemId fail, jumpParam:%s, err:%s", jumpParam, err)
      return errdef.COLLECTION_INFO_FAIL
    }

    if collection == nil {
      log.Log.Errorf("notify_trace: collection not exists, jumpParam:%s, err:%s", jumpParam, err)
      return errdef.COLLECTION_NOT_EXISTS
    }

    if collection.Status != 0 {
      log.Log.Errorf("notify_trace: collection not put shelf, itemId:%s", jumpParam)
      return errdef.COLLECTION_NOT_PUT_SHELF
    }
  }

  return errdef.SUCCESS
}

// 撤回系统推送
func (svc *NotifyModule) CancelSystemNotify(systemId int64) int {
  msg := svc.notify.GetSystemNotifyById(fmt.Sprint(systemId))
  if msg == nil {
    log.Log.Errorf("notify_trace: system notify not found, id:%d", systemId)
    return errdef.NOTIFY_MSG_NOT_EXISTS
  }

  if msg.AndroidTaskId == "" && msg.IosTaskId == "" {
    log.Log.Error("notify_trace: can not cancel, taskId is empty")
    return errdef.NOTIFY_CAN_NOT_CANCEL
  }

  // 只有未发送状态的消息才可撤回
  if msg.SendStatus != 1 {
    log.Log.Error("notify_trace: can not cancel, send status not 0")
    return errdef.NOTIFY_CAN_NOT_CANCEL
  }

  umodel := umeng.New()
  if err := umodel.CancelNotify(msg.AndroidTaskId, config.Global.Mode, umeng.ANDROID); err != nil {
    log.Log.Errorf("notify_trace: cancel android notify err:%s", err)
    return errdef.NOTIFY_CANCEL_FAIL
  }

  if err := umodel.CancelNotify(msg.IosTaskId, config.Global.Mode, umeng.IOS); err != nil {
    log.Log.Errorf("notify_trace: cancel ios notify err:%s", err)
    return errdef.NOTIFY_CANCEL_FAIL
  }

  // 将消息状态设置为已撤回(send_status 2)
  if err := svc.notify.UpdateSendStatus(2, systemId); err != nil {
    log.Log.Errorf("notify_trace: update send status err:%s", err)
    return errdef.NOTIFY_CANCEL_FAIL
  }

  svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
  svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("撤回系统消息【%s】", msg.SystemTopic))
  return errdef.SUCCESS
}

// 删除系统推送
func (svc *NotifyModule) DelSystemNotify(systemId int64) int {
  msg := svc.notify.GetSystemNotifyById(fmt.Sprint(systemId))
  if msg == nil {
    log.Log.Errorf("notify_trace: system notify not found, id:%d", systemId)
    return errdef.NOTIFY_MSG_NOT_EXISTS
  }

  // 未发送状态的消息 需要先撤回 方可删除
  if msg.SendStatus == 1 {
    log.Log.Error("notify_trace: can not del, send status is 1")
    return errdef.NOTIFY_CAN_NOT_DEL
  }

  affected, err := svc.notify.DelSystemNotify(systemId)
  if affected != 1 || err != nil {
    log.Log.Errorf("notify_trace: del system notify err:%s", err)
    return errdef.NOTIFY_DEL_FAIL
  }

  svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_DELETE)
  svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("删除系统消息【%s】", msg.SystemTopic))
  return errdef.SUCCESS
}
