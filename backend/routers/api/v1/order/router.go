package order

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"

	//"cmart-service/server/middleware/jwt"
)

// 订单模块
func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	order := api.Group("/order")
	order.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 订单列表
		order.GET("/list", OrderList)
		// 订单回调 [掉单时 人工操作]
		order.POST("/callback", OrderCallback)
		// 设置订单为已退款状态
		order.POST("/refund/status", SetRefundStatus)

		//流水列表
		//order.GET("/water/list", WaterOrderList)
	}
}
