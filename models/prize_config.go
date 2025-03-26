package models

type PrizeConfig struct {
	Id                int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	PrizeImg          string `json:"prize_img" xorm:"not null default '' comment('奖品图') VARCHAR(512)"`
	Price             int    `json:"price" xorm:"not null default 0 comment('单价（分）') INT(11)"`
	PrizeType         int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型 -1 表示无奖励 未中奖 0 藏品 1 转赠券 2 实物类 3 抽奖券') TINYINT(2)"`
	RelateId          string `json:"relate_id" xorm:"not null default '0' comment('关联藏品/转赠券id') VARCHAR(60)"`
	PrizeName         string `json:"prize_name" xorm:"not null default '' comment('奖品名称') VARCHAR(128)"`
	MinNum            int    `json:"min_num" xorm:"not null comment('区间最小数') INT(8)"`
	MaxNum            int    `json:"max_num" xorm:"not null comment('区间最大数') INT(8)"`
	Count             int    `json:"count" xorm:"not null default 0 comment('数量限制 0表示无限制') INT(10)"`
	Rate              int    `json:"rate" xorm:"not null default 0 comment('中奖概率 例如50% 则值为 5000') INT(8)"`
	Status            int    `json:"status" xorm:"not null default 1 comment('状态 0. 无效 1. 正常') index TINYINT(1)"`
	CreateAt          int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt          int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	Title             string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(128)"`
	PrizeLevel        int    `json:"prize_level" xorm:"not null default 100 comment('奖品等级 100表示未中奖') INT(10)"`
	LotteryType       int    `json:"lottery_type" xorm:"not null default 0 comment('奖品所属类型 0 抽奖 1 抽签') TINYINT(1)"`
	AvailableQuantity int    `json:"available_quantity" xorm:"not null default 1 comment('奖品可得藏品/抽奖券/抽签券数量') INT(8)"`
}
