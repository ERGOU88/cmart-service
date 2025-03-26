package cdraw

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mdraw"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/util"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strconv"
	"strings"
	"time"
)

type DrawModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	collection *mcollection.CollectionModel
	draw       *mdraw.DrawModel
}

func New(c *gin.Context) DrawModule {
	socket := dao.AppEngine.NewSession()
	return DrawModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		draw:       mdraw.NewDrawModel(),
		Engine:     socket,
	}
}

// 发起助力
func (svc *DrawModule) InitAssistance(userId, itemId, activityId string) (int, string) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		return errdef.USER_NOT_EXISTS, ""
	}

	collection, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("draw_trace: get collection by itemId fail, itemId:%s, err:%s", itemId, err)
		return errdef.COLLECTION_INFO_FAIL, ""
	}

	if collection == nil {
		log.Log.Errorf("draw_trace: collection not exists, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS, ""
	}

	activity, err := svc.draw.GetDrawLotsActivityById(activityId)
	if err != nil {
		log.Log.Errorf("draw_trace: get draw lots activity by id fail, userId:%s, activityId:%s, itemId:%s, err:%s",
			userId, activityId, itemId, err)
		return errdef.DRAW_GET_ACTIVITY_FAIL, ""
	}

	if activity == nil {
		log.Log.Errorf("draw_trace: activity not exists, userId:%s, activityId:%s, itemId:%s, err:%s",
			userId, activityId, itemId, err)
		return errdef.DRAW_ACTIVITY_NOT_EXISTS, ""
	}

	if activity.ItemId != itemId {
		log.Log.Errorf("draw_trace: invalid itemId, activityItemId:%s, itemId:%s", activity.ItemId, itemId)
		return errdef.INVALID_PARAMS, ""
	}

	now := int(time.Now().Unix())
	// 活动开始时间 >= 当前时间 表示活动尚未开始
	if activity.BeginTm >= now {
		log.Log.Errorf("draw_trace: activity not started, now:%d, beginTm:%d", now, activity.BeginTm)
		return errdef.DRAW_ACTIVITY_NOT_STARTED, ""
	}

	// 活动结束时间 < 当前时间  表示活动已结束
	if activity.EndTm < now {
		log.Log.Errorf("draw_trace: activity ended, now:%d, endTm:%d", now, activity.EndTm)
		return errdef.DRAW_ACTIVITY_ENDED, ""
	}

	// 用户是否已发起过助力
	record, err := svc.draw.GetInitAssistanceRecord(userId, activityId)
	if err != nil {
		log.Log.Errorf("draw_trace: get init assistance record fail, userId:%s, activityId:%s", userId, activityId)
		return errdef.DRAW_GET_INIT_ASSISTANCE_FAIL, ""
	}

	if record != nil {
		//log.Log.Errorf("draw_trace: init assistance record already exists, userId:%s, activityId:%s", userId, activityId)
		//return errdef.DRAW_INIT_ASSISTANCE_ALREADY_EXISTS
		return errdef.SUCCESS, fmt.Sprintf("%s%s&%s", config.Global.AssistanceUrl, record.AssistanceUri, fmt.Sprintf("invite_code=%s", user.InviteCode))
	}

	// 用户是否预约过 预约后方可发起助力
	apInfo, err := svc.collection.GetUserAppointmentInfo(userId, itemId)
	if err != nil {
		log.Log.Errorf("draw_trace: get user appointment info fail,itemId:%s, userId:%s, err:%s", itemId, userId, err)
		return errdef.COLLECTION_GET_APPOINTMENT_FAIL, ""
	}

	if apInfo == nil {
		log.Log.Errorf("draw_trace: user not appointment, userId:%s, itemId:%s", userId, itemId)
		return errdef.COLLECTION_USER_NOT_APPOINTMENT, ""
	}

	// 活动结束时间_用户id_藏品id_活动id
	uri, err := util.AesEncrypt([]byte(fmt.Sprintf("%d_%s_%s_%d", activity.EndTm, userId, itemId, activity.Id)), []byte(consts.AES_SECRET))
	if err != nil {
		log.Log.Errorf("draw_trace: ase encrypt fail, activityId:%s, userId:%s, endTm:%d, err:%s", activityId, userId, activity.EndTm, err)
		return errdef.DRAW_INIT_ASSISTANCE_FAIL, ""
	}

	aid, _ := strconv.Atoi(activityId)
	info := &models.InitiateAssistanceRecord{
		ActivityId:    aid,
		ItemId:        itemId,
		UserId:        userId,
		AssistanceNum: 3,
		AssistanceUri: fmt.Sprintf("%x", string(uri)),
		BeginTm:       activity.BeginTm,
		EndTm:         activity.EndTm,
		CreateAt:      now,
		UpdateAt:      now,
		Detail:        svc.GenAssistanceContent(collection),
	}

	affected, err := svc.draw.InitAssistanceRecord(info)
	if affected != 1 || err != nil {
		log.Log.Errorf("draw_trace: init assistance record fail, activityId:%s, userId:%s, itemId:%s",
			activityId, userId, itemId)
		return errdef.DRAW_INIT_ASSISTANCE_FAIL, ""
	}

	return errdef.SUCCESS, fmt.Sprintf("%s%s&%s", config.Global.AssistanceUrl, info.AssistanceUri, fmt.Sprintf("invite_code=%s", user.InviteCode))
}

