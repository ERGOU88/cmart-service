package cactivity

import (
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mdraw"
	"cmart-service/server/models/muser"
	"cmart-service/server/global/backend/log"
	"fmt"
)

type ActivityModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	collection *mcollection.CollectionModel
	user       *muser.UserModel
	draw       *mdraw.DrawModel
}

func New(c *gin.Context) ActivityModule {
	socket := dao.AppEngine.NewSession()
	return ActivityModule{
		context:    c,
		collection: mcollection.NewCollectionModel(socket),
		user:       muser.NewUserModel(socket),
		draw:       mdraw.NewDrawModel(),
		Engine:     socket,
	}
}

// 获取活动列表
func (svc *ActivityModule) GetActivityList(page, size int) (int, []*mdraw.ActivityDetail, int64) {
	offset := (page - 1) * size
	list, total, err := svc.draw.FindActivityList("", offset, size)
	if err != nil {
		log.Log.Errorf("activity_trace: get activity list fail, err:%s", err)
		return errdef.ERROR, nil, 0
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mdraw.ActivityDetail{}, 0
	}

	res := make([]*mdraw.ActivityDetail, len(list))
	for index, item := range list {
		info := &mdraw.ActivityDetail{
			Id:  item.Id,
			ItemId: item.ItemId,
			Title: item.Title,
			Introduction: item.Introduction,
			BeginTm: item.BeginTm,
			EndTm: item.PublishTm,
			ActivityType: item.ActivityType,
			WinLotteryTotal: item.WinLotteryTotal,
			Status: item.Status,
			CreateAt: item.CreateAt,
			UpdateAt: item.UpdateAt,
			ChannelId: fmt.Sprintf("%s_%d", item.ItemId, item.Id),
		}

		collection, err := svc.collection.GetCollectionByItemId(item.ItemId)
		if err != nil {
			log.Log.Errorf("activity_trace: get collection by itemId fail, itemId:%s, err:%s", item.ItemId, err)
		}

		if collection != nil {
			info.ItemName = collection.CollectionName
		}

		info.PartakeNum, err = svc.collection.GetAppointmentNumByCollection(item.ItemId)
		if err != nil {
			log.Log.Errorf("activity_trace: get appointment num by collection fail, itemId:%s, activityId:%s, err:%s",
				item.ItemId, item.Id, err)
		}

		info.WinLotteryNum, err = svc.draw.GetTotalWinUser(item.Id, item.ItemId)
		if err != nil {
			log.Log.Errorf("activity_trace: get total win user fail,itemId:%s, activityId:%s, err:%s",
				item.ItemId, item.Id, err)
		}

		info.AssistNum, err = svc.draw.GetTotalAssistByActivityId(fmt.Sprint(item.Id))
		if err != nil {
			log.Log.Errorf("activity_trace: get total assist by activityId fail, itemId:%s, activityId:%s, err:%s",
				item.ItemId, item.Id, err)
		}

		// 藏品id_活动id
		channelId := fmt.Sprintf("%s_%d", item.ItemId, item.Id)
		ulist, err := svc.user.FindUserListByChannelId("user_id", channelId)
		if err != nil {
			log.Log.Errorf("activity_trace: find user list by channelId fail, channelId:%s,  err:%s", channelId, err)
		}

		info.NewUserNum = len(ulist)
		res[index] = info
	}

	return errdef.SUCCESS, res, total
}

// 通过活动id 获取 中签用户
func (svc *ActivityModule) GetLuckyUserByActivityId(activityId string, page, size int) (int, []string, int64) {
	if activityId == "" {
		return errdef.INVALID_PARAMS, []string{}, 0
	}

	activity, err := svc.draw.GetDrawLotsActivityById(activityId)
	if err != nil {
		log.Log.Errorf("activity_trace: get activity by id fail, activityId:%s, err:%s", activityId, err)
		return errdef.ERROR, []string{}, 0
	}

	if activity == nil {
		log.Log.Errorf("activity_trace: activity not exists, activityId:%s", activityId)
		return errdef.DRAW_ACTIVITY_NOT_EXISTS, []string{}, 0
	}

	offset := (page - 1) * size
	results, total, err := svc.draw.FindDrawResultList(activityId, offset, size)
	if err != nil {
		log.Log.Errorf("activity_trace; find draw result list fail, activityId:%s, err:%s", activityId, err)
		return errdef.DRAW_GET_RESULT_FAIL, nil, 0
	}

	if len(results) == 0 {
		return errdef.SUCCESS, []string{}, 0
	}

	res := make([]string, 0)
	for _, item := range results {
		user := svc.user.FindUserByUserid(item.UserId)
		if user != nil {
			res = append(res, user.MobileNum)
		}
	}

	return errdef.SUCCESS, res, total
}
