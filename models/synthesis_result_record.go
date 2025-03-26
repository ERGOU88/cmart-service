package models

type SynthesisResultRecord struct {
	Id             int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ResultId       int    `json:"result_id" xorm:"not null default 0 comment('合成结果配置id') INT(11)"`
	ResultImg      string `json:"result_img" xorm:"not null default '' comment('合成结果图') VARCHAR(512)"`
	UserId         string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	ResultName     string `json:"result_name" xorm:"not null default '' comment('合成结果名称') VARCHAR(128)"`
	ResultType     int    `json:"result_type" xorm:"not null default 0 comment('合成结果类型  0 合成失败 1 合成中止(不销毁合成材料) 2 合成成功 3 合成变异') index TINYINT(2)"`
	RelateId       string `json:"relate_id" xorm:"not null default '0' comment('关联合成藏品的itemid') VARCHAR(60)"`
	DestructionIds string `json:"destruction_ids" xorm:"not null default '' comment('关联需销毁藏品的id 铸造表id（多个)') VARCHAR(1024)"`
	EntityId       int    `json:"entity_id" xorm:"not null default 0 comment('关联藏品铸造表id') INT(11)"`
	Status         int    `json:"status" xorm:"not null default 0 comment('状态（0. 待发放 1. 已发放）') index TINYINT(1)"`
	IsDelete       int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	Extra          string `json:"extra" xorm:"comment('拓展字段 可记录相关信息') MEDIUMTEXT"`
	CreateAt       int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt       int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	HasSuccess     int    `json:"has_success" xorm:"not null default 0 comment('是否合成成功 0 失败 1 成功') TINYINT(1)"`
	SynthesisName  string `json:"synthesis_name" xorm:"not null default '' comment('合成的藏品名称') VARCHAR(128)"`
}
