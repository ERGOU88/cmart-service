package models

type SynthesisConditions struct {
	Id              int    `json:"id" xorm:"not null pk autoincr comment('主键id') INT(11)"`
	ActivityId      int    `json:"activity_id" xorm:"not null comment('关联合成活动表id') index INT(11)"`
	ItemId          string `json:"item_id" xorm:"not null default '' comment('合成所需的藏品id') VARCHAR(128)"`
	Count           int    `json:"count" xorm:"not null comment('合成所需的藏品数量') INT(11)"`
	Status          int    `json:"status" xorm:"not null default 0 comment('状态 0 正常 1 废弃') TINYINT(2)"`
	CreateAt        int    `json:"create_at" xorm:"default 0 comment('创建时间') INT(11)"`
	UpdateAt        int    `json:"update_at" xorm:"default 0 comment('更新时间') INT(11)"`
	NeedDestruction int    `json:"need_destruction" xorm:"not null default 0 comment('合成中止时 是否需要销毁 0 无需销毁 1 需要消耗') INT(4)"`
}
