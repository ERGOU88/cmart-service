package information

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/sign"
)

// 福利资讯模块
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	information := api.Group("/information")
	information.Use(sign.CheckSign())
	{
		// 福利资讯列表
		information.POST("/list", InformationList)
		// 福利详情
		information.POST("/detail", InformationDetail)
	}
}


