package mcollection

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"fmt"
)

type NftCollectionParams struct {
	Id                  int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	CollectionName      string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)" binding:"required"`
	CollectionImage     string `json:"collection_image" xorm:"not null default '' comment('藏品主图路径') VARCHAR(512)" binding:"required"`
	CollectionDetail    string `json:"collection_detail" xorm:"comment('藏品详情') TEXT"`
	TagId               int    `json:"tag_id" xorm:"not null default 0 comment('标签id') INT(11)" binding:"required"`
	YMin                int    `json:"y_min" xorm:"not null default 0 comment('y轴旋转下限') INT(8)"`
	YMax                int    `json:"y_max" xorm:"not null default 0 comment('y轴旋转上限') INT(8)"`
	CurPrice            int    `json:"cur_price" xorm:"not null default 0 comment('商品价格（分）') INT(10)"`
	ItemId              string `json:"item_id" xorm:"not null default '' comment('藏品id') unique VARCHAR(128)"`
	SaleTime            string `json:"sale_time" binding:"required"`
	CreatorId           int    `json:"creator_id" xorm:"not null default 0 comment('创作者id') INT(11)"`
	SeriesId            int    `json:"series_id" xorm:"not null default 0 comment('藏品系列id') INT(11)"`
	Display3d           string `json:"display3d" xorm:"not null default '' comment('3D展示链接') VARCHAR(512)"`
	MediaUrl            string `json:"media_url" xorm:"not null default '' comment('3d模型/图片/视频/音频 地址') VARCHAR(512)"`
	HasEntity           int    `json:"has_entity" xorm:"not null default 0 comment('是否有实物定制 1 有 0 没有') TINYINT(1)"`
	MediaType           int    `json:"media_type" xorm:"not null default 0 comment('0 3d 1 图片 2 视频 3 音频') TINYINT(1)"`
	IapProductId        string `json:"iap_product_id" xorm:"not null default '' comment('对应苹果的商品id') VARCHAR(256)" binding:"required"`
	Stock               int    `json:"stock" xorm:"not null comment('销售的库存数量') INT(11)" binding:"required"`
	MaxBuy              int    `json:"max_buy" xorm:"not null default 0 comment('限购 0 表示无限制') INT(11)"`
	MinBuy              int    `json:"min_buy" xorm:"not null default 0 comment('起购数') INT(11)"`
	TotalStock          int    `json:"total_stock" xorm:"not null comment('总库存') INT(11)" binding:"required"`
	ReserveSystem       int    `json:"reserve_system" xorm:"not null default 0 comment('系统预留库存') INT(11)"`
	ReserveSh           int    `json:"reserve_sh" xorm:"not null default 1 comment('预留给上海博物馆 最低1份') INT(11)"`
	Params3d            string `json:"params3d"`     // 3d模型展示参数
	BuyType             int    `json:"buy_type"`     // 0 需要预约购买 1 无需预约
	Introduction        string `json:"introduction"` // 介绍
	DynamicImg          string `json:"dynamic_img" xorm:"not null default '' comment('动态图') VARCHAR(512)"`
	SellingPoint        string `json:"selling_point" xorm:"not null default '' comment('卖点') VARCHAR(60)"`
	Status              int    `json:"status" xorm:"not null default 1 comment('藏品状态（0. 正常 1. 下架）') TINYINT(2)"`
	BeginAppointmentTm  string `json:"begin_appointment_tm"`
	EndAppointmentTm    string `json:"end_appointment_tm"`
	Sortorder           int    `json:"sortorder"`
	AdvancePurchaseTm   int    `json:"advance_purchase_tm" xorm:"not null default 0 comment('可提前购买的时间戳') INT(11)"`
	HasActivity         int    `json:"has_activity" xorm:"not null default 0 comment('是否参与活动 0 未参与 1 参与') TINYINT(2)"`
	WinLotteryTotal     int    `json:"win_lottery_total" xorm:"not null default 0 comment('中签总数') INT(11)"`
	LimitPurchase       int    `json:"limit_purchase" xorm:"-"`
	ActivityId          int    `json:"activity_id" xorm:"not null default 0 comment('活动id') INT(11)"`
	ExecTm              int    `json:"exec_tm"` // 执行抽签的时间
	CollectionType      int    `json:"collection_type" xorm:"not null default 0 comment('藏品类型 0 售卖藏品 1 空投藏品') TINYINT(2)"`
	ShareContent        string `json:"share_content"`
	IsReview            int    `json:"is_review" xorm:"-"`
	LevelNum            int    `json:"level_num"`
	IsLimitPurchase     int    `json:"is_limit_purchase" xorm:"not null default 0 comment('是否限购') TINYINT(1)"`
	LimitPurchaseNum    int    `json:"limit_purchase_num" xorm:"not null default 0 comment('单账号购买限制的数量') INT(11)"`
	IsFirstDiscount     int    `json:"is_first_discount" xorm:"not null default 0 comment('是否限制新人优惠购') TINYINT(1)"`
	FirstDiscountPrice  int    `json:"first_discount_price" xorm:"not null default 0 comment('第一次优惠的价格') TINYINT(1)"`
	NewUseLimitPurchase int    `json:"new_use_limit_purchase"`
	CanReqBlockChain    int    `json:"can_req_block_chain" xorm:"-"` // 默认0 请求区块链 1 不请求区块链
}

// 编辑藏品状态
type EditCollectionStatus struct {
	Id      int `json:"id"`
	Status  int `json:"status"`   // 0 上架 1 下架
	BuyType int `json:"buy_type"` // 0 无需预约购买 1 需要
}

