package user

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	user := api.Group("/user")
	// 修改用户钱包状态
	user.GET("/modify/wallet/status", ModifyWalletStatus)
	user.GET("/modify/wallet/confirm", ModifyWalletConfirm)
	user.Use(jwt.JwtAuth(), oplog.RecordOpLog())
	{
		// 获取用户列表
		user.GET("/list", UserList)
		// 后台封禁用户
		user.POST("/forbid", ForbidUser)
		// 后台解封用户
		user.POST("/unforbid", UnForbidUser)
		// 渠道列表
		user.GET("/channel/list", ChannelList)
		// 添加渠道
		user.POST("/add/channel", AddChannel)
		// 设置有效拉新榜单
		user.POST("/set/invite/rank", SetRankByInvite)
		//重置交易密码
		user.POST("/reset/deal_pass", ResetDealPass)
		//重置短信限制
		user.POST("/reset/sms_limit", ResetSMSLimit)
	}
}
