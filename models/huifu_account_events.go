package models

type HuifuAccountEvents struct {
	Id        int64  `json:"id" xorm:"pk autoincr comment('主键') BIGINT(20)"`
	UserId    string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	Event     string `json:"event" xorm:"comment('事件内容（json字符串）') MEDIUMTEXT"`
	CreateAt  int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	EventType string `json:"event_type" xorm:"not null default '' comment('EGISTER_ACCOUNT 注册开户 BIND_BANK_CARD 绑定银行卡 SET_PASSWORD 设置密码 CHANGE_PASSWORD 修改密码 SIGN_PROTOCOL 协议签约 FILE_UPLOAD 附件上传 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约 RESETING_USER_PHONE_NUMBER 重置会员手机号 QUICK_BIND_REGISTER_ACCOUNT 快捷绑卡开户 CLOSE_ACCOUNT 销户 FACE_VERIFICATION 人脸验证 WALLET_PAY_NOTIFY 支付回调') VARCHAR(128)"`
}
