package clottery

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
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/models/mlottery"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"time"
)

type LotteryModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	User       *muser.UserModel
	lottery    *mlottery.LotteryModel
	collection *mcollection.CollectionModel
	notify     *mnotify.NotifyModel
	coupon     *mcoupon.CouponModel
}

func New(c *gin.Context) LotteryModule {
	socket := dao.AppEngine.NewSession()
	return LotteryModule{
		context:    c,
		User:       muser.NewUserModel(socket),
		lottery:    mlottery.NewLotteryModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		notify:     mnotify.NewNotifyModel(socket),
		coupon:     mcoupon.NewCouponModel(socket),
		Engine:     socket,
	}
}

func (svc *LotteryModule) GenTimesByOpType(opType string) int64 {
	switch opType {
	case "1":
		return 1
	case "2":
		return 5
	}

	return 0
}

// 获取用户剩余抽奖次数
func (svc *LotteryModule) GetUserLotteryRemainTimes(userId, lotteryType string) int64 {
	var total int64
	var err error
	switch lotteryType {
	case "0":
		total, err = svc.lottery.GetLotteryCouponTotalByUser(userId)
		if err != nil {
			log.Log.Errorf("lottery_trace: get lottery coupon total by User fail, userId:%s, err:%s", userId, err)
			return 0
		}
	case "1":
		total, err = svc.lottery.GetDrawCouponTotalByUser(userId)
		if err != nil {
			log.Log.Errorf("lottery_trace: get lottery coupon total by User fail, userId:%s, err:%s", userId, err)
			return 0
		}
	}

	return total
}

func (svc *LotteryModule) GetLotteryRecord(userId string, page, size int) ([]*mlottery.LotteryResult, int, int) {
	offset := (page - 1) * size
	condition := fmt.Sprintf("is_delete=0 AND user_id='%s' AND lottery_type=0", userId)
	list, err := svc.lottery.GetLotteryRecord(condition, offset, size)
	if err != nil {
		log.Log.Errorf("lottery_trace: get lottery record fail, err:%s", err)
		return nil, errdef.ERROR, 0
	}

	if len(list) == 0 {
		return []*mlottery.LotteryResult{}, errdef.SUCCESS, 0
	}

	res := make([]*mlottery.LotteryResult, len(list))
	for index, item := range list {
		info := &mlottery.LotteryResult{
			Id:        item.Id,
			UserId:    item.UserId,
			PrizeName: item.PrizeName,
			PrizeType: item.PrizeType,
			//RelateId: item.RelateId,
			Status:      item.Status,
			CreateAt:    item.CreateAt,
			HasWin:      item.HasWin,
			PrizeLevel:  item.PrizeLevel,
			LotteryType: item.LotteryType,
		}

		res[index] = info
	}

	total, err := svc.lottery.GetTotalByCondition(condition)
	if err != nil {
		log.Log.Errorf("lottery_trace: get lottery total fail, err:%s", err)
	}

	return res, errdef.SUCCESS, int(total)
}

