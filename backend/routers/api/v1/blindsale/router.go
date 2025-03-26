package blindsale

import (
	"cmart-service/server/global/backend/log"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	log.Log.Infof("blind sale module ..........")
	api := engine.Group("/backend/v1")
	sale := api.Group("/blind/sale")
	sale.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 新增藏品寄售 itemId 生效时间  设置限价
		sale.POST("/add", AddSaleBlind)

		// 设置限价
		sale.POST("/update_limit_price", UpdateSaleBlindLimitPrice)

		//编辑流通量
		sale.POST("/update_turn_weight", UpdateSaleBlindTurnWeight)

		//关闭寄售接口
		sale.POST("/close_sale", CloseSaleBlind)

		// 寄售列表接口
		sale.GET("/sale_list", SaleBlindList)
		//
		//// 子账号列表  展示
		//sale.GET("/platform_user/list", PlatformUserList)
		// 卖单列表
		sale.GET("/platform_user/sale/list", PlatformUserSaleList)
		// 新增卖单
		sale.POST("/platform_user/sale_record/add", saleRecordAdd)
		// 撤单
		sale.POST("/platform_user/sale_record/cancel", saleRecordCancel)
		//
		////二级市场订单列表
		//sale.GET("/order/list", SaleOrderList)
		//
		////二级市场流水列表
		//sale.GET("/circulation/list", SaleCirculationList)
		//
		////查询子账号下拥有的藏品列表
		sale.GET("/platform_user/blind/list", platformUserBlindList)
		//// 新增公告
		//sale.POST("/announcement/add", AnnouncementAdd)
		//// 新增公告
		//sale.POST("/announcement/edit", AnnouncementEdit)
		//// 公告置顶操作
		//sale.POST("/announcement/top", AnnouncementTop)
		//// 公告列表
		//sale.GET("/announcement/list", AnnouncementList)
		////新增锁单
		//sale.POST("/limit/add", OrderLockAdd)
		////锁单详情
		//sale.GET("/limit/info", OrderLockInfo)
		////取消锁单
		//sale.POST("/limit/cancel", OrderLockCancel)
		////用于锁单的藏品列表
		//sale.GET("/limit/products", OrderLockProduct)

	}
}
