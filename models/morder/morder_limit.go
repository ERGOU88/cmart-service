package morder

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"time"
)

// 增加未付款订单次数
func (m *OrderModel) IncrNotPayTimes(userId, dt string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.ORDER_LIMIT_TIMES, userId, dt), 1)
}

// 如果有支付成功 清除记录的未付款次数
func (m *OrderModel) CleanNotPayTimes(userId, dt string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.ORDER_LIMIT_TIMES, userId, dt))
}

// 设置过期时间
func (m *OrderModel) ExpireKey(key string, duration int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(key, duration)
}

// 获取未支付次数
func (m *OrderModel) GetNotPayTimes(userId, dt string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.ORDER_LIMIT_TIMES, userId, dt))
}

// 记录用户当天被封禁的次数
func (m *OrderModel) IncrForbidTimes(userId, dt string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.ORDER_FORBID_TIMES, userId, dt), 1)
}

// 获取用户当天被封禁的次数
func (m *OrderModel) GetForbidTimes(userId, dt string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.ORDER_FORBID_TIMES, userId, dt))
}

// 设置用户禁止下单状态
func (m *OrderModel) SetForbidStatus(userId, status string, duration int64) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.ORDER_FORBID_STATUS, userId), duration, status)
}

// 支付成功 删除封禁状态
func (m *OrderModel) DelForbidStatus(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.ORDER_FORBID_STATUS, userId))
}

// 获取用户禁止下单状态
func (m *OrderModel) GetForbidStatus(userId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.ORDER_FORBID_STATUS, userId))
}

func (m *OrderModel) ForbidPlaceOrder(userId string) error {
	dt := time.Now().Format(consts.FORMAT_DATE_HOUR)
	times, err := m.IncrNotPayTimes(userId, dt)
	if err != nil {
		log.Log.Errorf("forbid_trace: incr not pay times fail, userId:%s, err:%s", userId, err)
	}

	if times == 1 {
		if _, err := m.ExpireKey(rdskey.MakeKey(rdskey.ORDER_LIMIT_TIMES, userId, dt), rdskey.KEY_EXPIRE_DAY*3); err != nil {
			log.Log.Errorf("forbid_trace: expire key fail, userId:%s, err:%s,", userId, err)
		}

		return err
	}

	if times > 0 && times%3 == 0 {
		date := time.Now().Format(consts.FORMAT_DATE)
		ftimes, err := m.IncrForbidTimes(userId, date)
		if err != nil {
			log.Log.Errorf("forbid_trace: incr forbid times fail, userId:%s, date:%s, err:%s", userId, date, err)
		}

		// 当日自然小时内 第一次连续三次未支付 封禁1小时
		if ftimes == 1 {
			if _, err := m.ExpireKey(rdskey.MakeKey(rdskey.ORDER_FORBID_TIMES, userId, dt), rdskey.KEY_EXPIRE_DAY*3); err != nil {
				log.Log.Errorf("forbid_trace: expire key fail, userId:%s, err:%s,", userId, err)
			}

			if err := m.SetForbidStatus(userId, "1", rdskey.KEY_EXPIRE_HOUR); err != nil {
				log.Log.Errorf("forbid_trace: expire forbid key fail, userId:%s, err:%s,", userId, err)
			}
		}

		// 当日自然小时内 第二次及二次以上 连续三次未支付 封禁6小时
		if ftimes >= 2 {
			if err := m.SetForbidStatus(userId, "1", rdskey.KEY_EXPIRE_HOUR*6); err != nil {
				log.Log.Errorf("forbid_trace: expire forbid key fail, userId:%s, err:%s,", userId, err)
			}
		}

		return err
	}

	return nil
}
