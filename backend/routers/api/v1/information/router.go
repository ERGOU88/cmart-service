package information

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
)

// 福利资讯模块
func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	information := api.Group("/information")
	information.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 福利资讯列表
		information.GET("/list", InformationList)
		// 添加福利资讯
		information.POST("/add", AddInformation)
		// 更新福利资讯
		information.POST("/update", UpdateInformation)
	}
}
