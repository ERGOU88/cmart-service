package csynthesis

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mconfigure"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/msale"
	"cmart-service/server/models/msynthesis"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/util"
	"fmt"
	//"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strings"
	"time"
)

type SynthesisModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	collection *mcollection.CollectionModel
	synthesis  *msynthesis.SynthesisModel
	config     *mconfigure.ConfigModel
	notify     *mnotify.NotifyModel
	sale       *msale.SaleModel
}

func New(c *gin.Context) SynthesisModule {
	socket := dao.AppEngine.NewSession()
	return SynthesisModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		synthesis:  msynthesis.NewSynthesisModel(socket),
		config:     mconfigure.NewConfigModel(socket),
		notify:     mnotify.NewNotifyModel(socket),
		sale:       msale.NewSaleModel(socket),
		Engine:     socket,
	}
}

// 获取合成活动列表
func (svc *SynthesisModule) GetActivityList(page, size int) (int, []*msynthesis.ActivityDetail, int64) {
	offset := (page - 1) * size
	condition := fmt.Sprint("status=1")
	list, total, err := svc.synthesis.FindActivityList(condition, offset, size)
	if err != nil {
		log.Log.Errorf("synthesis_trace: find activity list fail, err:%s", err)
		return errdef.SYNTHESIS_LIST_FAIL, nil, 0
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*msynthesis.ActivityDetail{}, 0
	}

	now := int(time.Now().Unix())
	for _, item := range list {
		// 活动结束时间_用户id_藏品id_活动id
		p, err := util.AesEncrypt([]byte(fmt.Sprintf("%d", item.Id)), []byte(consts.AES_SECRET))
		if err != nil {
			log.Log.Errorf("synthesis_trace: ase encrypt fail, activityId:%s, endTm:%d, err:%s", item.Id, item.EndTm, err)
			//return errdef.SYNTHESIS_LIST_FAIL, nil, 0
		}

		item.ReqParam = fmt.Sprintf("%x", string(p))
		item.ActivityStatus = svc.GetActivityStatus(item.BeginTm, item.EndTm, now)
	}

	return errdef.SUCCESS, list, total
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

func (svc *SynthesisModule) GetActivityDetail(id, userId string) (int, *msynthesis.ActivityDetail) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("synthesis_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	detail, err := svc.synthesis.GetActivityById(id)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get activity by id fail, id:%s, err:%s", id, err)
		return errdef.SYNTHESIS_ACTIVITY_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("synthesis_trace: get activity by id fail, id:%s, err:%s", id, err)
		return errdef.SYNTHESIS_ACTIVITY_FAIL, nil
	}

	if detail.Status != 1 {
		return errdef.SYNTHESIS_ACTIVITY_CLOSED, nil
	}

	now := int(time.Now().Unix())
	collection, err := svc.collection.GetCollectionByItemId(detail.ItemId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get collection fail, itemId:%s, err:%s", detail.ItemId, err)
		return errdef.SYNTHESIS_ACTIVITY_FAIL, nil
	}

	if collection == nil {
		log.Log.Errorf("synthesis_trace: collection not found, itemId:%s", detail.ItemId)
		return errdef.SYNTHESIS_ACTIVITY_FAIL, nil
	}

	var code int
	code, detail.Condition = svc.GenSynthesisCondition(fmt.Sprint(detail.Id))
	if code != errdef.SUCCESS {
		return code, nil
	}

	detail.CollectionInfo = svc.GenCollectionInfo(userId, collection)
	detail.ActivityStatus = svc.GetActivityStatus(detail.BeginTm, detail.EndTm, now)

	return errdef.SUCCESS, detail
}

