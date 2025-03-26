package promotion

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
)

// 推广模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	promotion := api.Group("/promotion")
	promotion.Use(sign.CheckSign())
	{
		// 用户收益详情
		promotion.POST("/user/profit", jwt.JwtAuth(), UserProfit)
		// 用户拉新详情
		promotion.POST("/user/invite", jwt.JwtAuth(), UserInvite)
	}
}
