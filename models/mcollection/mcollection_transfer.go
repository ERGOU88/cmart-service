package mcollection

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
)

// 设置转赠锁
func (m *CollectionModel) SetTransferLock(userId string, castingId int64) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.COLLECTION_TRANS_LOCK, userId, castingId)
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
func (m *CollectionModel) SetTransferLockExpire(userId string, castingId int64) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.COLLECTION_TRANS_LOCK, userId, castingId), 5)
}

// 执行成功 删除锁
func (m *CollectionModel) DelTransferLock(userId string, castingId int64) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_TRANS_LOCK, userId, castingId))
}