func (svc *SynthesisModule) GenSynthesisCondition(acId string) (int, []*msynthesis.SynthesisCondition) {
	list, err := svc.synthesis.GetSynthesisConditionById(acId)
	if err != nil {
		log.Log.Errorf("synthesis_trace- get condition fail, id:%s, err:%s", acId, err)
		return errdef.SYNTHESIS_CONDITION_FAIL, nil
	}

	for _, item := range list {
		collection, err := svc.collection.GetCollectionByItemId(item.ItemId)
		if collection == nil || err != nil {
			log.Log.Errorf("synthesis_trace: get collection fail, itemId:%s", item.ItemId)
			continue
		}

		item.NeedDestruction = 0
		item.Prvurl = collection.CollectionImage
		item.Name = collection.CollectionName
	}

	return errdef.SUCCESS, list
}

func (svc *SynthesisModule) GenCollectionInfo(userId string, detail *models.NftCollection) *msynthesis.CollectionDetail {
	collection := &msynthesis.CollectionDetail{
		Name:         detail.CollectionName,
		ItemId:       detail.ItemId,
		Details:      detail.CollectionDetail,
		Roty1:        detail.YMin,
		Roty2:        detail.YMax,
		MediaUrl:     detail.MediaUrl,
		Prvurl:       detail.CollectionImage,
		DynamicImg:   detail.DynamicImg,
		SellingPoint: detail.SellingPoint,
		CreateAt:     detail.CreateAt,
	}

	if detail.Params3d != "" {
		if err := util.JsonFast.UnmarshalFromString(detail.Params3d, &collection.Params3d); err != nil {
			log.Log.Errorf("collection_trace: unmarshal params3d fail, err:%s", err)
		}
	}

	switch detail.MediaType {
	case 0:
		// 纯3D
		collection.Type = "3D"
	case 1:
		// 图片
		collection.Type = "2D"
	case 2:
		// 视频
		collection.Type = "VIDEO"
	case 3:
		// 音频
		collection.Type = "AUDIO"
	}

	creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(detail.CreatorId))
	if err != nil {
		log.Log.Errorf("collection_trace: get creator info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if creator != nil {
		collection.Developer = creator.CreatorName
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(detail.TagId))
	if err != nil {
		log.Log.Errorf("collection_trace: get tag info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if tag != nil {
		collection.Tag = tag.TagName
	}

	stockInfo, err := svc.collection.GetCollectionStockInfo(detail.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", detail.ItemId, err)
	}

	collection.Quantity = stockInfo.Stock
	condition := fmt.Sprintf("level_num=%d AND level_type=0", detail.LevelNum)
	level, err := svc.config.GetNftLevel(condition)
	if err != nil {
		log.Log.Errorf("collection_trace: get nft level fail, itemId:%s, err:%s", detail.ItemId, err)
	}

	userItem, err := svc.collection.GetUserCollection(userId, detail.ItemId, consts.OWNER_TYPE_USER, 0, 1)
	if err != nil {
		log.Log.Errorf("collection_trace: get user collection by itemId fail, userId:%s, itemId:%d, err:%s", userId, detail.ItemId, err)
	}

	if userItem != nil {
		collection.Owned = 1
	}

	if level != nil {
		collection.LevelInfo = &msynthesis.LevelInfo{
			LevelNum:  level.LevelNum,
			LevelName: level.LevelName,
			IconUrl:   level.IconUrl,
		}
	}

	return collection
}

func (svc *SynthesisModule) GetAutoSynthesisParams(acId, userId string) (int, interface{}) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("synthesis_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	detail, err := svc.synthesis.GetActivityById(acId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get activity by id fail, id:%s, err:%s", acId, err)
		return errdef.SYNTHESIS_ACTIVITY_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("synthesis_trace: get activity by id fail, id:%s, err:%s", acId, err)
		return errdef.SYNTHESIS_ACTIVITY_FAIL, nil
	}

	if detail.Status != 1 {
		return errdef.SYNTHESIS_ACTIVITY_CLOSED, nil
	}

	now := int(time.Now().Unix())
	detail.ActivityStatus = svc.GetActivityStatus(detail.BeginTm, detail.EndTm, now)
	switch detail.ActivityStatus {
	case 0:
		return errdef.SYNTHESIS_ACTIVITY_NOT_BEGIN, nil
	case 2:
		return errdef.SYNTHESIS_ACTIVITY_END, nil
	}

	return svc.GetAutoSynthesisParamByCondition(fmt.Sprint(detail.Id), userId, user.AccountType)
}

