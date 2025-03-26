package sale

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

// 寄售模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	sale := api.Group("/sale")
	sale.Use(sign.CheckSign())
	{
		// 二级寄售列表
		sale.POST("/list", jwt.JwtAuth(), SaleList)
		// 寄售藏品详情信息
		sale.POST("/detail/info", jwt.JwtAuth(), SaleDetailInfo)
		// 寄售藏品售卖列表
		sale.POST("/detail/list", jwt.JwtAuth(), SaleDetailList)
		// 用户上架
		sale.POST("/user/pub", jwt.JwtAuth(), UserSalePub)
		// 用户下架
		sale.POST("/user/unpub", jwt.JwtAuth(), UserSaleUnPub)
		// 寄售订单列表
		sale.POST("/self/order/list", jwt.JwtAuth(), SaleSelfOrderList)
		//分区列表
		sale.POST("/partition/list", jwt.JwtAuth(), Partitions)

	}
}
