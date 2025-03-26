package mblind

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/util"
	"fmt"
	"github.com/go-xorm/xorm"
)

type BlindBoxModel struct {
	Blind   *models.NftBlind
	Series  *models.NftBlindSeries
	Stock   *models.NftBlindBoxStock
	Casting *models.NftBlindCasting
	//SummaryRecord *models.CollectionSummaryRecord
	Engine *xorm.Session
}

func NewBlindBoxModel(engine *xorm.Session) *BlindBoxModel {
	return &BlindBoxModel{
		Blind:   new(models.NftBlind),
		Series:  new(models.NftBlindSeries),
		Stock:   new(models.NftBlindBoxStock),
		Casting: new(models.NftBlindCasting),
		//SummaryRecord: new(models.CollectionSummaryRecord),
		Engine: engine,
	}
}

// 盲盒itemId 自增
func (m *BlindBoxModel) IncrBlindBoxItemId() (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.BLINDBOX_ITEM_ID, 1)
}
func (m *BlindBoxModel) GetCancelCasting(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt(rdskey.MakeKey(rdskey.BLINDBOX_CANCEL_CAST, itemId))
}

func (m *BlindBoxModel) GetBlindByDb(blindId string) (*models.NftBlind, error) {
	var blind models.NftBlind
	_, err := m.Engine.Where("blind_id = ?", blindId).Get(&blind)
	return &blind, err
}

// 获取授权方信息
func (m *BlindBoxModel) GetCreatorInfo(creatorId string) (*models.NftCreator, error) {
	// 从redis获取
	rdsInfo, err := m.GetCreatorInfoByRds(creatorId)
	if rdsInfo != nil && err == nil {
		return rdsInfo, nil
	}

	// 数据库获取
	dbInfo, err := m.GetCreatorInfoByDb(creatorId)
	if dbInfo != nil && err == nil {
		m.SetCreatorInfoToRds(dbInfo)
	}

	return dbInfo, err
}

// GetCreatorInfoByRds 从redis获取授权方信息
func (m *BlindBoxModel) GetCreatorInfoByRds(creatorId string) (*models.NftCreator, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_CREATOR, creatorId))
	if info == "" || err != nil {
		return nil, err
	}

	creator := &models.NftCreator{}
	if err := util.JsonFast.UnmarshalFromString(info, creator); err != nil {
		return nil, err
	}

	return creator, nil
}

// GetCreatorInfoByDb 通过创作者id获取创作者信息
func (m *BlindBoxModel) GetCreatorInfoByDb(creatorId string) (*models.NftCreator, error) {
	info := &models.NftCreator{}
	ok, err := m.Engine.Where("id=?", creatorId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// SetCreatorInfoToRds 授权方信息设置到redis
func (m *BlindBoxModel) SetCreatorInfoToRds(creator *models.NftCreator) error {
	cInfo, err := util.JsonFast.MarshalToString(creator)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_CREATOR, fmt.Sprint(creator.Id)), rdskey.KEY_EXPIRE_MIN*60, cInfo)
}

func (m *BlindBoxModel) IncrCollectionOrderNum(blindId string, num int64) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.BLINDBOX_INCR_NUM, blindId), num)
}

func (m *BlindBoxModel) AddCastingRecord(casting *models.NftBlindCasting) (int64, error) {
	return m.Engine.InsertOne(casting)
}

// 添加铸造预留给系统的盲盒序号
func (m *BlindBoxModel) SAddSysCastingOrderNum(blindId string, orderNum int64) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM_SYS, blindId), orderNum)
}

// 添加铸造售卖盲盒的序号
func (m *BlindBoxModel) SAddCastingOrderNum(blindId string, orderNum int64) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM, blindId), orderNum)
}

// 修改盲盒
func (m *BlindBoxModel) UpdateBlind(id int, cols string, mp map[string]interface{}) (int64, error) {
	if cols != "" {
		m.Engine.Cols(cols)
	}

	return m.Engine.Table(&models.NftBlind{}).Where("id=?", id).Update(mp)
}

// 随机弹出一个预留给系统的盲盒序号
func (m *BlindBoxModel) SPopSysCastingOrderNum(blindId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SPOP(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM_SYS, blindId))
}

const (
	UPDATE_SYS_BLINDBOX_STOCK = "UPDATE `nft_blind_box_stock` SET `system_frozen`= `system_frozen`+ ? WHERE item_id=? AND " +
		"`reserve_system` >= `system_frozen`+ ? AND `system_frozen` + ? >= 0 LIMIT 1"
)

// 更新系统预留库存
func (m *BlindBoxModel) UpdateSysCollectionStock(blindId string, count int) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_SYS_BLINDBOX_STOCK, count, blindId, count, count)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

// 随机弹出一个售卖盲盒序号
func (m *BlindBoxModel) SPopCastingOrderNum(blindId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SPOP(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM, blindId))
}

