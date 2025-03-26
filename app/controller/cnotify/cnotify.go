package cnotify

import (
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/muser"
)

type NotifyModule struct {
	context *gin.Context
	Engine  *xorm.Session
	notify  *mnotify.NotifyModel
	user    *muser.UserModel
}

func New(c *gin.Context) NotifyModule {
	socket := dao.AppEngine.NewSession()
	return NotifyModule{
		context: c,
		notify:  mnotify.NewNotifyModel(socket),
		user:    muser.NewUserModel(socket),
		Engine:  socket,
	}
}

// 获取未读消息数量
func (svc *NotifyModule) GetUnreadNum(userId string) map[string]int64 {
	mp := make(map[string]int64, 0)
	mp["sys_notify"] = 0

	if userId == "" {
		log.Log.Errorf("notify_trace: user need login")
		return mp
	}

	if info := svc.user.FindUserByUserid(userId); info == nil {
		log.Log.Errorf("notify_trace: user not found, userId:%s", userId)
		return mp
	}

	lastReadId, err := svc.GetUserLastReadId(userId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("notify_trace: get user last readId fail, userId:%s, err:%s", userId, err)
		return mp
	}

	//mp["sys_notify"] = svc.notify.GetUnreadSystemMsgNum(userId)
	mp["sys_notify"] = svc.notify.GetUnreadMsgNum(userId, lastReadId)
	return mp
}

// 获取系统通知列表
func (svc *NotifyModule) GetSystemNotify(userId string, page, size int) []*models.SystemMessage {
	offset := (page - 1) * size
	list := svc.notify.GetSystemNotify(userId, offset, size)
	if list == nil {
		return []*models.SystemMessage{}
	}

	if userId == "" {
		return list
	}

	lastReadId, err := svc.GetUserLastReadId(userId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("notify_trace: get user last readId fail, userId:%s, err:%s", userId, err)
		return []*models.SystemMessage{}
	}

	log.Log.Infof("notify_trace: lastReadId:%s", lastReadId)
	for _, msg := range list {
		// 0 未读 1 已读
		//if msg.Status == 0 && lastReadId == 0 {
		//	lastReadId = msg.Id
		//}

		if msg.Id <= lastReadId {
			msg.Status = 1
		}

		// 剔除h5标签
		//msg.SystemContent = util.TrimHtml(msg.SystemContent)
	}

	lastId := list[0].Id
	log.Log.Infof("notify_trace: lastReadId:%s", lastId)
	if userId != "" && lastId > lastReadId {
		svc.RecordUserLastReadId(userId, lastId)
		// 状态更新为已读
		svc.UpdateNotifyStatus(userId, lastId)
	}

	return list
}

// 记录用户读取的消息Id
func (svc *NotifyModule) RecordUserLastReadId(userId string, lastReadId int64) error {
	rds := dao.NewRedisDao()
	return rds.Set(rdskey.MakeKey(rdskey.USER_READ_MSG_ID, userId), lastReadId)
}

func (svc *NotifyModule) GetUserLastReadId(userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.USER_READ_MSG_ID, userId))
}

// 状态更新为已读
func (svc *NotifyModule) UpdateNotifyStatus(userId string, lastReadId int64) {
	if err := svc.notify.UpdateSystemNotifyStatus(userId, lastReadId); err != nil {
		log.Log.Errorf("notify_trace: update system notify status err:%s", err)
	}
	return
}

// 获取系统消息详情
func (svc *NotifyModule) GetSystemMsgById(systemId string) *models.SystemMessage {
	return svc.notify.GetSystemNotifyById(systemId)
}
