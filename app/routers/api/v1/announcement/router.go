package announcement

import (
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

// 寄售模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	announcement := api.Group("/announcement")
	announcement.Use(sign.CheckSign())
	{
		// 公告列表
		announcement.POST("/list", announcementList)
		announcement.POST("/detail", announcementDetail)
	}
}
