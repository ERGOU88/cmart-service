package models

type UserBalance struct {
	Id       int64  `json:"id" xorm:"pk autoincr comment('主键') BIGINT(20)"`
	UserId   string `json:"user_id" xorm:"not null comment('用户id') unique VARCHAR(60)"`
	Balance  int64  `json:"balance" xorm:"not null default 0 comment('余额') index BIGINT(20)"`
	Total    int64  `json:"total" xorm:"not null default 0 comment('总收益') BIGINT(20)"`
	CreateAt int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
}