func (svc *SynthesisModule) UserSynthesis(acId, userId string, selected map[string]string) (int, *models.SynthesisResultRecord) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("synthesis_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	detail, err := svc.synthesis.GetActivityById(acId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get activity by id fail, id:%s, err:%s", acId, err)
		return errdef.SYNTHESIS_ACTIVITY_FAIL, nil
	}

	if detail.Status != 1 {
		return errdef.SYNTHESIS_ACTIVITY_CLOSED, nil
	}

	now := int(time.Now().Unix())
	detail.ActivityStatus = svc.GetActivityStatus(detail.BeginTm, detail.EndTm, now)
	switch detail.ActivityStatus {
	case 0:
		return errdef.SYNTHESIS_ACTIVITY_NOT_BEGIN, nil
	case 2:
		return errdef.SYNTHESIS_ACTIVITY_END, nil
	}

	b, err := svc.synthesis.SetSynthesisLock(userId, acId)
	if !b || err != nil {
		log.Log.Errorf("synthesis_trace: set lock fail, userId:%s, acId:%s, b:%v, err:%s", userId, acId, b, err)
		return errdef.SYNTHESIS_REPEAT_OP, nil
	}

	if _, err := svc.synthesis.SetSynthesisLockExpire(userId, acId); err != nil {
		log.Log.Errorf("synthesis_trace: set lock expire fail, userId:%s, b:%v, acId:%s, err:%s", userId, b, acId, err)
	}

	defer func() {
		if _, err = svc.synthesis.DelSynthesisLock(userId, acId); err != nil {
			log.Log.Errorf("synthesis_trace: del lock fail,userId:%s, acId:%s, err:%s", userId, acId, err)
		}
	}()

	code, idList, endIdList := svc.ValidateSelectedInfo(acId, userId, selected)
	if code != errdef.SUCCESS {
		return code, nil
	}

	results, err := svc.synthesis.GetResultConfigByActivityId(acId)
	if err != nil || results == nil {
		log.Log.Errorf("synthesis_trace: get result conf by acId fail, userId:%s, acId:%s, err:%s", userId, acId, err)
		return errdef.SYNTHESIS_RESULT_CONIFG_FAIL, nil
	}

	hasSuccess, conf, curCode := svc.SynthesisProcess(results)
	log.Log.Infof("synthesis_result: userId:%s, hasSuccess:%v, conf:%+v, curCode:%d", userId, hasSuccess, conf, curCode)

	return svc.GrantSynthesisItem(conf, user, hasSuccess, idList, endIdList)
}

func (svc *SynthesisModule) GetAutoSynthesisParamByCondition(acId, userId string, accountType int) (int, map[string]string) {
	conditions, err := svc.synthesis.GetSynthesisConditionById(acId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get synthesis condition by id fail, id:%s, userId:%s", acId, userId)
		return errdef.SYNTHESIS_AUTO_CONDITION_FAIL, nil
	}

	mp := make(map[string]string, 0)
	for _, item := range conditions {
		ids, err := svc.sale.GetOnConsignmentByCondition(userId, item.ItemId, accountType)
		if err != nil {
			log.Log.Errorf("synthesis_trace: get on consignment by condition fail, err:%s", err)
			return errdef.SYNTHESIS_AUTO_CONDITION_FAIL, nil
		}

		castIds := ""
		if len(ids) > 0 {
			castIds = strings.Join(ids, ",")
		}

		log.Log.Infof("synthesis_trace: ids:%s", ids)

		res, err := svc.collection.GetAutoListByItemId(userId, item.ItemId, castIds, consts.OWNER_TYPE_USER, 0, item.Count)
		if err != nil {
			log.Log.Errorf("synthesis_trace: get on consignment by condition fail, err:%s", err)
			return errdef.SYNTHESIS_AUTO_CONDITION_FAIL, nil
		}

		if len(res) > 0 {
			resIds := strings.Join(res, ",")
			mp[item.ItemId] = resIds
		}
	}

	return errdef.SUCCESS, mp

}

