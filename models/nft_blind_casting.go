package models

type NftBlindCasting struct {
	Id           int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	BlindId      string `json:"blind_id" xorm:"not null comment('盲盒id') index VARCHAR(128)"`
	BlindNo      string `json:"blind_no" xorm:"not null comment('盲盒唯一编号') unique VARCHAR(128)"`
	BlindHash    string `json:"blind_hash" xorm:"not null comment('盲盒铸造后对应的hash') VARCHAR(512)"`
	OwnerId      string `json:"owner_id" xorm:"not null comment('盲盒所有者id') index VARCHAR(128)"`
	OwnerType    int    `json:"owner_type" xorm:"not null default 0 comment('所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户') index TINYINT(1)"`
	CreateAt     int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	ReceiveAt    int    `json:"receive_at" xorm:"not null default 0 comment('获取时间') index INT(11)"`
	OrderNum     int    `json:"order_num" xorm:"not null default 0 comment('盲盒序号') index INT(11)"`
	Status       int    `json:"status" xorm:"not null default 0 comment('状态 0 未使用 1 已使用 ') index TINYINT(1)"`
	TxHash       string `json:"tx_hash" xorm:"not null default '' comment('流转hash') VARCHAR(512)"`
	TaskId       string `json:"task_id" xorm:"not null default '' comment('任务id （唯一）') VARCHAR(256)"`
	IsDelete     int    `json:"is_delete" xorm:"not null default 0 comment('销毁状态 0 未销毁 1 待销毁 2 销毁中 3 已销毁') TINYINT(1)"`
	IsOpen       int    `json:"is_open" xorm:"not null default 0 comment('开启状态 0 未开启 1 已开启') TINYINT(1)"`
	SaleRecordId int64  `json:"sale_record_id" xorm:"default 0 comment('绑定售卖记录的ID') BIGINT(20)"`
	Price        int64  `json:"price" xorm:"comment('实际价格') BIGINT(20)"`
}
