package models

type DisplaceResultRecord struct {
	Id                int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ResultId          int    `json:"result_id" xorm:"not null default 0 comment('置换结果配置id') index INT(11)"`
	ResultImg         string `json:"result_img" xorm:"not null default '' comment('置换结果图') VARCHAR(512)"`
	UserId            string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	ResultName        string `json:"result_name" xorm:"not null default '' comment('置换结果名称 例： 置换成功') VARCHAR(128)"`
	ResultType        int    `json:"result_type" xorm:"not null default 0 comment('置换结果类型  0 置换成功') TINYINT(2)"`
	RelateId          string `json:"relate_id" xorm:"not null default '0' comment('关联置换的藏品itemid/抽奖券批次id/抽签券批次id') VARCHAR(60)"`
	RelateType        int    `json:"relate_type" xorm:"not null default 0 comment('关联类型 0 藏品 1 抽奖券 2 抽签券') TINYINT(2)"`
	DestructionIds    string `json:"destruction_ids" xorm:"not null default '' comment('关联需销毁藏品的id 铸造表id（多个)') VARCHAR(1024)"`
	EntityId          string `json:"entity_id" xorm:"not null default '' comment('关联藏品铸造表id/抽奖券实体id/抽签券实体id') VARCHAR(256)"`
	Status            int    `json:"status" xorm:"not null default 0 comment('状态（0. 待发放 1. 已发放）') index TINYINT(1)"`
	IsDelete          int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	Extra             string `json:"extra" xorm:"comment('拓展字段 可记录相关信息') MEDIUMTEXT"`
	CreateAt          int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt          int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	HasSuccess        int    `json:"has_success" xorm:"not null default 0 comment('是否置换成功 0 默认成功') TINYINT(1)"`
	DisplaceName      string `json:"displace_name" xorm:"not null default '' comment('置换的藏品名称/抽奖券名称') VARCHAR(128)"`
	AvailableQuantity int    `json:"available_quantity" xorm:"not null default 0 comment('置换可得藏品/抽奖券/抽签券数量') INT(8)"`
}