// 保底抽奖
func (svc *LotteryModule) UserLotteryByMinGuarantee(userId, opType, lotteryType string) (int, []*mlottery.UserLotteryDetail, int64) {
	if lotteryType == "0" {
		status, err := svc.lottery.GetLotteryStatus()
		if err != nil && err != redis.ErrNil {
			log.Log.Errorf("lottery_trace: get lottery status fail, err:%s", err)
			return errdef.LOTTERY_STATUS_FAIL, nil, 0
		}

		if status != "1" && status != "" {
			log.Log.Errorf("lottery_trace: lottery not open, status:%s", status)
			return errdef.LOTTERY_NOT_OPEN, nil, 0
		}
	}

	b, err := svc.lottery.SetLotteryLock(userId, lotteryType)
	if !b || err != nil {
		log.Log.Errorf("lottery_trace: set lottery lock fail, userId:%s, b:%v, err:%s", userId, b, err)
		return errdef.LOTTERY_REPEAT_OP, nil, 0
	}

	if _, err := svc.lottery.SetLotteryLockExpire(userId, lotteryType); err != nil {
		log.Log.Errorf("lottery_trace: set lock expire fail, userId:%s, b:%v, err:%s", userId, b, err)
	}

	defer func() {
		if _, err = svc.lottery.DelLotteryLock(userId, lotteryType); err != nil {
			log.Log.Errorf("lottery_trace: del lock fail,userId:%s, err:%s", userId, err)
		}
	}()

	user := svc.User.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("lottery_trace: User not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil, 0
	}

	times := svc.GenTimesByOpType(opType)
	if times == 0 {
		log.Log.Errorf("lottery_trace: invalid opType, userId:%s, opType:%d", userId, opType)
		return errdef.LOTTERY_INVALID_OP_TYPE, nil, 0
	}

	var total, couponType int64
	switch lotteryType {
	// 抽奖
	case "0":
		total, err = svc.lottery.GetLotteryCouponTotalByUser(userId)
		if err != nil {
			log.Log.Errorf("lottery_trace: get lottery coupon total by User fail, userId:%s, err:%s", userId, err)
			return errdef.LOTTERY_GET_TIMES_FAIL, nil, 0
		}

		couponType = 2
	// 抽签
	case "1":
		total, err = svc.lottery.GetDrawCouponTotalByUser(userId)
		if err != nil {
			log.Log.Errorf("lottery_trace: get draw coupon total by User fail, userId:%s, err:%s", userId, err)
			return errdef.LOTTERY_GET_TIMES_FAIL, nil, 0
		}

		couponType = 3
	default:
		log.Log.Errorf("lottery_trace: userId:%s, invalid lotteryType:%s", userId, lotteryType)
		return errdef.INVALID_PARAMS, nil, 0
	}

	if total < times {
		log.Log.Errorf("lottery_trace: times not enough, total:%d, times:%d, lotteryType:%s", total, times, lotteryType)
		return errdef.LOTTERY_TIMES_NOT_ENOUGH, nil, total
	}

	prizes, err := svc.lottery.GetPrizeConfList(lotteryType)
	if err != nil {
		log.Log.Errorf("lottery_trace: get prize conf list fail, userId:%s, err:%s", userId, err)
		return errdef.LOTTERY_PRIZE_FAIL, nil, total
	}

	if len(prizes) == 0 {
		return errdef.LOTTERY_PRIZE_FAIL, nil, total
	}

	now := int(time.Now().Unix())
	//affected, err := svc.lottery.UpdateLotteryCouponInfo(userId, now, int(times))
	//if affected != times || err != nil {
	//	log.Log.Errorf("lottery_trace: update lottery coupon info fail,userId:%s, affected:%d, err:%s", userId, affected, err)
	//	return errdef.LOTTERY_FAIL, nil, total
	//}

	res := make([]*mlottery.UserLotteryDetail, times)
	for i := 0; i < int(times); i++ {
		hasWin, prize, curCode := svc.LotteryProcess(prizes)
		log.Log.Infof("lottery_result: userId:%s, hasWin:%v, prize:%+v, curCode:%d, times:%d, curTimes:%d", userId, hasWin, prize, curCode, times, i+1)
		result := svc.DistributeRewardsByMinGuarantee(prize, user, hasWin)
		info := &mlottery.UserLotteryDetail{
			UserId: userId,
			//PrizeName: result.PrizeName,
			PrizeLevel: result.PrizeLevel,
		}

		res[i] = info

		total--
	}

	affected, err := svc.lottery.UpdateLotteryCouponInfo(userId, int(couponType), now, int(times))
	if affected != times || err != nil {
		log.Log.Errorf("lottery_trace: update lottery coupon info fail,userId:%s, affected:%d, err:%s", userId, affected, err)
	}

	return errdef.SUCCESS, res, total
}

