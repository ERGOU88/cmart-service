package models

type NftLevelConfig struct {
	Id        int    `json:"id" xorm:"not null pk autoincr comment('主键id') INT(11)"`
	LevelNum  int    `json:"level_num" xorm:"not null comment('等级数 数字越大 级别越高') unique(level_info) INT(4)"`
	IconUrl   string `json:"icon_url" xorm:"not null default '' comment('等级icon url') VARCHAR(256)"`
	LevelType int    `json:"level_type" xorm:"not null default 0 comment('0 藏品 1 盲盒') unique(level_info) TINYINT(2)"`
	LevelName string `json:"level_name" xorm:"not null comment('等级名称') VARCHAR(60)"`
	Status    int    `json:"status" xorm:"not null default 0 comment('0 可用 1 不可用') TINYINT(2)"`
	CreateAt  int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt  int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
}