// 校验用户选择的藏品信息
func (svc *SynthesisModule) ValidateSelectedInfo(acId, userId string, selected map[string]string) (int, []string, []string) {
	conditions, err := svc.synthesis.GetSynthesisConditionById(acId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get synthesis condition by id fail, id:%s, userId:%s", acId, userId)
		return errdef.SYNTHESIS_CONDITION_FAIL, nil, nil
	}

	if len(conditions) != len(selected) {
		log.Log.Errorf("synthesis_trace: lake of condition,  len(condition):%d, len(selected):%d, userId:%s, mp:%+v", len(conditions), len(selected), userId, selected)
		return errdef.SYNTHESIS_LAKE_OF_CONDITION, nil, nil
	}

	idList := make([]string, 0)
	// 中止时 需要销毁的材料id
	endIdList := make([]string, 0)
	//mp := make(map[string][]string, 0)
	for itemId, ids := range selected {
		idArr := strings.Split(ids, ",")
		list, err := svc.collection.GetCastingByIds(itemId, userId, idArr)
		if err != nil {
			log.Log.Errorf("synthesis_trace: get casting by ids fail,userId:%s, err:%s", userId, err)
			return errdef.SYNTHESIS_GET_SELECTED_FAIL, nil, nil
		}

		if len(list) != len(idArr) {
			log.Log.Errorf("synthesis_trace: len not match, len(list):%d, len(idArr):%d, userId:%s, mp:%+v", len(list), len(idArr), userId, selected)
			return errdef.SYNTHESIS_SELECTED_NOT_MATCH, nil, nil
		}

		for _, item := range list {
			record, err := svc.sale.GetUserConsignmentRecord(userId, itemId, item.OrderNum)
			if err != nil {
				log.Log.Errorf("synthesis_trace: get user consignment record fail, userId:%s, itemId:%s, orderNum:%d, err:%s", userId, itemId, item.OrderNum, err)
				continue
			}

			if record != nil {
				log.Log.Errorf("synthesis_trace: collection has consigned,  userId:%s, itemId:%s, orderNum:%d, activityId:%s", userId, itemId, item.OrderNum, acId)
				return errdef.SYNTHESIS_HAS_CONSIGNED, nil, nil
			}
		}

		for _, condition := range conditions {
			if condition.ItemId == itemId {
				if condition.Count != len(idArr) {
					log.Log.Errorf("synthesis_trace: len not match, condition.Count:%d, len(idArr):%d, userId:%s, mp:%+v", condition.Count, len(idArr), userId, selected)
					return errdef.SYNTHESIS_SELECTED_NOT_MATCH, nil, nil
				}

				// 中止时 需销毁
				if condition.NeedDestruction == 1 {
					//mp[itemId] = idArr
					endIdList = append(endIdList, idArr...)
				}
			}
		}

		idList = append(idList, idArr...)
	}

	return errdef.SUCCESS, idList, endIdList

}