// 发放奖励(保底抽奖模式)
func (svc *LotteryModule) DistributeRewardsByMinGuarantee(prize *models.PrizeConfig, user *models.User, hasWin bool) *models.WinningResult {
	extra, _ := util.JsonFast.MarshalToString(prize)
	now := int(time.Now().Unix())
	result := &models.WinningResult{
		PrizeId:     prize.Id,
		PrizeImg:    prize.PrizeImg,
		UserId:      user.UserId,
		PrizeLevel:  prize.PrizeLevel,
		PrizeName:   prize.PrizeName,
		PrizeType:   prize.PrizeType,
		RelateId:    prize.RelateId,
		Status:      0,
		HasWin:      0,
		Extra:       extra,
		CreateAt:    now,
		UpdateAt:    now,
		LotteryType: prize.LotteryType,
	}

	// 作为保底的6等奖
	sixPrize, err := svc.lottery.GetPrizeConfBySix()
	if err != nil {
		log.Log.Errorf("lottery_trace: get prize conf by six fail, err:%s", err)
	}

	switch prize.PrizeType {
	// 奖品类型 -1 表示无奖励 未中奖
	case -1:
	// 藏品奖励
	case 0:
		// 发放藏品奖励
		code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, "", prize.RelateId, user)
		if code != errdef.SUCCESS && orderNum > 0 {
			svc.SAddCollectionOrderNum(consts.OP_TYPE_PARADROP, prize.RelateId, int64(orderNum))
		}

		if code == errdef.SUCCESS {
			result.EntityId = fmt.Sprint(castingId)
			result.HasWin = 1
			result.Status = 1
		} else {
			result.Status = 0
		}

	// 转赠券奖励
	case 1:
		err, id := svc.DistributeCoupon(prize.LotteryType, prize.RelateId, user.UserId)
		if err != nil {
			result.PrizeId = sixPrize.Id
			result.PrizeImg = sixPrize.PrizeImg
			result.UserId = user.UserId
			result.PrizeLevel = sixPrize.PrizeLevel
			result.PrizeName = sixPrize.PrizeName
			result.PrizeType = sixPrize.PrizeType
			result.RelateId = sixPrize.RelateId
			result.Status = 0
			result.HasWin = 1
			result.LotteryType = sixPrize.LotteryType

			//code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, sixPrize.RelateId, User)
			//if code != errdef.SUCCESS && orderNum > 0 {
			//	svc.SAddBlindBoxOrderNum(consts.OP_TYPE_PARADROP, sixPrize.RelateId, int64(orderNum))
			//}
			//
			//if code == errdef.SUCCESS {
			//	result.EntityId = int(castingId)
			//	result.HasWin = 1
			//	result.Status = 1
			//}
		} else {
			result.EntityId = fmt.Sprint(id)
			result.HasWin = 1
			result.Status = 1
		}
	case 2:
		if hasWin {
			result.HasWin = 1
		}

		// 记录发放数量
		num, err := svc.lottery.IncrLotteryDistributeNum(prize.Id)
		if err != nil {
			log.Log.Errorf("lottery_trace: incr lottery distribute num fail, prizeId:%d, err:%s", prize.Id, err)
		}

		if int(num) > prize.Count && prize.Count >= 0 || err != nil {
			result.PrizeId = sixPrize.Id
			result.PrizeImg = sixPrize.PrizeImg
			result.UserId = user.UserId
			result.PrizeLevel = sixPrize.PrizeLevel
			result.PrizeName = sixPrize.PrizeName
			result.PrizeType = sixPrize.PrizeType
			result.RelateId = sixPrize.RelateId
			result.Status = 0
			result.HasWin = 1
			result.LotteryType = sixPrize.LotteryType

			//code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, sixPrize.RelateId, User)
			//if code != errdef.SUCCESS && orderNum > 0 {
			//	svc.SAddBlindBoxOrderNum(consts.OP_TYPE_PARADROP, sixPrize.RelateId, int64(orderNum))
			//}
			//
			//if code == errdef.SUCCESS {
			//	result.EntityId = int(castingId)
			//	result.HasWin = 1
			//	result.Status = 1
			//}
		}

	case 3:
		err, id := svc.DistributeCoupon(prize.LotteryType, prize.RelateId, user.UserId)
		if err != nil {
			result.PrizeId = sixPrize.Id
			result.PrizeImg = sixPrize.PrizeImg
			result.UserId = user.UserId
			result.PrizeLevel = sixPrize.PrizeLevel
			result.PrizeName = sixPrize.PrizeName
			result.PrizeType = sixPrize.PrizeType
			result.RelateId = sixPrize.RelateId
			result.Status = 0
			result.HasWin = 1
			result.LotteryType = sixPrize.LotteryType

			//code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, sixPrize.RelateId, User)
			//if code != errdef.SUCCESS && orderNum > 0 {
			//	svc.SAddBlindBoxOrderNum(consts.OP_TYPE_PARADROP, sixPrize.RelateId, int64(orderNum))
			//}
			//
			//if code == errdef.SUCCESS {
			//	result.EntityId = int(castingId)
			//	result.HasWin = 1
			//	result.Status = 1
			//}
		} else {
			result.EntityId = fmt.Sprint(id)
			result.HasWin = 1
			result.Status = 1
		}

	default:
		result.PrizeId = sixPrize.Id
		result.PrizeImg = sixPrize.PrizeImg
		result.UserId = user.UserId
		result.PrizeLevel = sixPrize.PrizeLevel
		result.PrizeName = sixPrize.PrizeName
		result.PrizeType = sixPrize.PrizeType
		result.RelateId = sixPrize.RelateId
		result.Status = 0
		result.HasWin = 1
		result.LotteryType = sixPrize.LotteryType

		//code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, sixPrize.RelateId, User)
		//if code != errdef.SUCCESS && orderNum > 0 {
		//	svc.SAddBlindBoxOrderNum(consts.OP_TYPE_PARADROP, sixPrize.RelateId, int64(orderNum))
		//}
		//
		//if code == errdef.SUCCESS {
		//	result.EntityId = int(castingId)
		//	result.HasWin = 1
		//	result.Status = 1
		//}
	}

	if _, err := svc.RecordLotteryResult(result); err != nil {
		log.Log.Errorf("lottery_trace: record lottery result fail, userId:%s, result:%+v", user.UserId, result)
	}

	return result
}