// 助力展示内容
func (svc *DrawModule) GenAssistanceContent(collection *models.NftCollection) string {
	extra := &mdraw.AssistanceContentInfo{
		ItemId:       collection.ItemId,
		ItemName:     collection.CollectionName,
		ItemCover:    collection.CollectionImage,
		ItemPrice:    fmt.Sprintf("%.2f", float64(collection.CurPrice)/100),
		SellingPoint: collection.SellingPoint,
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(collection.TagId))
	if err != nil {
		log.Log.Errorf("draw_trace: get tag info fail, tagId:%d, err:%s", collection.TagId, err)
	}

	if tag != nil {
		extra.ItemTag = tag.TagName
	}

	stockInfo, err := svc.collection.GetCollectionStockInfo(collection.ItemId)
	if err != nil {
		log.Log.Errorf("draw_trace: get collection stock info fail, itemId:%s", collection.ItemId)
	}

	if stockInfo != nil {
		extra.ItemStock = stockInfo.Stock
	}

	str, _ := util.JsonFast.MarshalToString(extra)
	return str
}

// 好友助力
func (svc *DrawModule) FriendAssistance(toUserId, params string) int {
	// 助力的用户是否存在
	user := svc.user.FindUserByUserid(toUserId)
	if user == nil {
		return errdef.USER_NOT_EXISTS
	}

	code, arr := svc.AesDecryptByAssistance(params)
	if code != errdef.SUCCESS {
		return code
	}

	// 助力结束时间 被助力的用户 藏品id 活动id
	endTm, userId, itemId, activityId := arr[0], arr[1], arr[2], arr[3]

	if toUserId == userId {
		log.Log.Errorf("draw_trace: can not to self, toUserId:%s, userId:%s", toUserId, userId)
		return errdef.DRAW_CAN_NOT_TO_ONE_SELF
	}

	// 获取用户在该活动下给他人助力的次数
	times, err := svc.draw.GetUserAssistTimesByDb(toUserId, activityId)
	if err != nil {
		log.Log.Errorf("draw_trace: get user assist times by db fail, acId:%s, userId:%s, err:%s", activityId, toUserId, err)
	}

	if times >= 1 {
		return errdef.DRAW_ASSIS_TIMES_FULL
	}

	now := int(time.Now().Unix())
	tm, _ := strconv.Atoi(endTm)
	if now > tm && tm != 0 {
		log.Log.Errorf("draw_trace: activity ended, arr:%v, tm:%d, now:%d", arr, tm, now)
		return errdef.DRAW_ACTIVITY_ENDED
	}

	// 用户是否已发起过助力
	record, err := svc.draw.GetInitAssistanceRecord(userId, activityId)
	if err != nil {
		log.Log.Errorf("draw_trace: get init assistance record fail, toUserId:%s,  userId:%s, activityId:%s", toUserId, userId, activityId)
		return errdef.DRAW_GET_INIT_ASSISTANCE_FAIL
	}

	if itemId != record.ItemId {
		log.Log.Errorf("draw_trace: invalid param, clientItemId:%s, itemId:%s", itemId, record.ItemId)
		return errdef.INVALID_PARAMS
	}

	// 未发起过
	if record == nil {
		log.Log.Errorf("draw_trace: init assistance record not exists, toUserId:%s, activityId:%s", userId, activityId)
		return errdef.DRAW_INIT_ASSISTANCE_NOT_EXISTS
	}

	// 查看是否已助力过
	info, err := svc.draw.GetAssistanceByUserId(fmt.Sprint(record.Id), userId, activityId, toUserId)
	if err != nil {
		log.Log.Errorf("draw_trace: get assistance by toUserId fail, record.Id:%d, arr:%v, toUserId:%s", record.Id, arr, toUserId)
		return errdef.DRAW_GET_ASSISTANCE_REOCRD_FAIL
	}

	if info != nil {
		log.Log.Errorf("draw_trace: assistance already exists, record.Id:%d, arr:%v, toUserId:%s", record.Id, arr, toUserId)
		return errdef.DRAW_ASSISTANCE_ALREADY_EXISTS
	}

	// 获取助力总数
	total, err := svc.draw.GetFriendAssistTotal(fmt.Sprint(record.Id), userId, activityId)
	if err != nil {
		log.Log.Errorf("draw_trace: get friend assistance total fail, assistanceId:%d, userId:%s, activityId:%s,"+
			" err:%s", fmt.Sprint(record.Id), userId, activityId, err)
		return errdef.DRAW_FRIEND_ASSISTANCE_TOTAL_FAIL
	}

	// 助力是否已达上限
	if total == int64(record.AssistanceNum) {
		log.Log.Errorf("draw_trace: friend assistance full, total:%d, num:%d", total, record.AssistanceNum)
		return errdef.DRAW_FRIEND_ASSISTANCE_FULL
	}

	aid, _ := strconv.Atoi(activityId)
	assistanceInfo := &models.FriendAssistanceRecord{
		ActivityId:   aid,
		AssistanceId: record.Id,
		ItemId:       itemId,
		UserId:       userId,
		AssistUserId: toUserId,
		BeginTm:      record.BeginTm,
		EndTm:        record.EndTm,
		CreateAt:     now,
		UpdateAt:     now,
	}

	affected, err := svc.draw.AddFriendAssistanceRecord(assistanceInfo)
	if affected != 1 || err != nil {
		log.Log.Errorf("draw_trace: add friend assistance record fail, assistanceInfo:%+v, err:%s", assistanceInfo, err)
		return errdef.DRAW_FRIEND_ASSISTANCE_FAIL
	}

	if _, err := svc.draw.RecordAssistUserByRds(userId, toUserId, activityId, now); err != nil {
		log.Log.Errorf("draw_trace: record assist user by rds fail, err:%s", err)
	}

	return errdef.SUCCESS
}

