package models

type ProxyProfit struct {
	Id         int    `json:"id" xorm:"not null pk autoincr comment('ID') INT(11)"`
	Account    string `json:"account" xorm:"not null comment('影响的代理用户') VARCHAR(45)"`
	Rate       string `json:"rate" xorm:"not null comment('当前状态的分成比例 收款代理和平台的比例／爷爷和儿子的比例') VARCHAR(50)"`
	Amount     int    `json:"amount" xorm:"not null comment('分入金额') INT(10)"`
	OrderId    string `json:"order_id" xorm:"not null comment('订单id') VARCHAR(128)"`
	DivideType int    `json:"divide_type" xorm:"not null comment('分成类型  1 自己  2 爸爸 3爷爷') INT(3)"`
	TeamId     string `json:"team_id" xorm:"not null default '0' comment('组id') VARCHAR(50)"`
	Status     int    `json:"status" xorm:"not null default 0 comment('状态 0 有效 1 无效') TINYINT(3)"`
	CreateAt   int    `json:"create_at" xorm:"comment('创建时间') INT(11)"`
	UpdateAt   int    `json:"update_at" xorm:"comment('更新时间') INT(11)"`
}
