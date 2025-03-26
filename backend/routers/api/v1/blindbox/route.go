package blindbox

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"

	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	blindbox := api.Group("/blindbox").Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		blindbox.GET("/series", GetBlindSeries)
		//开启动画
		blindbox.GET("/open/media", GetBlindOpenMedia)
		//盲盒列表
		blindbox.GET("/list", ListBlindBox)
		//盲盒添加
		blindbox.POST("/add", AddBlindBox)
		//盲盒铸造
		blindbox.POST("/casting", CastingBlindBox)
		// 取消铸造
		blindbox.POST("/cancel/cast", CancelCast)
		// 获取铸造结果
		blindbox.GET("/casting/result", CastingResult)
		//盲盒详情
		blindbox.GET("/info", InfoBlindBox)
		//盲盒编辑
		blindbox.POST("/edit", EditBlindBox)
		//盲盒排序
		blindbox.POST("/sort", SortBlindBox)
		//盲盒空投
		blindbox.POST("/airdrop", AirDropBlindBox)
		//盲盒发货列表
		blindbox.GET("/ship", ShipListBlindBox)
		//盲盒开启情况
		blindbox.GET("/open/list", OpenedListBlindBox)
		// 组合空投
		blindbox.POST("/airdrop/combined", AirdropCombined)
		//上下架
		blindbox.POST("/edit/status", EditBlindBoxStatus)
		//设置售罄
		blindbox.POST("/set/saleOut", EditBlindBoxSaleOut)
		//发货列表
		blindbox.GET("/soldout/list", SoldOutList)
		// blindbox.POST("/status")
	}

}
