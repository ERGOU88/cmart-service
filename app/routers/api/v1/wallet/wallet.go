package wallet

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

// 钱包模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	wallet := api.Group("/wallet")
	{
		// 钱包列表
		wallet.POST("/list", sign.CheckSign(), jwt.JwtAuth(), WalletList)
		// 开通钱包
		wallet.POST("/open", sign.CheckSign(), jwt.JwtAuth(), OpenWallet)
		// 杉德钱包通知
		wallet.POST("/sande/notify", WalletSandeNotify)
		// 易宝钱包通知
		wallet.POST("/yop/notify", WalletYopNotify)
		// 易宝钱包通知
		wallet.POST("/yop/reopen/notify", WalletReOpenYopNotify)
		// 钱包支付
		wallet.POST("/pay", sign.CheckSign(), jwt.JwtAuth(), WalletPay)
		//汇付钱包通知
		wallet.POST("/hf/notify", WalletHuiFuNotify)
	}
}
