package models

type AmountDetail struct {
	Id       int    `json:"id" xorm:"not null pk autoincr comment('ID') INT(11)"`
	UserId   string `json:"user_id" xorm:"not null comment('影响的用户') VARCHAR(60)"`
	Amount   int    `json:"amount" xorm:"not null default 0 comment('金额') INT(11)"`
	Types    int    `json:"types" xorm:"not null default 0 comment('0 收益 1 提现') TINYINT(3)"`
	RecordId int    `json:"record_id" xorm:"not null default 0 comment('收益/提现 关联的数据表id') INT(11)"`
	CreateAt int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
}
