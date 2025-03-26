package displace

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	displace := api.Group("/displace")
	displace.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 添加/更新 活动详情
		displace.POST("/add/activity", AddActivity)
		// 获取活动详情
		displace.GET("/activity/detail", ActivityDetail)
		// 设置活动状态
		displace.POST("/set/activity/status", SetActivityStatus)
		// 置换活动列表
		displace.GET("/activity/list", ActivityList)
		// 销毁汇总
		displace.GET("/destruction/summary", DestructionSummary)
		// 置换记录流水
		displace.GET("/record", SynthesisRecord)
		// 某个置换的销毁流水
		displace.GET("/destruction/record", DestructionRecord)

	}
}
