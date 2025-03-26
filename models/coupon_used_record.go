package models

type CouponUsedRecord struct {
	Id         int64  `json:"id" xorm:"pk autoincr comment('自增id') BIGINT(20)"`
	CouponName string `json:"coupon_name" xorm:"not null comment('电子券名称') VARCHAR(64)"`
	CouponCode string `json:"coupon_code" xorm:"not null default '' comment('券码') VARCHAR(256)"`
	CouponType int    `json:"coupon_type" xorm:"not null default 1 comment('1 电子券') TINYINT(2)"`
	UserId     string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	CastingId  int64  `json:"casting_id" xorm:"not null default 0 comment('铸造的藏品id') unique BIGINT(20)"`
	UsedTm     int    `json:"used_tm" xorm:"not null default 0 comment('使用时间') INT(11)"`
	CreateAt   int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt   int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
}
