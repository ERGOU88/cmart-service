package collection

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	collection := api.Group("/collection")
	collection.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 添加藏品
		collection.POST("/add", AddCollection)
		// 更新藏品
		collection.POST("/update", UpdateCollection)
		// 更新藏品状态
		collection.POST("/edit/status", EditCollectionStatus)
		// 藏品列表
		collection.GET("/list", CollectionList)
		// 藏品详情
		collection.GET("/detail", CollectionDetail)
		// 铸造藏品
		collection.POST("/casting", CastingCollection)
		// 添加藏品系列
		collection.POST("/add/series", AddSeries)
		// 更新藏品系列
		collection.POST("/update/series", UpdateSeries)
		// 系列
		collection.GET("/series/list", SeriesList)
		// 添加tag
		collection.POST("/add/tag", AddTag)
		// tag列表
		collection.GET("/tag/list", TagList)
		// 添加创作者
		collection.POST("/add/creator", AddCreator)
		// 更新创作者
		collection.POST("/update/creator", UpdateCreator)
		// 创作者列表
		collection.GET("/creator/list", CreatorList)
		// 藏品转赠
		collection.POST("/transfer", CollectionTransfer)
		// 取消铸造
		collection.POST("/cancel/cast", CancelCast)
		// 获取铸造结果
		collection.GET("/casting/result", CastingResult)
		// 设置/取消已售罄
		collection.POST("/set/soldOut", SetSoldOut)
		// 空投藏品
		collection.POST("/paradrop", CollectionParadrop)
		// 修改藏品权重
		collection.POST("/update/sort", UpdateSort)
		// 用户藏品明细
		collection.GET("/owner/collection/list", OwnerCollectionList)
		// 已售明细
		collection.GET("/soldout/collection/list", SoldOutCollectionList)
		// 单个藏品批量空投藏品
		collection.POST("/single/airdrop/collection", SingleAirdropCollection)
		// 批量空投藏品
		collection.POST("/airdrop/collection", AirdropCollection)
		// 用户ID空投藏品
		collection.POST("/airdrop/user/collection", AirdropUserCollection)
		// 设置特殊售卖
		collection.POST("/set/special", SetSpecial)
		// 藏品结果汇总表
		collection.GET("/summary/record/list", SummaryRecordList)
		// 再次空投藏品
		collection.POST("/airdrop/new/collection", AirdropNewCollection)
		// 管理后台空投明细
		collection.GET("/airdrop/summary/list", AirdropCollectionList)
		// 管理后台赠送明细
		collection.GET("/transfer/list", TransferCollectionList)
		// 组合空投
		collection.POST("/airdrop/combined", AirdropCombined)
		// 区块链查询
		collection.POST("/blockchain/query", BlockchainQuery)
		// 销毁藏品
		collection.POST("/destruction", DestructionCollection)
	}
}
