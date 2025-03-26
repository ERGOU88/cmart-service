package mdraw

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
	"errors"
	"fmt"
)

// redis记录中签用户
func (m *DrawModel) RecordWinLotteryUser(activityId int, itemId, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.DRAW_WIN_USER, activityId, itemId), userId)
}

// 中签人数自增 如并发执行 防止中签人数 > 设置的中签数
func (m *DrawModel) IncrWinLotteryNum(activityId int, num int64, itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.DRAW_INCR_WIN_NUM, activityId, itemId), num)
}

// 获取中签用户总数
func (m *DrawModel) GetTotalWinUser(activityId int, itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SCARD(rdskey.MakeKey(rdskey.DRAW_WIN_USER, activityId, itemId))
}

// 用户是否中签
func (m *DrawModel) HasWinLotteryByUserId(activityId int, itemId, userId string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SISMEMBER(rdskey.MakeKey(rdskey.DRAW_WIN_USER, activityId, itemId), userId)
}

// 是否已中签过
func (m *DrawModel) HasWinLottery(activityId int, itemId, userId string) (bool, error) {
	ok, err := m.HasWinLotteryByUserId(activityId, itemId, userId)
	if err != nil {
		info, err := m.GetDrawResult(userId, fmt.Sprint(activityId), itemId)
		if info == nil || err != nil {
			return false, errors.New("get draw result fail")
		}

		ok = true
	}


	return ok, nil
}
