package synthesis

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

// 合成模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	synthesis := api.Group("/synthesis")
	synthesis.Use(sign.CheckSign())
	{
		// 合成流程
		synthesis.POST("/process", jwt.JwtAuth(), SynthesisProcess)
		// 合成活动列表
		synthesis.POST("/activity/list", ActivityList)
		// 合成活动详情
		synthesis.POST("/activity/detail", jwt.JwtAuth(), ActivityDetail)
		// 自动合成
		synthesis.POST("/auto/process", jwt.JwtAuth(), AutoSynthesisProcess)
	}
}
