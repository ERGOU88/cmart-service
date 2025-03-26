package lottery

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	lottery := api.Group("/lottery")
	lottery.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 添加/更新 奖品
		lottery.POST("/set/prize", SetPrize)
		// 获取可用的奖品列表
		lottery.GET("/prize/list", PrizeList)
		// 用户中奖记录
		lottery.GET("/record", LotteryRecord)
		// 更新用户中奖记录状态
		lottery.POST("/update/record", UpdateRecord)
		// 奖品中奖数量
		lottery.GET("/prize/total", LotteryTotalByPrize)
		// 设置抽奖活动开启/关闭状态
		lottery.GET("/set/status", SetLotteryStatus)
		// 获取抽奖活动状态
		lottery.GET("/get/status", GetLotteryStatus)
	}
}

