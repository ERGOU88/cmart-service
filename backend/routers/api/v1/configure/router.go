package configure

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	configure := api.Group("/config")
	configure.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 添加banner
		configure.POST("/add/banner", AddBanner)
		// 更新banner
		configure.POST("/update/banner", UpdateBanner)
		// 删除banner
		configure.POST("/del/banner", DelBanner)
		// 获取banner列表
		configure.GET("/banners", GetBanners)
		// 获取腾讯cos通行证
		configure.GET("/cos/access", CosTempAccess)
		// 添加新包
		configure.POST("/package/add", AddPackage)
		// 更新包信息
		configure.POST("/package/update", UpdatePackage)
		// 删除包
		configure.POST("/package/del", DelPackage)
		// 获取包信息列表
		configure.GET("/package/list", PackageList)
		// 获取包详情信息
		configure.GET("/package/detail", PackageDetail)
		// 设置全民代理分成比例
		configure.POST("/set/rate", SetPromotionRate)
		// 获取全民代理分成比例
		configure.GET("/rate", GetPromotionRate)
		// 设置支付通道统一费率
		configure.POST("/set/payfee/rate", SetPayFeeRate)
		// 获取支付通道统一费率
		configure.GET("/get/payfee/rate", GetPayFeeRate)
		// 添加nft等级配置
		configure.POST("/add/level", AddNftLevel)
		// 更新nft等级配置
		configure.POST("/update/level", UpdateNftLevel)
		// nft等级配置列表
		configure.GET("/level/list", LevelList)
		// 支付渠道配置
		configure.GET("/pay/channel", PayChannel)
		// 添加支付渠道
		configure.POST("/add/pay/channel", AddPayChannel)
		// 更新支付渠道
		configure.POST("/update/pay/channel", UpdatePayChannel)
	}
}
