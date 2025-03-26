package models

type LockOrderDetail struct {
	Id          int64  `json:"id" xorm:"pk autoincr BIGINT(20)"`
	LockOrderId int64  `json:"lock_order_id" xorm:"not null comment('锁单表id') index BIGINT(20)"`
	OrderId     string `json:"order_id" xorm:"not null comment('订单编号') VARCHAR(64)"`
	UserId      string `json:"user_id" xorm:"not null comment('子账号id') VARCHAR(100)"`
	UserMobile  string `json:"user_mobile" xorm:"not null comment('子账号手机号') VARCHAR(32)"`
	Status      int    `json:"status" xorm:"not null default 0 comment('状态(0已锁定，1已释放,2已取消)') INT(11)"`
	CreateAt    int64  `json:"create_at" xorm:"not null comment('锁单时间') BIGINT(20)"`
	UpdateAt    int64  `json:"update_at" xorm:"not null comment('更新时间') BIGINT(20)"`
}