func (svc *DrawModule) AesDecryptByAssistance(params string) (int, []string) {
	bts, _ := hex.DecodeString(params)
	aesInfo, err := util.AesDecrypt(bts, []byte(consts.AES_SECRET))
	if err != nil {
		log.Log.Errorf("draw_trace: aes decrypt fail, str:%s, err:%s", string(bts), err)
		return errdef.INVALID_PARAMS, []string{}
	}

	// 活动结束时间_用户id_藏品id_活动id
	arr := strings.Split(string(aesInfo), "_")
	if len(arr) != 4 {
		log.Log.Errorf("draw_trace: invalid params, arr:%+v", arr)
		return errdef.INVALID_PARAMS, []string{}
	}

	return errdef.SUCCESS, arr
}

// 获取助力详情页内容
func (svc *DrawModule) GetAssistanceDetail(params string) (int, *mdraw.AssistanceDetail) {
	userId := ""
	ok, err := jwt.Auth(svc.context)
	if ok && err == nil {
		userId = jwt.GetUserInfo(svc.context, consts.USER_ID)
	}

	code, arr := svc.AesDecryptByAssistance(params)
	if code != errdef.SUCCESS {
		return code, nil
	}

	// 助力结束时间 被助力的用户 藏品id 活动id
	endTm, toUserId, itemId, activityId := arr[0], arr[1], arr[2], arr[3]
	log.Log.Infof("draw_trace: endTm:%s, toUserId:%s, itemId:%s, activityId:%s", endTm, toUserId, itemId, activityId)
	// 用户是否已发起过助力
	record, err := svc.draw.GetInitAssistanceRecord(toUserId, activityId)
	if err != nil {
		log.Log.Errorf("draw_trace: get init assistance record fail, userId:%s, toUserId:%s, activityId:%s", userId, toUserId, activityId)
		return errdef.DRAW_GET_INIT_ASSISTANCE_FAIL, nil
	}

	if itemId != record.ItemId {
		log.Log.Errorf("draw_trace: invalid param, clientItemId:%s, itemId:%s", itemId, record.ItemId)
		return errdef.INVALID_PARAMS, nil
	}

	// 发起助力的用户信息
	toUInfo := svc.user.FindUserByUserid(toUserId)
	if toUInfo == nil {
		log.Log.Errorf("draw_trace: user not exists, userId:%s", toUserId)
		return errdef.USER_NOT_EXISTS, nil
	}

	code, list := svc.GetFriendAssistanceList(fmt.Sprint(record.Id), toUserId, activityId)
	if code != errdef.SUCCESS {
		return code, nil
	}

	now := int(time.Now().Unix())
	remainTm := record.EndTm - now
	if remainTm < 0 {
		remainTm = 0
	}

	detail := &mdraw.AssistanceDetail{
		UserId:         toUserId,
		Avatar:         toUInfo.Avatar,
		NickName:       toUInfo.NickName,
		RemainTm:       remainTm,
		AssistanceNum:  record.AssistanceNum,
		AssistedNum:    len(list),
		AssistanceList: list,
		// todo: 暂时写死 藏品id_活动id
		ChannelId: fmt.Sprintf("%s_%s", itemId, activityId),
	}

	if err := util.JsonFast.UnmarshalFromString(record.Detail, &detail.Content); err != nil {
		log.Log.Errorf("draw_trace: unmarshal from string fail, detail:%s, err:%s", record.Detail, err)
	}

	if userId == "" {
		return errdef.SUCCESS, detail
	}

	user := svc.user.FindUserByUserid(userId)
	if user != nil {
		detail.CurUserId = user.UserId
		detail.CurAvatar = user.Avatar
	}

	if userId == toUserId {
		return errdef.SUCCESS, detail
	}

	// 查看是否已助力过
	info, err := svc.draw.GetAssistanceByUserId(fmt.Sprint(record.Id), toUserId, activityId, userId)
	if err != nil {
		log.Log.Errorf("draw_trace: get assistance by userId fail, record.Id:%d, arr:%v, userId:%s", record.Id, arr, userId)
	}

	if info != nil {
		detail.HasAssistance = true
	}

	return errdef.SUCCESS, detail
}

