package coupon

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	coupon := api.Group("/coupon")
	coupon.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 添加转赠券
		coupon.POST("/add/transfer", AddTransferCoupon)
		// 添加电子券
		coupon.POST("/add/electronic", AddElectronicCoupon)
		// 添加抽奖券
		coupon.POST("/add/lottery", AddLotteryCoupon)
		// 添加批量购买券
		coupon.POST("/add/bulk", AddBulkCoupon)
		// 添加抽签券
		coupon.POST("/add/draw", AddDrawCoupon)
		// 券批次列表
		coupon.GET("/batch/list", CouponBatchList)
		// 券列表
		coupon.GET("/list", CouponList)
		// 组合空投卡券
		coupon.POST("/airdrop", AirDropCoupon)
		// 设置券批次 及 所属批次的券无效/有效
		coupon.POST("/batch/status", SetBatchStatus)
		// 券列表 直接空投
		coupon.POST("/list/airdrop", ListAirDrop)
	}
}
