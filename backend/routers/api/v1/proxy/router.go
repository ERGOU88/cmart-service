package proxy

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/oplog"
	"github.com/gin-gonic/gin"

	//"cmart-service/server/middleware/jwt"
)

// 代理模块
func Router(engine *gin.Engine) {
	api := engine.Group("/backend/v1")
	proxy := api.Group("/proxy")
	proxy.Use(oplog.RecordOpLog())
	{
		// 添加代理
		proxy.POST("/add", jwt.JwtAuth(), AddProxy)
		// 代理登陆
		proxy.POST("/login", ProxyLogin)
		// 代理收益 [平台查看]
		proxy.GET("/profit", jwt.JwtAuth(), ProxyProfit)
		// 代理列表
		proxy.GET("/list", jwt.JwtAuth(), ProxyList)
		// 代理提现
		proxy.POST("/withdrawal", jwt.JwtAuth(), ProxyWithdrawal)
		// 代理修改密码
		proxy.POST("/change/password", jwt.JwtAuth(), ProxyChangePwd)
		// 代理收益明细
		proxy.GET("/profit/list", jwt.JwtAuth(), ProxyProfitList)
		// 代理用户明细
		proxy.GET("/user/list", jwt.JwtAuth(), ProxyUserList)
		// 代理后台 首页统计报表
		proxy.GET("/stat", jwt.JwtAuth(), ProxyStat)
		// 代理统计曲线图
		proxy.GET("/stat/curve", jwt.JwtAuth(), ProxyStatCurve)
		// 查看所有代理[例如 总代可查看二级及三级代]
		proxy.GET("/all", jwt.JwtAuth(), AllProxy)
		// 代理获取提现短信验证码
		proxy.POST("/sms/code", jwt.JwtAuth(), SmsCode)
		// 总代设置三级代收益点数
		proxy.POST("/set/rate", jwt.JwtAuth(), SetProxyRate)
		// 总代获取没有设置收益点位的代理
		proxy.GET("/without/rate", jwt.JwtAuth(), WithoutRateProxy)
	}
}

