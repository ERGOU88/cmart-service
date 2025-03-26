package synthesis

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	synthesis := api.Group("/synthesis")
	synthesis.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 添加/更新 活动详情
		synthesis.POST("/add/activity", AddActivity)
		// 获取活动详情
		synthesis.GET("/activity/detail", ActivityDetail)
		// 设置活动状态
		synthesis.POST("/set/activity/status", SetActivityStatus)
		// 合成活动列表
		synthesis.GET("/activity/list", ActivityList)
		// 销毁汇总
		synthesis.GET("/destruction/summary", DestructionSummary)
		// 合成记录流水
		synthesis.GET("/record", SynthesisRecord)
		// 某个合成的销毁流水
		synthesis.GET("/destruction/record", DestructionRecord)
		
	}
}
