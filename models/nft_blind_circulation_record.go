package models

type NftBlindCirculationRecord struct {
	Id           int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	UserId       string `json:"user_id" xorm:"not null comment('转赠/发行方用户id') index VARCHAR(60)"`
	ToUserId     string `json:"to_user_id" xorm:"not null default '' comment('被转赠方用户id') VARCHAR(60)"`
	Status       int    `json:"status" xorm:"default 0 comment('0 转赠成功 1 转赠失败') TINYINT(1)"`
	RecordType   int    `json:"record_type" xorm:"not null default 0 comment('记录类型 0 发行 1 购买(发放) 2 系统赠送 3 空投 4 用户间转赠 5 合成 6 销毁 7寄售售卖') index TINYINT(1)"`
	CreateAt     int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt     int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	TransferHash string `json:"transfer_hash" xorm:"not null default '' comment('流转hash') VARCHAR(512)"`
	CastingId    int64  `json:"casting_id" xorm:"not null comment('对应铸造结果数据id') BIGINT(20)"`
	OrderId      string `json:"order_id" xorm:"not null default '' comment('用户购买时的订单id') index VARCHAR(50)"`
	OperatorType int    `json:"operator_type" xorm:"not null default 0 comment('管理后台操作类型 0 赠送 1 空投') TINYINT(1)"`
	TaskId       string `json:"task_id" xorm:"not null default '' comment('任务id （唯一）') VARCHAR(256)"`
	BlindId      string `json:"blind_id" xorm:"not null comment('盲盒id') VARCHAR(32)"`
}
