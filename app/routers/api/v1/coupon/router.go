package coupon

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	coupon := api.Group("/coupon")
	coupon.Use(sign.CheckSign(), jwt.JwtAuth())
	{
		// 用户卡券列表
		coupon.POST("/user/list", UserCouponList)
	}
}
