package models

type NftBlindBoxPrize struct {
	Id           int    `json:"id" xorm:"not null pk autoincr comment('主键id') INT(11)"`
	BlindId      string `json:"blind_id" xorm:"not null comment('关联盲盒id') index VARCHAR(32)"`
	PrizeType    int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型(0藏品，1奖券)') TINYINT(1)"`
	PrizeId      string `json:"prize_id" xorm:"not null default '' comment('奖品id') VARCHAR(128)"`
	OpeningImg   string `json:"opening_img" xorm:"not null default '' comment('开启结果图') VARCHAR(512)"`
	OpeningTitle string `json:"opening_title" xorm:"not null default '' comment('开启文案') VARCHAR(128)"`
	Count        int    `json:"count" xorm:"not null comment('奖品数量') INT(11)"`
	Rate         int    `json:"rate" xorm:"not null comment('中奖比例') INT(11)"`
	MinNum       int    `json:"min_num" xorm:"not null comment('区间最小数') INT(11)"`
	MaxNum       int    `json:"max_num" xorm:"not null comment('区间最大数') INT(11)"`
	Status       int    `json:"status" xorm:"not null default 0 comment('状态 0 正常 1 废弃') TINYINT(2)"`
	Extend       string `json:"extend" xorm:"not null default '' comment('扩展字段') VARCHAR(255)"`
	CreateAt     int    `json:"create_at" xorm:"default 0 comment('创建时间') INT(11)"`
	UpdateAt     int    `json:"update_at" xorm:"default 0 comment('更新时间') INT(11)"`
	PrizeLevel   int    `json:"prize_level" xorm:"not null default 100 comment('奖品等级 100表示未中奖') INT(10)"`
	IsProtect    int    `json:"is_protect" xorm:"not null default 0 comment('保底奖品(0保底奖品，1保底奖品)') TINYINT(4)"`
	PrizeName    string `json:"prize_name" xorm:"not null comment('奖品名称') VARCHAR(100)"`
	PrizeImage   string `json:"prize_image" xorm:"not null comment('奖品主图') VARCHAR(100)"`
}
