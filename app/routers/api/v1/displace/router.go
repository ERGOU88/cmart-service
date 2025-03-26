package displace

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	displace := api.Group("/displace")
	displace.Use(sign.CheckSign())
	{
		// 用户置换
		displace.POST("/process", jwt.JwtAuth(), DisplaceProcess)
		// 置换活动列表
		displace.POST("/activity/list", ActivityList)
		// 置换活动详情
		displace.POST("/activity/detail", jwt.JwtAuth(), ActivityDetail)
		// 获取填充材料
		displace.POST("/auto/param", jwt.JwtAuth(), GetAutoDisplaceParams)
	}
}
