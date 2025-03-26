package models

type WalletDetail struct {
	Id         int    `json:"id" xorm:"not null pk autoincr comment('主键id') INT(10)"`
	Title      string `json:"title" xorm:"not null default '' comment('名称') VARCHAR(255)"`
	Icon       string `json:"icon" xorm:"not null default '' comment('icon') VARCHAR(255)"`
	Background string `json:"background" xorm:"not null default '' comment('背景') VARCHAR(255)"`
	Status     int    `json:"status" xorm:"not null default 0 comment('状态 0 可用，1禁用') TINYINT(4)"`
	Sort       int    `json:"sort" xorm:"not null default 0 comment('排序') TINYINT(4)"`
	Desc       string `json:"desc" xorm:"not null default '' comment('描述') VARCHAR(255)"`
	Rate       int    `json:"rate" xorm:"not null default 0 comment('费率') INT(8)"`
	Mid        string `json:"mid" xorm:"not null default '' comment('商户id') VARCHAR(255)"`
	AppKey     string `json:"app_key" xorm:"VARCHAR(255)"`
	AppSecret  string `json:"app_secret" xorm:"VARCHAR(255)"`
	PublicKey  string `json:"public_key" xorm:"TEXT"`
	PrivateKey string `json:"private_key" xorm:"TEXT"`
	CreateAt   int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt   int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	Identifier string `json:"identifier" xorm:"comment('钱包标识') VARCHAR(255)"`
}
