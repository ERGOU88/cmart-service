package consts

const (
	SERVICE_NAME = "FPV"
)

const (
	// 1 账户登陆/注册 2 验证旧手机 3 更换手机绑定 4 注销账号 5 预约藏品 6 购买藏品 7 赠送藏品 8 空投藏品 9 优先购中签 10 绑定银行卡 11 代理提现
	ACCOUNT_LOGIN_OR_REG_TYPE      = "1"
	ACCOUNT_VERIFY_OLD_MOBILE_NUM  = "2"
	ACCOUNT_CHANGE_MOBILE_NUM_TYPE = "3"
	ACCOUNT_CANCEL_TYPE            = "4"
	COLLECTION_APPOINTMENT_TYPE    = "5"
	COLLECTION_PURCHASED_TYPE      = "6"
	COLLECTION_TRANSFER_TYPE       = "7"
	COLLECTION_PARADROP_TYPE       = "8"
	ADVANCE_PURCHASE_WIN_LOTTERY   = "9"
	BIND_BANK_ACCOUNT_TYPE         = "10"
	PROXY_WITHDRAWAL_TYPE          = "11"
)

const (
	// 账号登陆/注册 短信模版
	ACCOUNT_MODE = "本次验证码为:%s(有效期为5分钟),如非您本人操作,请忽略此条信息!"
)

const (
	// 每个用户24小时内 最多发送十条短信验证码 todo:方便测试
	SMS_INTERVAL_NUM = 20
)

// 0 未注销 1 注销中 2 已注销
const (
	NOT_LOGGED_OUT     = 0
	LOGGING_OFF        = 1
	ALREADY_LOGGED_OUT = 2
)

// 注销账号 有60天冷静期
const (
	LOGGED_OUT_TM = 60 * 24 * 60 * 60
)

const (
	APPOINTMENT_COLLECTION_MSG = "您已成功预约《%s》, 将于%s正式发售, 请及时关注哦~"
	PURCHASED_COLLECTION_MSG   = "恭喜您，您已成功购买《%s》，Animeta，发现您热爱的动漫藏品。"
	PURCHASED_BLIND_BOX_MSG    = "恭喜您，您已成功购买盲盒《%s》，Animeta，发现您热爱的动漫藏品。"
	// 用户间转赠/系统赠送/空投藏品 消息
	TRANSFER_COLLECTION_MSG = "恭喜您，您成功收到%s%s的《%s》~"
	// 优先购中签消息
	ADVANCE_PURCHASE_WIN_LOTTERY_MSG = "恭喜您中签《%s》优先购资格，请在%s前完成付款，超时未支付，优先购买资格将被释放。Animeta，发现您热爱的动漫藏品。"
	// 空投转赠券/电子券
	AIR_DROP_COUPON_MSG = "恭喜您，您成功收到Animeta空投的卡券《%s》～"

	DISPLACE_MSG = "恭喜您，获得置换的《%s》～"
	// 抽中券
	LOTTERY_COUPON_MSG = "恭喜您抽中《%s》～"
	// 合成藏品
	SYNTHESIS_COLLECTION_MSG = "恭喜您，成功合成《%s》，Animeta，发现您热爱的动漫藏品。"

	BLINDBOX_COLLECTION_MSG = "恭喜您，成功开启盲盒~ 获得《%s》，Animeta，发现您热爱的动漫藏品。"
)
