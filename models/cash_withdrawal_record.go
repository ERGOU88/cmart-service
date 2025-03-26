package models

type CashWithdrawalRecord struct {
	Id            int    `json:"id" xorm:"not null pk autoincr comment('主键') INT(11)"`
	UserId        string `json:"user_id" xorm:"not null default '' comment('用户id/代理id') index VARCHAR(60)"`
	Amount        int    `json:"amount" xorm:"not null comment('提现金额') INT(11)"`
	BankName      string `json:"bank_name" xorm:"not null comment('银行名称 招商银行 华夏银行 ...各种银行') VARCHAR(60)"`
	CardNum       string `json:"card_num" xorm:"not null comment('银行卡号') VARCHAR(45)"`
	Open          string `json:"open" xorm:"not null default '' comment('开户人') VARCHAR(45)"`
	Status        int    `json:"status" xorm:"not null default 0 comment('状态 0 已提交 1 成功 2 失败') TINYINT(2)"`
	MobileNum     string `json:"mobile_num" xorm:"not null default '' comment('银行预留手机号码') VARCHAR(60)"`
	BankAccountId int    `json:"bank_account_id" xorm:"not null comment('对应bank_account表id') INT(11)"`
	CreateAt      int    `json:"create_at" xorm:"default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"default 0 comment('更新时间') INT(11)"`
	DateInfo      string `json:"date_info" xorm:"not null default '' comment('日期') VARCHAR(60)"`
	TaskId        int    `json:"task_id" xorm:"not null comment('提现id') INT(8)"`
	CashType      int    `json:"cash_type" xorm:"not null default 0 comment('0 用户提现 1 代理提现') TINYINT(2)"`
	CurBalance    int    `json:"cur_balance" xorm:"not null comment('当前余额') INT(11)"`
}
