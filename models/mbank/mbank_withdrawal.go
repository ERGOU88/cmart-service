package mbank

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
)

// 设置锁
func (m *BankModel) SetWithdrawalLock(userId string) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.BANK_WITHDRAWAL_LOCK, userId)
	b, err := rds.SETNX(key)
	if err != nil {
		return false, err
	}
	
	if !b {
		return false, nil
	}
	
	return true, nil
}

// 设置锁过期时间
func (m *BankModel) SetWithdrawalLockExpire(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.BANK_WITHDRAWAL_LOCK, userId), 3)
}

// 执行成功 删除锁
func (m *BankModel) DelWithdrawalLock(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BANK_WITHDRAWAL_LOCK, userId))
}

