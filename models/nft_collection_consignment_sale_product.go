package models

type NftCollectionConsignmentSaleProduct struct {
	Id           int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	ItemId       string `json:"item_id" xorm:"not null comment('藏品id') VARCHAR(128)"`
	ItemNo       string `json:"item_no" xorm:"not null comment('藏品唯一编号') VARCHAR(128)"`
	ItemHash     string `json:"item_hash" xorm:"not null comment('藏品铸造后对应的hash') VARCHAR(512)"`
	OwnerId      string `json:"owner_id" xorm:"not null comment('藏品所有者id') unique(casting_owner_id) VARCHAR(128)"`
	OwnerType    int    `json:"owner_type" xorm:"not null default 0 comment('所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户') TINYINT(1)"`
	SaleOut      int    `json:"sale_out" xorm:"not null default 0 comment('是否售出 0正在售卖  1已售出') TINYINT(1)"`
	CreateAt     int64  `json:"create_at" xorm:"not null default 0 comment('创建时间') unique(casting_owner_id) BIGINT(20)"`
	OrderNum     int    `json:"order_num" xorm:"not null default 0 comment('藏品序号') INT(11)"`
	SalePrice    int    `json:"sale_price" xorm:"not null default 0 comment('售卖价格') INT(11)"`
	IsLock       int    `json:"is_lock" xorm:"not null default 0 comment('是否锁定，锁定则其他用户无法下单') TINYINT(1)"`
	CastingId    int64  `json:"casting_id" xorm:"not null default 0 comment('铸造表的主键') unique(casting_owner_id) BIGINT(20)"`
	SaleOutAt    int64  `json:"sale_out_at" xorm:"default 0 comment('售卖时间') BIGINT(20)"`
	SaleRecordId int64  `json:"sale_record_id" xorm:"default 0 comment('绑定售卖记录的ID') BIGINT(20)"`
	WalletIds    string `json:"wallet_ids" xorm:"not null comment('藏品唯一编号') VARCHAR(128)"`
	CostPrice    int64  `json:"cost_price" xorm:"not null default 0 comment('成本价') BIGINT(20)"`
}
