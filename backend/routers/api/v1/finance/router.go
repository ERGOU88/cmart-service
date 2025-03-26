package finance

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
)

// 财务模块
func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	finance := api.Group("/finance")
	finance.Use(jwt.JwtAuth())
	{
		// 收益流水
		finance.GET("/revenue/flow", RevenueFlow)
		// 提现列表
		finance.GET("/withdrawal/list", WithdrawalList)
		// 提现审批
		finance.POST("/withdrawal/approve", WithdrawalApprove)
	}
}
