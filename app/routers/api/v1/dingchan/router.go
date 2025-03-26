package dingchan

import "github.com/gin-gonic/gin"

//实盘接入：https://open.dingblock.tech/imp/product_tx.html
//公告接入：https://open.dingblock.tech/imp/notice.html
//交易记录：https://open.dingblock.tech/imp/saleRecord.html

// Router 盯链路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api")
	dingchan := api.Group("/dingchan")
	dingchan.Use()
	{
		dingchan.GET("/firm-offer", FirmOffer)
		dingchan.GET("/order-list", OrderList)
		dingchan.GET("/notice-list", NoticeList)
		dingchan.GET("/import", UserOrders)
	}
}
