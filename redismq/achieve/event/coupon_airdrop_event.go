package event

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/models/mnotify"
	producer "cmart-service/server/redismq/event"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"time"
)

func LoopCouponAirDropEvent() {
	for !closing {
		log.Log.Infof("LoopCouponAirDropEvent start")
		conn := dao.RedisPool().Get()
		values, err := redis.Values(conn.Do("BRPOP", rdskey.COUPON_AIR_DROP_LIST, 0))
		conn.Close()

		if err != nil {
			log.Log.Errorf("coupon_airdrop_trace: loopPop event fail, err:%s", err)
			// 防止出现错误时 频繁刷日志
			time.Sleep(time.Second)
			continue
		}

		if len(values) < 2 {
			log.Log.Errorf("coupon_airdrop_trace: invalid values, len:%d, values:%+v", len(values), values)
		}

		bts, ok := values[1].([]byte)
		if !ok {
			log.Log.Errorf("coupon_airdrop_trace: value[1] unSupport type")
			continue
		}

		log.Log.Infof("coupon_airdrop_trace: airDrop msg, bts:%s", string(bts))

		if err := AirDropCouponEventConsumer(bts); err != nil {
			log.Log.Errorf("coupon_airdrop_trace: event consumer fail, err:%s, msg:%s", err, string(bts))
			// 重试
			producer.PushEventMsg(bts, rdskey.COUPON_AIR_DROP_LIST)
		}

	}

}

func AirDropCouponEventConsumer(bts []byte) error {
	event := protocol.AirDropCouponEvent{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("coupon_airdrop_trace: proto unmarshal event err:%s", err)
		return err
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	if err := session.Begin(); err != nil {
		return err
	}

	cModel := mcoupon.NewCouponModel(session)
	batch, err := cModel.GetCouponBatchById(fmt.Sprint(event.BatchId))
	if batch == nil || err != nil {
		log.Log.Errorf("coupon_airdrop_trace: get coupon batch by id fail, batchId:%d, err:%s", event.BatchId, err)
		session.Rollback()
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
		couponId, err = cModel.SPopCouponId(fmt.Sprint(event.BatchId))
		if err != nil {
			log.Log.Errorf("coupon_airdrop_trace: spop couponId fail, batchId:%d, err:%s", event.BatchId, err)
			session.Rollback()
			return err
		}

		coupon, err = cModel.GetCouponInfoById(fmt.Sprint(couponId))
		if err != nil || coupon == nil {
			log.Log.Errorf("coupon_airdrop_trace: get coupon info by id fail, couponId:%d, err:%s", couponId, err)
			session.Rollback()
			return errors.New("get coupon info by id fail")
		}
	}

	coupon.UserId = event.UserId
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
		if err := AddCouponInfo(cModel, coupon); err != nil {
			session.Rollback()
			return err
		}

	} else {
		// 更新卡券所有者信息
		if err := UpdateCouponInfo(cModel, coupon); err != nil {
			session.Rollback()
			return err
		}
	}

	nModel := mnotify.NewNotifyModel(session)
	// 系统通知
	content := fmt.Sprintf(consts.AIR_DROP_COUPON_MSG, batch.CouponName)
	if _, err := nModel.AddMsgNotify(now, int(consts.MSG_TYPE_AIR_DROP_COUPON_NOTIFY), event.UserId, content, "空投卡券"); err != nil {
		log.Log.Errorf("coupon_airdrop_trace: add airdrop coupon notify fail, err:%s", err)
		session.Rollback()
		return err
	}

	rds := dao.NewRedisDao()
	total, err := rds.INCRBY(rdskey.MakeKey(rdskey.COUPON_AIR_DROP_TOTAL, fmt.Sprint(event.BatchId), event.Xid), 1)
	if err != nil {
		log.Log.Errorf("coupon_airdrop_trace: incrby air drop success total fail, err:%s", err)
		session.Rollback()
		return err
	}

	// 异步空投券完成
	if int(total) == event.TotalNum || total == 1 {
		cols := ""
		if total == 1 {
			// 记录发放开始时间
			batch.StartTime = now
			cols = "start_time"
			// 如果只发放一个
			if event.TotalNum == 1 {
				cols = "start_time, end_time, take_count"
				batch.TakeCount += 1
				batch.EndTime = now
			}

		} else {
			// 记录发放结束时间
			batch.EndTime = now
			batch.TakeCount += event.TotalNum
			cols = "end_time, take_count"
			// 删除空投锁
			rds.Del(rdskey.MakeKey(rdskey.COUPON_AIR_DROP_LOCK, event.OpertionUniqueId))
			rds.EXPIRE(rdskey.MakeKey(rdskey.COUPON_AIR_DROP_TOTAL, fmt.Sprint(event.BatchId), event.Xid), rdskey.KEY_EXPIRE_DAY)
		}

		str, _ := util.JsonFast.MarshalToString(batch)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("coupon_airdrop_trace: update coupon batch fail, batchId:%d, err:%s", batch.Id, err)
			session.Rollback()
			rds.INCRBY(rdskey.MakeKey(rdskey.COUPON_AIR_DROP_TOTAL, fmt.Sprint(event.BatchId), event.Xid), -1)
			return err
		}

		affected, err := cModel.UpdateCouponBatchInfo(fmt.Sprint(batch.Id), cols, mp)
		if err != nil {
			log.Log.Errorf("coupon_airdrop_trace: update coupon batch fail, batchId:%d, err:%s", batch.Id, err)
			session.Rollback()
			rds.INCRBY(rdskey.MakeKey(rdskey.COUPON_AIR_DROP_TOTAL, fmt.Sprint(event.BatchId), event.Xid), -1)
			return err
		}

		if affected != 1 {
			log.Log.Errorf("coupon_airdrop_trace: update coupon batch fail, batchId:%d, affected != 1", batch.Id)
			session.Rollback()
			rds.INCRBY(rdskey.MakeKey(rdskey.COUPON_AIR_DROP_TOTAL, fmt.Sprint(event.BatchId), event.Xid), -1)
			return errors.New("update coupon batch status fail")
		}

		// 清除缓存
		cModel.DelCouponBatchByRds(fmt.Sprint(batch.Id))
	}

	session.Commit()

	return nil
}

// 更新卡券所有者
func UpdateCouponInfo(cModel *mcoupon.CouponModel, coupon *models.NftCoupon) error {
	str, _ := util.JsonFast.MarshalToString(coupon)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("coupon_airdrop_trace: update coupon batch fail, couponId:%d, err:%s", coupon.Id, err)
		return err
	}

	cols := "user_id, received_tm, valid_start_tm, valid_end_tm, update_at"
	condition := fmt.Sprintf("id=%d", coupon.Id)
	// 更改券所有者 及 券属性
	affected, err := cModel.UpdateCouponInfo(condition, cols, mp)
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
func AddCouponInfo(cModel *mcoupon.CouponModel, coupon *models.NftCoupon) error {
	affected, err := cModel.AddCouponInfo(coupon)
	if affected != 1 || err != nil {
		log.Log.Errorf("coupon_airdrop_trace: add coupon info fail, coupon:%+v, err:%s", coupon, err)
		return errors.New("add coupon fail")
	}

	return nil
}
