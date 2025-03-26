package notify

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
)

// 通知模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	notify := api.Group("/notify")
	notify.Use(sign.CheckSign())
	
	{
		// 未读数量
		notify.POST("/unread/quantity", jwt.JwtAuth(), UnreadNum)
		// 系统通知列表
		notify.POST("/system", SystemNotify)
		// 系统消息详情
		notify.POST("/system/message/detail", SystemMessageDetail)
	}
}
