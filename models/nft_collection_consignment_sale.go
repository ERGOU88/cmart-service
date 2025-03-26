package models

type NftCollectionConsignmentSale struct {
	Id                   int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	ItemId               string `json:"item_id" xorm:"not null comment('藏品id') unique VARCHAR(128)"`
	TurnWeight           int    `json:"turn_weight" xorm:"default 0 comment('流通量调整权重(+/-)') INT(11)"`
	IsLimitPrice         int    `json:"is_limit_price" xorm:"not null default 0 comment('是否限价') TINYINT(1)"`
	LimitLowestPrice     int    `json:"limit_lowest_price" xorm:"default 0 comment('限制的最低价') INT(11)"`
	LimitPrice           int    `json:"limit_price" xorm:"not null default 0 comment('限制的最高价格') INT(11)"`
	IsConsignmentSale    int    `json:"is_consignment_sale" xorm:"not null default 0 comment('是否开启售卖') TINYINT(1)"`
	ConsignmentSaleBegin int64  `json:"consignment_sale_begin" xorm:"not null default 0 comment('售卖开始时间') BIGINT(20)"`
	ConsignmentSaleEnd   int64  `json:"consignment_sale_end" xorm:"not null default 0 comment('售卖结束时间') BIGINT(20)"`
	CreateAt             int64  `json:"create_at" xorm:"not null default 0 comment('创建时间') BIGINT(20)"`
	UpdateAt             int64  `json:"update_at" xorm:"not null default 0 comment('更新时间') BIGINT(20)"`
}