type UpdateSortParam struct {
	Id        int `json:"id"`
	Sortorder int `json:"sortorder"`
}

type SetSpecialParams struct {
	ItemId    string `json:"item_id"  binding:"required"` //藏品ID
	IsSpecial int    `json:"is_special"`                  //是否特殊售卖   1开启    0关闭
}

type OwnerCollectionList struct {
	OwnerId         int    `json:"owner_id"`
	CollectionName  string `json:"collection_name"`
	CollectionImage string `json:"collection_image"`
	ItemHash        string `json:"item_hash"`
	ItemNo          string `json:"item_no"`
	ReceiveAt       int    `json:"receive_at"`
	ReceiveAtStr    string `json:"receive_at_str"`
	RecordType      int    `json:"record_type"`
	ItemId          string `json:"item_id"`
	Cost            int64  `json:"cost"`
}

//type RedisAirDrop struct {
//	BlindId           string `json:"item_id"`
//	ToItemId         string `json:"to_item_id"`
//	MobileNum        string `json:"mobile_num"`
//	UserId           string `json:"user_id"`
//	TotalNum         int    `json:"total_num"`
//	Xid              int64  `json:"xid"`
//	SysId            string `json:"sys_id"`
//	UserName         string `json:"user_name"`
//	RoleName         string `json:"role_name"`
//	IsNew            bool   `json:"is_new"`
//	OpertionUniqueId string `json:"opertion_unique_id"`
//}

type RedisFailAirDrop struct {
	ToItemId  string `json:"to_item_id"`
	MobileNum string `json:"mobile_num"`
	UserId    string `json:"user_id"`
	TotalNum  int    `json:"total_num"`
	Xid       int64  `json:"xid"`
	SysId     string `json:"sys_id"`
	UserName  string `json:"user_name"`
	RoleName  string `json:"role_name"`
}

type NftCollection struct {
	Id                   int        `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	CollectionName       string     `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	CollectionImage      string     `json:"collection_image" xorm:"not null default '' comment('藏品主图路径') VARCHAR(512)"`
	BackgroundImage      string     `json:"background_image" xorm:"not null default '' comment('背景图') VARCHAR(512)"`
	CollectionDetail     string     `json:"collection_detail" xorm:"comment('藏品详情') TEXT"`
	Status               int        `json:"status" xorm:"not null default 1 comment('藏品状态（0. 正常 1. 下架）') TINYINT(2)"`
	IsDelete             int        `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') index TINYINT(4)"`
	TagId                int        `json:"tag_id" xorm:"not null default 0 comment('标签id') INT(11)"`
	TagName              string     `json:"tag_name"`
	Keywords             string     `json:"keywords" xorm:"not null default '' comment('关键词') VARCHAR(255)"`
	Sortorder            int        `json:"sortorder" xorm:"not null default 0 comment('排序') index INT(11)"`
	YMin                 int        `json:"y_min" xorm:"not null default -180 comment('y轴旋转下限') INT(8)"`
	YMax                 int        `json:"y_max" xorm:"not null default 180 comment('y轴旋转上限') INT(8)"`
	SaleNum              int        `json:"sale_num" xorm:"not null default 0 comment('销量') INT(11)"`
	CurPrice             int        `json:"cur_price" xorm:"not null default 0 comment('商品价格（分）') INT(10)"`
	MarketPrice          int        `json:"market_price" xorm:"not null default 0 comment('划线价格（分）') INT(10)"`
	IsRecommend          int        `json:"is_recommend" xorm:"not null default 0 comment('推荐（0：不推荐；1：推荐）') TINYINT(1)"`
	HasCast              int        `json:"has_cast" xorm:"not null default 0 comment('是否已铸造 0 未铸造 1 已铸造') TINYINT(1)"`
	ItemId               string     `json:"item_id" xorm:"not null default '' comment('藏品id') unique VARCHAR(128)"`
	IsTop                int        `json:"is_top" xorm:"not null default 0 comment('置顶（0：不置顶；1：置顶；）') TINYINT(1)"`
	AfterService         string     `json:"after_service" xorm:"default '' comment('售后服务') VARCHAR(1000)"`
	SaleTime             int        `json:"sale_time" xorm:"not null default 0 comment('发售时间') INT(11)"`
	CreatorId            int        `json:"creator_id" xorm:"not null default 0 comment('创作者id') INT(11)"`
	CreatorName          string     `json:"creator_name"`
	CreatorAvatar        string     `json:"creator_avatar"`
	CreatorType          int        `json:"creator_type" xorm:"not null default 0 comment('创作者类型 0 平台 1 普通用户') TINYINT(1)"`
	SeriesId             int        `json:"series_id" xorm:"not null default 0 comment('藏品系列id') INT(11)"`
	SeriesName           string     `json:"series_name"`
	Display3d            string     `json:"display3d" xorm:"not null default '' comment('3D展示链接') VARCHAR(512)"`
	CollectionSort       int        `json:"collection_sort" xorm:"not null default 0 comment('排序权重 倒序') INT(11)"`
	CreateAt             int        `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt             int        `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	MediaUrl             string     `json:"media_url" xorm:"not null default '' comment('3d模型/图片/视频/音频 地址') VARCHAR(512)"`
	HasEntity            int        `json:"has_entity" xorm:"not null default 0 comment('是否有实物定制 1 有 0 没有') TINYINT(1)"`
	MediaType            int        `json:"media_type" xorm:"not null default 0 comment('0 3d 1 图片 2 视频 3 音频') TINYINT(1)"`
	IapProductId         string     `json:"iap_product_id" xorm:"not null default '' comment('对应苹果的商品id') VARCHAR(256)"`
	Params3d             string     `json:"params3d" xorm:"not null default '' comment('3D模型参数') VARCHAR(1000)"`
	BuyType              int        `json:"buy_type" xorm:"not null default 0 comment('0 需要预约购买 1 无需预约') TINYINT(1)"`
	Introduction         string     `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(512)"`
	DynamicImg           string     `json:"dynamic_img" xorm:"not null default '' comment('动态图') VARCHAR(512)"`
	SellingPoint         string     `json:"selling_point" xorm:"not null default '' comment('卖点') VARCHAR(60)"`
	TotalCast            int64      `json:"total_cast"`      // 总铸造
	AppointmentNum       int64      `json:"appointment_num"` // 预约总数
	Stock                int        `json:"stock"`
	TotalStock           int        `json:"total_stock"`
	BeginAppointmentTm   int        `json:"begin_appointment_tm"`
	EndAppointmentTm     int        `json:"end_appointment_tm"`
	SoldOutStatus        int        `json:"sold_out_status"`         // 1 已设为售罄 0 未设未售罄
	ReserveSystemNum     int        `json:"reserve_system_num"`      // 赠送总数
	ReserveFreeSystemNum int64      `json:"reserve_free_system_num"` // 已赠送数
	ReserveAirSystemNum  int64      `json:"reserve_air_system_num"`  // 空投数
	ReserveSh            int        `json:"reserve_sh"`              // 预留给上博的数量
	IsSpecial            int        `json:"is_special"`
	DisplayStatus        int        `json:"display_status"`
	AdvancePurchaseTm    int        `json:"advance_purchase_tm" xorm:"not null default 0 comment('可提前购买的时间戳') INT(11)"`
	HasActivity          int        `json:"has_activity" xorm:"not null default 0 comment('是否参与活动 0 未参与 1 参与') TINYINT(2)"`
	WinLotteryTotal      int        `json:"win_lottery_total"`
	ActivityId           int        `json:"activity_id" xorm:"not null default 0 comment('活动id') INT(11)"`
	LimitPurchase        int        `json:"limit_purchase" xorm:"-"`
	ExecTm               int        `json:"exec_tm"`         // 执行抽签的时间
	CollectionType       int        `json:"collection_type"` // 藏品类型 0 售卖型 1 空投型
	ShareContent         string     `json:"share_content"`
	LevelNum             int        `json:"level_num"`
	IsReview             int        `json:"is_review"`
	LevelInfo            *LevelInfo `json:"level_info" xorm:"-"`
	IsLimitPurchase      int        `json:"is_limit_purchase" xorm:"not null default 0 comment('是否限购') TINYINT(1)"`
	LimitPurchaseNum     int        `json:"limit_purchase_num" xorm:"not null default 0 comment('单账号购买限制的数量') INT(11)"`
	IsFirstDiscount      int        `json:"is_first_discount" xorm:"not null default 0 comment('是否有优惠购') TINYINT(1)"`
	FirstDiscountPrice   int        `json:"first_discount_price" xorm:"not null default 0 comment('第一次优惠的价格') INT(10)"`
	NewUseLimitPurchase  int        `json:"new_use_limit_purchase" xorm:"not null default 0 comment('限制新人购买') TINYINT(1)"`
	CanReqBlockChain     int        `json:"can_req_block_chain" xorm:"-"` // 默认0 请求区块链 1 不请求区块链
}

