package models

type CollectionSummaryRecord struct {
	Id               int    `json:"id" xorm:"not null pk autoincr INT(10)"`
	CollectionName   string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	ItemId           string `json:"item_id" xorm:"not null default '0' comment('藏品ID') VARCHAR(255)"`
	UserId           int    `json:"user_id" xorm:"not null default 0 comment('用户ID') index INT(10)"`
	MobileNum        string `json:"mobile_num" xorm:"not null default '' comment('手机号') VARCHAR(255)"`
	OpertionUniqueId string `json:"opertion_unique_id" xorm:"not null default '' comment('操作ID') index VARCHAR(255)"`
	Status           int    `json:"status" xorm:"not null default 0 comment('状态   1：成功   0：失败') TINYINT(1)"`
	Type             int    `json:"type" xorm:"not null default 1 comment('类型   1：空投') TINYINT(1)"`
	CreateAt         int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	ItemType         int    `json:"item_type" xorm:"not null default 0 comment('类型（0藏品，1盲盒）') TINYINT(1)"`
}
