package mwallet

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
)

// 设置钱包锁
func (m *WalletModel) SetWalletLock(userId string) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.WALLET_LOCK, userId)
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
func (m *WalletModel) SetLockExpire(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.WALLET_LOCK, userId), 4)
}

// 执行成功 删除锁
func (m *WalletModel) DelLock(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.WALLET_LOCK, userId))
}

