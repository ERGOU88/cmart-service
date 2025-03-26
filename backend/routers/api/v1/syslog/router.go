package syslog

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	syslog := api.Group("/syslog")
	syslog.Use(jwt.JwtAuth())
	{
		// 操作日志列表
		syslog.GET("/operation/list", OperationList)
	}
}