type NftSeries struct {
	Id              int    `json:"id" xorm:"not null pk autoincr comment('藏品系列id') INT(11)"`
	SeriesName      string `json:"series_name" xorm:"not null default '' comment('藏品系列名称') VARCHAR(60)"`
	BackgroundImage string `json:"background_image" xorm:"not null default '' comment('背景图') VARCHAR(512)"`
	SeriesCover     string `json:"series_cover" xorm:"not null default '' comment('藏品系列封面图') VARCHAR(512)"`
	SeriesDetail    string `json:"series_detail" xorm:"comment('藏品系列详情') TEXT"`
	SeriesImages    string `json:"series_images" xorm:"not null default '' comment('藏品系列相册') VARCHAR(1000)"`
	Status          int    `json:"status" xorm:"not null default 1 comment('藏品系列状态（0. 正常 1. 隐藏）') TINYINT(2)"`
	IsDelete        int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除') index TINYINT(4)"`
	Introduction    string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(500)"`
	Keywords        string `json:"keywords" xorm:"not null default '' comment('关键词') VARCHAR(255)"`
	Sortorder       int    `json:"sortorder" xorm:"not null default 0 comment('排序') index INT(11)"`
	IsRecommend     int    `json:"is_recommend" xorm:"not null default 0 comment('推荐（0：不推荐；1：推荐）') TINYINT(1)"`
	IsTop           int    `json:"is_top" xorm:"not null default 0 comment('置顶（0：不置顶；1：置顶；）') TINYINT(1)"`
	CreatorId       int    `json:"creator_id" xorm:"not null default 0 comment('创作者id') INT(11)"`
	CreatorName     string `json:"creator_name"`
	CreatorType     int    `json:"creator_type" xorm:"not null default 0 comment('创作者类型 0 平台 1 普通用户') TINYINT(1)"`
	//SeriesSort      int    `json:"series_sort" xorm:"not null default 0 comment('排序权重 倒序') INT(11)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	DynamicImg    string `json:"dynamic_img" xorm:"not null default '' comment('动态图片') VARCHAR(512)"`
	DisplayStatus int    `json:"display_status" xorm:"not null default 0 comment('后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄') TINYINT(2)"`
	IsReview      int    `json:"is_review"`
}

