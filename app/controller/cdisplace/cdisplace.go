package cdisplace

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mconfigure"
	"cmart-service/server/models/mcoupon"
	mdisplace "cmart-service/server/models/mdisplace"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/msale"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strings"
	"time"
)

type DisplaceModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	collection *mcollection.CollectionModel
	displace   *mdisplace.DisplaceModel
	config     *mconfigure.ConfigModel
	notify     *mnotify.NotifyModel
	sale       *msale.SaleModel
	coupon     *mcoupon.CouponModel
}

func New(c *gin.Context) DisplaceModule {
	socket := dao.AppEngine.NewSession()
	return DisplaceModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		displace:   mdisplace.NewDisplaceModel(socket),
		config:     mconfigure.NewConfigModel(socket),
		notify:     mnotify.NewNotifyModel(socket),
		sale:       msale.NewSaleModel(socket),
		coupon:     mcoupon.NewCouponModel(socket),
		Engine:     socket,
	}
}

// 获取合成活动列表
func (svc *DisplaceModule) GetActivityList(page, size int) (int, []*mdisplace.ActivityDetail, int64) {
	offset := (page - 1) * size
	condition := fmt.Sprint("status=1")
	list, total, err := svc.displace.FindActivityList(condition, offset, size)
	if err != nil {
		log.Log.Errorf("displace_trace: find activity list fail, err:%s", err)
		return errdef.DISPLACE_LIST_FAIL, nil, 0
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mdisplace.ActivityDetail{}, 0
	}

	now := int(time.Now().Unix())
	for _, item := range list {
		// 活动结束时间_用户id_藏品id_活动id
		p, err := util.AesEncrypt([]byte(fmt.Sprintf("%d", item.Id)), []byte(consts.AES_SECRET))
		if err != nil {
			log.Log.Errorf("displace_trace: ase encrypt fail, activityId:%s, endTm:%d, err:%s", item.Id, item.EndTm, err)
			//return errdef.DISPLACE_LIST_FAIL, nil, 0
		}

		item.ReqParam = fmt.Sprintf("%x", string(p))
		item.ActivityStatus = svc.GetActivityStatus(item.BeginTm, item.EndTm, now)
	}

	return errdef.SUCCESS, list, total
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

func (svc *DisplaceModule) GetAutoDisplaceParams(id, userId string) (int, map[string]string) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("displace_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	detail, err := svc.displace.GetActivityById(id)
	if err != nil {
		log.Log.Errorf("displace_trace: get activity by id fail, id:%s, err:%s", id, err)
		return errdef.DISPLACE_ACTIVITY_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("displace_trace: get activity by id fail, id:%s, err:%s", id, err)
		return errdef.DISPLACE_ACTIVITY_FAIL, nil
	}

	if detail.Status != 1 {
		return errdef.DISPLACE_ACTIVITY_CLOSED, nil
	}

	now := int(time.Now().Unix())
	detail.ActivityStatus = svc.GetActivityStatus(detail.BeginTm, detail.EndTm, now)
	switch detail.ActivityStatus {
	case 0:
		return errdef.DISPLACE_ACTIVITY_NOT_BEGIN, nil
	case 2:
		return errdef.DISPLACE_ACTIVITY_END, nil
	}

	return svc.GetAutoDisplaceParamByCondition(id, userId, user.AccountType)
}

func (svc *DisplaceModule) GetAutoDisplaceParamByCondition(acId, userId string, accountType int) (int, map[string]string) {
	conditions, err := svc.displace.GetDisplaceConditionById(acId)
	if err != nil {
		log.Log.Errorf("displace_trace: get displace condition by id fail, id:%s, userId:%s", acId, userId)
		return errdef.SYNTHESIS_AUTO_CONDITION_FAIL, nil
	}

	mp := make(map[string]string, 0)
	for _, item := range conditions {
		ids, err := svc.sale.GetOnConsignmentByCondition(userId, item.ItemId, accountType)
		if err != nil {
			log.Log.Errorf("displace_trace: get on consignment by condition fail, err:%s", err)
			return errdef.SYNTHESIS_AUTO_CONDITION_FAIL, nil
		}

		castIds := ""
		if len(ids) > 0 {
			castIds = strings.Join(ids, ",")
		}

		log.Log.Infof("displace_trace: ids:%s", ids)

		res, err := svc.collection.GetAutoListByItemId(userId, item.ItemId, castIds, consts.OWNER_TYPE_USER, 0, item.Count)
		if err != nil {
			log.Log.Errorf("displace_trace: get on consignment by condition fail, err:%s", err)
			return errdef.SYNTHESIS_AUTO_CONDITION_FAIL, nil
		}

		if len(res) > 0 {
			resIds := strings.Join(res, ",")
			mp[item.ItemId] = resIds
		}
	}

	return errdef.SUCCESS, mp

}

func (svc *DisplaceModule) GetActivityDetail(id, userId string) (int, *mdisplace.ActivityDetail) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("displace_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	detail, err := svc.displace.GetActivityById(id)
	if err != nil {
		log.Log.Errorf("displace_trace: get activity by id fail, id:%s, err:%s", id, err)
		return errdef.DISPLACE_ACTIVITY_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("displace_trace: get activity by id fail, id:%s, err:%s", id, err)
		return errdef.DISPLACE_ACTIVITY_FAIL, nil
	}

	if detail.Status != 1 {
		return errdef.DISPLACE_ACTIVITY_CLOSED, nil
	}

	now := int(time.Now().Unix())
	var code int
	code, detail.Condition = svc.GenDisplaceCondition(fmt.Sprint(detail.Id))
	if code != errdef.SUCCESS {
		return code, nil
	}

	detail.Result, err = svc.GenDisplaceResult(fmt.Sprint(detail.Id))
	if err != nil {
		return errdef.DISPLACE_GET_RESULT_FAIL, nil
	}

	if detail.Result.ResultImg == "" {
		detail.Result.ResultImg = detail.Cover
	}

	detail.ActivityStatus = svc.GetActivityStatus(detail.BeginTm, detail.EndTm, now)

	return errdef.SUCCESS, detail
}

func (svc *DisplaceModule) GenDisplaceResult(acId string) (*mdisplace.DisplaceResult, error) {
	list, err := svc.displace.GetResultConfigByActivityId(acId)
	if err != nil {
		return nil, err
	}

	if len(list) == 0 {
		return nil, errors.New("get result config by acid fail")
	}

	info := &mdisplace.DisplaceResult{}
	for _, item := range list {
		switch item.ResultType {
		case 0:
			info.Id = item.Id
			info.RelateType = item.RelateType
			info.AvailableQuantity = item.AvailableQuantity
			info.Title = item.Title
			switch item.RelateType {
			case 0:
				collection, err := svc.collection.GetCollectionByItemId(item.RelateId)
				if collection != nil && err == nil {
					item.ResultName = collection.CollectionName
					item.ResultImg = collection.CollectionImage
				}

			case 1, 2:
				batch, err := svc.coupon.GetCouponBatchById(item.RelateId)
				if batch != nil && err == nil {
					item.ResultName = batch.CouponName
					item.ResultImg = batch.Icon
				}
			}

			break
		}
	}

	return info, nil
}

func (svc *DisplaceModule) GenDisplaceCondition(acId string) (int, []*mdisplace.DisplaceCondition) {
	list, err := svc.displace.GetDisplaceConditionById(acId)
	if err != nil {
		log.Log.Errorf("displace_trace: get condition fail, id:%s, err:%s", acId, err)
		return errdef.DISPLACE_CONDITION_FAIL, nil
	}

	for _, item := range list {
		collection, err := svc.collection.GetCollectionByItemId(item.ItemId)
		if collection == nil || err != nil {
			log.Log.Errorf("displace_trace: get collection fail, itemId:%s", item.ItemId)
			continue
		}

		item.Prvurl = collection.CollectionImage
		item.Name = collection.CollectionName
	}

	return errdef.SUCCESS, list
}

func (svc *DisplaceModule) UserDisplace(acId, userId string, selected map[string]string) (int, *models.DisplaceResultRecord) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("displace_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	detail, err := svc.displace.GetActivityById(acId)
	if err != nil {
		log.Log.Errorf("displace_trace: get activity by id fail, id:%s, err:%s", acId, err)
		return errdef.DISPLACE_ACTIVITY_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("displace_trace: get activity by id fail, id:%s, err:%s", acId, err)
		return errdef.DISPLACE_ACTIVITY_FAIL, nil
	}

	if detail.Status != 1 {
		return errdef.DISPLACE_ACTIVITY_CLOSED, nil
	}

	now := int(time.Now().Unix())
	detail.ActivityStatus = svc.GetActivityStatus(detail.BeginTm, detail.EndTm, now)
	switch detail.ActivityStatus {
	case 0:
		return errdef.DISPLACE_ACTIVITY_NOT_BEGIN, nil
	case 2:
		return errdef.DISPLACE_ACTIVITY_END, nil
	}

	b, err := svc.displace.SetDisplaceLock(userId, acId)
	if !b || err != nil {
		log.Log.Errorf("displace_trace: set lock fail, userId:%s, acId:%s, b:%v, err:%s", userId, acId, b, err)
		return errdef.DISPLACE_REPEAT_OP, nil
	}

	if _, err := svc.displace.SetDisplaceLockExpire(userId, acId); err != nil {
		log.Log.Errorf("displace_trace: set lock expire fail, userId:%s, b:%v, acId:%s, err:%s", userId, b, acId, err)
	}

	defer func() {
		if _, err = svc.displace.DelDisplaceLock(userId, acId); err != nil {
			log.Log.Errorf("displace_trace: del lock fail,userId:%s, acId:%s, err:%s", userId, acId, err)
		}
	}()

	code, idList := svc.ValidateSelectedInfo(acId, userId, selected)
	if code != errdef.SUCCESS {
		return code, nil
	}

	results, err := svc.displace.GetResultConfigByActivityId(acId)
	if err != nil || results == nil {
		log.Log.Errorf("displace_trace: get result conf by acId fail, userId:%s, acId:%s, err:%s", userId, acId, err)
		return errdef.DISPLACE_RESULT_CONIFG_FAIL, nil
	}

	hasSuccess, conf, curCode := svc.DisplaceProcess(results)
	log.Log.Infof("synthesis_result: userId:%s, hasSuccess:%v, conf:%+v, curCode:%d", userId, hasSuccess, conf, curCode)

	return svc.GrantDisplaceItem(conf, user, hasSuccess, idList)
}

// 校验用户选择的藏品信息
func (svc *DisplaceModule) ValidateSelectedInfo(acId, userId string, selected map[string]string) (int, []string) {
	conditions, err := svc.displace.GetDisplaceConditionById(acId)
	if err != nil {
		log.Log.Errorf("displace_trace: get mdisplace condition by id fail, id:%s, userId:%s", acId, userId)
		return errdef.DISPLACE_CONDITION_FAIL, nil
	}

	if len(conditions) != len(selected) {
		log.Log.Errorf("displace_trace: lake of condition,  len(condition):%d, len(selected):%d, userId:%s, mp:%+v", len(conditions), len(selected), userId, selected)
		return errdef.DISPLACE_LAKE_OF_CONDITION, nil
	}

	idList := make([]string, 0)
	for itemId, ids := range selected {
		idArr := strings.Split(ids, ",")
		list, err := svc.collection.GetCastingByIds(itemId, userId, idArr)
		if err != nil {
			log.Log.Errorf("displace_trace: get casting by ids fail,userId:%s, err:%s", userId, err)
			return errdef.DISPLACE_GET_SELECTED_FAIL, nil
		}

		if len(list) != len(idArr) {
			log.Log.Errorf("displace_trace: len not match, len(list):%d, len(idArr):%d, userId:%s, mp:%+v", len(list), len(idArr), userId, selected)
			return errdef.DISPLACE_SELECTED_NOT_MATCH, nil
		}

		for _, item := range list {
			record, err := svc.sale.GetUserConsignmentRecord(userId, itemId, item.OrderNum)
			if err != nil {
				log.Log.Errorf("displace_trace: get user consignment record fail, userId:%s, itemId:%s, orderNum:%d, err:%s", userId, itemId, item.OrderNum, err)
				continue
			}

			if record != nil {
				log.Log.Errorf("displace_trace: collection has consigned,  userId:%s, itemId:%s, orderNum:%d, activityId:%s", userId, itemId, item.OrderNum, acId)
				return errdef.DISPLACE_HAS_CONSIGNED, nil
			}
		}

		for _, condition := range conditions {
			if condition.ItemId == itemId {
				if condition.Count != len(idArr) {
					log.Log.Errorf("displace_trace: len not match, condition.Count:%d, len(idArr):%d, userId:%s, mp:%+v", condition.Count, len(idArr), userId, selected)
					return errdef.DISPLACE_SELECTED_NOT_MATCH, nil
				}
			}
		}

		idList = append(idList, idArr...)
	}

	return errdef.SUCCESS, idList

}

// 发放置换物品
func (svc *DisplaceModule) GrantDisplaceItem(results *models.DisplaceResultConfig, user *models.User, hasSuccess bool, idList []string) (int, *models.DisplaceResultRecord) {
	extra, _ := util.JsonFast.MarshalToString(results)
	now := int(time.Now().Unix())
	res := &models.DisplaceResultRecord{
		ResultId:          results.Id,
		ResultImg:         results.ResultImg,
		UserId:            user.UserId,
		ResultName:        results.ResultName,
		RelateType:        results.RelateType,
		ResultType:        results.ResultType,
		RelateId:          results.RelateId,
		Status:            0,
		HasSuccess:        0,
		Extra:             extra,
		CreateAt:          now,
		UpdateAt:          now,
		AvailableQuantity: results.AvailableQuantity,
	}

	destructionIds, _ := util.JsonFast.MarshalToString(idList)
	switch results.ResultType {
	case 0:
		if hasSuccess {
			res.HasSuccess = 1
		}

		// 记录已置换数量
		num, err := svc.displace.IncrDisplaceNum(fmt.Sprint(results.Id), int64(results.AvailableQuantity))
		if err != nil {
			log.Log.Errorf("displace_trace: incr mdisplace num fail, prizeId:%d, err:%s", results.Id, err)
		}

		if int(num) > results.Count && results.Count >= 0 {
			svc.displace.IncrDisplaceNum(fmt.Sprint(results.Id), int64(results.AvailableQuantity)*-1)
			return errdef.DISPLACE_STOCK_NOT_ENOUGH, nil
		}

		if err := svc.Engine.Begin(); err != nil {
			svc.displace.IncrDisplaceNum(fmt.Sprint(results.Id), int64(results.AvailableQuantity)*-1)
			return errdef.ERROR, nil
		}

		code := svc.DestructionCollection(user.UserId, idList)
		if code != errdef.SUCCESS {
			svc.displace.IncrDisplaceNum(fmt.Sprint(results.Id), int64(results.AvailableQuantity)*-1)
			svc.Engine.Rollback()
			return errdef.DISPLACE_DESTRUCTION_FAIL, nil
		}

		// 发放藏品奖励
		//code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_SYNTHESIS, results.RelateId, user)
		//if code != errdef.SUCCESS && orderNum > 0 {
		//	svc.Engine.Rollback()
		//	svc.SAddBlindBoxOrderNum(consts.OP_TYPE_SYNTHESIS, results.RelateId, int64(orderNum))
		//	svc.displace.IncrDisplaceNum(fmt.Sprint(results.Id), int64(results.AvailableQuantity)*-1)
		//}

		collection, err := svc.collection.GetCollectionByItemId(res.RelateId)
		if collection != nil && err == nil {
			res.ResultImg = collection.CollectionImage
			res.DisplaceName = collection.CollectionName
		}
		res.DestructionIds = destructionIds
		//res.EntityId = fmt.Sprint(castingId)
		res.HasSuccess = 1
		res.Status = 1

	default:
		res.ResultType = 0
		res.ResultName = "置换中止"
		res.RelateId = ""
		res.ResultImg = ""
		res.RelateId = ""
		svc.Engine.Rollback()
		return errdef.SUCCESS, res
	}

	if _, err := svc.RecordDisplaceResult(res); err != nil {
		log.Log.Errorf("displace_trace: record mdisplace result fail, userId:%s, res:%+v", user.UserId, res)
	}
	svc.Engine.Commit()

	for i := 0; i < results.AvailableQuantity; i++ {
		svc.PushDisplaceEvent(user.UserId, results.RelateId, res.Id, results.RelateType, now)
	}

	return errdef.SUCCESS, res
}

func (svc *DisplaceModule) PushDisplaceEvent(userId, relateId string, id, relateType, now int) {
	if err := mq.PushEventMsg(mq.NewEvent(userId, mq.DisplaceEventInfo(relateId,
		userId, id, relateType), int32(consts.MSG_TYPE_DISPLACE_COLLECTION_NOTIFY), now), config.Global.PulsarDisplaceTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("displace_trace: push displace event fail, userId:%s, relateId:%s, relateType:%d, id:%d, err:%s", userId,
			relateId, relateType, id, err)
	}
}

// 发放置换的卡券
func (svc *DisplaceModule) GrantCoupon(id, batchId, userId string) error {
	if err := svc.Engine.Begin(); err != nil {
		return err
	}

	batch, err := svc.coupon.GetCouponBatchById(batchId)
	if batch == nil || err != nil {
		log.Log.Errorf("displace_trace: get coupon batch by id fail, batchId:%s, err:%s", batchId, err)
		svc.Engine.Rollback()
		return errors.New("get coupon batch fail")
	}

	tms := time.Now()
	now := int(tms.Unix())
	var (
		couponId int
		coupon   *models.NftCoupon
	)

	// 配额 0 表示数量没有限制
	if batch.Quota == 0 {
		coupon = &models.NftCoupon{
			BatchId:         batch.Id,
			BatchName:       batch.BatchName,
			CouponName:      batch.CouponName,
			CouponCode:      util.GetXIDStr(),
			CouponReduction: batch.CouponReduction,
			Icon:            batch.Icon,
			CouponType:      batch.CouponType,
			CreateAt:        now,
			UpdateAt:        now,
			IsMutex:         batch.IsMutex,
			IsPermanentUse:  batch.IsPermanentUse,
		}

	} else {
		couponId, err = svc.coupon.SPopCouponId(batchId)
		if err != nil {
			log.Log.Errorf("displace_trace:  spop couponId fail, batchId:%s, err:%s", batchId, err)
			svc.Engine.Rollback()
			return err
		}

		coupon, err = svc.coupon.GetCouponInfoById(fmt.Sprint(couponId))
		if err != nil || coupon == nil {
			log.Log.Errorf("displace_trace:  get coupon info by id fail, couponId:%d, err:%s", couponId, err)
			svc.Engine.Rollback()
			return errors.New("get coupon info by id fail")
		}
	}

	coupon.UserId = userId
	coupon.ReceivedTm = now
	coupon.UpdateAt = now
	switch batch.ValidType {
	case 0:
		// 没有限制
		coupon.ValidStartTm = 0
		coupon.ValidEndTm = 0
	case 1:
		// 相对时效（领取后N天有效）
		coupon.ValidStartTm = coupon.ReceivedTm
		//coupon.ValidEndTm = coupon.ReceivedTm + coupon.CouponReduction
		// 获取当天23:59:59的时间戳
		tm := util.GetDateTime(tms.Format(consts.FORMAT_DATE))
		coupon.ValidEndTm = int(tm) + batch.ValidDuration
	case 2:
		// 绝对时效（领取后XXX-XXX时间段有效）
		coupon.ValidStartTm = batch.ValidStartTm
		coupon.ValidEndTm = batch.ValidEndTm
	}

	// 配额 0 表示发放数量没有限制 所以 在发放时 添加卡钳
	if batch.Quota == 0 {
		// 添加卡券及所有者信息
		if err := svc.AddCouponInfo(coupon); err != nil {
			svc.Engine.Rollback()
			return err
		}

	} else {
		// 更新卡券所有者信息
		if err := svc.UpdateCouponInfo(coupon); err != nil {
			svc.Engine.Rollback()
			return err
		}
	}

	// 系统通知
	content := fmt.Sprintf(consts.DISPLACE_MSG, batch.CouponName)
	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_AIR_DROP_COUPON_NOTIFY), userId, content, "置换卡券"); err != nil {
		log.Log.Errorf("coupon_airdrop_trace: add airdrop coupon notify fail, err:%s", err)
	}

	//cols := "take_count"
	//batch.TakeCount += 1
	//str, _ := util.JsonFast.MarshalToString(batch)
	//mp, err := util.JsonStringToMap(str)
	//if err != nil {
	//	log.Log.Errorf("displace_trace: update coupon batch fail, batchId:%d, err:%s", batch.Id, err)
	//	svc.Engine.Rollback()
	//	return err
	//}
	//
	//affected, err := svc.coupon.UpdateCouponBatchInfo(fmt.Sprint(batch.Id), cols, mp)
	//if err != nil {
	//	log.Log.Errorf("displace_trace: update coupon batch fail, batchId:%d, err:%s", batch.Id, err)
	//	svc.Engine.Rollback()
	//	return err
	//}
	//
	//if affected != 1 {
	//	log.Log.Errorf("displace_trace: update coupon batch fail, batchId:%d, affected != 1", batch.Id)
	//	svc.Engine.Rollback()
	//	return errors.New("update coupon batch status fail")
	//}

	record, err := svc.displace.GetDisplaceResultRecordById(id)
	if record == nil || err != nil {
		log.Log.Errorf("displace_trace: get displace result record by id fail, id:%s, err:%s", id, err)
	}

	if record != nil {
		rds := dao.NewRedisDao()
		if _, err := rds.SADD(rdskey.MakeKey(rdskey.DISPLACE_ENTITY_ID, id), coupon.Id); err != nil {
			log.Log.Errorf("displace_trace: sadd entity id fail, id:%s, couponId:%d", id, coupon.Id)
		}

		num, err := rds.SCARD(rdskey.MakeKey(rdskey.DISPLACE_ENTITY_ID, id))
		if err != nil {
			log.Log.Errorf("displace_trace: scard fail,id:%s, couponId:%d, err:%s", id, coupon.Id, err)
		}
		if num == record.AvailableQuantity {
			ids, err := rds.SMEMBERS(rdskey.MakeKey(rdskey.DISPLACE_ENTITY_ID, id))
			if err != nil {
				log.Log.Errorf("displace_trace: smembers fail, id:%s, couponId:%d, err:%s", err, id, coupon.Id, err)
			}

			if len(ids) > 0 {
				entityIds, _ := util.JsonFast.MarshalToString(ids)
				affected, err := svc.displace.UpdateDisplaceResultRecord(id, entityIds)
				if affected != 1 || err != nil {
					log.Log.Errorf("displace_trace: update coupon entityids fail, id:%s, coupon:%+v, err:%s", id, coupon, err)
				}
			}
		}

		//ids := make([]int, 0)
		//if record.EntityId != "" {
		//	if err := util.JsonFast.UnmarshalFromString(record.EntityId, &ids); err != nil {
		//		log.Log.Errorf("displace_trace: unmarshal entityid fail, id:%s, err:%s", id, err)
		//	}
		//
		//	ids = append(ids, int(coupon.Id))
		//} else {
		//	ids[0] = int(coupon.Id)
		//}
		//entityIds, _ := util.JsonFast.MarshalToString(ids)
		//affected, err := svc.displace.UpdateDisplaceResultRecord(id, entityIds)
		//if affected != 1 || err != nil {
		//	log.Log.Errorf("displace_trace: update coupon entityids fail, id:%s, coupon:%+v, err:%s", id, coupon, err)
		//}
	}

	// 清除缓存
	svc.coupon.DelCouponBatchByRds(fmt.Sprint(batch.Id))

	svc.Engine.Commit()

	return nil
}

