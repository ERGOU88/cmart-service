package bank

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
)

// 银卡模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	bank := api.Group("/bank")
	
	bank.Use(sign.CheckSign())
	{
		// 用户绑定银行卡账户
		bank.POST("/user/bind", jwt.JwtAuth(), UserBindBankCard)
		// 获取用户绑定的银行卡账户
		bank.POST("/bind/list", jwt.JwtAuth(), UserBindBankCardList)
		// 用户提现
		bank.POST("/user/withdrawal", jwt.JwtAuth(), UserWithdrawal)
	}
}
