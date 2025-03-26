package client

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/sign"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	client := api.Group("/client")
	client.Use(sign.CheckSign())
	{
		// 客户端初始化时调用
		client.GET("/init", InitInfo)
	}
}
