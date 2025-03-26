package models

type PromotionProfitRecord struct {
	Id              int    `json:"id" xorm:"not null pk autoincr comment('ID') INT(11)"`
	Rate            int    `json:"rate" xorm:"not null comment('当前平台推广给予的分成比例 保留两位小数  扩大1w倍') INT(8)"`
	ProfitType      int    `json:"profit_type" xorm:"not null default 0 comment('分润类型 0 全民分润 1 代理分润') TINYINT(2)"`
	Profit          int64  `json:"profit" xorm:"not null default 0 comment('获得的利润 扩大100w倍') BIGINT(20)"`
	OrderId         string `json:"order_id" xorm:"not null default '' comment('订单id') VARCHAR(50)"`
	PayAmount       int    `json:"pay_amount" xorm:"not null default 0 comment('订单金额（分）') INT(10)"`
	OrderUserId     string `json:"order_user_id" xorm:"not null comment('订单的用户id') VARCHAR(60)"`
	UserId          string `json:"user_id" xorm:"not null comment('分润的用户id/代理id') VARCHAR(60)"`
	CreateAt        int    `json:"create_at" xorm:"comment('创建时间') INT(11)"`
	UpdateAt        int    `json:"update_at" xorm:"comment('更新时间') INT(11)"`
	DivideType      int    `json:"divide_type" xorm:"not null default 0 comment('分成类型  0 自己 1 爸爸 2 爷爷') INT(3)"`
	DateInfo        string `json:"date_info" xorm:"not null default '' comment('日期') VARCHAR(60)"`
	DivisibleAmount int64  `json:"divisible_amount" xorm:"not null default 0 comment('实际可分润的金额(净销售额)') BIGINT(20)"`
	ChannelType     int    `json:"channel_type" xorm:"not null default 0 comment('下单通道') INT(8)"`
	ChannelRate     int    `json:"channel_rate" xorm:"not null default 0 comment('通道费率') INT(8)"`
}
