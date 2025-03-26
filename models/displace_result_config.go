package models

type DisplaceResultConfig struct {
	Id                int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ActivityId        int    `json:"activity_id" xorm:"not null comment('关联活动id') index INT(11)"`
	ResultImg         string `json:"result_img" xorm:"not null default '' comment('置换结果图') VARCHAR(512)"`
	ResultType        int    `json:"result_type" xorm:"not null default 0 comment('结果类型  0 置换成功') TINYINT(2)"`
	RelateId          string `json:"relate_id" xorm:"not null default '0' comment('关联藏品id/抽奖券id/抽签券id') VARCHAR(60)"`
	RelateType        int    `json:"relate_type" xorm:"not null default 0 comment('关联类型 0 藏品 1 抽奖券 2 抽签券') TINYINT(2)"`
	ResultName        string `json:"result_name" xorm:"not null default '' comment('名称') VARCHAR(128)"`
	Count             int    `json:"count" xorm:"not null default 0 comment('置换数量限制') INT(10)"`
	AvailableQuantity int    `json:"available_quantity" xorm:"not null comment('置换可得藏品/抽奖券/抽签券数量') INT(8)"`
	Status            int    `json:"status" xorm:"not null default 1 comment('状态 0. 无效 1. 正常') index TINYINT(1)"`
	CreateAt          int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt          int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	Title             string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(128)"`
}
