package pay

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

// 支付模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	pay := api.Group("/pay")
	{
		// app支付
		pay.POST("/app/trade", sign.CheckSign(), jwt.JwtAuth(), AppPay)
		// 支付宝支付 回调通知
		pay.POST("/alipay/notify", AliPayNotify)
		// 微信支付回调通知
		pay.POST("/wechat/notify", WechatNotify)
		// jsapi支付
		pay.POST("/applet/trade", sign.CheckSign(), jwt.JwtAuth(), AppletPay)
		pay.POST("/h5/trade", sign.CheckSign(), jwt.JwtAuth(), H5Pay)
		// 苹果支付校验 todo: 异步消费
		pay.POST("/apple/check", sign.CheckSign(), jwt.JwtAuth(), ApplePayCheck)
		// 易联异步回调
		pay.POST("/epay/notify", EPayNotify)
		// 易联同步回调
		pay.POST("/epay/sync/notify", jwt.JwtAuth(), EPaySyncNotify)
		// 支付通道
		pay.POST("/channel", PayChannel)
		// 杉德支付回调通知
		pay.POST("/sand/notify", SandPayNotify)
		// 杉德寄售付款回调通知
		pay.POST("/sand/consignment/notify", SandConsignmentNotify)
		// 杉德支付宝支付回调
		pay.POST("/sand/alipay/notify", SandAliPayNotify)
		// 易宝支付回调通知
		pay.POST("/yop/pay/notify", YopPayNotify)
		// 易宝清算回调通知
		pay.POST("/yop/cs/notify", YopCSPayNotify)
		// 汇付支付回调地址
		pay.POST("/hf/pay/notify", HuiFuPayNotify)

	}
}