// 更新卡券所有者
func (svc *DisplaceModule) UpdateCouponInfo(coupon *models.NftCoupon) error {
	str, _ := util.JsonFast.MarshalToString(coupon)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("displace_trace: update coupon batch fail, couponId:%d, err:%s", coupon.Id, err)
		return err
	}

	cols := "user_id, received_tm, valid_start_tm, valid_end_tm, update_at"
	condition := fmt.Sprintf("id=%d", coupon.Id)
	// 更改券所有者 及 券属性
	affected, err := svc.coupon.UpdateCouponInfo(condition, cols, mp)
	if err != nil {
		log.Log.Errorf("displace_trace: update coupon fail, couponId:%d, err:%s", coupon.Id, err)
		return err
	}

	if affected != 1 {
		log.Log.Errorf("displace_trace: update coupon fail, couponId:%d, affected != 1", coupon.Id)
		return errors.New("update coupon status fail")
	}

	return nil
}

// 添加卡券所有者
func (svc *DisplaceModule) AddCouponInfo(coupon *models.NftCoupon) error {
	affected, err := svc.coupon.AddCouponInfo(coupon)
	if affected != 1 || err != nil {
		log.Log.Errorf("displace_trace: add coupon info fail, coupon:%+v, err:%s", coupon, err)
		return errors.New("add coupon fail")
	}

	return nil
}

