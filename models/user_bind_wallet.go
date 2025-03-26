package models

type UserBindWallet struct {
	Id            int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	UserId        string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	BizUserNo     string `json:"biz_user_no" xorm:"not null default '' comment('传给三方的用户id') VARCHAR(60)"`
	OrderId       string `json:"order_id" xorm:"not null default '' comment('订单id') VARCHAR(50)"`
	OrderNo       string `json:"order_no" xorm:"not null default '' comment('传给三方的用户id') VARCHAR(50)"`
	Status        int    `json:"status" xorm:"not null default 0 comment('状态 0 开通中 1 已开通 2 禁用') TINYINT(4)"`
	Sort          int    `json:"sort" xorm:"not null default 0 comment('排序') TINYINT(4)"`
	WalletId      int    `json:"wallet_id" xorm:"not null comment('钱包id 对应wallet_detail表id') INT(10)"`
	MasterAccount string `json:"master_account" xorm:"not null default '' comment('用户云账户id') index VARCHAR(128)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	Identifier    string `json:"identifier" xorm:"comment('钱包标识') VARCHAR(255)"`
}