// 铸造藏品参数
type CastingParam struct {
	ItemId string `json:"item_id" binding:"required"`
}

// 管理后台赠送/空投 藏品
type CollectionTransfer struct {
	ItemId string `json:"item_id" binding:"required"`
	//Count       int      `json:"count" binding:"required"`
	ToHashAddr  []string `json:"to_hash_addr"` // todo: 不用hash地址了 使用手机号
	ToMobileNum []string `json:"to_mobile_num" binding:"required"`
}

// 取消藏品铸造
type CancelCast struct {
	ItemId string `json:"item_id" binding:"required"`
}

type SetSoldOut struct {
	Status   int    `json:"status"` // 1 售罄 0 正常
	ItemId   string `json:"item_id" binding:"required"`
	SeriesId int    `json:"series_id"`
}

type SoldOutCollectionInfo struct {
	ItemNo       string `json:"item_no"`
	ReceiveAt    int    `json:"receive_at"`
	ReceiveAtStr string `json:"receive_at_str"`
	UserId       string `json:"user_id"`
	MobileNum    string `json:"mobile_num"`
	UserHash     string `json:"user_hash"`
}

type AirDropCollectionInfo struct {
	ItemNo       string `json:"item_no"`
	ReceiveAt    int    `json:"receive_at"`
	ReceiveAtStr string `json:"receive_at_str"`
	UserId       string `json:"user_id"`
	MobileNum    string `json:"mobile_num"`
	ItemHash     string `json:"item_hash"`
}

// 组合空投
type CombinedAirDrop struct {
	Ids      []string `json:"ids" binding:"required"`        // 筛选条件藏品id列表
	ToItemId string   `json:"to_item_id" binding:"required"` // 赠送的藏品id
}

// 添加藏品
func (m *CollectionModel) AddCollection(info *models.NftCollection) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 修改藏品
func (m *CollectionModel) UpdateCollection(id int, cols string, mp map[string]interface{}) (int64, error) {
	if cols != "" {
		m.Engine.Cols(cols)
	}

	return m.Engine.Table(&models.NftCollection{}).Where("id=?", id).Update(mp)
}

// 记录已取消铸造的藏品  1 取消
func (m *CollectionModel) RecordCancelCollection(itemId string) error {
	rds := dao.NewRedisDao()
	return rds.Set(rdskey.MakeKey(rdskey.COLLECTION_CANCEL_CAST, itemId), 1)
}

// 获取已取消铸造的藏品
func (m *CollectionModel) GetCancelCollection(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt(rdskey.MakeKey(rdskey.COLLECTION_CANCEL_CAST, itemId))
}

// 添加藏品库存信息
func (m *CollectionModel) AddCollectionStock(stock *models.NftCollectionStock) (int64, error) {
	return m.Engine.InsertOne(stock)
}

// 更新藏品库存信息
func (m *CollectionModel) UpdateCollectionStockInfo(cols string, stock *models.NftCollectionStock) (int64, error) {
	if cols != "" {
		m.Engine.Cols(cols)
	}
	return m.Engine.Where("item_id=?", stock.ItemId).Update(stock)
}

