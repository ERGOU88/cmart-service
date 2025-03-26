package models

type FriendAssistanceRecord struct {
	Id           int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ActivityId   int    `json:"activity_id" xorm:"not null default 0 comment('活动id 关联抽签活动表') index(uaid) INT(11)"`
	AssistanceId int    `json:"assistance_id" xorm:"not null default 0 comment('发起助力id 关联 发起助力记录表') index(uaid) INT(11)"`
	ItemId       string `json:"item_id" xorm:"not null default '' comment('抽签活动关联的物品id') index VARCHAR(128)"`
	UserId       string `json:"user_id" xorm:"not null default '' comment('发起助力的用户id') index(uaid) VARCHAR(60)"`
	AssistUserId string `json:"assist_user_id" xorm:"not null default '' comment('助力的用户id') index(uaid) VARCHAR(60)"`
	BeginTm      int    `json:"begin_tm" xorm:"not null default 0 comment('助力开始时间') INT(11)"`
	EndTm        int    `json:"end_tm" xorm:"not null default 0 comment('助力结束时间') INT(11)"`
	Status       int    `json:"status" xorm:"not null default 0 comment('状态（0. 有效 1. 无效）') index TINYINT(1)"`
	IsDelete     int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	CreateAt     int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt     int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
}