func (svc *DrawModule) GetFriendAssistanceList(assistanceId, toUserId, activityId string) (int, []*mdraw.AssistanceUserInfo) {
	cols := "assist_user_id"
	list, err := svc.draw.FindFriendAssistList(cols, assistanceId, toUserId, activityId)
	if err != nil {
		log.Log.Errorf("draw_trace: find friend assistance list fail, recordId:%d, toUserId:%s, activityId:%s, err:%s",
			assistanceId, toUserId, activityId, err)
		return errdef.DRAW_GET_ALL_ASSISTANCE_FAIL, nil
	}

	if len(list) > 0 {
		assistanceList := make([]*mdraw.AssistanceUserInfo, len(list))
		for index, item := range list {
			assistanceInfo := &mdraw.AssistanceUserInfo{}
			uInfo := svc.user.FindUserByUserid(item)
			if uInfo != nil {
				assistanceInfo.UserId = uInfo.UserId
				assistanceInfo.NickName = uInfo.NickName
				assistanceInfo.Avatar = uInfo.Avatar
			}

			assistanceList[index] = assistanceInfo

		}

		return errdef.SUCCESS, assistanceList
	}

	return errdef.SUCCESS, []*mdraw.AssistanceUserInfo{}
}

// 获取活动列表
func (svc *DrawModule) GetActivityList() ([]*models.DrawLotsActivity, int64, error) {
	condition := "status = 1 and activity_type=0"
	return svc.draw.FindActivityList(condition, 0, 5)
}

