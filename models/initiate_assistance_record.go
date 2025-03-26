package models

type InitiateAssistanceRecord struct {
	Id            int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ActivityId    int    `json:"activity_id" xorm:"not null default 0 comment('活动id 关联抽签活动表') unique(uaid) INT(11)"`
	ItemId        string `json:"item_id" xorm:"not null default '' comment('抽签活动关联的物品id') index VARCHAR(128)"`
	UserId        string `json:"user_id" xorm:"not null default '' comment('发起助力的用户id') unique(uaid) VARCHAR(60)"`
	AssistanceNum int    `json:"assistance_num" xorm:"not null default 3 comment('可助力的人数 默认3') INT(8)"`
	AssistanceUri string `json:"assistance_uri" xorm:"not null default '' comment('助力页面uri') VARCHAR(512)"`
	BeginTm       int    `json:"begin_tm" xorm:"not null default 0 comment('助力开始时间') INT(11)"`
	EndTm         int    `json:"end_tm" xorm:"not null default 0 comment('助力结束时间') INT(11)"`
	Status        int    `json:"status" xorm:"not null default 1 comment('助力状态（0. 关闭 1. 正常）') index TINYINT(1)"`
	IsDelete      int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	Detail        string `json:"detail" xorm:"comment('发起助力的内容详情') MEDIUMTEXT"`
}
