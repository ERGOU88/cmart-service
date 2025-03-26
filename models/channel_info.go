package models

type ChannelInfo struct {
	Id        int    `json:"id" xorm:"not null pk autoincr INT(10)"`
	Name      string `json:"name" xorm:"not null default '' comment('渠道名称') VARCHAR(255)"`
	ChannelId string `json:"channel_id" xorm:"not null default '' comment('渠道ID') unique VARCHAR(128)"`
	Icon      string `json:"icon" xorm:"not null default '' comment('图标') VARCHAR(255)"`
	Status    int    `json:"status" xorm:"not null default 1 comment('状态 1 正常') TINYINT(2)"`
	Sort      int    `json:"sort" xorm:"not null default 0 comment('渠道排序') INT(10)"`
	CreateAt  int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt  int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
}
