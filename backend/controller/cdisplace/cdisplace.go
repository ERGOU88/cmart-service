package cdisplace

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mcoupon"
	mdisplace "cmart-service/server/models/mdisplace"
	"cmart-service/server/models/msynthesis"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"time"
)

type DisplaceModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	displace   *mdisplace.DisplaceModel
	collection *mcollection.CollectionModel
	coupon     *mcoupon.CouponModel
}

func New(c *gin.Context) DisplaceModule {
	socket := dao.AppEngine.NewSession()
	return DisplaceModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		displace:   mdisplace.NewDisplaceModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		coupon:     mcoupon.NewCouponModel(socket),
		Engine:     socket,
	}
}

func (svc *DisplaceModule) AddDisplaceActivity(params *mdisplace.ActivityParams) int {
	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("displace_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	if len(params.Condition) == 0 || len(params.Config) == 0 || params.Activity == nil {
		log.Log.Errorf("displace_trace: invalid param, param:%+v", params)
		svc.Engine.Rollback()
		return errdef.INVALID_PARAMS
	}

	if params.OldActivityId > 0 {
		activity, err := svc.displace.GetActivityById(fmt.Sprint(params.OldActivityId))
		if activity == nil || err != nil {
			log.Log.Errorf("displace_trace: get activity fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}

		status := svc.GetActivityStatus(activity.BeginTm, activity.EndTm, int(time.Now().Unix()))
		if status != 0 && activity.Status == 1 {
			log.Log.Errorf("displace_trace: activity has begin, acId:%d, status:%d, err:%s", params.OldActivityId, status, err)
			svc.Engine.Rollback()
			return errdef.SYNTHESIS_CAN_NOT_EDIT
		}
	}

	if params.OldActivityId == 0 {
		if _, err := svc.displace.AddActivity(params.Activity); err != nil {
			log.Log.Errorf("displace_trace: add activity fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
	}

	if params.Activity.Id == 0 {
		params.Activity.Id = params.OldActivityId
	}

	now := int(time.Now().Unix())
	//ids := make([]int, len(list))
	newList := make([]models.DisplaceResultConfig, len(params.Config))
	for index, item := range params.Config {
		//if index == 0 {
		//	rate = list[index].MaxNum
		//}
		//
		//if index > 0 {
		//	rate += list[index].MaxNum - list[index - 1].MaxNum
		//}

		//if item.Id > 0 {
		//	ids[index] = item.Id
		//}

		info := models.DisplaceResultConfig{
			ActivityId:        params.Activity.Id,
			ResultImg:         item.ResultImg,
			ResultType:        item.ResultType,
			RelateId:          item.RelateId,
			RelateType:        item.RelateType,
			ResultName:        item.ResultName,
			AvailableQuantity: item.AvailableQuantity,
			Count:             item.Count,
			Status:            1,
			Title:             item.Title,
			CreateAt:          now,
			UpdateAt:          now,
		}

		newList[index] = info
	}

	params.Activity.CreateAt = now
	params.Activity.UpdateAt = now

	//if params.OldActivityId == 0 {

	affected, err := svc.displace.AddResultConfig(newList)
	if affected != int64(len(params.Config)) || err != nil {
		log.Log.Errorf("displace_trace: add prize list fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	newCondition := make([]models.DisplaceConditions, 0)
	for _, val := range params.Condition {
		condition := models.DisplaceConditions{}
		condition.ActivityId = params.Activity.Id
		condition.CreateAt = now
		condition.UpdateAt = now
		condition.Status = val.Status
		condition.Count = val.Count
		condition.ItemId = val.ItemId
		newCondition = append(newCondition, condition)
	}

	affected, err = svc.displace.AddDisplaceCondition(newCondition)
	if affected != int64(len(newCondition)) || err != nil {
		log.Log.Errorf("displace_trace: add prize list fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	//}

	if params.OldActivityId > 0 {

		str, _ := util.JsonFast.MarshalToString(params.Activity)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("displace_trace: string to map fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}

		if _, err := svc.displace.UpdateActivity(fmt.Sprint(params.OldActivityId), "", mp); err != nil {
			log.Log.Errorf("displace_trace: update activity fail, id:%d, err:%s", params.OldActivityId, err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}

		if err := svc.displace.UpdateResultConfig(now, fmt.Sprint(params.OldActivityId)); err != nil {
			log.Log.Errorf("displace_trace: update result config fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}

		if err := svc.displace.UpdateDisplaceCondition(now, fmt.Sprint(params.OldActivityId)); err != nil {
			log.Log.Errorf("displace_trace: update conditions fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
	}

	svc.Engine.Commit()

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("设置 置换配置, 配置信息:%+v", params))
	return errdef.SUCCESS
}

func (svc *DisplaceModule) GetActivityInfo(acId string) (int, *mdisplace.ActivityInfo) {
	detail := &mdisplace.ActivityInfo{}

	acInfo, err := svc.displace.GetActivityDetailById(acId)
	if err != nil {
		log.Log.Errorf("displace_trace: get activity fail, err:%s", err)
		return errdef.ERROR, nil
	}

	detail.Activity = acInfo

	conditions, err := svc.displace.GetConditionById(acId)
	if err != nil {
		log.Log.Errorf("displace_trace: get condition by id fail, err:%s", err)
		return errdef.ERROR, nil
	}

	detail.Condition = conditions

	results, err := svc.displace.GetResultConfigByActivityId(acId)
	if err != nil {
		log.Log.Errorf("displace_trace: get results by id fail, err:%s", err)
		return errdef.ERROR, nil
	}

	detail.Config = results

	return errdef.SUCCESS, detail
}

func (svc *DisplaceModule) SetActivityStatus(param *msynthesis.SetStatusParam) int {
	acInfo, err := svc.displace.GetActivityDetailById(fmt.Sprint(param.Id))
	if err != nil {
		log.Log.Errorf("displace_trace: get activity fail, err:%s", err)
		return errdef.ERROR
	}

	if acInfo == nil {
		log.Log.Errorf("displace_trace: get activity fail, id:%d, err:%s", param.Id, err)
		return errdef.ERROR
	}

	acInfo.Status = param.Status
	acInfo.UpdateAt = int(time.Now().Unix())
	str, _ := util.JsonFast.MarshalToString(acInfo)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("displace_trace: string to map fail, err:%s", err)
		return errdef.ERROR
	}

	if _, err := svc.displace.UpdateActivity(fmt.Sprint(param.Id), "status, update_at", mp); err != nil {
		log.Log.Errorf("displace_trace: update activity fail, err:%s", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *DisplaceModule) GetActivityList(page, size int) (int, int64, []*mdisplace.ActivityDetailByBackend) {
	offset := (page - 1) * size
	list, err := svc.displace.GetActivityListByBackend(offset, size)
	if err != nil {
		log.Log.Errorf("displace_trace: get activity list fail, err:%s", err)
		return errdef.ERROR, 0, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, 0, []*mdisplace.ActivityDetailByBackend{}
	}

	now := int(time.Now().Unix())
	for _, item := range list {
		conditions, err := svc.displace.GetConditionById(fmt.Sprint(item.Id))
		if err != nil {
			log.Log.Errorf("displace_trace: get condition by id fail, err:%s", err)
		}

		if conditions != nil {
			for _, items := range conditions {
				collection, err := svc.collection.GetCollectionByItemId(items.ItemId)
				if collection != nil && err == nil {
					item.ConditionName = collection.CollectionName
					item.ItemId = collection.ItemId
					item.Count = items.Count
				}
			}
		}

		item.ResultInfo = make(map[int][]mdisplace.ResultInfo, 0)
		item.ActivityStatus = svc.GetActivityStatus(item.BeginTm, item.EndTm, now)

		results, err := svc.displace.GetResultConfigByActivityId(fmt.Sprint(item.Id))
		if results == nil || err != nil {
			log.Log.Errorf("displace_trace: get results fail, id:%d, err:%s", item.Id, err)
			continue
		}

		for _, result := range results {
			item.RealQuota = result.Count
			item.Ratio = fmt.Sprintf("%d:%d", item.Count, result.AvailableQuantity)
			res := mdisplace.ResultInfo{}
			switch result.ResultType {
			// 成功
			case 0:
				// 关联类型 0 藏品 1 抽奖券 2 抽签券 3 批量券
				switch result.RelateType {
				case 0:
					collection, err := svc.collection.GetCollectionByItemId(result.RelateId)
					if collection != nil && err == nil {
						res.SuccessName = collection.CollectionName
					}

					total, err := svc.displace.GetResultRecordTotalByType(0, result.Id)
					if err != nil {
						log.Log.Errorf("displace_trace: get result record total by type fail, err:%s", err)
					}

					res.SuccessNum = int(total) * result.AvailableQuantity
				case 1, 2, 3:
					batch, err := svc.coupon.GetCouponBatchById(result.RelateId)
					if batch != nil && err == nil {
						res.SuccessName = batch.CouponName
					}

					total, err := svc.displace.GetResultRecordTotalByType(0, result.Id)
					if err != nil {
						log.Log.Errorf("displace_trace: get result record total by type fail, err:%s", err)
					}

					res.SuccessNum = int(total) * result.AvailableQuantity
				}
			}

			value, ok := item.ResultInfo[result.ResultType]
			if !ok {
				value = make([]mdisplace.ResultInfo, 0)
			}

			value = append(value, res)

			item.ResultInfo[result.ResultType] = value
		}

	}

	total, err := svc.displace.GetActivityTotal()
	if err != nil {
		log.Log.Errorf("displace_trace: get activity total fail, err:%s", err)
	}

	return errdef.SUCCESS, total, list
}

func (svc *DisplaceModule) GetActivityStatus(beginTm, endTm, now int) int {
	// 活动进行中
	if now >= beginTm && now < endTm {
		return 1
	}

	// 活动已结束
	if now >= endTm {
		return 2
	}

	return 0
}

func (svc *DisplaceModule) DestructionSummary() (int, []*mdisplace.DestructionSummary) {
	list, err := svc.displace.GetDestructionSummary()
	if err != nil {
		return errdef.ERROR, nil
	}

	for _, item := range list {
		collection, err := svc.collection.GetCollectionByItemId(item.ItemId)
		if collection != nil && err == nil {
			item.Name = collection.CollectionName
		}
	}

	return errdef.SUCCESS, list
}

func (svc *DisplaceModule) GetDisplaceRecord(page, size int) (int, []*mdisplace.DisplaceResultRecord, int64) {
	offset := (page - 1) * size
	list, err := svc.displace.GetDisplaceRecord(offset, size)
	if err != nil {
		return errdef.ERROR, nil, 0
	}

	if list == nil {
		return errdef.SUCCESS, []*mdisplace.DisplaceResultRecord{}, 0
	}

	for _, item := range list {
		condition, err := svc.displace.GetResultConditionById(item.ResultId)
		if err != nil {
			log.Log.Errorf("displace_trace: get result condition by id fail, id:%d, err:%s", item.ResultId, err)
		}

		if err == nil && condition != nil {
			activity, err := svc.displace.GetActivityById(fmt.Sprint(condition.ActivityId))
			if err != nil {
				log.Log.Errorf("displace_trace: get activity by id fail, id:%d, err:%s", condition.ActivityId, err)
			}

			if activity != nil && err == nil {
				item.ActivityId = activity.Id
				item.ActivityName = activity.Title
			}
		}

		user := svc.user.FindUserByUserid(item.UserId)
		if user != nil {
			item.MobileNum = user.MobileNum
		}
	}

	total, err := svc.displace.GetDisplaceRecordTotal()
	if err != nil {
		log.Log.Errorf("displace_trace: get displace record total fail, err:%s", err)
	}

	return errdef.SUCCESS, list, total
}

func (svc *DisplaceModule) GetDestructionRecord(id string) (int, []*mdisplace.NftCollectionCasting) {
	result, err := svc.displace.GetResultRecordById(id)
	if result == nil || err != nil {
		log.Log.Errorf("displace_trace: get result record by id fail, id:%d, err:%s", id, err)
		return errdef.ERROR, nil
	}

	var castingIds []string
	if err := util.JsonFast.Unmarshal([]byte(result.DestructionIds), &castingIds); err != nil {
		log.Log.Errorf("displace_trace: unmarshal fail, err:%s", err)
		return errdef.ERROR, nil
	}

	list, err := svc.displace.GetCastingInfoByIds(castingIds)
	if err != nil {
		return errdef.ERROR, nil
	}

	if list == nil {
		return errdef.SUCCESS, []*mdisplace.NftCollectionCasting{}
	}

	for _, item := range list {
		collection, err := svc.collection.GetCollectionByItemId(item.ItemId)
		if collection != nil && err == nil {
			item.Name = collection.CollectionName
		}

		record, err := svc.displace.GetCirculationRecordByCastingId(fmt.Sprint(item.Id))
		if record != nil && err == nil {
			item.UpdateAt = record.UpdateAt
		}
	}

	return errdef.SUCCESS, list
}
