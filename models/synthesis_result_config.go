package models

type SynthesisResultConfig struct {
	Id         int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ActivityId int    `json:"activity_id" xorm:"not null comment('关联活动id') index INT(11)"`
	ResultImg  string `json:"result_img" xorm:"not null default '' comment('合成结果图') VARCHAR(512)"`
	ResultType int    `json:"result_type" xorm:"not null default 0 comment('结果类型  0 合成失败 1 合成中止(不销毁合成材料) 2 合成成功 3 合成变异') TINYINT(2)"`
	RelateId   string `json:"relate_id" xorm:"not null default '0' comment('关联藏品id') VARCHAR(60)"`
	ResultName string `json:"result_name" xorm:"not null default '' comment('名称') VARCHAR(128)"`
	MinNum     int    `json:"min_num" xorm:"not null comment('区间最小数') INT(8)"`
	MaxNum     int    `json:"max_num" xorm:"not null comment('区间最大数') INT(8)"`
	Count      int    `json:"count" xorm:"not null default 0 comment('数量限制') INT(10)"`
	Rate       int    `json:"rate" xorm:"not null default 0 comment('中奖概率 例如50% 则值为 5000') INT(8)"`
	Status     int    `json:"status" xorm:"not null default 1 comment('状态 0. 无效 1. 正常') index TINYINT(1)"`
	CreateAt   int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt   int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	Title      string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(128)"`
}
