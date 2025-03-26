package user

import (
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/middleware/sign"
	"github.com/gin-gonic/gin"
)

// 用户账户模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api/v1")
	user := api.Group("/user")
	// todo: 先不校验签名
	user.Use(sign.CheckSign())
	{
		// 获取短信验证码
		user.POST("/smscode", SmsCode)
		// 短信验证码登陆
		user.POST("/smscode/login", SmsCodeLogin)
		// 手机一键登陆
		user.POST("/mobile/login", MobilePhoneLogin)
		// 用户信息
		user.POST("/info", jwt.JwtAuth(), UserInfo)
		// 修改用户信息
		user.POST("/edit/info", jwt.JwtAuth(), EditUserInfo)
		// 绑定设备token
		user.POST("/bind/deviceToken", jwt.JwtAuth(), BindDeviceToken)
		// 版本更新（数据库控制）
		user.POST("/version/up", VersionUp)
		// 实名认证
		user.POST("/real/auth", jwt.JwtAuth(), RealAuth)
		// 用户拥有的头像列表
		user.POST("/avatar/list", jwt.JwtAuth(), UserAvatarList)
		// 校验旧手机验证码 [用于更换手机绑定校验]
		user.POST("/check/smscode", jwt.JwtAuth(), CheckSmsCode)
		// 校验新手机验证码 更换手机
		user.POST("/change/mobile", jwt.JwtAuth(), ChangeMobileNum)
		// 注销账号
		user.POST("/cancel/account", jwt.JwtAuth(), CancelAccount)
		// 登出
		user.POST("/login/out", jwt.JwtAuth(), LoginOut)
		// 游客登录
		user.POST("/visitor/login", VisitorLogin)
		// 微信 通过code获取openId
		user.POST("/wx/access/info", jwt.JwtAuth(), WxAccessInfo)
		// 拉新排行榜
		user.POST("/invite/rank", jwt.JwtAuth(), InviteRank)
		//设置交易密码
		user.POST("/deal/pass", jwt.JwtAuth(), SetDealPass)
		//校验交易密码
		user.POST("/deal/pass/check", jwt.JwtAuth(), CheckDealPass)
	}
}
