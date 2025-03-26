package blindbox

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

// 寄售盲盒模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	blindbox := api.Group("/blindbox")
	blindbox.Use(sign.CheckSign())
	{
		// 二级寄售列表
		blindbox.POST("/list", jwt.JwtAuth(), BlindBoxList)
		// 寄售盲盒详情信息
		blindbox.POST("/detail/info", jwt.JwtAuth(), BlindBoxDetailInfo)
		// 寄售盲盒售卖列表
		blindbox.POST("/detail/list", jwt.JwtAuth(), BlindBoxDetailList)
		// 用户上架
		blindbox.POST("/user/pub", jwt.JwtAuth(), BlindBoxSalePub)
		// 用户下架
		blindbox.POST("/user/unpub", jwt.JwtAuth(), BlindBoxSaleUnPub)
		// 寄售订单列表
		blindbox.POST("/self/order/list", jwt.JwtAuth(), BlindBoxSelfOrderList)
		// 用户盲盒聚合列表
		blindbox.POST("/user", UserBlindBoxList)
		// 用户拥有的某个盲盒列表
		blindbox.POST("/user/list", UserBlindBoxListByBlindId)
		// 用户已有盲盒详情
		blindbox.POST("/user/detail", UserBlindBoxDetail)
		// 用户开盲盒
		blindbox.POST("/open", jwt.JwtAuth(), UserOpenBlindBox)
		// 用户开盒记录
		blindbox.POST("/open/record", jwt.JwtAuth(), UserOpenBlindBoxRecord)
		// 某个盲盒 所有用户开盒记录
		blindbox.POST("/open/all", jwt.JwtAuth(), OpenBlindBoxByAll)
		// 盲盒1级市场发售列表
		blindbox.POST("/sale/list", BlindBoxSaleList)
		// 盲盒1级市场发售详情
		blindbox.POST("/sale/detail", BlindBoxSaleDetail)
		// 预约盲盒
		blindbox.POST("/appointment", jwt.JwtAuth(), AppointmentBlindBox)
	}
}
