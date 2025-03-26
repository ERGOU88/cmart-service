package mcollection

// 从redis获取藏品库存
//func (m *CollectionModel) GetCollectionStockByRds(itemId string) (int, error) {
//	rds := dao.NewRedisDao()
//	return rds.GetInt(rdskey.MakeKey(rdskey.COLLECTION_STOCK, itemId))
//}

// 将藏品库存设置到redis
//func (m *CollectionModel) SetCollectionStockToRds(itemId string, stock int) error {
//	rds := dao.NewRedisDao()
//	return rds.Set(rdskey.MakeKey(rdskey.COLLECTION_STOCK, itemId), stock)
//}

// 操作redis藏品库存
//func (m *CollectionModel) IncrCollectionStock(itemId string, num int64) (int64, error) {
//	rds := dao.NewRedisDao()
//	return rds.INCRBY(rdskey.MakeKey(rdskey.COLLECTION_STOCK, itemId), num)
//}

