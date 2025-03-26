package models

type NftCoupon struct {
	Id              int64  `json:"id" xorm:"pk autoincr comment('券ID') BIGINT(20)"`
	BatchId         int64  `json:"batch_id" xorm:"not null comment('批次ID 关联nft_coupon主键id') index BIGINT(20)"`
	BatchName       string `json:"batch_name" xorm:"not null default '' comment('批次名称') VARCHAR(50)"`
	CouponName      string `json:"coupon_name" xorm:"not null comment('转赠券/电子券标题') VARCHAR(64)"`
	CouponCode      string `json:"coupon_code" xorm:"not null default '' comment('券码') VARCHAR(256)"`
	CouponReduction int    `json:"coupon_reduction" xorm:"not null default 0 comment('券减免转赠时长/金额') INT(11)"`
	Icon            string `json:"icon" xorm:"not null default '' comment('券icon') VARCHAR(256)"`
	CouponType      int    `json:"coupon_type" xorm:"not null default 0 comment('0 转赠券 1 电子券 2 抽奖券 3 抽签券') index TINYINT(2)"`
	UserId          string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	ReceivedTm      int    `json:"received_tm" xorm:"not null default 0 comment('领取时间') INT(11)"`
	ValidStartTm    int    `json:"valid_start_tm" xorm:"not null default 0 comment('使用开始时间 0 表示没有限制') INT(11)"`
	CirculationId   int64  `json:"circulation_id" xorm:"not null default 0 comment('藏品流转记录id 关联nft_circulation_record表') index BIGINT(20)"`
	CastingId       int64  `json:"casting_id" xorm:"not null default 0 comment('铸造的藏品id') index BIGINT(20)"`
	ValidEndTm      int    `json:"valid_end_tm" xorm:"not null default 0 comment('使用结束时间 0 表示没有限制') INT(11)"`
	UsedTm          int    `json:"used_tm" xorm:"not null default 0 comment('使用时间') INT(11)"`
	Status          int    `json:"status" xorm:"not null default 0 comment('0-未使用、1-已使用、2-已过期、3-冻结 、4-已强制失效') index INT(1)"`
	CreateAt        int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt        int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	IsMutex         int    `json:"is_mutex" xorm:"not null default 0 comment('是否互斥 0 false 可以叠加使用 1 互斥 不可叠加使用') TINYINT(1)"`
	IsPermanentUse  int    `json:"is_permanent_use" xorm:"not null default 0 comment('是否可以永久使用 0 则为单次消耗 1 为永久使用') TINYINT(4)"`
}
