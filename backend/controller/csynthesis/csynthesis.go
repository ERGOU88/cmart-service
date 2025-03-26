package csynthesis

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/msynthesis"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"time"
)

type SynthesisModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	synthesis  *msynthesis.SynthesisModel
	collection *mcollection.CollectionModel
}

func New(c *gin.Context) SynthesisModule {
	socket := dao.AppEngine.NewSession()
	return SynthesisModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		synthesis:  msynthesis.NewSynthesisModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		Engine:     socket,
	}
}

func (svc *SynthesisModule) AddSynthesisActivity(params *msynthesis.ActivityParams) int {
	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("synthesis_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	if len(params.Condition) == 0 || len(params.Config) == 0 || params.Activity == nil {
		svc.Engine.Rollback()
		return errdef.INVALID_PARAMS
	}

	if params.OldActivityId > 0 {
		activity, err := svc.synthesis.GetActivityById(fmt.Sprint(params.OldActivityId))
		if activity == nil || err != nil {
			log.Log.Errorf("synthesis_trace: get activity fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}

		status := svc.GetActivityStatus(activity.BeginTm, activity.EndTm, int(time.Now().Unix()))
		if status != 0 && activity.Status == 1 {
			log.Log.Errorf("synthesis_trace: activity has begin, acId:%d, status:%d, err:%s", params.OldActivityId, status, err)
			svc.Engine.Rollback()
			return errdef.SYNTHESIS_CAN_NOT_EDIT
		}
	}

	if params.OldActivityId == 0 {
		if _, err := svc.synthesis.AddActivity(params.Activity); err != nil {
			log.Log.Errorf("synthesis_trace: add activity fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
	}

	if params.Activity.Id == 0 {
		params.Activity.Id = params.OldActivityId
	}

	now := int(time.Now().Unix())
	rate := 0
	//ids := make([]int, len(list))
	newList := make([]models.SynthesisResultConfig, len(params.Config))
	for index, item := range params.Config {
		rate += item.MaxNum - item.MinNum + 1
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

		info := models.SynthesisResultConfig{
			ActivityId: params.Activity.Id,
			ResultImg:  item.ResultImg,
			ResultType: item.ResultType,
			RelateId:   item.RelateId,
			ResultName: item.ResultName,
			MaxNum:     item.MaxNum,
			MinNum:     item.MinNum,
			Count:      item.Count,
			Rate:       item.Rate,
			Status:     1,
			Title:      item.Title,
			CreateAt:   now,
			UpdateAt:   now,
		}

		newList[index] = info
	}

	if rate != 10000 {
		log.Log.Errorf("synthesis_trace: invalid rate, rate:%v", rate)
		svc.Engine.Rollback()
		return errdef.INVALID_PARAMS
	}

	params.Activity.CreateAt = now
	params.Activity.UpdateAt = now

	//if params.OldActivityId == 0 {

	affected, err := svc.synthesis.AddResultConfig(newList)
	if affected != int64(len(params.Config)) || err != nil {
		log.Log.Errorf("synthesis_trace: add prize list fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	newCondition := make([]models.SynthesisConditions, len(params.Condition))
	for _, val := range params.Condition {
		condition := models.SynthesisConditions{}
		condition.ActivityId = params.Activity.Id
		condition.CreateAt = now
		condition.UpdateAt = now
		condition.Status = val.Status
		condition.Count = val.Count
		condition.ItemId = val.ItemId
		condition.NeedDestruction = val.NeedDestruction
		newCondition = append(newCondition, condition)
	}

	affected, err = svc.synthesis.AddSynthesisCondition(newCondition)
	if affected != int64(len(newCondition)) || err != nil {
		log.Log.Errorf("synthesis_trace: add prize list fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	//}

	if params.OldActivityId > 0 {

		str, _ := util.JsonFast.MarshalToString(params.Activity)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("synthesis_trace: string to map fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}

		if _, err := svc.synthesis.UpdateActivity(fmt.Sprint(params.OldActivityId), "", mp); err != nil {
			log.Log.Errorf("synthesis_trace: update activity fail, id:%d, err:%s", params.OldActivityId, err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}

		if err := svc.synthesis.UpdateResultConfig(now, fmt.Sprint(params.OldActivityId)); err != nil {
			log.Log.Errorf("synthesis_trace: update result config fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}

		if err := svc.synthesis.UpdateSynthesisCondition(now, fmt.Sprint(params.OldActivityId)); err != nil {
			log.Log.Errorf("synthesis_trace: update conditions fail, err:%s", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
	}

	svc.Engine.Commit()

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("设置合成配置, 配置信息:%+v", params))
	return errdef.SUCCESS
}

func (svc *SynthesisModule) GetActivityInfo(acId string) (int, *msynthesis.ActivityInfo) {
	detail := &msynthesis.ActivityInfo{}

	acInfo, err := svc.synthesis.GetActivityDetailById(acId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get activity fail, err:%s", err)
		return errdef.ERROR, nil
	}

	detail.Activity = acInfo

	conditions, err := svc.synthesis.GetConditionById(acId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get condition by id fail, err:%s", err)
		return errdef.ERROR, nil
	}

	detail.Condition = conditions

	results, err := svc.synthesis.GetResultConfigByActivityId(acId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get results by id fail, err:%s", err)
		return errdef.ERROR, nil
	}

	detail.Config = results

	return errdef.SUCCESS, detail
}

func (svc *SynthesisModule) SetActivityStatus(param *msynthesis.SetStatusParam) int {
	acInfo, err := svc.synthesis.GetActivityDetailById(fmt.Sprint(param.Id))
	if err != nil {
		log.Log.Errorf("synthesis_trace: get activity fail, err:%s", err)
		return errdef.ERROR
	}

	if acInfo == nil {
		log.Log.Errorf("synthesis_trace: get activity fail, id:%d, err:%s", param.Id, err)
		return errdef.ERROR
	}

	acInfo.Status = param.Status
	acInfo.UpdateAt = int(time.Now().Unix())
	str, _ := util.JsonFast.MarshalToString(acInfo)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("synthesis_trace: string to map fail, err:%s", err)
		return errdef.ERROR
	}

	if _, err := svc.synthesis.UpdateActivity(fmt.Sprint(param.Id), "status, update_at", mp); err != nil {
		log.Log.Errorf("synthesis_trace: update activity fail, err:%s", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *SynthesisModule) GetActivityList(page, size int) (int, int64, []*msynthesis.ActivityDetailByBackend) {
	offset := (page - 1) * size
	list, err := svc.synthesis.GetActivityListByBackend(offset, size)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get activity list fail, err:%s", err)
		return errdef.ERROR, 0, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, 0, []*msynthesis.ActivityDetailByBackend{}
	}

	now := int(time.Now().Unix())
	for _, item := range list {
		item.ResultInfo = make(map[int][]msynthesis.ResultInfo, 0)
		item.ActivityStatus = svc.GetActivityStatus(item.BeginTm, item.EndTm, now)

		results, err := svc.synthesis.GetResultConfigByActivityId(fmt.Sprint(item.Id))
		if results == nil || err != nil {
			log.Log.Errorf("synthesis_trace: get results fail, id:%d, err:%s", item.Id, err)
			continue
		}

		for _, result := range results {
			res := msynthesis.ResultInfo{}
			switch result.ResultType {
			// 失败
			case 0:
				res.FailRate = result.Rate
				total, err := svc.synthesis.GetResultRecordTotalByType(0, result.Id)
				if err != nil {
					log.Log.Errorf("synthesis_trace: get result record total by type fail, err:%s", err)
				}

				res.FailNum = int(total)
				// 中止
			case 1:
				res.StopRate = result.Rate
				total, err := svc.synthesis.GetResultRecordTotalByType(1, result.Id)
				if err != nil {
					log.Log.Errorf("synthesis_trace: get result record total by type fail, err:%s", err)
				}

				res.StopNum = int(total)
			// 成功
			case 2:
				res.SuccessRate = result.Rate
				collection, err := svc.collection.GetCollectionByItemId(result.RelateId)
				if collection != nil && err == nil {
					res.SuccessName = collection.CollectionName
				}

				total, err := svc.synthesis.GetResultRecordTotalByType(2, result.Id)
				if err != nil {
					log.Log.Errorf("synthesis_trace: get result record total by type fail, err:%s", err)
				}

				res.SuccessNum = int(total)
			// 变异
			case 3:
				res.MutationRate = result.Rate
				collection, err := svc.collection.GetCollectionByItemId(result.RelateId)
				if collection != nil && err == nil {
					res.MutationName = collection.CollectionName
				}

				total, err := svc.synthesis.GetResultRecordTotalByType(3, result.Id)
				if err != nil {
					log.Log.Errorf("synthesis_trace: get result record total by type fail, err:%s", err)
				}

				res.MutationNum = int(total)
			}

			value, ok := item.ResultInfo[result.ResultType]
			if !ok {
				value = make([]msynthesis.ResultInfo, 0)
			}

			value = append(value, res)

			item.ResultInfo[result.ResultType] = value
		}

	}

	total, err := svc.synthesis.GetActivityTotal()
	if err != nil {
		log.Log.Errorf("synthesis_trace: get activity total fail, err:%s", err)
	}

	return errdef.SUCCESS, total, list
}

func (svc *SynthesisModule) GetActivityStatus(beginTm, endTm, now int) int {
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

func (svc *SynthesisModule) DestructionSummary() (int, []*msynthesis.DestructionSummary) {
	list, err := svc.synthesis.GetDestructionSummary()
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

func (svc *SynthesisModule) GetSynthesisRecord(page, size int) (int, []*msynthesis.SynthesisResultRecord, int64) {
	offset := (page - 1) * size
	list, err := svc.synthesis.GetSynthesisRecord(offset, size)
	if err != nil {
		return errdef.ERROR, nil, 0
	}

	if list == nil {
		return errdef.SUCCESS, []*msynthesis.SynthesisResultRecord{}, 0
	}

	for _, item := range list {
		condition, err := svc.synthesis.GetResultConditionById(item.ResultId)
		if err != nil {
			log.Log.Errorf("synthesis_trace: get result condition by id fail, id:%d, err:%s", item.ResultId, err)
		}

		if err == nil && condition != nil {
			activity, err := svc.synthesis.GetActivityById(fmt.Sprint(condition.ActivityId))
			if err != nil {
				log.Log.Errorf("synthesis_trace: get activity by id fail, id:%d, err:%s", condition.ActivityId, err)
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

	total, err := svc.synthesis.GetSynthesisRecordTotal()
	if err != nil {
		log.Log.Errorf("synthesis_trace: get synthesis record total fail, err:%s", err)
	}

	return errdef.SUCCESS, list, total
}

func (svc *SynthesisModule) GetDestructionRecord(id string) (int, []*msynthesis.NftCollectionCasting) {
	result, err := svc.synthesis.GetResultRecordById(id)
	if result == nil || err != nil {
		log.Log.Errorf("synthesis_trace: get result record by id fail, id:%d, err:%s", id, err)
		return errdef.ERROR, nil
	}

	var castingIds []string
	if err := util.JsonFast.Unmarshal([]byte(result.DestructionIds), &castingIds); err != nil {
		log.Log.Errorf("synthesis_trace: unmarshal fail, err:%s", err)
		return errdef.ERROR, nil
	}

	list, err := svc.synthesis.GetCastingInfoByIds(castingIds)
	if err != nil {
		return errdef.ERROR, nil
	}

	if list == nil {
		return errdef.SUCCESS, []*msynthesis.NftCollectionCasting{}
	}

	for _, item := range list {
		collection, err := svc.collection.GetCollectionByItemId(item.ItemId)
		if collection != nil && err == nil {
			item.Name = collection.CollectionName
		}

		record, err := svc.synthesis.GetCirculationRecordByCastingId(fmt.Sprint(item.Id))
		if record != nil && err == nil {
			item.UpdateAt = record.UpdateAt
		}
	}

	return errdef.SUCCESS, list
}
