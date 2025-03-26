package models

type NftPlatformBuyRecord struct {
	Id             int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	ItemId         string `json:"item_id" xorm:"not null comment('藏品id') index VARCHAR(128)"`
	CollectionName string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	OwnerId        string `json:"owner_id" xorm:"not null comment('藏品所有者id(采购者id)') index VARCHAR(128)"`
	MobileNum      string `json:"mobile_num" xorm:"not null default '' comment('手机号码') VARCHAR(60)"`
	PriceStart     int    `json:"price_start" xorm:"default 0 comment('采购最低价') INT(11)"`
	PriceEnd       int    `json:"price_end" xorm:"not null comment('采购最高价') INT(255)"`
	Total          int    `json:"total" xorm:"not null default 0 comment('采购数量') INT(11)"`
	IsCancel       int    `json:"is_cancel" xorm:"not null default 0 comment('是否停止(0采购中，1停止)') TINYINT(1)"`
	DealCount      int    `json:"deal_count" xorm:"default 0 comment('成交数量') INT(10)"`
	DealPrice      int    `json:"deal_price" xorm:"default 0 comment('成交总金额') INT(10)"`
	UpdateAt       int64  `json:"update_at" xorm:"not null default 0 comment('更新时间') BIGINT(20)"`
	CreateAt       int64  `json:"create_at" xorm:"not null default 0 comment('创建时间') BIGINT(20)"`
}
