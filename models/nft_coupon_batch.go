package models

type NftCouponBatch struct {
	Id              int64  `json:"id" xorm:"pk autoincr comment('批次ID') BIGINT(20)"`
	BatchName       string `json:"batch_name" xorm:"not null default '' comment('批次名称') VARCHAR(50)"`
	CouponName      string `json:"coupon_name" xorm:"not null comment('转赠券/电子券标题') VARCHAR(64)"`
	Icon            string `json:"icon" xorm:"not null default '' comment('图片') VARCHAR(256)"`
	CouponType      int    `json:"coupon_type" xorm:"not null default 0 comment('0 转赠券 1 电子券') index TINYINT(2)"`
	CouponReduction int    `json:"coupon_reduction" xorm:"not null default 0 comment('券减免转赠时长/金额') INT(11)"`
	Quota           int    `json:"quota" xorm:"not null default 0 comment('配额：发券数量') INT(10)"`
	TakeCount       int    `json:"take_count" xorm:"not null default 0 comment('已领取的券数量') index INT(10)"`
	UsedCount       int    `json:"used_count" xorm:"not null default 0 comment('已使用的券数量') index INT(10)"`
	StartTime       int    `json:"start_time" xorm:"not null default 0 comment('发放开始时间') INT(11)"`
	EndTime         int    `json:"end_time" xorm:"not null default 0 comment('发放结束时间 0表示没有限制') INT(11)"`
	ValidType       int    `json:"valid_type" xorm:"not null default 1 comment('时效:0表示没有限制 1相对时效（领取后N天有效） 2绝对时效（领取后XXX-XXX时间段有效）') TINYINT(1)"`
	ValidStartTm    int    `json:"valid_start_tm" xorm:"not null default 0 comment('使用开始时间 0 表示没有限制') INT(11)"`
	ValidEndTm      int    `json:"valid_end_tm" xorm:"not null default 0 comment('使用结束时间 0 表示没有限制') INT(11)"`
	ValidDuration   int    `json:"valid_duration" xorm:"not null default 0 comment('自领取之日起有效时长 0 表示没有限制') INT(11)"`
	Status          int    `json:"status" xorm:"not null default 1 comment('0 生成中 1 生效 2强制失效（之前已领取的自动作废）') index INT(1)"`
	CreateAt        int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt        int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	IsMutex         int    `json:"is_mutex" xorm:"not null default 0 comment('是否互斥 0 false 可以叠加使用 1 互斥 不可叠加使用') TINYINT(1)"`
	IsPermanentUse  int    `json:"is_permanent_use" xorm:"not null default 0 comment('是否可以永久使用 0 则为单次消耗 1 为永久使用') TINYINT(4)"`
}
