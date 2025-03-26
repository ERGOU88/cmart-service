package models

type NftPlatformSaleRecord struct {
	Id             int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	ItemId         string `json:"item_id" xorm:"not null comment('藏品id') index VARCHAR(128)"`
	OwnerId        string `json:"owner_id" xorm:"not null comment('藏品所有者id') index VARCHAR(128)"`
	MobileNum      string `json:"mobile_num" xorm:"not null default '' comment('手机号码') VARCHAR(60)"`
	SalePrice      int    `json:"sale_price" xorm:"not null default 0 comment('售卖价格') INT(11)"`
	Total          int    `json:"Total" xorm:"not null default 0 comment('寄售数量') INT(11)"`
	CollectionName string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	IsCancel       int    `json:"is_cancel" xorm:"not null default 0 comment('是否撤单') TINYINT(1)"`
	CreateAt       int64  `json:"create_at" xorm:"not null default 0 comment('创建时间') BIGINT(20)"`
	UpdateAt       int64  `json:"update_at" xorm:"not null default 0 comment('更新时间') BIGINT(20)"`
	ItemType       int    `json:"item_type" xorm:"default 0 comment('类型(0藏品，1盲盒)') TINYINT(1)"`
}
