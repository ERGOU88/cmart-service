package models

type UserInviteRecord struct {
	Id         int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	InviterId  string `json:"inviter_id" xorm:"not null default '' comment('邀请人id') index VARCHAR(60)"`
	InviteeId  string `json:"invitee_id" xorm:"not null default '' comment('被邀请人id') unique VARCHAR(60)"`
	InviteCode string `json:"invite_code" xorm:"not null default '' comment('邀请码') VARCHAR(60)"`
	DateInfo   string `json:"date_info" xorm:"not null default '' comment('日期') VARCHAR(60)"`
	Status     int    `json:"status" xorm:"not null default 1 comment('状态（0. 无效 1. 正常）') TINYINT(1)"`
	CreateAt   int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt   int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	InviteType int    `json:"invite_type" xorm:"not null default 0 comment('0 用户拉新  1 代理拉新') TINYINT(2)"`
}
