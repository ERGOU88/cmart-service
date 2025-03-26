package event

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mcoupon"
	producer "cmart-service/server/redismq/event"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"time"
)

func LoopGenCouponEvent() {
	for !closing {
		log.Log.Infof("loopGenCouponEvent start")
		conn := dao.RedisPool().Get()
		values, err := redis.Values(conn.Do("BRPOP", rdskey.MSG_GEN_COUPON_KEY, 0))
		conn.Close()
		if err != nil {
			log.Log.Errorf("coupon_trace: loopPop event fail, err:%s", err)
			// 防止出现错误时 频繁刷日志
			time.Sleep(time.Second)
			continue
		}

		if len(values) < 2 {
			log.Log.Errorf("coupon_trace: invalid values, len:%d, values:%+v", len(values), values)
		}

		bts, ok := values[1].([]byte)
		if !ok {
			log.Log.Errorf("coupon_trace: value[1] unSupport type")
			continue
		}

		log.Log.Infof("coupon_trace: gen coupon msg, bts:%s", string(bts))
		if err := GenCouponEventConsumer(bts); err != nil {
			log.Log.Errorf("coupon_trace: event consumer fail, err:%s, msg:%s", err, string(bts))
			// 重新投递消息
			producer.PushEventMsg(bts, rdskey.MSG_GEN_COUPON_KEY)
		}

	}
}

// 生成转赠券/电子券
func GenCouponEventConsumer(bts []byte) error {
	event := protocol.GenCouponEvent{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("coupon_trace: proto unmarshal event err:%s", err)
		return err
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		log.Log.Errorf("coupon_trace: session begin fail, err:%s", err)
		return err
	}

	cModel := mcoupon.NewCouponModel(session)
	// 获取券批次信息
	batch, err := cModel.GetCouponBatchById(fmt.Sprint(event.BatchId))
	if err != nil {
		log.Log.Errorf("coupon_trace: get coupon batch by id fail, batchId:%d, err:%s", event.BatchId, err)
		session.Rollback()
		return err
	}

	if batch == nil {
		log.Log.Errorf("coupon_trace: coupon batch not found, batchId:%d", event.BatchId)
		session.Rollback()
		return errors.New("collection not found")
	}

	now := int(time.Now().Unix())
	coupon := &models.NftCoupon{
		BatchId:         batch.Id,
		BatchName:       batch.BatchName,
		CouponName:      batch.CouponName,
		CouponCode:      event.CouponCode,
		CouponReduction: batch.CouponReduction,
		Icon:            batch.Icon,
		CouponType:      batch.CouponType,
		CreateAt:        now,
		UpdateAt:        now,
		IsMutex:         batch.IsMutex,
		IsPermanentUse:  batch.IsPermanentUse,
	}

	affected, err := cModel.AddCouponInfo(coupon)
	if affected != 1 || err != nil {
		session.Rollback()
		log.Log.Errorf("coupon_trace: add coupon info fail, coupon:%+v, err:%s", coupon, err)
		return errors.New("add coupon fail")
	}

	successNum, err := cModel.IncrGenSuccessNum(fmt.Sprint(batch.Id), 1)
	if err != nil {
		log.Log.Errorf("coupon_trace: incr gen success num fail, batchId:%s, err:%s", batch.Id, err)
		session.Rollback()
		return err
	}

	if _, err := cModel.SAddCouponId(fmt.Sprint(batch.Id), int(coupon.Id)); err != nil {
		log.Log.Errorf("coupon_trace: sadd coupon id fail, batchId:%d, err:%s", batch.Id, err)
		session.Rollback()
		cModel.IncrGenSuccessNum(fmt.Sprint(batch.Id), -1)
		return err
	}

	if int(successNum) >= event.Quota {
		// 设置为生效中
		batch.Status = 1
		batch.UpdateAt = now
		str, _ := util.JsonFast.MarshalToString(batch)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("coupon_trace: update coupon batch fail, batchId:%d, err:%s", batch.Id, err)
			session.Rollback()
			cModel.IncrGenSuccessNum(fmt.Sprint(batch.Id), -1)
			return err
		}

		cols := "status, update_at"
		affected, err := cModel.UpdateCouponBatchInfo(fmt.Sprint(batch.Id), cols, mp)
		if err != nil {
			log.Log.Errorf("coupon_trace: update coupon batch fail, batchId:%d, err:%s", batch.Id, err)
			session.Rollback()
			cModel.IncrGenSuccessNum(fmt.Sprint(batch.Id), -1)
			return err
		}

		if affected != 1 {
			log.Log.Errorf("coupon_trace: update coupon batch fail, batchId:%d, affected != 1", batch.Id)
			session.Rollback()
			cModel.IncrGenSuccessNum(fmt.Sprint(batch.Id), -1)
			return errors.New("update coupon batch status fail")
		}

		// 清除缓存
		cModel.DelCouponBatchByRds(fmt.Sprint(batch.Id))
	}

	log.Log.Infof("coupon_trace: gen success, batchId:%d, quota:%d, count:%d", event.BatchId, event.Quota, successNum)
	session.Commit()

	return nil
}
