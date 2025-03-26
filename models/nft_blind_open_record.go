package models

type NftBlindOpenRecord struct {
	Id            int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	BlindId       string `json:"blind_id" xorm:"not null default '0' comment('盲盒id') VARCHAR(32)"`
	BlindNo       string `json:"blind_no" xorm:"not null default '' comment('盲盒唯一编号') VARCHAR(512)"`
	UserId        string `json:"user_id" xorm:"not null default '' comment('盲盒开启者用户id') index VARCHAR(60)"`
	PrizeType     int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型(1藏品，2奖券)') index TINYINT(1)"`
	PrizeId       string `json:"prize_id" xorm:"not null default '' comment('奖品id') VARCHAR(128)"`
	PrizeName     string `json:"prize_name" xorm:"not null default '' comment('奖品名称') VARCHAR(128)"`
	PrizeImg      string `json:"prize_img" xorm:"not null default '' comment('奖品主图') VARCHAR(256)"`
	EntityId      int    `json:"entity_id" xorm:"not null default 0 comment('关联奖品铸造表id（如盲盒铸造）') INT(11)"`
	Status        int    `json:"status" xorm:"not null default 0 comment('状态（0. 未开启 1. 已开启）') index TINYINT(1)"`
	IsDelete      int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	HasSuccess    int    `json:"has_success" xorm:"not null default 0 comment('是否开启成功 0 失败 1 成功') TINYINT(1)"`
	Extra         string `json:"extra" xorm:"comment('拓展字段 可记录相关信息') MEDIUMTEXT"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	BlindEntityId int    `json:"blind_entity_id" xorm:"comment('关联盲盒铸造id') INT(11)"`
}
