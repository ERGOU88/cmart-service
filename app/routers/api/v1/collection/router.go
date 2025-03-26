package collection

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	collection := api.Group("/collection")
	collection.Use(sign.CheckSign())
	{
		// banner
		collection.POST("/banner", Banners)
		// 藏品系列
		collection.POST("/series", CollectionSeries)
		// 系列主题详情
		collection.POST("/series/detail", SeriesDetail)
		// 藏品详情
		collection.POST("/detail", CollectionDetail)
		// 用户/馆藏 藏品
		collection.POST("/user", UserCollectionList)
		// 用户/馆藏 藏品 v2版
		collection.POST("/user/v2", UserCollectionListV2)
		// 用户/馆藏 拥有的某个藏品列表
		collection.POST("/user/list", UserCollectionListByItemId)
		// 用户/馆藏 已有藏品详情
		collection.POST("/user/detail", UserCollectionDetail)
		// 预约藏品
		collection.POST("/appointment", jwt.JwtAuth(), AppointmentCollection)
		// 检查是否已预约
		collection.POST("/check/appointment", CheckAppointment)
		// 最新上线藏品列表 [发售日历]
		collection.POST("/latest/launch", LatestLaunchList)
		// 藏品排行榜 top10
		collection.POST("/rank/list", CollectionRankList)
		// 校验是否可转赠
		collection.POST("/verify/transfer", jwt.JwtAuth(), VerifyTransfer)
		// 获取用户转赠记录[包含转赠、被转赠]
		collection.POST("/transfer/record", jwt.JwtAuth(), TransferRecord)
		// 获取用户藏品记录[包含购买、系统赠送、系统空投、转赠、 被转赠]
		collection.POST("/record", jwt.JwtAuth(), CollectionRecord)
		// 藏品转赠[老版本]
		collection.POST("/transfer", jwt.JwtAuth(), CollectionTransfer)
		// 转赠结算[转赠v2版 包含使用转赠券 查询转赠券抵扣/使用转赠券抵扣并转赠]
		collection.POST("/transfer/v2", jwt.JwtAuth(), TransferSettlement)
		// 藏品列表
		collection.POST("/list", CollectionList)
		// 区块链查询
		collection.POST("/blockchain/query", BlockchainQuery)
	}
}
