package routers

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/backend/routers/api/v1/activity"
	"cmart-service/server/backend/routers/api/v1/admin"
	"cmart-service/server/backend/routers/api/v1/blindbox"
	"cmart-service/server/backend/routers/api/v1/blindsale"
	"cmart-service/server/backend/routers/api/v1/collection"
	"cmart-service/server/backend/routers/api/v1/configure"
	"cmart-service/server/backend/routers/api/v1/coupon"
	"cmart-service/server/backend/routers/api/v1/displace"
	"cmart-service/server/backend/routers/api/v1/doc"
	"cmart-service/server/backend/routers/api/v1/finance"
	"cmart-service/server/backend/routers/api/v1/information"
	"cmart-service/server/backend/routers/api/v1/lottery"
	"cmart-service/server/backend/routers/api/v1/notify"
	"cmart-service/server/backend/routers/api/v1/order"
	"cmart-service/server/backend/routers/api/v1/proxy"
	"cmart-service/server/backend/routers/api/v1/sale"
	"cmart-service/server/backend/routers/api/v1/stat"
	"cmart-service/server/backend/routers/api/v1/synthesis"
	"cmart-service/server/backend/routers/api/v1/syslog"
	"cmart-service/server/backend/routers/api/v1/user"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware"
	"github.com/gin-gonic/gin"
	"net/http"
)

func InitRouters(engine *gin.Engine) {
	// 初始化中间件
	middleware.InitMiddleware(engine, log.Log, config.Global.Log.ShowColor)
	// 生产环境 不展示api文档 及 错误码文档
	if config.Global.Mode != string(consts.ModeProd) {
		// 错误码文档
		doc.Router(engine)
	}

	engine.Use(gin.Recovery())
	engine.Any("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
		return
	})

	// 后台配置模块（banner等）
	configure.Router(engine)
	// 后台用户管理模块
	user.Router(engine)
	// 后台管理员模块
	admin.Router(engine)
	// 站内信模块
	notify.Router(engine)
	// 藏品模块
	collection.Router(engine)
	// 订单模块
	order.Router(engine)
	// 系统日志模块
	syslog.Router(engine)
	// 活动模块
	activity.Router(engine)
	// 财务模块
	finance.Router(engine)
	// 统计模块
	stat.Router(engine)
	// 转赠券/电子券/抽奖券/抽签券 模块
	coupon.Router(engine)
	// 资讯模块
	information.Router(engine)
	// 代理模块
	proxy.Router(engine)
	// 抽奖模块
	lottery.Router(engine)
	// 合成模块
	synthesis.Router(engine)
	// 寄售模块
	sale.Router(engine)
	// 置换模块
	displace.Router(engine)
	//盲盒模块
	blindbox.Router(engine)
	// 盲盒寄售模块
	blindsale.Router(engine)
}