func (svc *LotteryModule) UserLottery(userId, opType, lotteryType string) (int, []*mlottery.UserLotteryDetail, int64) {
	if lotteryType == "0" {
		status, err := svc.lottery.GetLotteryStatus()
		if err != nil && err != redis.ErrNil {
			log.Log.Errorf("lottery_trace: get lottery status fail, err:%s", err)
			return errdef.LOTTERY_STATUS_FAIL, nil, 0
		}

		if status != "1" && status != "" {
			log.Log.Errorf("lottery_trace: lottery not open, status:%s", status)
			return errdef.LOTTERY_NOT_OPEN, nil, 0
		}
	}

	b, err := svc.lottery.SetLotteryLock(userId, lotteryType)
	if !b || err != nil {
		log.Log.Errorf("lottery_trace: set lottery lock fail, userId:%s, b:%v, err:%s", userId, b, err)
		return errdef.LOTTERY_REPEAT_OP, nil, 0
	}

	if _, err := svc.lottery.SetLotteryLockExpire(userId, lotteryType); err != nil {
		log.Log.Errorf("lottery_trace: set lock expire fail, userId:%s, b:%v, err:%s", userId, b, err)
	}

	defer func() {
		if _, err = svc.lottery.DelLotteryLock(userId, lotteryType); err != nil {
			log.Log.Errorf("lottery_trace: del lock fail,userId:%s, err:%s", userId, err)
		}
	}()

	user := svc.User.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("lottery_trace: User not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil, 0
	}

	times := svc.GenTimesByOpType(opType)
	if times == 0 {
		log.Log.Errorf("lottery_trace: invalid opType, userId:%s, opType:%d", userId, opType)
		return errdef.LOTTERY_INVALID_OP_TYPE, nil, 0
	}

	var total, couponType int64
	switch lotteryType {
	// 抽奖
	case "0":
		total, err = svc.lottery.GetLotteryCouponTotalByUser(userId)
		if err != nil {
			log.Log.Errorf("lottery_trace: get lottery coupon total by User fail, userId:%s, err:%s", userId, err)
			return errdef.LOTTERY_GET_TIMES_FAIL, nil, 0
		}

		couponType = 2
	// 抽签
	case "1":
		total, err = svc.lottery.GetDrawCouponTotalByUser(userId)
		if err != nil {
			log.Log.Errorf("lottery_trace: get draw coupon total by User fail, userId:%s, err:%s", userId, err)
			return errdef.LOTTERY_GET_TIMES_FAIL, nil, 0
		}

		couponType = 3
	default:
		log.Log.Errorf("lottery_trace: userId:%s, invalid lotteryType:%s", userId, lotteryType)
		return errdef.INVALID_PARAMS, nil, 0
	}

	if total < times {
		log.Log.Errorf("lottery_trace: times not enough, total:%d, times:%d, lotteryType:%s", total, times, lotteryType)
		return errdef.LOTTERY_TIMES_NOT_ENOUGH, nil, total
	}

	prizes, err := svc.lottery.GetPrizeConfList(lotteryType)
	if err != nil {
		log.Log.Errorf("lottery_trace: get prize conf list fail, userId:%s, err:%s", userId, err)
		return errdef.LOTTERY_PRIZE_FAIL, nil, total
	}

	if len(prizes) == 0 {
		return errdef.LOTTERY_PRIZE_FAIL, nil, total
	}

	now := int(time.Now().Unix())
	//affected, err := svc.lottery.UpdateLotteryCouponInfo(userId, now, int(times))
	//if affected != times || err != nil {
	//	log.Log.Errorf("lottery_trace: update lottery coupon info fail,userId:%s, affected:%d, err:%s", userId, affected, err)
	//	return errdef.LOTTERY_FAIL, nil, total
	//}

	res := make([]*mlottery.UserLotteryDetail, times)
	for i := 0; i < int(times); i++ {
		hasWin, prize, curCode := svc.LotteryProcess(prizes)
		log.Log.Infof("lottery_result: userId:%s, hasWin:%v, prize:%+v, curCode:%d, times:%d, curTimes:%d", userId, hasWin, prize, curCode, times, i+1)
		result := svc.DistributeRewards(prize, user, hasWin)
		info := &mlottery.UserLotteryDetail{
			UserId: userId,
			//PrizeName: result.PrizeName,
			PrizeLevel: result.PrizeLevel,
		}

		res[i] = info

		total--
	}

	affected, err := svc.lottery.UpdateLotteryCouponInfo(userId, int(couponType), now, int(times))
	if affected != times || err != nil {
		log.Log.Errorf("lottery_trace: update lottery coupon info fail,userId:%s, affected:%d, err:%s", userId, affected, err)
	}

	return errdef.SUCCESS, res, total
}

