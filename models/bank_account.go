package models

type BankAccount struct {
	Id           int    `json:"id" xorm:"not null pk autoincr comment('id') INT(11)"`
	UserId       string `json:"user_id" xorm:"not null comment('用户id') index VARCHAR(60)"`
	BankName     string `json:"bank_name" xorm:"not null default '' comment('银行名称') unique(bank_card) VARCHAR(60)"`
	BankLogo     string `json:"bank_logo" xorm:"not null default '' comment('银行logo') VARCHAR(128)"`
	Abbreviation string `json:"abbreviation" xorm:"not null default '' comment('银行英文简写 标识 例：ICBC 工商银行') VARCHAR(60)"`
	Province     string `json:"province" xorm:"not null default '' comment('银行卡开户省') VARCHAR(60)"`
	City         string `json:"city" xorm:"not null default '' comment('银行卡开户市') VARCHAR(60)"`
	CardNum      string `json:"card_num" xorm:"not null comment('银行卡号') unique(bank_card) VARCHAR(45)"`
	Open         string `json:"open" xorm:"not null default '' comment('开户人') VARCHAR(45)"`
	MobileNum    string `json:"mobile_num" xorm:"not null default '' comment('银行预留手机号码') VARCHAR(60)"`
	Status       int    `json:"status" xorm:"not null default 0 comment('状态 0 正常 1 停止') TINYINT(2)"`
	Details      string `json:"details" xorm:"default '' comment('详细') VARCHAR(1000)"`
	CreateAt     int    `json:"create_at" xorm:"default 0 comment('创建时间') INT(11)"`
	UpdateAt     int    `json:"update_at" xorm:"default 0 comment('更新时间') INT(11)"`
}