// 获取创作者列表
func (m *CollectionModel) GetCreatorList(offset, size int) ([]*models.NftCreator, error) {
	var list []*models.NftCreator
	if err := m.Engine.Limit(size, offset).Desc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取创作者总数
func (m *CollectionModel) GetCreatorTotal() (int64, error) {
	total, err := m.Engine.Count(&models.NftCreator{})
	if err != nil {
		return 0, err
	}

	return total, nil
}

/*// 藏品列表
func (m *CollectionModel) GetCollectionList(offset, size int, creatorName, collectionName string, hasCast string, tagIdList string) ([]*NftCollection, error) {
	var list []*NftCollection
	sql := "SELECT nc.*, c.`creator_name`, c.`creator_avatar` FROM nft_collection AS nc LEFT JOIN nft_creator AS c " +
		"ON nc.creator_id=c.id where 1=1"

	if creatorName != "" && collectionName != "" {
		sql += " and collection_name LIKE '%" + collectionName + "%' AND creator_name LIKE '%" + creatorName + "%' " +
			"ORDER BY nc.id DESC LIMIT ?, ?"
		if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
			return nil, err
		}

		return list, nil
	}

	//藏品名称搜索
	if collectionName != "" {
		sql += " and collection_name LIKE '%" + collectionName + "%'"
	}
	//授权方搜索
	if creatorName != "" {
		sql += " and creator_name LIKE '%" + creatorName + "%'"
	}

	if tagIdList != "" {
		sql += fmt.Sprintf(" AND `nc`.`tag_id` in (%s) ", tagIdList)
	}

	//铸造状态搜索
	if hasCast != "" {
		sql += fmt.Sprintf(" AND `nc`.`has_cast` in (%s) ", hasCast)
	}

	sql += " ORDER BY nc.id DESC LIMIT ?, ?"

	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}
	return list, nil
}*/

func (m *CollectionModel) GetCollectionList(offset, size int, creatorName, collectionName, hasCast, tagIdList, orderName, orderType, status, collectionType string) ([]*NftCollection, error) {
	var list []*NftCollection
	sql := "SELECT"
	sql += " `nc`.*,"
	sql += " `c`.`creator_name`,"
	sql += " `c`.`creator_avatar`,"
	sql += " appointment_num "
	//sql += " count(`nuar`.`id`) AS `appointment_num` "
	sql += " FROM"
	sql += " `nft_collection` AS `nc`"

	//sql += " LEFT JOIN `nft_user_appointment_record` AS `nuar` ON `nc`.`item_id` = `nuar`.`item_id`"
	sql += " LEFT JOIN `nft_creator` AS `c` ON `nc`.`creator_id` = `c`.`id` "
	sql += " LEFT JOIN (select item_id,count(nuar.id) as appointment_num from `nft_user_appointment_record` AS `nuar` group by nuar.item_id) AS `nuar` ON `nc`.`item_id` = `nuar`.`item_id` "
	sql += " WHERE 1=1"

	if creatorName != "" && collectionName != "" {
		sql += " and collection_name LIKE '%" + collectionName + "%' AND creator_name LIKE '%" + creatorName + "%' "
	}

	//藏品名称搜索
	if collectionName != "" {
		sql += " and collection_name LIKE '%" + collectionName + "%'"
	}
	//授权方搜索
	if creatorName != "" {
		sql += " and creator_name LIKE '%" + creatorName + "%'"
	}

	if tagIdList != "" {
		sql += fmt.Sprintf(" AND `nc`.`tag_id` in (%s) ", tagIdList)
	}

	// 铸造状态搜索
	if hasCast != "" {
		sql += fmt.Sprintf(" AND `nc`.`has_cast` in (%s) ", hasCast)
	}

	// 上下架状态搜索 藏品状态（0. 正常 1. 下架）
	if status != "" {
		sql += fmt.Sprintf(" AND `nc`.`status` = %s ", status)
	}

	if collectionType != "" {
		sql += fmt.Sprintf(" AND `nc`.`collection_type` = %s", collectionType)
	}

	//sql += " GROUP BY"
	//sql += " `nc`.`item_id` "
	//排序查询
	sql += " ORDER BY"
	if orderName != "" {
		sql += fmt.Sprintf(" %s %s", orderName, orderType)
	} else {
		sql += " `nc`.`id` DESC"
	}
	sql += " LIMIT ?, ?"

	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// 获取藏品详情
func (m *CollectionModel) GetCollectionDetail(itemId string) (*NftCollection, error) {
	detail := &NftCollection{}
	sql := "SELECT nc.*, c.`creator_name`, c.`creator_avatar` FROM nft_collection AS nc LEFT JOIN nft_creator AS c " +
		"ON nc.creator_id=c.id WHERE nc.item_id=?"
	ok, err := m.Engine.SQL(sql, itemId).Get(detail)
	if !ok || err != nil {
		return nil, err
	}

	return detail, nil
}

// 获取系列总数
func (m *CollectionModel) GetSeriesTotal(seriesName string, creatorName string) (int64, error) {
	//total, err := m.Engine.Count(&models.NftCollectionSeries{})

	sql := "SELECT"
	sql += " count(*) "
	sql += " FROM"
	sql += " `nft_collection_series` AS `ncs`"
	sql += " LEFT JOIN `nft_creator` AS `nc` ON `ncs`.`creator_id` = `nc`.`id` "
	sql += " WHERE 1=1"

	if seriesName != "" {
		sql += " and `ncs`.`series_name` like '%" + seriesName + "%'"
	}

	if creatorName != "" {
		sql += " and `nc`.`creator_name` like '%" + creatorName + "%'"
	}

	total, err := m.Engine.SQL(sql).Count()

	if err != nil {
		return 0, err
	}

	return total, nil
}

/*// 获取藏品总数
func (m *CollectionModel) GetCollectionTotal() (int64, error) {
	total, err := m.Engine.Count(&models.NftCollection{})
	if err != nil {
		return 0, err
	}

	return total, nil
}*/

// 获取藏品总数
func (m *CollectionModel) GetCollectionTotal(sql string) (int64, error) {
	/*total, err := m.Engine.Where(where).Count(&models.NftCollection{})
	if err != nil {
		return 0, err
	}

	return total, nil*/
	total, err := m.Engine.SQL(sql).Count()
	if err != nil {
		return 0, err
	}
	return total, nil
}

// 获取标签总数
func (m *CollectionModel) GetTagTotal() (int64, error) {
	total, err := m.Engine.Count(&models.NftCollectionTag{})
	if err != nil {
		return 0, err
	}

	return total, nil
}

// 获取系列
func (m *CollectionModel) GetSeriesList(offset, size int, seriesName string, creatorName string) ([]*NftSeries, error) {
	var list []*NftSeries

	sql := "SELECT"
	sql += " `ncs`.*,`nc`.`creator_name` "
	sql += " FROM"
	sql += " `nft_collection_series` AS `ncs`"
	sql += " LEFT JOIN `nft_creator` AS `nc` ON `ncs`.`creator_id` = `nc`.`id` "
	sql += " WHERE 1=1"

	if seriesName != "" {
		sql += " and `ncs`.`series_name` like '%" + seriesName + "%'"
	}

	if creatorName != "" {
		sql += " and `nc`.`creator_name` like '%" + creatorName + "%'"
	}

	sql += " order by `ncs`.`id` DESC LIMIT ?, ?"

	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	/*if err := m.Engine.Table(&models.NftCollectionSeries{}).Limit(size, offset).Desc("id").Find(&list); err != nil {
		return nil, err
	}*/

	return list, nil
}

// 标签列表
func (m *CollectionModel) GetTagList(offset, size int) ([]*models.NftCollectionTag, error) {
	var list []*models.NftCollectionTag
	if err := m.Engine.Limit(size, offset).Desc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// GetTagListByTagName 根据标签名称查询列表
func (m *CollectionModel) GetTagListByTagName(tagName string) ([]*models.NftCollectionTag, error) {
	var list []*models.NftCollectionTag
	sql := "select id,tag_name,create_at,update_at from nft_collection_tag"
	if tagName != "" {
		sql += " where tag_name LIKE '%" + tagName + "%'"
	}

	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 藏品序号
func (m *CollectionModel) IncrCollectionOrderNum(itemId string, num int64) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.COLLECTION_INCR_NUM, itemId), num)
}

// 通过itemId 获取 铸造总量
func (m *CollectionModel) GetTotalCastingByItemId(itemId string) (int64, error) {
	total, err := m.Engine.Where("item_id=?", itemId).Count(&models.NftCollectionCasting{})
	if err != nil {
		return 0, err
	}

	return total, nil
}

// 藏品itemId 自增
func (m *CollectionModel) IncrCollectionItemId() (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.COLLECTION_ITEM_ID, 1)
}