// 发放奖励
func (svc *LotteryModule) DistributeRewards(prize *models.PrizeConfig, user *models.User, hasWin bool) *models.WinningResult {
	extra, _ := util.JsonFast.MarshalToString(prize)
	now := int(time.Now().Unix())
	result := &models.WinningResult{
		PrizeId:           prize.Id,
		PrizeImg:          prize.PrizeImg,
		UserId:            user.UserId,
		PrizeLevel:        prize.PrizeLevel,
		PrizeName:         prize.PrizeName,
		PrizeType:         prize.PrizeType,
		RelateId:          prize.RelateId,
		Status:            0,
		HasWin:            0,
		Extra:             extra,
		CreateAt:          now,
		UpdateAt:          now,
		LotteryType:       prize.LotteryType,
		AvailableQuantity: prize.AvailableQuantity,
	}

	switch prize.PrizeType {
	// 奖品类型 -1 表示无奖励 未中奖
	case -1:
	// 藏品奖励
	case 0:
		// 发放藏品奖励
		//code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, prize.RelateId, user)
		//if code != errdef.SUCCESS && orderNum > 0 {
		//	svc.SAddCollectionOrderNum(consts.OP_TYPE_PARADROP, prize.RelateId, int64(orderNum))
		//}

		//if code == errdef.SUCCESS {
		//	result.EntityId = int(castingId)
		result.HasWin = 1
		result.Status = 0
		//} else {
		//	result.PrizeType = -1
		//	result.RelateId = ""
		//	result.PrizeName = "未中奖"
		//	result.PrizeLevel = 100
		//	result.HasWin = 0
		//}

	// 转赠券奖励
	case 1:
		//err, id := svc.DistributeCoupon(prize.LotteryType, prize.RelateId, user.UserId)
		//if err != nil {
		//	result.PrizeType = -1
		//	result.RelateId = ""
		//	result.PrizeName = "未中奖"
		//	result.PrizeLevel = 100
		//} else {
		//	result.EntityId = int(id)
		result.HasWin = 1
		result.Status = 0
		//}
	case 2:
		if hasWin {
			result.HasWin = 1
		}

		// 记录发放数量
		num, err := svc.lottery.IncrLotteryDistributeNum(prize.Id)
		if err != nil {
			log.Log.Errorf("lottery_trace: incr lottery distribute num fail, prizeId:%d, err:%s", prize.Id, err)
		}

		if int(num) > prize.Count && prize.Count >= 0 {
			result.PrizeType = -1
			result.RelateId = ""
			result.PrizeName = "未中奖"
			result.PrizeLevel = 100
			result.HasWin = 0
		}

	case 3:
		//err, id := svc.DistributeCoupon(prize.LotteryType, prize.RelateId, user.UserId)
		//if err != nil {
		//	result.PrizeType = -1
		//	result.RelateId = ""
		//	result.PrizeName = "未中奖"
		//	result.PrizeLevel = 100
		//} else {
		//	result.EntityId = int(id)
		result.HasWin = 1
		result.Status = 1
		//}

	default:
		result.PrizeType = -1
		result.PrizeName = "未中奖"
		result.RelateId = ""
		result.PrizeLevel = 100
	}

	if _, err := svc.RecordLotteryResult(result); err != nil {
		log.Log.Errorf("lottery_trace: record lottery result fail, userId:%s, result:%+v", user.UserId, result)
	}

	if result.HasWin == 1 {
		switch result.PrizeType {
		// 0藏品 1转赠券 3抽奖券 4批量券
		case 0, 1, 3, 4:
			for i := 0; i < prize.AvailableQuantity; i++ {
				svc.PushLotteryEvent(user.UserId, result.RelateId, result.Id, result.PrizeType, now)
			}

		}
	}

	return result
}

func (svc *LotteryModule) PushLotteryEvent(userId, relateId string, id, relateType, now int) {
	if err := mq.PushEventMsg(mq.NewEvent(userId, mq.AsyncTransferEventInfo(relateId,
		userId, id, relateType), int32(consts.MSG_TYPE_TRANSFER_COLLECTION_NOTIFY), now), config.Global.PulsarTransferTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("lottery_trace: push transfer event fail, userId:%s, relateId:%s, relateType:%d, id:%d, err:%s", userId,
			relateId, relateType, id, err)
	}
}

