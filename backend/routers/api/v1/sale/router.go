package sale

import (
	"cmart-service/server/global/backend/log"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	log.Log.Infof("sale module ..........")
	api := engine.Group("/backend/v1")
	sale := api.Group("/sale")
	sale.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 新增藏品寄售 itemId 生效时间  设置限价
		sale.POST("/collection/add", AddSaleCollection)

		// 新增藏品寄售 itemId 生效时间  设置限价
		sale.POST("/collection/update_limit_price", UpdateSaleCollectionLimitPrice)

		//编辑流通量
		sale.POST("/collection/update_turn_weight", UpdateSaleCollectionTurnWeight)

		//关闭寄售接口
		sale.POST("/collection/close_sale", CloseSaleCollection)

		// 寄售列表接口
		sale.GET("/collection/sale_list", SaleCollectionList)

		// 子账号列表  展示
		sale.GET("/platform_user/list", PlatformUserList)
		// 卖单列表  藏品名称 限价 卖单手机号 uid 总卖单量 成交量 剩余卖单量 卖单价格 成交额 挂单时间 todo test
		sale.GET("/platform_user/sale/list", PlatformUserSaleList)
		// 新增卖单
		sale.POST("/platform_user/sale_record/add", saleRecordAdd)
		// 撤单
		sale.POST("/platform_user/sale_record/cancel", saleRecordCancel)

		//二级市场订单列表
		sale.GET("/order/list", SaleOrderList)
		//盲盒二级订单
		sale.GET("/order/blind/list", SaleBlindOrderList)

		//二级市场流水列表
		sale.GET("/circulation/list", SaleCirculationList)

		//查询子账号下拥有的藏品列表
		sale.GET("/platform_user/collection/list", platformUserCollectionList)
		// 新增公告
		sale.POST("/announcement/add", AnnouncementAdd)
		// 新增公告
		sale.POST("/announcement/edit", AnnouncementEdit)
		// 公告置顶操作
		sale.POST("/announcement/top", AnnouncementTop)
		// 公告列表
		sale.GET("/announcement/list", AnnouncementList)
		//新增锁单
		sale.POST("/limit/add", OrderLockAdd)
		//锁单详情
		sale.GET("/limit/info", OrderLockInfo)
		//取消锁单
		sale.POST("/limit/cancel", OrderLockCancel)
		//用于锁单的藏品列表
		sale.GET("/limit/products", OrderLockProduct)
		//添加分区
		sale.POST("/partition/add", PartitionAdd)
		//分区列表
		sale.GET("/partition/list", PartitionList)
		//分区排序
		sale.POST("/partition/sort", PartitionSort)
		//分区藏品
		sale.GET("/partition/options", PartitionOptions)
		//分区修改
		sale.POST("/partition/edit", PartitionEdit)

	}
}