// 发放合成物品
func (svc *SynthesisModule) GrantSynthesisItem(results *models.SynthesisResultConfig, user *models.User, hasSuccess bool,
	idList, endIdList []string) (int, *models.SynthesisResultRecord) {
	extra, _ := util.JsonFast.MarshalToString(results)
	now := int(time.Now().Unix())
	res := &models.SynthesisResultRecord{
		ResultId:   results.Id,
		ResultImg:  results.ResultImg,
		UserId:     user.UserId,
		ResultName: results.ResultName,
		ResultType: results.ResultType,
		RelateId:   results.RelateId,
		Status:     0,
		HasSuccess: 0,
		Extra:      extra,
		CreateAt:   now,
		UpdateAt:   now,
	}

	if err := svc.Engine.Begin(); err != nil {
		return errdef.SYNTHESIS_RESULT_CONIFG_FAIL, nil
	}

	destructionIds, _ := util.JsonFast.MarshalToString(idList)
	switch results.ResultType {
	// 合成失败 todo: 销毁藏品
	case 0:
		code := svc.DestructionCollection(user.UserId, idList)
		if code != errdef.SUCCESS {
			svc.Engine.Rollback()
			return errdef.SYNTHESIS_DESTRUCTION_FAIL, nil
		}

		res.DestructionIds = destructionIds
	// 合成中止
	case 1:
		log.Log.Infof("synthesis_trace: end, endId:%+v", endIdList)
		if len(endIdList) > 0 {
			affected, err := svc.collection.DestructionCasting(user.UserId, endIdList, 1)
			if int(affected) != len(endIdList) || err != nil {
				log.Log.Errorf("synthesis_trace: destruction casting fail, userId:%s, val:%+v, err:%s", user.UserId, endIdList, err)
				svc.Engine.Rollback()
				return errdef.SYNTHESIS_DESTRUCTION_FAIL, nil
			}

			endIds, _ := util.JsonFast.MarshalToString(endIdList)
			res.DestructionIds = endIds
		}
		//if mp != nil {
		//	for _, val := range mp {
		//		affected, err := svc.collection.DestructionCasting(user.UserId, val, 1)
		//		if int(affected) != len(val) || err != nil {
		//			log.Log.Errorf("synthesis_trace: destruction casting fail, userId:%s, val:%+v, err:%s", user.UserId, val, err)
		//			svc.Engine.Rollback()
		//			return errdef.SYNTHESIS_DESTRUCTION_FAIL, nil
		//		}
		//	}
		//
		//	res.DestructionIds = endIdList
		//}

	// 合成成功 / 合成变异
	// todo：发放合成后的藏品 并销毁藏品
	case 2, 3:
		if hasSuccess {
			res.HasSuccess = 1
		}

		// 记录已合成数量
		num, err := svc.synthesis.IncrSynthesisNum(fmt.Sprint(results.Id), 1)
		if err != nil {
			log.Log.Errorf("synthesis_trace: incr synthesis num fail, prizeId:%d, err:%s", results.Id, err)
		}

		if int(num) > results.Count && results.Count >= 0 {
			svc.synthesis.IncrSynthesisNum(fmt.Sprint(results.Id), -1)
			svc.Engine.Rollback()
			return errdef.SYNTHESIS_STOCK_NOT_ENOUGH, nil
		}

		code := svc.DestructionCollection(user.UserId, idList)
		if code != errdef.SUCCESS {
			svc.synthesis.IncrSynthesisNum(fmt.Sprint(results.Id), -1)
			svc.Engine.Rollback()
			return errdef.SYNTHESIS_DESTRUCTION_FAIL, nil
		}

		// 发放藏品奖励
		code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_SYNTHESIS, results.RelateId, user)
		if code != errdef.SUCCESS && orderNum > 0 {
			svc.SAddCollectionOrderNum(consts.OP_TYPE_SYNTHESIS, results.RelateId, int64(orderNum))
		}

		if code == errdef.SUCCESS {
			collection, err := svc.collection.GetCollectionByItemId(res.RelateId)
			if collection != nil && err == nil {
				res.ResultImg = collection.CollectionImage
				res.SynthesisName = collection.CollectionName
			}
			res.DestructionIds = destructionIds
			res.EntityId = int(castingId)
			res.HasSuccess = 1
			res.Status = 1
		} else {
			svc.synthesis.IncrSynthesisNum(fmt.Sprint(results.Id), -1)
			svc.Engine.Rollback()
			res.HasSuccess = 0
			res.Status = 0
			// 如果失败 状态修改为 合成中止
			res.ResultType = 1
			res.ResultName = "合成中止"
			res.ResultImg = ""
			res.RelateId = ""
			return errdef.SYNTHESIS_RESULT_CONIFG_FAIL, res
		}

	default:
		res.ResultType = 0
		res.ResultName = "合成中止"
		res.RelateId = ""
		res.ResultImg = ""
		res.RelateId = ""
		svc.Engine.Rollback()
		return errdef.SYNTHESIS_RESULT_CONIFG_FAIL, res
	}

	if _, err := svc.RecordSynthesisResult(res); err != nil {
		log.Log.Errorf("synthesis_trace: record synthesis result fail, userId:%s, res:%+v", user.UserId, res)
	}

	svc.Engine.Commit()

	return errdef.SUCCESS, res
}

