package models

type SynthesisActivity struct {
	Id            int    `json:"id" xorm:"not null pk autoincr comment('主键id') INT(11)"`
	Title         string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(256)"`
	ItemId        string `json:"item_id" xorm:"not null default '' comment('可合成的藏品id') VARCHAR(128)"`
	Introduction  string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(512)"`
	Cover         string `json:"cover" xorm:"not null default '' comment('封面图') VARCHAR(256)"`
	Quota         int    `json:"quota" xorm:"not null default 0 comment('活动配额') INT(11)"`
	BeginTm       int    `json:"begin_tm" xorm:"not null default 0 comment('开始时间') INT(11)"`
	EndTm         int    `json:"end_tm" xorm:"not null default 0 comment('结束时间') INT(11)"`
	SynthesisType int    `json:"synthesis_type" xorm:"not null default 0 comment('合成类型 0 藏品') TINYINT(2)"`
	Status        int    `json:"status" xorm:"not null default 0 comment('状态 0 关闭 1 开启') index TINYINT(2)"`
	CreateAt      int    `json:"create_at" xorm:"default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"default 0 comment('更新时间') INT(11)"`
}
