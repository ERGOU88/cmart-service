package models

type WinningResult struct {
	Id                int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	PrizeId           int    `json:"prize_id" xorm:"not null default 0 comment('奖品配置id') INT(11)"`
	PrizeImg          string `json:"prize_img" xorm:"not null default '' comment('奖品图') VARCHAR(512)"`
	UserId            string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	PrizeName         string `json:"prize_name" xorm:"not null default '' comment('奖品名称') VARCHAR(128)"`
	PrizeType         int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型 0 藏品 1 转赠券 2 实物类') TINYINT(2)"`
	RelateId          string `json:"relate_id" xorm:"not null default '0' comment('关联藏品/转赠券id') VARCHAR(60)"`
	EntityId          string `json:"entity_id" xorm:"not null default '' comment('关联藏品铸造表id/抽奖券实体id/抽签券实体id') VARCHAR(256)"`
	Status            int    `json:"status" xorm:"not null default 0 comment('状态（0. 待兑奖 1. 已兑奖）') index TINYINT(1)"`
	IsDelete          int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	Extra             string `json:"extra" xorm:"comment('拓展字段 可记录相关信息') MEDIUMTEXT"`
	CreateAt          int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt          int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	HasWin            int    `json:"has_win" xorm:"not null default 0 comment('是否中奖 0 未中奖 1 中奖') TINYINT(1)"`
	PrizeLevel        int    `json:"prize_level" xorm:"not null default 0 comment('奖品等级 0 表示未中奖') INT(10)"`
	LotteryType       int    `json:"lottery_type" xorm:"not null default 0 comment('所属类型 0 抽奖 1 抽签') TINYINT(1)"`
	AvailableQuantity int    `json:"available_quantity" xorm:"not null default 1 comment('奖品可得藏品/抽奖券/抽签券数量') INT(8)"`
}