// redis记录盲盒销量
func (m *BlindBoxModel) IncrCollectionSaleNumByRds(blindId string, num int64) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.BLINDBOX_INCR_SALE_NUM, blindId), num)
}

// 通过盲盒序号 盲盒id 获取铸造信息
func (m *BlindBoxModel) GetCastingInfoByOrderNum(blindId string, orderNum int) (*models.NftBlindCasting, error) {
	info := &models.NftBlindCasting{}
	ok, err := m.Engine.Where("blind_id=? AND order_num=?", blindId, orderNum).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 添加发行/发放/转赠记录
func (m *BlindBoxModel) AddTransferRecord(info *models.NftBlindCirculationRecord) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 更改盲盒所有人 或 修改未售卖藏品状态 订单超时/取消订单 修改为可用
func (m *BlindBoxModel) UpdateBlindCastingInfo(cols, condition string, info *models.NftBlindCasting) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(info)
}

// 获取盲盒成功铸造数量
func (m *BlindBoxModel) GetCastNum(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.BLINDBOX_CAST_NUM, itemId))
}

// 记录已取消铸造的盲盒  1 取消
func (m *BlindBoxModel) RecordCancelCollection(itemId string) error {
	rds := dao.NewRedisDao()
	return rds.Set(rdskey.MakeKey(rdskey.BLINDBOX_CANCEL_CAST, itemId), 1)
}

// 从redis/mysql 获取库存信息
func (m *BlindBoxModel) GetBlindStockInfo(itemId string) (*models.NftBlindBoxStock, error) {
	info, err := m.GetBlindStockInfoByRds(itemId)
	if info != nil && err == nil {
		log.Log.Infof("load in rds cache")
		return info, err
	}

	// redis无 数据库load
	dbInfo, err := m.GetBlindStockInfoByDb(itemId)
	if dbInfo != nil && err == nil {
		// 设置到redis
		m.SetBlindStockInfoToRds(itemId, dbInfo)
	}

	return dbInfo, nil
}

// redis读取库存信息
func (m *BlindBoxModel) GetBlindStockInfoByRds(itemId string) (*models.NftBlindBoxStock, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_STOCK, itemId))
	if info == "" || err != nil {
		return nil, err
	}

	sInfo := &models.NftBlindBoxStock{}
	if err := util.JsonFast.UnmarshalFromString(info, sInfo); err != nil {
		return nil, err
	}

	return sInfo, nil
}

// 获取藏品库存信息
func (m *BlindBoxModel) GetBlindStockInfoByDb(itemId string) (*models.NftBlindBoxStock, error) {
	info := &models.NftBlindBoxStock{}
	ok, err := m.Engine.Where("blind_id=?", itemId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 库存信息设置到redis
func (m *BlindBoxModel) SetBlindStockInfoToRds(itemId string, stockInfo *models.NftBlindBoxStock) error {
	info, err := util.JsonFast.MarshalToString(stockInfo)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_STOCK, itemId), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 根据盲盒id获取盲盒的拥有这用户id
func (m *BlindBoxModel) GetCombinedAirDropUserWithBlindId(itemIds string, count int) ([]string, error) {
	sql := fmt.Sprintf("SELECT owner_id FROM nft_blind_casting WHERE item_id in (%s) AND owner_type != 2 "+
		"GROUP BY owner_id HAVING count(distinct(item_id))=%d", itemIds, count)
	var list []string
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 根据藏品编号获取拥有着用户id
func (m *BlindBoxModel) GetCombinedAirDropUserWithItemId(itemIds string, count int) ([]string, error) {
	sql := fmt.Sprintf("SELECT owner_id FROM nft_collection_casting WHERE item_id in (%s) AND owner_type != 2 "+
		"GROUP BY owner_id HAVING count(distinct(item_id))=%d", itemIds, count)
	var list []string
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

type CombinedInfo struct {
	OwnerId string `json:"owner_id"`
	Count   int    `json:"count"`
}

// 获取用户拥有的藏品组合数量
func (m *BlindBoxModel) GetCombinedTotalByUser(userId, blindIds string) (*CombinedInfo, error) {
	sql := fmt.Sprintf("SELECT owner_id,count(id) AS count FROM nft_collection_casting WHERE owner_id=%s "+
		"AND owner_type != 2 AND is_delete=0 AND item_id in(%s) GROUP BY item_id ORDER BY count ASC LIMIT 1", userId, blindIds)
	info := &CombinedInfo{}
	ok, err := m.Engine.SQL(sql).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 最终发放的名额列表 [用户拥有N套/N个 则拥有N个名额]
func (m *BlindBoxModel) GetGrantUserList(uList []string, blindIds string) []string {
	grantlist := make([]string, 0)
	for _, uid := range uList {
		// 查看用户拥有的藏品组合数量
		info, err := m.GetCombinedTotalByUser(uid, blindIds)
		if info == nil || err != nil {
			log.Log.Errorf("[blind_trace] [AirdropCombined]: get combined total by user fail,userId:%s, itemId:%s, err:%s",
				uid, blindIds, err)
			continue
		}

		if info.Count == 0 {
			log.Log.Errorf("[blind_trace] [AirdropCombined]: combined total is 0, userId:%s, itemId:%s", info.OwnerId, blindIds)
			continue
		}

		if info.Count == 1 {
			log.Log.Errorf("[blind_trace] [AirdropCombined]: combined total is 1, userId:%s, itemId:%s", info.OwnerId, blindIds)
			grantlist = append(grantlist, uid)
			continue
		}

		// 组合数量 > 1
		if info.Count > 1 {
			log.Log.Errorf("[blind_trace] [AirdropCombined]: combined total is %d, userId:%s, itemId:%s", info.Count, info.OwnerId, blindIds)
			// 用户有N套组合 则应有N个发放名额
			for i := 0; i < info.Count; i++ {
				grantlist = append(grantlist, info.OwnerId)
			}
		}
	}

	return grantlist
}

// 获取藏品剩余售卖数量
func (m *BlindBoxModel) SCardCastingOrderNum(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SCARD(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM, itemId))
}

// AddSummaryLog 添加系统日志
func (m *BlindBoxModel) AddSummaryLog(info *models.CollectionSummaryRecord) (int64, error) {
	return m.Engine.InsertOne(info)
}

func (m *BlindBoxModel) GetSummaryLogByUniqueId(uniqueId string) ([]*models.CollectionSummaryRecord, error) {
	var list []*models.CollectionSummaryRecord
	if err := m.Engine.Where("opertion_unique_id=?", uniqueId).Find(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// 添加盲盒成功铸造数量
func (m *BlindBoxModel) IncrCastNum(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.BLINDBOX_CAST_NUM, itemId), 1)
}

func (m *BlindBoxModel) DelSeriesDetailByRds(seriesId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_SERIES_DETAIL, seriesId))
}

func (m *BlindBoxModel) DelBlindBoxByRds(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_INFO, itemId))
}

