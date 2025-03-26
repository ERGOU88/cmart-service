package models

type NftCollectionStock struct {
	ItemId        string `json:"item_id" xorm:"not null pk comment('藏品id') VARCHAR(128)"`
	Stock         int    `json:"stock" xorm:"not null comment('销售的库存数量') index INT(11)"`
	MaxBuy        int    `json:"max_buy" xorm:"not null default 1 comment('限购 0 表示无限制') INT(11)"`
	MinBuy        int    `json:"min_buy" xorm:"not null default 1 comment('起购数') INT(11)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	PurchasedNum  int    `json:"purchased_num" xorm:"not null default 0 comment('已购买数量 [冻结库存]') index INT(11)"`
	TotalStock    int    `json:"total_stock" xorm:"not null comment('总库存') INT(11)"`
	ReserveSystem int    `json:"reserve_system" xorm:"not null default 0 comment('系统预留库存') INT(11)"`
	ReserveSh     int    `json:"reserve_sh" xorm:"not null default 1 comment('预留给上海博物馆 最低1份') INT(11)"`
	SystemFrozen  int    `json:"system_frozen" xorm:"not null default 0 comment('系统冻结库存') index INT(11)"`
}
