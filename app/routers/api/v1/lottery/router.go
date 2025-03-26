package lottery

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

// 抽奖模块
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	lottery := api.Group("/lottery")
	lottery.Use(sign.CheckSign())
	{
		// 抽奖流程
		lottery.POST("/process", jwt.JwtAuth(), LotteryProcess)
		// 获取用户剩余抽奖券数量
		lottery.POST("/remain", jwt.JwtAuth(), LotteryRemainTimes)
		// 用户抽奖记录
		lottery.POST("/record", jwt.JwtAuth(), LotteryUserRecord)
	}
}
