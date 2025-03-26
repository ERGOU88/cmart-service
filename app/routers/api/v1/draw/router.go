package draw

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
)

// 抽签模块
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	draw := api.Group("/draw")
	draw.Use(sign.CheckSign())
	{
		// 发起助力
		draw.POST("/initiate/assistance", jwt.JwtAuth(), InitiateAssistance)
		// 好友助力
		draw.POST("/friend/assistance/:param", jwt.JwtAuth(), FriendAssistance)
		// 助力详情
		draw.GET("/assistance/detail/:param", AssistanceDetail)
		// 抽签流程
		draw.GET("/process", DrawLotteryProcess)
	}
}

