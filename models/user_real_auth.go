package models

type UserRealAuth struct {
	Id       int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	RealName string `json:"real_name" xorm:"not null comment('用户真实姓名') VARCHAR(60)"`
	UserId   string `json:"user_id" xorm:"not null comment('用户id') unique VARCHAR(60)"`
	IdCard   string `json:"id_card" xorm:"not null comment('身份证号') VARCHAR(60)"`
	Province string `json:"province" xorm:"not null default '' comment('省份') VARCHAR(60)"`
	City     string `json:"city" xorm:"not null default '' comment('城市') VARCHAR(60)"`
	District string `json:"district" xorm:"not null default '' comment('县') VARCHAR(60)"`
	Area     string `json:"area" xorm:"not null default '' comment('完整地址') VARCHAR(128)"`
	Sex      string `json:"sex" xorm:"not null default '' comment('性别') VARCHAR(10)"`
	Birthday string `json:"birthday" xorm:"not null default '' comment('出生日期') VARCHAR(128)"`
	Status   int    `json:"status" xorm:"not null default 0 comment('0 有效 1 作废') TINYINT(1)"`
	CreateAt int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
}