// 获取抽签结果
func (svc *DrawModule) GetDrawResult(activityId, itemId string) int {
	defer svc.Engine.Close()
	collection, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil || collection == nil {
		log.Log.Errorf("draw_trace: collection not exists, itemId:%s, err:%s", itemId, err)
		return errdef.COLLECTION_NOT_EXISTS
	}

	// 藏品未上架
	if collection.Status != 0 {
		log.Log.Errorf("draw_trace: collection status:%d", collection.Status)
		return errdef.ERROR
	}

	// 获取所有预约用户
	//users, err := svc.collection.GetAppointmentTotalByRds(itemId)
	//if err != nil {
	//	log.Log.Errorf("draw_trace: get appointment user by rds fail, itemId:%s, err:%s", itemId, err)
	//	return errdef.ERROR
	//}

	activity, err := svc.draw.GetDrawLotsActivityById(activityId)
	if activity == nil || err != nil {
		log.Log.Errorf("draw_trace: get draw lots activity by id fail, activityId:%s, err:%s", activityId, err)
		return errdef.DRAW_ACTIVITY_NOT_EXISTS
	}

	if activity.ItemId != itemId {
		log.Log.Errorf("draw_trace: invalid itemId, activityItemId:%s, itemId:%s", activity.ItemId, itemId)
		return errdef.INVALID_PARAMS
	}

	if activity.Status == 2 {
		log.Log.Infof("draw_trace: draw process already success, activityId:%d, itemId:%s,", activity.Id, activity.ItemId)
		return errdef.SUCCESS
	}

	now := int(time.Now().Unix())
	if now < collection.EndAppointmentTm || now > collection.AdvancePurchaseTm {
		log.Log.Errorf("draw_trace: invalid exec tm, now:%d, endTm:%d, advancePurchaseTm:%d", now,
			collection.EndAppointmentTm, collection.AdvancePurchaseTm)
		return errdef.ERROR
	}
	//
	var totalNum int
	total, err := svc.collection.GetAppointmentNumByCollection(itemId)
	if err != nil {
		log.Log.Errorf("draw_trace: get appointment num by collection fail, itemId:%s, err:%s", itemId, err)
		return errdef.ERROR
	}

	totalNum = int(total)
	//totalNum, err = svc.collection.GetAppointmentTotalByRds(itemId)
	//if totalNum == 0 || err != nil {
	//	log.Log.Errorf("draw_trace: get appointment total by rds fail, itemId:%s, err:%s", itemId, err)
	//	total, err := svc.collection.GetAppointmentNumByCollection(itemId)
	//	if err != nil {
	//		log.Log.Errorf("draw_trace: get appointment num by collection fail, itemId:%s, err:%s", itemId, err)
	//		return errdef.ERROR
	//	}
	//
	//	totalNum = int(total)
	//}

	if totalNum == 0 {
		log.Log.Infof("draw_trace: appointment num 0, itemId:%", itemId)
		return errdef.SUCCESS
	}

	// 中签概率 = 中签总数 / 预约总数 保留两位小数 万分之N
	rate := int(util.Decimal((float64(activity.WinLotteryTotal) / float64(totalNum)) * 10000))
	log.Log.Infof("rate:%d, total:%d, totalNum:%d", rate, activity.WinLotteryTotal, totalNum)
	if rate >= 10000 {
		rate = 10000
	}

	// 预约人数 <= 设置的中签人数  直接写入中签结果
	if totalNum <= activity.WinLotteryTotal {
		// 获取所有预约用户
		users, err := svc.collection.GetAppointmentUsers(itemId)
		if err != nil {
			log.Log.Errorf("draw_trace: get appointment user by rds fail, itemId:%s, err:%s", itemId, err)
			return errdef.ERROR
		}

		for _, userId := range users {
			ok, status := svc.UserLotteryProcess(activity.Id, rate, totalNum, activity.WinLotteryTotal, now, collection.AdvancePurchaseTm,
				collection.SaleTime, collection.ItemId, userId)
			if !ok && status == 1 {
				break
			}

			if !ok {
				continue
			}
		}

	} else {
		for i := 0; i < totalNum; i++ {
			userId, err := svc.collection.SPopAppointmentUser(itemId)
			if err != nil {
				log.Log.Errorf("draw_trace: spop appointment user fail, err:%s", err)
				continue
			}

			ok, status := svc.UserLotteryProcess(activity.Id, rate, totalNum, activity.WinLotteryTotal, now, collection.AdvancePurchaseTm,
				collection.SaleTime, collection.ItemId, userId)
			if !ok && status == 1 {
				if _, err := svc.collection.SAddAppointmentUserByRds(userId, itemId); err != nil {
					log.Log.Errorf("collection_trace: record appointment user by rds fail, userId:%s, itemId:%s, err:%s", userId, itemId, err)
				}

				break
			}

			if !ok {
				if _, err := svc.collection.SAddAppointmentUserByRds(userId, itemId); err != nil {
					log.Log.Errorf("collection_trace: record appointment user by rds fail, userId:%s, itemId:%s, err:%s", userId, itemId, err)
				}

				continue
			}
		}
	}

	winTotal, err := svc.draw.GetTotalWinUser(activity.Id, itemId)
	if err != nil {
		log.Log.Errorf("draw_trace: get total win user fail, activityId:%d, itemId:%s, err:%s", activity.Id, itemId, err)
		return errdef.SUCCESS
	}

	// 如果中签人数 >= 设置的中签人数 || 中签人数 == 预约人数
	if winTotal >= activity.WinLotteryTotal || winTotal == totalNum {
		log.Log.Infof("draw_trace: lottery process success, activityId:%s, itemId:%s", activityId, itemId)
		// 2 表示完成抽签流程
		activity.Status = 2
		str, _ := util.JsonFast.MarshalToString(activity)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("collection_trace: string to map fail, err:%s", err)
		}

		affected, err := svc.draw.UpdateDrawLotsActivity(svc.Engine, fmt.Sprint(activityId), "status", mp)
		if affected != 1 || err != nil {
			log.Log.Errorf("draw_trace: update draw lots activity fail, activity:%+v, err:%s", activity, err)
		}

	}

	if winTotal < activity.WinLotteryTotal {
		log.Log.Infof("draw_trace: curWinTotal:%d, winTotal:%d, itemId:%s", winTotal, activity.WinLotteryTotal, activity.ItemId)
		//time.Sleep(5 * time.Second)
		//return svc.GetDrawResult(activityId, itemId)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

var drawInfo = []bool{
	true,
}

// 用户抽签流程
func (svc *DrawModule) UserLotteryProcess(activityId, rate, totalNum, winLotteryTotal, now, advancePurchaseTm, saleTime int, itemId, userId string) (bool, int) {
	// 是否已中签
	ok, err := svc.draw.HasWinLottery(activityId, itemId, userId)
	if err != nil {
		log.Log.Errorf("draw_trace: get draw result fail, userId:%s, itemId:%s, activityId:%d, err:%s",
			userId, itemId, activityId, err)
		return false, 0
	}

	if ok {
		log.Log.Infof("draw_trace: user already win lottery, userId:%s, itemId:%s, activityId:%s",
			userId, itemId, activityId)
		return false, 0
	}

	// 用户是否已发起过助力
	record, err := svc.draw.GetInitAssistanceRecord(userId, fmt.Sprint(activityId))
	if err != nil {
		log.Log.Errorf("draw_trace: get init assistance record fail, userId:%s, activityId:%s", userId, activityId)
		return false, 0
	}

	var total int64
	if record != nil {
		// 获取助力总数
		total, err = svc.draw.GetFriendAssistTotal(fmt.Sprint(record.Id), userId, fmt.Sprint(activityId))
		if err != nil {
			log.Log.Errorf("draw_trace: get friend assistance total fail, assistanceId:%d, toUserId:%s, activityId:%s,"+
				" err:%s", fmt.Sprint(record.Id), userId, activityId, err)
			return false, 0
		}
	}

	detail := &mdraw.UserDrawDetail{
		UserId:         userId,
		AssistanceNum:  total,
		AppointmentNum: totalNum,
		BaseRate:       rate,
		RealRate:       rate,
	}

	if rate != 10000 && total > 0 {
		// 基础倍率 * （总助力人数 + 1）
		detail.RealRate = rate * int(total+1)
	}

	hasWin, prate := svc.LotteryProcess(detail.RealRate, winLotteryTotal)
	log.Log.Infof("draw_trace: generate randNum code:%d, userId:%s, hasWin:%t", prate.CurCode, userId, hasWin)
	// 优先购开启剩余时长
	remainTm := advancePurchaseTm - now
	// 剩余时长 > 10分钟 未中签直接返回
	if remainTm > 10*60 && hasWin == false {
		log.Log.Infof("draw_trace: user not winLottery, userId:%s, rate:%d, appointmentTotal:%d, total:%d, assistanceNum:%d",
			userId, detail.RealRate, totalNum, winLotteryTotal, detail.AssistanceNum)
		return false, 0
	}

	if remainTm <= 10*60 {
		log.Log.Infof("draw_trace: remainTm <= 600seconds itemId:%s, activityId:%d, generate randNum code:%d, userId:%s, hasWin:%t",
			itemId, activityId, prate.CurCode, userId, hasWin)
	}

	detail.RemainTm = remainTm
	// 如果 优先购时间 - 当前时间 <= 10分钟 中签人数还未抽完
	num, err := svc.draw.IncrWinLotteryNum(activityId, 1, itemId)
	if err != nil {
		log.Log.Errorf("draw_trace: incr win lottery num fail, activityId:%d, itemId:%s", activityId, itemId)
		return false, 0
	}

	if int(num) > winLotteryTotal {
		log.Log.Errorf("draw_trace: winLotteryNum full, activityId:%d, itemId:%s", activityId, itemId)
		return false, 1
	}

	detail.Prate = prate

	extra, _ := util.JsonFast.MarshalToString(detail)
	if err := svc.RecordDrawResult(activityId, now, itemId, userId, extra); err != nil {
		log.Log.Errorf("draw_trace: record draw result fail, userId:%s, itemId:%s, activityId:%d, err:%s", userId, itemId, activityId, err)
		return false, 0
	}

	log.Log.Infof("draw_trace: user winLottery, userId:%s, rate:%d, appointmentTotal:%d, total:%d, assistanceNum:%d",
		userId, detail.RealRate, totalNum, winLotteryTotal, detail.AssistanceNum)
	// 中签短信通知
	if err := mq.PushEventMsg(mq.NewEvent(userId, mq.WinLotteryEventInfo(itemId, saleTime),
		consts.EVENT_WIN_LOTTERY, advancePurchaseTm), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("draw_trace: push win lottery event fail, itemId:%s, userId:%s, err:%s", itemId, userId, err)
	}

	return true, 0
}

// 抽签流程
func (svc *DrawModule) LotteryProcess(rate, total int) (bool, *mdraw.Prate) {
	// 第一步 根据随机数匹配是否中签
	//r := rand.New(rand.NewSource(time.Now().UnixNano()))
	//code := r.Intn(10000)
	code := util.GenerateRandnum(0, 9999)

	var hasWin bool
	var rateInfo *mdraw.Prate

	if rate >= 10000 {
		rate = 10000
	}

	rateList := []mdraw.Prate{
		{rate, total, 0, rate, 0},
	}

	// 匹配是否中签
	for i, v := range drawInfo {
		rateInfo = &rateList[i]
		rateInfo.CurCode = code
		//rateInfo = rate
		// 满足中奖条件
		if code >= rateInfo.CodeA && code < rateInfo.CodeB {
			hasWin = v
			break
		}
	}

	return hasWin, rateInfo
}

// 记录抽签结果
func (svc *DrawModule) RecordDrawResult(activityId, now int, itemId, userId, extra string) error {
	result := &models.DrawResult{
		ItemId:     itemId,
		ActivityId: activityId,
		UserId:     userId,
		CreateAt:   now,
		UpdateAt:   now,
		Extra:      extra,
	}

	affected, err := svc.draw.AddDrawResult(result)
	if affected != 1 || err != nil {
		log.Log.Errorf("draw_trace: add draw result fail, result:%+v, err:%s", result, err)
		svc.draw.IncrWinLotteryNum(activityId, -1, itemId)
		return errors.New("add draw result fail")
	}

	// redis记录中签用户
	if _, err := svc.draw.RecordWinLotteryUser(activityId, itemId, userId); err != nil {
		log.Log.Errorf("draw_trace: record win lottery user fail, activityId:%d, itemId:%s, userId:%s, err:%s",
			activityId, itemId, userId, err)
	}

	return nil
}
