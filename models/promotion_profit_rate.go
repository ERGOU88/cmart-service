package models

type PromotionProfitRate struct {
	Id        int `json:"id" xorm:"not null pk autoincr comment('ID') INT(11)"`
	Rate      int `json:"rate" xorm:"not null comment('平台推广给予的分成比例 保留两位小数') INT(8)"`
	MinAmount int `json:"min_amount" xorm:"not null default 0 comment('最低提现金额') INT(8)"`
	MaxAmount int `json:"max_amount" xorm:"not null default 0 comment('最高提现金额') INT(8)"`
	CreateAt  int `json:"create_at" xorm:"comment('创建时间') INT(11)"`
	UpdateAt  int `json:"update_at" xorm:"comment('更新时间') INT(11)"`
}