const (
	UPDATE_SYS_COLLECTION_STOCK = "UPDATE `nft_collection_stock` SET `system_frozen`= `system_frozen`+ ? WHERE item_id=? AND " +
		"`reserve_system` >= `system_frozen`+ ? AND `system_frozen` + ? >= 0 LIMIT 1"
)

// 更新系统预留库存
func (m *CollectionModel) UpdateSysCollectionStock(itemId string, count int) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_SYS_COLLECTION_STOCK, count, itemId, count, count)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

// 通过主键id获取藏品信息
func (m *CollectionModel) GetCollectionById(id string) (*models.NftCollection, error) {
	m.Collection = new(models.NftCollection)
	ok, err := m.Engine.Where("id=?", id).Get(m.Collection)
	if !ok || err != nil {
		return nil, err
	}

	return m.Collection, nil
}

// 获取藏品预约人数
func (m *CollectionModel) GetAppointmentNumByCollection(itemId string) (int64, error) {
	total, err := m.Engine.Where("item_id=?", itemId).Count(&models.NftUserAppointmentRecord{})
	if err != nil {
		return 0, err
	}

	return total, nil
}

type CastingOrderNum struct {
	ItemId   string `json:"item_id"`
	OrderNum int    `json:"order_num"`
}

// 获取某藏品的所有编号
func (m *CollectionModel) GetCastingOrderNumByItemId(ownerId, itemId string) ([]*CastingOrderNum, error) {
	var list []*CastingOrderNum
	if err := m.Engine.Where("owner_type=2 AND owner_id=? AND item_id=?", ownerId, itemId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 后台设置藏品售罄状态
func (m *CollectionModel) SetSoldOutStatus(itemId string, status int) error {
	rds := dao.NewRedisDao()
	return rds.Set(rdskey.MakeKey(rdskey.COLLECTION_SOLD_OUT, itemId), status)
}

// 获取后台设置的藏品售罄状态
func (m *CollectionModel) GetSoldOutStatus(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt(rdskey.MakeKey(rdskey.COLLECTION_SOLD_OUT, itemId))
}

func (m *CollectionModel) GetAirCollectionNum(castingId string) (int64, error) {
	sql := "SELECT"
	sql += " count(*) "
	sql += " FROM"
	sql += " `nft_circulation_record` as `ncr` left join `nft_collection_casting` as `ncc` on `ncr`.`casting_id`=`ncc`.`id`"
	sql += " WHERE"
	sql += " record_type = 3 "
	sql += " AND item_id = ?"
	count, err := m.Engine.SQL(sql, castingId).Count()

	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetCollectionTransferCount
func (m *CollectionModel) GetCollectionFreeTransferCount(operatorType int, itemId string) (int64, error) {
	sql := "SELECT"
	sql += " count(*)"
	sql += " FROM"
	sql += " nft_circulation_record AS `r`"
	sql += " LEFT JOIN nft_collection_casting AS `c` ON `r`.`casting_id` = `c`.`id`"
	sql += " WHERE"
	sql += " `r`.`record_type` = 2"
	sql += " AND `r`.`operator_type` = ?"
	sql += " AND `c`.`item_id` = ?"
	//sql += " AND `r`.`user_id` = ?"

	//count, err := m.Engine.SQL(sql, operatorType, itemId, blockchain.DEVELOP_USER_ID).Count()
	count, err := m.Engine.SQL(sql, operatorType, itemId).Count()

	if err != nil {
		return 0, err
	}

	return count, nil
}

const (
	GET_USER_COLLECTION_RECORD = "SELECT ncc.`item_hash`, ncr.`record_type`, ncc.receive_at, " +
		"ncc.item_id, ncc.item_no, ncc.owner_id FROM nft_collection_casting AS ncc LEFT JOIN nft_circulation_record " +
		"AS ncr ON ncr.`casting_id` = ncc.id AND ncr.to_user_id=? WHERE ncc.owner_id=? AND `ncc`.is_delete=0 ORDER BY ncr.id DESC LIMIT ?, ?"
)

// GetCollectionListByOwnerid 根据藏品所有者id获取藏品列表
func (m *CollectionModel) GetCollectionListByOwnerid(offset int, size int, ownerId string) ([]*OwnerCollectionList, error) {
	var list []*OwnerCollectionList
	if err := m.Engine.SQL(GET_USER_COLLECTION_RECORD, ownerId, ownerId, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
	//sql := "SELECT"
	//sql += " `c`.*,"
	//sql += " `ncc`.`owner_id`,"
	//sql += " `ncc`.`item_hash`,"
	//sql += " `ncc`.`item_no`,"
	//sql += " `ncc`.`receive_at`"
	//sql += " FROM"
	//sql += " `nft_collection_casting` AS `ncc`"
	//sql += " LEFT JOIN nft_collection AS `c` ON `ncc`.`item_id`=`c`.`item_id`"
	//sql += " WHERE"
	//sql += " `ncc`.`owner_id` = ?"
	//sql += " AND `ncc`.`owner_type` =0"
	//sql += " ORDER BY `ncc`.`receive_at` DESC LIMIT ?, ?"
	//
	//var list []*OwnerCollectionList
	//if err := m.Engine.SQL(sql, ownerId, offset, size).Find(&list); err != nil {
	//	return nil, err
	//}
	//
	//return list, nil
}

func (m *CollectionModel) GetSoldOutCollectionByItemId(offset, size, ctype int, itemId string, searchType string, keyword string, startUnixTime string, endUnixTime string) ([]*SoldOutCollectionInfo, error) {
	sql := "SELECT"
	//sql += " `cc`.`item_id`,"
	sql += " `cc`.`item_no`,"
	sql += " `cc`.`receive_at`,"
	sql += " `u`.`user_id`,"
	sql += " `u`.`mobile_num`,"
	sql += " `u`.`user_hash`"
	sql += " FROM"
	sql += " `nft_collection_casting` AS `cc`"
	sql += " LEFT JOIN `nft_circulation_record` AS `cr` ON `cc`.`id` = `cr`.`casting_id`"
	sql += " LEFT JOIN `user` AS `u` ON `u`.`user_id` = `cr`.`to_user_id`"
	sql += " WHERE"

	if ctype == 2 {
		sql += " `cr`.`record_type` in (5, 8) "
	} else {
		sql += " `cr`.`record_type` in (1, 8) "
	}

	sql += " AND `cc`.`owner_type` = 0"
	sql += fmt.Sprintf(" AND `cc`.`item_id` = '%s'", itemId)

	//关键字查询
	if keyword != "" {
		if searchType == "user_id" || searchType == "mobile_num" {
			sql += fmt.Sprintf(" and `u`.`%s`='%s'", searchType, keyword)
			//sql += " and `u`.`" + searchType + "` =" + keyword
		} else {
			//sql += " and `cc`.`" + searchType + "` =" + keyword
			sql += fmt.Sprintf(" and `cc`.`%s`='%s'", searchType, keyword)
		}
	}

	//时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `cc`.`receive_at` >= %s", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `cc`.`receive_at` between %s and %s ", startUnixTime, endUnixTime)
		}
	}

	sql += " ORDER BY `cc`.`receive_at` DESC LIMIT ?, ?"
	fmt.Println(sql)
	var list []*SoldOutCollectionInfo
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *CollectionModel) GetFailSummaryRecordByOpId(opertionUniqueId string) ([]*CollectionSummaryRecord, error) {
	var list []*CollectionSummaryRecord
	if err := m.Engine.Table(&models.CollectionSummaryRecord{}).Where("opertion_unique_id=? and status=0", opertionUniqueId).Find(&list); err != nil {
		return nil, err
	}
	return list, nil
}

func (m *CollectionModel) GetAirDropCollectionSummarList(offset, size int, itemId string) ([]*CollectionSummaryRecord, error) {
	var list []*CollectionSummaryRecord
	if err := m.Engine.Where("item_id=?", itemId).Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *CollectionModel) GetSoldOutCollectionNum(itemId string) (int64, error) {
	sql := "SELECT"
	sql += " count(*) "
	sql += " FROM"
	sql += " `nft_circulation_record` as `ncr` left join `nft_collection_casting` as `ncc` on `ncr`.`casting_id`=`ncc`.`id`"
	sql += " WHERE"
	sql += " `ncr`.`record_type` in (1,3) and `ncc`.`owner_type`=0 "
	sql += " AND `ncc`.`item_id` = ?"
	count, err := m.Engine.SQL(sql, itemId).Count()

	if err != nil {
		return 0, err
	}

	return count, nil
}

// 获取藏品总数
func (m *CollectionModel) GetTransferCollectionListTotal(recordType, itemId, searchType, keyword, startUnixTime, endUnixTime string) (int64, error) {
	sql := "SELECT"
	sql += " count(*)"
	sql += " FROM"
	sql += " `nft_circulation_record` AS `ncr`"
	sql += " LEFT JOIN `nft_collection_casting` AS `ncc` ON `ncr`.`casting_id` = `ncc`.`id`"
	sql += " LEFT JOIN `user` AS `u` ON `ncc`.`owner_id` = `u`.`user_id` "
	sql += " WHERE"
	sql += " `ncr`.`record_type` = ? "
	sql += " AND `ncc`.`owner_type` in(0,1) "
	sql += " AND `ncc`.`item_id` = ?"

	//关键字查询
	if keyword != "" {
		if searchType == "owner_id" {
			sql += " and `ncc`.`" + searchType + "` =" + keyword
		} else if searchType == "mobile_num" {
			sql += " and `u`.`" + searchType + "` =" + keyword
		} else {
			sql += " and `ncc`.`" + searchType + "` ='%" + keyword + "%'"
		}
	}

	//时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `ncc`.`receive_at` >= %s", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `ncc`.`receive_at` between %s and %s ", startUnixTime, endUnixTime)
		}
	}

	total, err := m.Engine.SQL(sql, recordType, itemId).Count()
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (m *CollectionModel) GetTransferCollectionList(offset, size int, recordType, itemId, searchType, keyword, startUnixTime, endUnixTime string) ([]*AirDropCollectionInfo, error) {
	sql := "SELECT"
	sql += " `ncr`.`id`,"
	sql += " `ncc`.`item_no`,"
	sql += " `u`.`mobile_num`,"
	sql += " `u`.`user_id`,"
	sql += " `ncc`.`item_hash`,"
	sql += " `ncc`.`receive_at`"
	sql += " FROM"
	sql += " `nft_circulation_record` AS `ncr`"
	sql += " LEFT JOIN `nft_collection_casting` AS `ncc` ON `ncr`.`casting_id` = `ncc`.`id`"
	sql += " LEFT JOIN `user` AS `u` ON `ncr`.`to_user_id` = `u`.`user_id` "
	sql += " WHERE"
	sql += " `ncr`.`record_type` = ? "
	sql += " AND `ncc`.`owner_type` in(0,1) "
	sql += " AND `ncc`.`item_id` = ?"

	//关键字查询
	if keyword != "" {
		if searchType == "user_id" || searchType == "mobile_num" {
			sql += fmt.Sprintf(" and `u`.`%s`='%s'", searchType, keyword)
			//sql += fmt.Sprintf(" and `ncc`.`%s`='%s'", searchType, keyword)
		} else {
			sql += fmt.Sprintf(" and `ncc`.`%s`='%s'", searchType, keyword)
		}
	}

	//时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `ncc`.`receive_at` >= %s", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `ncc`.`receive_at` between %s and %s ", startUnixTime, endUnixTime)
		}
	}

	sql += " ORDER BY `ncc`.`receive_at` DESC LIMIT ?, ?"

	var list []*AirDropCollectionInfo
	if err := m.Engine.SQL(sql, recordType, itemId, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

type CombinedInfo struct {
	OwnerId string `json:"owner_id"`
	Count   int    `json:"count"`
}

// 获取用户拥有的藏品组合数量
func (m *CollectionModel) GetCombinedTotalByUser(userId, itemIds string) (*CombinedInfo, error) {
	sql := fmt.Sprintf("SELECT owner_id,count(id) AS count FROM nft_collection_casting WHERE owner_id=%s "+
		"AND owner_type != 2 AND is_delete=0 AND item_id in(%s) GROUP BY item_id ORDER BY count ASC LIMIT 1", userId, itemIds)
	info := &CombinedInfo{}
	ok, err := m.Engine.SQL(sql).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取藏品组合可空投的用户
func (m *CollectionModel) GetCombinedAirDropUser(itemIds string, count int) ([]string, error) {
	sql := fmt.Sprintf("SELECT owner_id FROM nft_collection_casting WHERE item_id in (%s) AND owner_type != 2 "+
		"GROUP BY owner_id HAVING count(distinct(item_id))=%d", itemIds, count)
	var list []string
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 最终发放的名额列表 [用户拥有N套/N个 则拥有N个名额]
func (m *CollectionModel) GetGrantUserList(uList []string, itemIds string) []string {
	grantlist := make([]string, 0)
	for _, uid := range uList {
		// 查看用户拥有的藏品组合数量
		info, err := m.GetCombinedTotalByUser(uid, itemIds)
		if info == nil || err != nil {
			log.Log.Errorf("collection_trace: get combined total by user fail,userId:%s, itemId:%s, err:%s",
				uid, itemIds, err)
			continue
		}

		if info.Count == 0 {
			log.Log.Errorf("collection_trace: combined total is 0, userId:%s, itemId:%s", info.OwnerId, itemIds)
			continue
		}

		if info.Count == 1 {
			log.Log.Errorf("collection_trace: combined total is 1, userId:%s, itemId:%s", info.OwnerId, itemIds)
			grantlist = append(grantlist, uid)
			continue
		}

		// 组合数量 > 1
		if info.Count > 1 {
			log.Log.Errorf("collection_trace: combined total is %d, userId:%s, itemId:%s", info.Count, info.OwnerId, itemIds)
			// 用户有N套组合 则应有N个发放名额
			for i := 0; i < info.Count; i++ {
				grantlist = append(grantlist, info.OwnerId)
			}
		}
	}

	return grantlist
}

const (
	GET_SELECTED_SERIES_TOTAL = "SELECT count(1) AS count FROM nft_collection_series AS s LEFT JOIN nft_creator AS c " +
		"ON s.creator_id=c.id WHERE s.status=0"
)

// 获取精选主题总数
func (m *CollectionModel) GetSelectedSeriesTotal() (int64, error) {
	total, err := m.Engine.SQL(GET_SELECTED_SERIES_TOTAL).Count()
	if err != nil {
		return 0, err
	}

	return total, nil
}

const (
	GET_LATEST_LAUNCH_TOTAL = "SELECT count(1) AS count FROM nft_collection WHERE status=0 AND collection_type=0 AND sale_time>=?"
)

// 获取最新上线的藏品总数[售卖类型]
func (m *CollectionModel) GetLatestLaunchTotal(now int64) (int64, error) {
	total, err := m.Engine.SQL(GET_LATEST_LAUNCH_TOTAL, now).Count()
	if err != nil {
		return 0, err
	}

	return total, nil
}

// 记录推送的广播消息
func (m *CollectionModel) SAddPushBroadCastMsg(mType int, itemId string) (int, error) {
	key := rdskey.MakeKey(rdskey.PUSH_BROADCAST, mType)
	rds := dao.NewRedisDao()
	return rds.SADD(key, itemId)
}

// 广播消息是否已推送
func (m *CollectionModel) HasPushBroadCastMsg(mType int, itemId string) (bool, error) {
	key := rdskey.MakeKey(rdskey.PUSH_BROADCAST, mType)
	rds := dao.NewRedisDao()
	return rds.SISMEMBER(key, itemId)
}

// 删除记录
func (m *CollectionModel) SREMPushBroadCastMsg(mType int, itemId string) (int, error) {
	key := rdskey.MakeKey(rdskey.PUSH_BROADCAST, mType)
	rds := dao.NewRedisDao()
	return rds.SREM(key, itemId)
}