const (
	GET_SELECTED_SERIES_TOTAL = "SELECT count(1) AS count FROM nft_blind_series AS s LEFT JOIN nft_creator AS c " +
		"ON s.creator_id=c.id WHERE s.status=0"
)

// 获取精选主题总数
func (m *BlindBoxModel) GetSelectedSeriesTotal() (int64, error) {
	total, err := m.Engine.SQL(GET_SELECTED_SERIES_TOTAL).Count()
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (m *BlindBoxModel) DelSelectedSeriesByRds(offset, limit int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_SERIES_LIST, offset, limit))
}

const (
	GET_LATEST_LAUNCH_TOTAL = "SELECT count(1) AS count FROM nft_blind WHERE status=1 AND blind_type=0 AND sale_time>=?"
)

// 获取最新上线的藏品总数[售卖类型]
func (m *BlindBoxModel) GetLatestLaunchTotal(now int64) (int64, error) {
	total, err := m.Engine.SQL(GET_LATEST_LAUNCH_TOTAL, now).Count()
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (m *BlindBoxModel) DelLatestLaunchListByRds(offset, size int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_LATEST_LAUNCH, offset, size))
}

// 获取盲盒总数
func (m *BlindBoxModel) GetBlindBoxTotal(sql string) (int64, error) {
	total, err := m.Engine.SQL(sql).Count()
	if err != nil {
		return 0, err
	}
	return total, nil
}

// 删除盲盒列表缓存
func (m *BlindBoxModel) DelBlindBoxListCache(offset, limit int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_LIST_INFO, offset, limit))
}

// 藏品信息设置到redis
func (m *BlindBoxModel) SetBlindBoxToRds(itemId string, info *models.NftBlind) error {
	cInfo, err := util.JsonFast.MarshalToString(info)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_INFO, itemId), rdskey.KEY_EXPIRE_MIN*10, cInfo)
}

// 后台设置盲盒售罄状态
func (m *BlindBoxModel) SetSoldOutStatus(itemId string, status int) error {
	rds := dao.NewRedisDao()
	return rds.Set(rdskey.MakeKey(rdskey.BLINDBOX_SOLD_OUT, itemId), status)
}

// 获取后台设置的藏品售罄状态
func (m *BlindBoxModel) GetSoldOutStatus(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt(rdskey.MakeKey(rdskey.BLINDBOX_SOLD_OUT, itemId))
}

// 获取redis记录的藏品销量
func (m *BlindBoxModel) GetBlindBoxSaleNumByRds(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.BLINDBOX_INCR_SALE_NUM, itemId))
}

// redis记录藏品销量
func (m *BlindBoxModel) IncrBlindBoxSaleNumByRds(itemId string, num int64) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.BLINDBOX_INCR_SALE_NUM, itemId), num)
}
