package models

type LockOrder struct {
	Id                int64  `json:"id" xorm:"pk autoincr BIGINT(20)"`
	ItemId            string `json:"item_id" xorm:"not null comment('藏品编号') VARCHAR(32)"`
	LockQuantity      int    `json:"lock_quantity" xorm:"not null comment('锁单数量') INT(11)"`
	Status            int    `json:"status" xorm:"not null default 0 comment('状态(0进行中，1锁单完成，2已取消，3释放完成)') index INT(11)"`
	CompletedQuantity int    `json:"completed_quantity" xorm:"not null default 0 comment('已完成数量') INT(11)"`
	ReleaseQuantity   int    `json:"release_quantity" xorm:"not null default 0 comment('已释放数量') INT(11)"`
	CreateAt          int64  `json:"create_at" xorm:"not null comment('创建时间') BIGINT(20)"`
	UpdateAt          int64  `json:"update_at" xorm:"not null comment('更新时间') BIGINT(20)"`
}