// 记录中奖结果
func (svc *DisplaceModule) RecordDisplaceResult(result *models.DisplaceResultRecord) (int64, error) {
	return svc.displace.AddDisplaceResultRecord(result)
}

// 销毁藏品 先标注为 销毁中
func (svc *DisplaceModule) DestructionCollection(userId string, idList []string) int {
	affected, err := svc.collection.DestructionCasting(userId, idList, 1)
	if affected != int64(len(idList)) || err != nil {
		log.Log.Errorf("displace_trace: destruction casting fail, userId:%s, len(idList):%d, affected:%d, err:%s", len(idList), affected, err)
		return errdef.DISPLACE_DESTRUCTION_FAIL
	}

	return errdef.SUCCESS
}

// opType 操作类型 1 转赠 2 空投
func (svc *DisplaceModule) SAddCollectionOrderNum(opType int, itemId string, orderNum int64) {
	switch opType {
	case consts.OP_TYPE_TRANSFER:
		// 赠送 返还到系统预留库存
		if _, err := svc.collection.SAddSysCastingOrderNum(itemId, orderNum); err != nil {
			log.Log.Errorf("displace_trace: sadd sys casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

	case consts.OP_TYPE_PARADROP, consts.OP_TYPE_SYNTHESIS:
		// 空投 返还到销售库存
		num, err := svc.collection.SAddCastingOrderNum(itemId, orderNum)
		if num != 1 || err != nil {
			log.Log.Errorf("displace_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

		if _, err := svc.collection.IncrCollectionSaleNumByRds(itemId, -1); err != nil {
			log.Log.Errorf("displace_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", itemId, orderNum, err)
		}
	}
}

// 转赠/空投/合成/置换 藏品
func (svc *DisplaceModule) CollectionTransfer(opType int, id, itemId, userId string) (int, int, int64) {
	toUser := svc.user.FindUserByUserid(userId)
	if toUser == nil {
		log.Log.Errorf("displace_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, 0, 0
	}

	collection, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("displace_trace: get collection by itemId:%s", itemId)
		return errdef.COLLECTION_INFO_FAIL, 0, 0
	}

	if collection == nil {
		log.Log.Errorf("displace_trace: collection not found, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS, 0, 0
	}

	if toUser.UserHash == "" {
		log.Log.Errorf("displace_trace: userHash is empty, userId:%s, userHash:%s,", toUser.UserId, toUser.UserHash)
		return errdef.USER_INVALID_HASH, 0, 0
	}

	var (
		orderNum, transferType, recordType, msgType int
		topic                                       string
	)
	switch opType {
	// 5 置换
	case consts.OP_TYPE_DISPLACE:
		// 随机获取一个销售的藏品序号
		orderNum, err = svc.collection.SPopCastingOrderNum(collection.ItemId)
		if err != nil {
			log.Log.Errorf("displace_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
		}

		// todo: 空投取的销售库存 是否应增加销量？
		if _, err := svc.collection.IncrCollectionSaleNumByRds(collection.ItemId, 1); err != nil {
			log.Log.Errorf("displace_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", collection.ItemId, orderNum, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

		transferType = 0
		recordType = int(consts.TYPE_DISPLACE)
		topic = "置换藏品"
		msgType = int(consts.MSG_TYPE_DISPLACE_COLLECTION_NOTIFY)

	case consts.OP_TYPE_DESTRUCTION:

	default:
		log.Log.Errorf("displace_trace: invalid opType, opType:%d", opType)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
	}

	// 获取藏品铸造信息
	detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("displace_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("displace_trace: ownerType not develop, itemId:%s, orderNum:%d, mobileNum:%s, ownerType:%d",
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
		log.Log.Errorf("displace_trace: add transfer record fail, toUserId:%s, id:%s, err:%s", toUser.UserId, detail.Id, err)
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
		log.Log.Errorf("displace_trace: update collection owned fail, toUid:%s, id:%s, err:%s",
			toUser.UserId, detail.Id, err)
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum, 0
	}

	if _, err := svc.notify.AddMsgNotify(now, msgType, toUser.UserId,
		fmt.Sprintf(consts.DISPLACE_MSG, collection.CollectionName), topic); err != nil {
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
			// todo
			log.Log.Errorf("displace_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0

		}

		// todo
		if resp.StatusCode != 200 {
			log.Log.Errorf("displace_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, "+
				"err:%s, msg:%s", config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err, resp.Status)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

	}

	rd, err := svc.displace.GetDisplaceResultRecordById(id)
	if rd == nil || err != nil {
		log.Log.Errorf("displace_trace: get displace result record by id fail, id:%s, err:%s", id, err)
	}

	if rd != nil {
		rds := dao.NewRedisDao()
		if _, err := rds.SADD(rdskey.MakeKey(rdskey.DISPLACE_ENTITY_ID, id), detail.Id); err != nil {
			log.Log.Errorf("displace_trace: sadd entity id fail, id:%s, couponId:%d", id, detail.Id)
		}

		num, err := rds.SCARD(rdskey.MakeKey(rdskey.DISPLACE_ENTITY_ID, id))
		if err != nil {
			log.Log.Errorf("displace_trace: scard fail,id:%s, couponId:%d, err:%s", id, detail.Id, err)
		}
		if num == rd.AvailableQuantity {
			ids, err := rds.SMEMBERS(rdskey.MakeKey(rdskey.DISPLACE_ENTITY_ID, id))
			if err != nil {
				log.Log.Errorf("displace_trace: smembers fail, id:%s, couponId:%d, err:%s", err, id, detail.Id, err)
			}

			if len(ids) > 0 {
				entityIds, _ := util.JsonFast.MarshalToString(ids)
				affected, err := svc.displace.UpdateDisplaceResultRecord(id, entityIds)
				if affected != 1 || err != nil {
					log.Log.Errorf("displace_trace: update coupon entityids fail, id:%s, coupon:%+v, err:%s", id, detail, err)
				}
			}
		}
		//ids := make([]int, 0)
		//if rd.EntityId != "" {
		//	if err := util.JsonFast.UnmarshalFromString(rd.EntityId, &ids); err != nil {
		//		log.Log.Errorf("displace_trace: unmarshal entityid fail, id:%s, err:%s", id, err)
		//	}
		//	ids = append(ids, int(detail.Id))
		//} else {
		//	ids[0] = int(detail.Id)
		//}
		//
		//entityIds, _ := util.JsonFast.MarshalToString(ids)
		//affected, err := svc.displace.UpdateDisplaceResultRecord(id, entityIds)
		//if affected != 1 || err != nil {
		//	log.Log.Errorf("displace_trace: update entityids fail, id:%s, detail:%+v, err:%s", id, detail, err)
		//}
	}

	content := fmt.Sprintf("恭喜您获得置换的《%s》～", collection.CollectionName)
	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.PushSystemNotifyEventInfo(content, int32(consts.MSG_TYPE_DISPLACE_COLLECTION_NOTIFY)),
		consts.EVENT_SYSTEM, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("displace_trace: push system notify event fail, userId:%s, err:%s", toUser.UserId, err)
	}

	return errdef.SUCCESS, orderNum, detail.Id
}

func (svc *DisplaceModule) DisplaceProcess(results []*models.DisplaceResultConfig) (bool, *models.DisplaceResultConfig, int) {
	var hasSuccess bool
	var result *models.DisplaceResultConfig
	var curCode int

	// 匹配合成配置
	for _, item := range results {
		result = item
		curCode = 0
		hasSuccess = true
		break

	}

	return hasSuccess, result, curCode
}
