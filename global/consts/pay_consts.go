package consts

const (
	TradeSuccess  = "TRADE_SUCCESS"
	TradeClosed   = "TRADE_CLOSED"
	TradeFinished = "TRADE_FINISHED"
	WaitBuyerPay  = "WAIT_BUYER_PAY"
)

// 1 支付回调
// 2 退款回调
// 3 退款申请
// 4 取消订单
const (
	PAY_NOTIFY    = 1
	REFUND_NOTIFY = 2
	APPLY_REFUND  = 3
	CANCEL_ORDER  = 4
)

const (
	// 可支付时长 3分钟
	PAYMENT_DURATION = 3 * 60
)

// 0 待支付
// 1 订单超时/未支付
// 2 已支付
// 3 苹果已完成票据上传 等待校验
// 4 已退款
const (
	ORDER_TYPE_WAIT = iota
	ORDER_TYPE_UNPAID
	ORDER_TYPE_PAID
	ORDER_TYPE_COMPLETED
	ORDER_TYPE_REFUND
)

//'分账状态 0未开始分账 1结算成功 2发起分账 3分账处理中  4分账成功'

const (
	DIVIDE_UKNOWN = iota
	DIVIDE_SETTLE_SUCCESS
	DIVIDE_INIT
	DIVIDE_PROCESS
	DIVIDE_SUCCESS
)

// 1001表示android
// 1002表示ios
// 1003表示小程序
// 1004表示h5
const (
	PLT_TYPE_ANDROID = 1001
	PLT_TYPE_IOS     = 1002
	PLT_TYPE_APPLET  = 1003
	PLT_TYPE_H5      = 1004
)

// 支付方式  支付宝 1 alipay 2 微信 weixin 3 苹果内购 apple 7 易联支付 10 杉德支付宝
const (
	ALIPAY_ID = 1
	WECHAT_ID = 2
	APPLE_ID  = 3

	EPAY_ID         = 7
	SANDE_ALIPAY_ID = 10

	ALIPAY         = "alipay"
	WECHAT         = "weixin"
	EPAY           = "epay"
	SANDE_ALIPAY   = "sande_alipay"
	SANDE_H5_QUICK = "sande_h5_quick"
	YOP_PAY        = "yop_pay"
	HUIFU_PAY      = "huifu"
)

// 苹果支付费率 30% 为保留两位小数 扩大1w倍 0.3 = 3000
const (
	APPLE_FEE_RATE = 3000
)
