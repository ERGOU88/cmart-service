package coupon

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/models/muser"
	redisMq "cmart-service/server/redismq/event"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strconv"
	"strings"
	"time"
)

type CouponModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	coupon     *mcoupon.CouponModel
	collection *mcollection.CollectionModel
}

func New(c *gin.Context) CouponModule {
	socket := dao.AppEngine.NewSession()
	return CouponModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		coupon:     mcoupon.NewCouponModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		Engine:     socket,
	}
}

// 后台添加电子券
func (svc *CouponModule) AddElectronicCoupon(params *mcoupon.AddCouponBatchParam) int {
	length := len(params.CouponCodes)
	if length == 0 || params.Quota == 0 || params.Quota != length {
		log.Log.Errorf("coupon_trace: invalid couponCodes:%+v", params.CouponCodes)
		return errdef.INVALID_PARAMS
	}

	now := int(time.Now().Unix())
	couponBatch := &models.NftCouponBatch{
		BatchName:       params.BatchName,
		CouponName:      params.CouponName,
		Icon:            params.Icon,
		CouponType:      params.CouponType,
		CouponReduction: params.CouponReduction,
		Quota:           params.Quota,
		StartTime:       params.StartTime,
		EndTime:         params.EndTime,
		ValidType:       params.ValidType,
		ValidStartTm:    params.ValidStartTm,
		ValidEndTm:      params.ValidEndTm,
		ValidDuration:   params.ValidDuration,
		CreateAt:        now,
		UpdateAt:        now,
		Status:          0,
		IsMutex:         params.IsMutex,
	}

	affected, err := svc.coupon.AddCouponBatch(couponBatch)
	if affected != 1 || err != nil {
		log.Log.Errorf("coupon_trace: add coupon batch fail, params:%+v, err:%s", params, err)
		return errdef.COUPON_TRANSFER_ADD_FAIL
	}

	if length > 0 {
		go func() {
			for cur, code := range params.CouponCodes {
				svc.PushGenCouponEvent(cur, int(couponBatch.Id), params.Quota, params.CouponType, code)
			}
		}()
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增电子券【批次ID:%d, 配额:%d】", couponBatch.Id, couponBatch.Quota))
	return errdef.SUCCESS
}

// 后台添加转赠券
func (svc *CouponModule) AddTransferCoupon(params *mcoupon.AddCouponBatchParam) int {
	if params.Quota < 0 {
		log.Log.Errorf("coupon_trace: invalid quota:%d", params.Quota)
		return errdef.INVALID_PARAMS
	}

	now := int(time.Now().Unix())
	couponBatch := &models.NftCouponBatch{
		BatchName:       params.BatchName,
		CouponName:      params.CouponName,
		Icon:            params.Icon,
		CouponType:      params.CouponType,
		CouponReduction: params.CouponReduction,
		Quota:           params.Quota,
		EndTime:         params.EndTime,
		ValidType:       params.ValidType,
		ValidDuration:   params.ValidDuration,
		CreateAt:        now,
		UpdateAt:        now,
		StartTime:       now,
		IsMutex:         params.IsMutex,
		IsPermanentUse:  params.IsPermanentUse,
	}

	// 1 相对时效
	if params.ValidType == 1 {
		couponBatch.ValidStartTm = now
		couponBatch.ValidEndTm = now + params.ValidDuration
	}

	// 2 绝对时效
	if params.ValidType == 2 {
		couponBatch.ValidStartTm = params.ValidStartTm
		couponBatch.ValidEndTm = params.ValidDuration
	}

	// 配额 0 表示数量没有限制 批次券直接设为可用
	if params.Quota == 0 {
		couponBatch.Status = 1
	} else {
		// 配额 > 0 需要异步生成 状态设为 生成中
		couponBatch.Status = 0
	}

	affected, err := svc.coupon.AddCouponBatch(couponBatch)
	if affected != 1 || err != nil {
		log.Log.Errorf("coupon_trace: add coupon batch fail, params:%+v, err:%s", params, err)
		return errdef.COUPON_TRANSFER_ADD_FAIL
	}

	if params.Quota > 0 {
		go func() {
			for i := 0; i < params.Quota; i++ {
				svc.PushGenCouponEvent(i, int(couponBatch.Id), params.Quota, params.CouponType, util.GetXIDStr())
			}
		}()
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增%s【批次ID:%d, 配额:%d】", svc.GenCouponName(params.CouponType), couponBatch.Id, couponBatch.Quota))
	return errdef.SUCCESS
}

func (svc *CouponModule) GenCouponName(couponType int) string {
	switch couponType {
	case 0:
		return "转赠券"
	case 1:
		return "电子券"
	case 2:
		return "抽奖券"
	case 3:
		return "抽签券"
	case 4:
		return "批量购买券"
	}

	return ""
}

// push生成转赠券/电子券事件
func (svc *CouponModule) PushGenCouponEvent(curNum, batchId, quota, couponType int, code string) {
	if err := redisMq.PushEventMsg(redisMq.GenCouponEvent(curNum, batchId, quota, couponType, code),
		rdskey.MSG_GEN_COUPON_KEY); err != nil {
		log.Log.Errorf("coupon_trace: push gen coupon event fail, err:%s", err)
	}
}

// 获取券批次列表 couponType 0 转赠券 1 电子券 2 抽奖券 3 抽签券
func (svc *CouponModule) GetCouponBatchList(page, size int, couponType, status string) ([]*models.NftCouponBatch, int) {
	offset := (page - 1) * size
	list, err := svc.coupon.GetCouponBatchList(offset, size, couponType, status)
	if err != nil {
		log.Log.Errorf("coupon_trace: get coupon batch list fail, err:%s", err)
		return nil, errdef.COUPON_BATCH_LIST_FAIL
	}

	if len(list) == 0 {
		return []*models.NftCouponBatch{}, errdef.SUCCESS
	}

	for _, item := range list {
		//if item.TakeCount == 0 {
		total, err := svc.coupon.GetTotalCouponByBatchId(fmt.Sprint(item.Id), couponType)
		if err != nil {
			log.Log.Errorf("coupon_trace: get total coupon by batchId fail, batchId:%d, err:%s", item.Id, err)
		}

		item.TakeCount = int(total)
		//}
	}

	return list, errdef.SUCCESS
}

// 获取券批次总数
func (svc *CouponModule) GetCouponBatchTotal(couponType, status string) int64 {
	total, err := svc.coupon.GetCouponBatchTotal(couponType, status)
	if err != nil {
		log.Log.Errorf("coupon_trace: get coupon batch total fail, err:%s", err)
	}

	return total
}

// 获取卡券总数
func (svc *CouponModule) GetCouponTotal(batchId, queryType, userId, status, cType string) int64 {
	couponType, _ := strconv.Atoi(cType)
	total, err := svc.coupon.GetTotalCouponByBackend(batchId, queryType, userId, status, couponType)
	if err != nil {
		log.Log.Errorf("coupon_trace: get coupon total fail, err:%s", err)
	}

	return total
}

// 获取券列表 couponType 0 转赠券 1 电子券
func (svc *CouponModule) GetCouponList(page, size int, couponType, batchId, queryType string) ([]*models.NftCoupon, int) {
	offset := (page - 1) * size
	list, err := svc.coupon.GetCouponListByBackend(offset, size, 0, batchId, queryType, "", couponType, "")
	if err != nil {
		log.Log.Errorf("coupon_trace: get coupon list fail, err:%s", err)
		return nil, errdef.COUPON_LIST_FAIL
	}

	if len(list) == 0 {
		return []*models.NftCoupon{}, errdef.SUCCESS
	}

	return list, errdef.SUCCESS
}

// 空投转赠券/电子券
func (svc *CouponModule) AirDropCoupon(reqParams *mcoupon.AirDropCouponReq) int {

	batch, err := svc.coupon.GetCouponBatchById(fmt.Sprint(reqParams.CouponBatchId))
	if batch == nil || err != nil {
		log.Log.Errorf("coupon_trace: get coupon batch by id fail, batchId:%s, err:%s", reqParams.CouponBatchId, err)
		return errdef.COUPON_BATCH_INFO_FAIL
	}

	count := len(reqParams.ItemIds)
	if count == 0 {
		return errdef.INVALID_PARAMS
	}

	itemIds := "'" + strings.Join(reqParams.ItemIds, "','") + "'"
	fmt.Printf("\n itemIds:%s", itemIds)
	// 获取同时拥有这些藏品的用户
	uList, err := svc.collection.GetCombinedAirDropUser(itemIds, count)
	if err != nil {
		log.Log.Errorf("coupon_trace: get combined airdrop user fail, itemIds:%s, err:%s", itemIds, err)
		return errdef.COLLECTION_COMBINED_AIRDROP_USER
	}

	if len(uList) == 0 {
		log.Log.Error("collection_trace: uList len 0")
		return errdef.SUCCESS
	}

	// 最终发放名额列表
	grantlist := svc.collection.GetGrantUserList(uList, itemIds)

	// 需空投的总人数
	totalNum := len(grantlist)

	// 配额 == 0 表示没有限制
	if batch.Quota > 0 {
		if batch.Status == 0 {
			return errdef.COUPON_HAS_BUILDING
		}

		if batch.Status == 2 {
			return errdef.COUPON_IS_INVALIDITY
		}

		// 查看剩余券数量
		num, err := svc.coupon.SCardCouponId(fmt.Sprint(batch.Id))
		if err != nil && err != redis.ErrNil {
			log.Log.Errorf("coupon_trace: scard coupon id fail, err:%s, batchId:%d", err, batch.Id)
			return errdef.COLLECTION_STOCK_INFO_FAIL
		}

		// 剩余库存不足
		if num < totalNum {
			log.Log.Errorf("coupon_trace: stock not enough, itemIds:%s, batchId:%d, curNum:%d, totalNum:%d",
				itemIds, batch.Id, num, totalNum)
			return errdef.COUPON_STOCK_NOT_ENOUGH
		}
	}

	xid := util.GetXID()
	opId := "batch" + fmt.Sprint(reqParams.CouponBatchId) + "_" + fmt.Sprint(xid)
	key := rdskey.MakeKey(rdskey.COUPON_AIR_DROP_LOCK, opId)
	rds := dao.NewRedisDao()
	b, err := rds.SETNX(key)
	if !b || err != nil {
		log.Log.Errorf("coupon_trace: other admin airdrop, opId:%s, batchId:%d, b:%v, err:%s", opId, reqParams.CouponBatchId, b, err)
		return errdef.COUPON_OTHER_AIRDROP
	}

	if _, err := rds.EXPIRE64(key, 300); err != nil {
		log.Log.Errorf("coupon_trace: expire airdrop repeat key err:%s", err)
		return errdef.COUPON_OTHER_AIRDROP
	}

	sysId := jwt.GetUserInfo(svc.context, consts.IDENTIFY)
	userName := jwt.GetUserInfo(svc.context, consts.USER_NAME)
	roleName := jwt.GetUserInfo(svc.context, consts.ROLE_NAME)
	for _, uid := range grantlist {
		bts, _ := util.JsonFast.Marshal(protocol.AirDropCouponEvent{
			ItemIds:          itemIds,
			BatchId:          batch.Id,
			UserId:           uid,
			TotalNum:         totalNum,
			Xid:              xid,
			SysId:            sysId,
			UserName:         userName,
			RoleName:         roleName,
			OpertionUniqueId: opId,
		})

		if err := redisMq.PushEventMsg(bts, rdskey.COUPON_AIR_DROP_LIST); err != nil {
			log.Log.Errorf("coupon_trace: push combined airDrop event fail, itemIds:%s, batchId:%d, "+
				"userId:%s, err:%s", itemIds, batch.Id, uid, err)
		}
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("空投%s【批次ID:%d, 券名称:%s, 筛选条件:%v, 可空投的用户列表:%v】",
		svc.GetCouponTypeName(batch.CouponType), batch.Id, batch.CouponName, reqParams.ItemIds, grantlist))

	return errdef.SUCCESS
}

// 获取券类型名称
func (svc *CouponModule) GetCouponTypeName(couponType int) string {
	switch couponType {
	case 0:
		return "转赠券"
	case 1:
		return "电子券"
	}

	return ""
}

func (svc *CouponModule) SetBatchStatus(params *mcoupon.SetStatusReq) int {
	batch, err := svc.coupon.GetCouponBatchById(fmt.Sprint(params.BatchId))
	if batch == nil || err != nil {
		log.Log.Errorf("coupon_trace: get coupon batch by id fail, batchId:%d, err:%s", params.BatchId, err)
		return errdef.COUPON_BATCH_INFO_FAIL
	}

	now := time.Now().Unix()
	cols := "status, update_at"
	mp := map[string]interface{}{
		"status":    2,
		"update_at": now,
	}

	if _, err := svc.coupon.UpdateCouponBatchInfo(fmt.Sprint(batch.Id), cols, mp); err != nil {
		log.Log.Errorf("coupon_trace: update coupon batch info fail, batchId:%d", batch.Id)
		return errdef.COUPON_SET_STATUS_FAIL
	}

	condition := fmt.Sprintf("batch_id=%d AND status=0", params.BatchId)
	cols = "status, update_at"
	mp = map[string]interface{}{
		// 4 强制失效
		"status":    4,
		"update_at": now,
	}

	// 将所属该批次下的卡券 设为无效
	if _, err := svc.coupon.UpdateCouponInfo(condition, cols, mp); err != nil {
		log.Log.Errorf("coupon_trace: update coupon info fail, batchId:%d, err:%s", params.BatchId, err)
		return errdef.COUPON_SET_STATUS_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("将%s设为无效,【批次ID:%d, 券名称:%s】",
		svc.GetCouponTypeName(batch.CouponType), batch.Id, batch.CouponName))

	return errdef.SUCCESS
}

func (svc *CouponModule) AirDrop(params *mcoupon.AirDropReq) int {
	batch, err := svc.coupon.GetCouponBatchById(fmt.Sprint(params.CouponBatchId))
	if batch == nil || err != nil {
		log.Log.Errorf("coupon_trace: get coupon batch by id fail, batchId:%s, err:%s", params.CouponBatchId, err)
		return errdef.COUPON_BATCH_INFO_FAIL
	}

	// 需空投的总人数
	totalNum := len(params.MobileList)

	// 配额 == 0 表示没有限制
	if batch.Quota > 0 {
		if batch.Status == 0 {
			return errdef.COUPON_HAS_BUILDING
		}

		if batch.Status == 2 {
			return errdef.COUPON_IS_INVALIDITY
		}

		// 查看剩余券数量
		num, err := svc.coupon.SCardCouponId(fmt.Sprint(batch.Id))
		if err != nil && err != redis.ErrNil {
			log.Log.Errorf("coupon_trace: scard coupon id fail, err:%s, batchId:%d", err, batch.Id)
			return errdef.COLLECTION_STOCK_INFO_FAIL
		}

		// 剩余库存不足
		if num < totalNum {
			log.Log.Errorf("coupon_trace: stock not enough, batchId:%d, curNum:%d, totalNum:%d",
				batch.Id, num, totalNum)
			return errdef.COUPON_STOCK_NOT_ENOUGH
		}
	}

	xid := util.GetXID()
	opId := "batch" + fmt.Sprint(params.CouponBatchId) + "_" + fmt.Sprint(xid)
	key := rdskey.MakeKey(rdskey.COUPON_AIR_DROP_LOCK, opId)
	rds := dao.NewRedisDao()
	b, err := rds.SETNX(key)
	if !b || err != nil {
		log.Log.Errorf("coupon_trace: other admin airdrop, opId:%s, batchId:%d, b:%v, err:%s", opId, params.CouponBatchId, b, err)
		return errdef.COUPON_OTHER_AIRDROP
	}

	if _, err := rds.EXPIRE64(key, 300); err != nil {
		log.Log.Errorf("coupon_trace: expire airdrop repeat key err:%s", err)
		return errdef.COUPON_OTHER_AIRDROP
	}

	sysId := jwt.GetUserInfo(svc.context, consts.IDENTIFY)
	userName := jwt.GetUserInfo(svc.context, consts.USER_NAME)
	roleName := jwt.GetUserInfo(svc.context, consts.ROLE_NAME)
	for _, mobileNum := range params.MobileList {
		user, err := svc.user.FindUserByPhone(mobileNum)
		if err != nil || user == nil {
			log.Log.Errorf("coupon_trace: find user by phone fail, mobileNum:%d, err:%s", mobileNum, err)
			continue
		}

		bts, _ := util.JsonFast.Marshal(protocol.AirDropCouponEvent{
			ItemIds:          "",
			BatchId:          batch.Id,
			UserId:           user.UserId,
			TotalNum:         totalNum,
			Xid:              xid,
			SysId:            sysId,
			UserName:         userName,
			RoleName:         roleName,
			OpertionUniqueId: opId,
		})

		if err := redisMq.PushEventMsg(bts, rdskey.COUPON_AIR_DROP_LIST); err != nil {
			log.Log.Errorf("coupon_trace: push combined airDrop event fail, batchId:%d, "+
				"userId:%s, err:%s", batch.Id, user.UserId, err)
		}
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("券列表空投%s【批次ID:%d, 券名称:%s, 空投的用户手机号列表:%v】",
		svc.GetCouponTypeName(batch.CouponType), batch.Id, batch.CouponName, params.MobileList))

	return errdef.SUCCESS
}
