package activity

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
)

// 活动模块
func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	activity := api.Group("/activity")
	activity.Use(jwt.JwtAuth())
	{
		// 获取活动列表
		activity.GET("/list", ActivityList)
		// 活动中签用户列表
		activity.GET("/win/users", ActivityWinLotteryUsers)
	}
}