// 发放券奖励（包含抽奖券、抽签券、转赠券）
func (svc *LotteryModule) DistributeCoupon(lotteryType int, batchId, userId string) (error, int64) {
	batch, err := svc.coupon.GetCouponBatchById(batchId)
	if batch == nil || err != nil {
		log.Log.Errorf("coupon_airdrop_trace: get coupon batch by id fail, batchId:%s, err:%s", batchId, err)
		return errors.New("get coupon batch fail"), 0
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
		}

	} else {
		couponId, err = svc.coupon.SPopCouponId(fmt.Sprint(batchId))
		if err != nil {
			log.Log.Errorf("coupon_airdrop_trace: spop couponId fail, batchId:%s, err:%s", batchId, err)
			return err, 0
		}

		coupon, err = svc.coupon.GetCouponInfoById(fmt.Sprint(couponId))
		if err != nil || coupon == nil {
			log.Log.Errorf("coupon_airdrop_trace: get coupon info by id fail, couponId:%d, err:%s", couponId, err)
			return errors.New("get coupon info by id fail"), 0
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
			return err, 0
		}

	} else {
		// 更新卡券所有者信息
		if err := svc.UpdateCouponInfo(coupon); err != nil {
			return err, 0
		}
	}

	topic := "系统通知"
	var msgType int32
	if lotteryType == 0 {
		topic = "中奖通知"
		msgType = int32(consts.MSG_TYPE_LOTTERY_NOTIFY)
	}

	if lotteryType == 1 {
		topic = "中签通知"
		msgType = int32(consts.MSG_TYPE_DRAW_NOTIFY)
	}
	// 系统通知
	content := fmt.Sprintf(consts.LOTTERY_COUPON_MSG, batch.CouponName)
	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_AIR_DROP_COUPON_NOTIFY), userId, content, topic); err != nil {
		log.Log.Errorf("coupon_airdrop_trace: add airdrop coupon notify fail, err:%s", err)
	}

	if err := mq.PushEventMsg(mq.NewEvent(userId, mq.PushSystemNotifyEventInfo(content, msgType),
		consts.EVENT_SYSTEM, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("coupon_airdrop_trace: push system notify event fail, userId:%s, err:%s", userId, err)
	}

	return nil, coupon.Id
}

// 更新卡券所有者
func (svc *LotteryModule) UpdateCouponInfo(coupon *models.NftCoupon) error {
	str, _ := util.JsonFast.MarshalToString(coupon)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("coupon_airdrop_trace: update coupon batch fail, couponId:%d, err:%s", coupon.Id, err)
		return err
	}

	cols := "user_id, received_tm, valid_start_tm, valid_end_tm, update_at"
	condition := fmt.Sprintf("id=%d", coupon.Id)
	// 更改券所有者 及 券属性
	affected, err := svc.coupon.UpdateCouponInfo(condition, cols, mp)
	if err != nil {
		log.Log.Errorf("coupon_airdrop_trace: update coupon fail, couponId:%d, err:%s", coupon.Id, err)
		return err
	}

	if affected != 1 {
		log.Log.Errorf("coupon_airdrop_trace: update coupon fail, couponId:%d, affected != 1", coupon.Id)
		return errors.New("update coupon status fail")
	}

	return nil
}

// 添加卡券所有者
func (svc *LotteryModule) AddCouponInfo(coupon *models.NftCoupon) error {
	affected, err := svc.coupon.AddCouponInfo(coupon)
	if affected != 1 || err != nil {
		log.Log.Errorf("coupon_airdrop_trace: add coupon info fail, coupon:%+v, err:%s", coupon, err)
		return errors.New("add coupon fail")
	}

	return nil
}