// 记录中奖结果
func (svc *SynthesisModule) RecordSynthesisResult(result *models.SynthesisResultRecord) (int64, error) {
	return svc.synthesis.AddSynthesisResultRecord(result)
}

// 销毁藏品 先标注为 销毁中
func (svc *SynthesisModule) DestructionCollection(userId string, idList []string) int {
	affected, err := svc.collection.DestructionCasting(userId, idList, 1)
	if affected != int64(len(idList)) || err != nil {
		log.Log.Errorf("synthesis_trace: destruction casting fail, userId:%s, len(idList):%d, affected:%d, err:%s", len(idList), affected, err)
		return errdef.SYNTHESIS_DESTRUCTION_FAIL
	}

	return errdef.SUCCESS
}

// opType 操作类型 1 转赠 2 空投
func (svc *SynthesisModule) SAddCollectionOrderNum(opType int, itemId string, orderNum int64) {
	switch opType {
	case consts.OP_TYPE_TRANSFER:
		// 赠送 返还到系统预留库存
		if _, err := svc.collection.SAddSysCastingOrderNum(itemId, orderNum); err != nil {
			log.Log.Errorf("synthesis_trace: sadd sys casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

	case consts.OP_TYPE_PARADROP, consts.OP_TYPE_SYNTHESIS:
		// 空投 返还到销售库存
		num, err := svc.collection.SAddCastingOrderNum(itemId, orderNum)
		if num != 1 || err != nil {
			log.Log.Errorf("synthesis_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

		if _, err := svc.collection.IncrCollectionSaleNumByRds(itemId, -1); err != nil {
			log.Log.Errorf("synthesis_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", itemId, orderNum, err)
		}
	}
}

// 转赠/空投/合成 藏品
func (svc *SynthesisModule) CollectionTransfer(opType int, itemId string, toUser *models.User) (int, int, int64) {
	collection, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("synthesis_trace: get collection by itemId:%s", itemId)
		return errdef.COLLECTION_INFO_FAIL, 0, 0
	}

	if collection == nil {
		log.Log.Errorf("synthesis_trace: collection not found, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS, 0, 0
	}

	if toUser.UserHash == "" {
		log.Log.Errorf("synthesis_trace: userHash is empty, userId:%s, userHash:%s,", toUser.UserId, toUser.UserHash)
		return errdef.USER_INVALID_HASH, 0, 0
	}

	var (
		orderNum, transferType, recordType, msgType int
		topic                                       string
	)
	switch opType {
	// 3 合成
	case consts.OP_TYPE_SYNTHESIS:
		// 随机获取一个销售的藏品序号
		orderNum, err = svc.collection.SPopCastingOrderNum(collection.ItemId)
		if err != nil {
			log.Log.Errorf("synthesis_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
		}

		// todo: 空投取的销售库存 是否应增加销量？
		if _, err := svc.collection.IncrCollectionSaleNumByRds(collection.ItemId, 1); err != nil {
			log.Log.Errorf("synthesis_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", collection.ItemId, orderNum, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

		transferType = 0
		recordType = int(consts.TYPE_SYNTHESIS)
		topic = "合成藏品"
		msgType = int(consts.MSG_TYPE_SYNTHESIS_COLLECTION_NOTIFY)

	case consts.OP_TYPE_DESTRUCTION:

	default:
		log.Log.Errorf("synthesis_trace: invalid opType, opType:%d", opType)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
	}

	// 获取藏品铸造信息
	detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("synthesis_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("synthesis_trace: ownerType not develop, itemId:%s, orderNum:%d, mobileNum:%s, ownerType:%d",
			collection.ItemId, orderNum, toUser.MobileNum, detail.OwnerType)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	now := int(time.Now().Unix())
	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 6))
	items, err := svc.collection.GetNotReqBlockchainItem()
	if err != nil {
		log.Log.Errorf("collection_trace: get not req block chain item fail, err:%s", err)
	}
	if len(items) > 0 {
		for _, val := range items {
			if val == detail.ItemId {
				opId = ""
				break
			}
		}
	}

	record := &models.NftCirculationRecord{
		UserId:       detail.OwnerId,
		ToUserId:     toUser.UserId,
		RecordType:   recordType,
		CreateAt:     now,
		UpdateAt:     now,
		CastingId:    detail.Id,
		OperatorType: transferType,
		TaskId:       opId,
	}

	// 添加转赠/空投 记录
	if _, err := svc.collection.AddTransferRecord(record); err != nil {
		log.Log.Errorf("synthesis_trace: add transfer record fail, toUserId:%s, id:%s, err:%s", toUser.UserId, detail.Id, err)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	cols := "owner_id, receive_at, status, owner_type"
	condition := fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, blockchain.DEVELOP_USER_ID)
	detail.ReceiveAt = now
	detail.OwnerId = toUser.UserId
	detail.Status = consts.IN_USED
	detail.OwnerType = toUser.AccountType
	// 更改拥有者
	if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
		log.Log.Errorf("synthesis_trace: update collection owned fail, toUid:%s, id:%s, err:%s",
			toUser.UserId, detail.Id, err)
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum, 0
	}

	if _, err := svc.notify.AddMsgNotify(now, msgType, toUser.UserId,
		fmt.Sprintf(consts.SYNTHESIS_COLLECTION_MSG, collection.CollectionName), topic); err != nil {
		log.Log.Errorf("redisMq_trace: add transfer msg fail, userId:%s, itemId:%s, err:%s", toUser.UserId,
			collection.ItemId, err)
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum, 0
	}

	if config.Global.CanReqBlockChain && opId != "" {
		// 请求区块链进行发放
		avataModel := avata.NewAvataModel()
		// 请求区块链进行转赠
		resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
			toUser.UserHash, detail.ItemHash, opId)
		if err != nil {
			log.Log.Errorf("synthesis_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0

		}

		if resp.StatusCode != 200 {
			log.Log.Errorf("synthesis_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, "+
				"err:%s, msg:%s", config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err, resp.Status)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

	}

	content := fmt.Sprintf("恭喜您成功合成《%s》～", collection.CollectionName)
	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.PushSystemNotifyEventInfo(content, int32(consts.MSG_TYPE_SYNTHESIS_COLLECTION_NOTIFY)),
		consts.EVENT_SYSTEM, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("coupon_airdrop_trace: push system notify event fail, userId:%s, err:%s", toUser.UserId, err)
	}

	return errdef.SUCCESS, orderNum, detail.Id
}

func (svc *SynthesisModule) SynthesisProcess(results []*models.SynthesisResultConfig) (bool, *models.SynthesisResultConfig, int) {
	code := util.GenerateRandnum(1, 10000)

	var hasSuccess bool
	var result *models.SynthesisResultConfig
	var curCode int

	// 匹配合成配置
	for _, item := range results {
		// 满足某项配置条件
		if code >= item.MinNum && code <= item.MaxNum {
			hasSuccess = true
			// 0 合成失败 1 合成中止 不销毁材料
			if item.ResultType == 0 || item.ResultType == 1 {
				hasSuccess = false
			}

			result = item
			curCode = code
			break
		}
	}

	return hasSuccess, result, curCode
}
