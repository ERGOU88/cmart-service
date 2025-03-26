package models

type ApplePayTranscation struct {
	Id            int    `json:"id" xorm:"not null pk autoincr INT(10)"`
	OrderId       string `json:"order_id" xorm:"not null default '' comment('订单号') VARCHAR(50)"`
	UserId        string `json:"user_id" xorm:"not null default '' comment('用户id') VARCHAR(60)"`
	TransactionId string `json:"transaction_id" xorm:"not null default '' comment('交易号') unique VARCHAR(128)"`
	Transaction   string `json:"transaction" xorm:"comment('交易密文') TEXT"`
	Status        int    `json:"status" xorm:"not null default 0 comment('状态 0 未处理，1已处理') TINYINT(1)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
}
