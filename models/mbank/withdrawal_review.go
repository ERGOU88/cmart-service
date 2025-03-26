package mbank

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
)

// 设置锁
func (m *BankModel) SetWithdrawalReviewLock(id string) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.BANK_WITHDRAWAL_REVIEW_LOCK, id)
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
func (m *BankModel) SetWithdrawalReviewLockExpire(id string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.BANK_WITHDRAWAL_REVIEW_LOCK, id), 3)
}

// 执行成功 删除锁
func (m *BankModel) DelWithdrawalReviewLock(id string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BANK_WITHDRAWAL_REVIEW_LOCK, id))
}

