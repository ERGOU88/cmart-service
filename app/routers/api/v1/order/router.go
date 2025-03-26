package order

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	order := api.Group("/order")
	order.Use(sign.CheckSign())
	{
		// 下单
		order.POST("/place", jwt.JwtAuth(), PlaceOrder)
		// 取消订单
		order.POST("/cancel", jwt.JwtAuth(), OrderCancel)
		// 订单列表
		order.POST("/list", jwt.JwtAuth(), OrderList)
		// 订单详情
		order.POST("/detail", jwt.JwtAuth(), OrderDetail)
		// 盲盒下单
		order.POST("/blindbox", jwt.JwtAuth(), PlaceBlindBox)
		// 批量下单
		order.POST("/bulk/purchase", jwt.JwtAuth(), BulkPurchase)
	}
}
