package models

type NftConsignmentPartition struct {
	Id            int    `json:"id" xorm:"not null pk autoincr INT(11)"`
	PartitionName string `json:"partition_name" xorm:"not null comment('分区名称') unique VARCHAR(100)"`
	Sort          int    `json:"sort" xorm:"not null default 0 comment('排序') INT(11)"`
	Status        int    `json:"status" xorm:"not null default 0 comment('状态(0展示，1隐藏)') TINYINT(1)"`
	CreateAt      int    `json:"create_at" xorm:"not null comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null comment('更新时间') INT(11)"`
}