// opType 操作类型 1 转赠 2 空投
func (svc *LotteryModule) SAddCollectionOrderNum(opType int, itemId string, orderNum int64) {
	switch opType {
	case consts.OP_TYPE_TRANSFER:
		// 赠送 返还到系统预留库存
		if _, err := svc.collection.SAddSysCastingOrderNum(itemId, orderNum); err != nil {
			log.Log.Errorf("lottery_trace: sadd sys casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

	case consts.OP_TYPE_PARADROP:
		// 空投 返还到销售库存
		num, err := svc.collection.SAddCastingOrderNum(itemId, orderNum)
		if num != 1 || err != nil {
			log.Log.Errorf("lottery_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

		if _, err := svc.collection.IncrCollectionSaleNumByRds(itemId, -1); err != nil {
			log.Log.Errorf("lottery_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", itemId, orderNum, err)
		}
	}
}

// 发放置换的卡券
func (svc *LotteryModule) GrantCoupon(id, batchId, userId string) error {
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
	content := fmt.Sprintf(consts.LOTTERY_COUPON_MSG, batch.CouponName)
	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_AIR_DROP_COUPON_NOTIFY), userId, content, "中奖通知"); err != nil {
		log.Log.Errorf("coupon_airdrop_trace: add airdrop coupon notify fail, err:%s", err)
	}

	rd, err := svc.lottery.GetLotteryRecordById(id)
	if rd == nil || err != nil {
		log.Log.Errorf("transfer_trace: get result record by id fail, id:%s, err:%s", id, err)
	}

	if rd != nil {
		rds := dao.NewRedisDao()
		if _, err := rds.SADD(rdskey.MakeKey(rdskey.LOTTERY_ENTITY_ID, id), coupon.Id); err != nil {
			log.Log.Errorf("transfer_trace: sadd entity id fail, id:%s, couponId:%d", id, coupon.Id)
		}

		num, err := rds.SCARD(rdskey.MakeKey(rdskey.LOTTERY_ENTITY_ID, id))
		if err != nil {
			log.Log.Errorf("transfer_trace: scard fail,id:%s, couponId:%d, err:%s", id, coupon.Id, err)
		}
		if num == rd.AvailableQuantity {
			ids, err := rds.SMEMBERS(rdskey.MakeKey(rdskey.LOTTERY_ENTITY_ID, id))
			if err != nil {
				log.Log.Errorf("transfer_trace: smembers fail, id:%s, couponId:%d, err:%s", err, id, coupon.Id, err)
			}

			if len(ids) > 0 {
				entityIds, _ := util.JsonFast.MarshalToString(ids)
				affected, err := svc.lottery.UpdateLotteryResultRecord(id, entityIds)
				if affected != 1 || err != nil {
					log.Log.Errorf("transfer_trace: update entityids fail, id:%s, coupon:%+v, err:%s", id, coupon, err)
				}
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

	// 清除缓存
	svc.coupon.DelCouponBatchByRds(fmt.Sprint(batch.Id))

	svc.Engine.Commit()

	return nil
}

// 转赠/空投 藏品
func (svc *LotteryModule) CollectionTransfer(opType int, itemId, id string, toUser *models.User) (int, int, int64) {
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR, 0, 0
	}

	collection, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("lottery_trace: get collection by itemId:%s", itemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INFO_FAIL, 0, 0
	}

	if collection == nil {
		log.Log.Errorf("lottery_trace: collection not found, itemId:%s", itemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_NOT_EXISTS, 0, 0
	}

	if toUser.UserHash == "" {
		log.Log.Errorf("lottery_trace: userHash is empty, userId:%s, userHash:%s,", toUser.UserId, toUser.UserHash)
		svc.Engine.Rollback()
		return errdef.USER_INVALID_HASH, 0, 0
	}

	var (
		orderNum, transferType, recordType, msgType int
		topic, actionName                           string
		eventType                                   int32
	)
	switch opType {
	case consts.OP_TYPE_TRANSFER:
		// 随机获取一个系统预留的藏品序号
		orderNum, err = svc.collection.SPopSysCastingOrderNum(collection.ItemId)
		if err != nil {
			log.Log.Errorf("lottery_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
		}

		// 更新系统预留藏品库存
		affected, err := svc.collection.UpdateSysCollectionStock(collection.ItemId, 1)
		if affected != 1 || err != nil {
			log.Log.Errorf("lottery_trace: update sys stock info fail, itemId:%s, err:%s, affected:%d",
				collection.ItemId, err, affected)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

		transferType = consts.TRANSFER_TYPE
		recordType = int(consts.TYPE_PRESENT)
		topic = "中奖通知-赠送藏品"
		actionName = "赠予"
		msgType = int(consts.MSG_TYPE_GIVE_COLLECTION_NOTIFY)
		eventType = consts.EVENT_TRANSFER_COLLECTION
	case consts.OP_TYPE_PARADROP:
		// 随机获取一个销售的藏品序号
		orderNum, err = svc.collection.SPopCastingOrderNum(collection.ItemId)
		if err != nil {
			log.Log.Errorf("lottery_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
		}

		// todo: 空投取的销售库存 是否应增加销量？
		if _, err := svc.collection.IncrCollectionSaleNumByRds(collection.ItemId, 1); err != nil {
			log.Log.Errorf("lottery_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", collection.ItemId, orderNum, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

		transferType = consts.PARADROP_TYPE
		recordType = int(consts.TYPE_PARADROP)
		topic = "中奖通知-空投藏品"
		actionName = "空投"
		msgType = int(consts.MSG_TYPE_PARADROP_COLLECTION_NOTIFY)
		eventType = consts.EVENT_PARADROP_COLLECTION
	default:
		log.Log.Errorf("lottery_trace: invalid opType, opType:%d", opType)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
	}

	// 获取藏品铸造信息
	detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("lottery_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("lottery_trace: ownerType not develop, itemId:%s, orderNum:%d, mobileNum:%s, ownerType:%d",
			collection.ItemId, orderNum, toUser.MobileNum, detail.OwnerType)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	now := int(time.Now().Unix())
	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))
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
		log.Log.Errorf("lottery_trace: add transfer record fail, toUserId:%s, id:%s, err:%s", toUser.UserId, detail.Id, err)
		svc.Engine.Rollback()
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
		log.Log.Errorf("lottery_trace: update collection owned fail, toUid:%s, id:%s, err:%s",
			toUser.UserId, detail.Id, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum, 0
	}

	if _, err := svc.notify.AddMsgNotify(now, msgType, toUser.UserId,
		fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, "Animeta", actionName, collection.CollectionName), topic); err != nil {
		log.Log.Errorf("redisMq_trace: add transfer msg fail, userId:%s, itemId:%s, err:%s", toUser.UserId,
			collection.ItemId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum, 0
	}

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

	if config.Global.CanReqBlockChain && opId != "" {
		// 请求区块链进行发放
		avataModel := avata.NewAvataModel()
		// 请求区块链进行转赠
		resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
			toUser.UserHash, detail.ItemHash, opId)
		if err != nil {
			log.Log.Errorf("lottery_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
			// todo:
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0

		}

		if resp.StatusCode != 200 {
			log.Log.Errorf("lottery_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, "+
				"err:%s, msg:%s", config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err, resp.Status)
			// todo:
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

	}

	svc.Engine.Commit()

	rd, err := svc.lottery.GetLotteryRecordById(id)
	if rd == nil || err != nil {
		log.Log.Errorf("transfer_trace: get result record by id fail, id:%s, err:%s", id, err)
	}

	if rd != nil {
		rds := dao.NewRedisDao()
		if _, err := rds.SADD(rdskey.MakeKey(rdskey.LOTTERY_ENTITY_ID, id), detail.Id); err != nil {
			log.Log.Errorf("transfer_trace: sadd entity id fail, id:%s, couponId:%d", id, detail.Id)
		}

		num, err := rds.SCARD(rdskey.MakeKey(rdskey.LOTTERY_ENTITY_ID, id))
		if err != nil {
			log.Log.Errorf("transfer_trace: scard fail,id:%s, couponId:%d, err:%s", id, detail.Id, err)
		}
		if num == rd.AvailableQuantity {
			ids, err := rds.SMEMBERS(rdskey.MakeKey(rdskey.LOTTERY_ENTITY_ID, id))
			if err != nil {
				log.Log.Errorf("transfer_trace: smembers fail, id:%s, couponId:%d, err:%s", err, id, detail.Id, err)
			}

			if len(ids) > 0 {
				entityIds, _ := util.JsonFast.MarshalToString(ids)
				affected, err := svc.lottery.UpdateLotteryResultRecord(id, entityIds)
				if affected != 1 || err != nil {
					log.Log.Errorf("transfer_trace: update entityids fail, id:%s, coupon:%+v, err:%s", id, detail, err)
				}
			}
		}
	}

	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.TransferEventInfo("Animeta",
		collection.ItemId, actionName, msgType), eventType, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("lottery_trace: push transfer event fail, toUserId:%s, userId:%s, itemId:%s, itemNo:%s, err:%s", toUser.UserId,
			toUser.UserId, detail.ItemId, detail.ItemNo, err)
	}

	content := fmt.Sprintf("恭喜您抽中《%s》～", collection.CollectionName)
	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.PushSystemNotifyEventInfo(content, int32(consts.MSG_TYPE_LOTTERY_NOTIFY)),
		consts.EVENT_SYSTEM, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("coupon_airdrop_trace: push system notify event fail, userId:%s, err:%s", toUser.UserId, err)
	}

	return errdef.SUCCESS, orderNum, detail.Id
}

// 记录中奖结果
func (svc *LotteryModule) RecordLotteryResult(result *models.WinningResult) (int64, error) {
	return svc.lottery.AddLotteryResult(result)
}

func (svc *LotteryModule) LotteryProcess(prizes []*models.PrizeConfig) (bool, *models.PrizeConfig, int) {
	code := util.GenerateRandnum(1, 10000)

	var hasWin bool
	var prize *models.PrizeConfig
	var curCode int

	// 匹配是否中签
	for _, item := range prizes {
		//rateInfo = &rateList[i]
		//rateInfo.CurCode = code
		//rateInfo = rate
		// 满足中奖条件
		if code >= item.MinNum && code <= item.MaxNum {
			hasWin = true
			//// 奖品类型 -1 表示无奖励 未中奖
			if item.PrizeType == -1 {
				hasWin = false
			}

			prize = item
			curCode = code
			break
		}
	}

	return hasWin, prize, curCode
}
