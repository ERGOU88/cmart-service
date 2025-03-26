package routers

import (
	"cmart-service/server/app/config"
	"cmart-service/server/app/routers/api/v1/announcement"
	"cmart-service/server/app/routers/api/v1/apple"
	"cmart-service/server/app/routers/api/v1/bank"
	"cmart-service/server/app/routers/api/v1/blindbox"
	"cmart-service/server/app/routers/api/v1/client"
	"cmart-service/server/app/routers/api/v1/collection"
	"cmart-service/server/app/routers/api/v1/coupon"
	"cmart-service/server/app/routers/api/v1/dingchan"
	"cmart-service/server/app/routers/api/v1/displace"
	"cmart-service/server/app/routers/api/v1/draw"
	"cmart-service/server/app/routers/api/v1/information"
	"cmart-service/server/app/routers/api/v1/lottery"
	"cmart-service/server/app/routers/api/v1/notify"
	"cmart-service/server/app/routers/api/v1/order"
	"cmart-service/server/app/routers/api/v1/pay"
	"cmart-service/server/app/routers/api/v1/promotion"
	"cmart-service/server/app/routers/api/v1/sale"
	"cmart-service/server/app/routers/api/v1/synthesis"
	"cmart-service/server/app/routers/api/v1/user"
	"cmart-service/server/app/routers/api/v1/wallet"
	"cmart-service/server/app/routers/api/v1/zhitan"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/middleware"
	"cmart-service/server/models"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 路由初始化
func InitRouters(engine *gin.Engine) {
	// 初始化中间件
	middleware.InitMiddleware(engine, log.Log, config.Global.Log.ShowColor)
	engine.Use(gin.Recovery())
	engine.Use(gzip.Gzip(gzip.DefaultCompression))
	engine.Any("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
		return
	})

	engine.GET("/download", func(c *gin.Context) {
		pkgInfo := &models.AppVersionControl{}
		ok, err := dao.AppEngine.Where("platform=0 AND status=1").Desc("version_code").Limit(1).Get(pkgInfo)
		if ok && err == nil {
			c.Redirect(http.StatusFound, pkgInfo.UpgradeUrl)
		} else {
			log.Log.Errorf("download_trace: get pkgInfo fail, err:%s", err)
		}
	})

	// 初始化接口
	client.Router(engine)
	// 用户体系
	user.Router(engine)
	// 藏品模块
	collection.Router(engine)
	// 订单模块
	order.Router(engine)
	// 通知模块
	notify.Router(engine)
	// 支付模块
	pay.Router(engine)
	// 苹果模块
	apple.Router(engine)
	// 抽签模块
	draw.Router(engine)
	// 卡券模块
	coupon.Router(engine)
	// 福利资讯模块
	information.Router(engine)
	// 推广模块
	promotion.Router(engine)
	// 银卡模块
	bank.Router(engine)
	// 钱包模块
	wallet.Router(engine)
	// 抽奖模块
	lottery.Router(engine)
	// 合成模块
	synthesis.Router(engine)
	// 寄售接口
	sale.Router(engine)
	// 公告接口
	announcement.Router(engine)
	// 智探接口
	zhitan.Router(engine)
	// 置换模块
	displace.Router(engine)
	// 盯链路由
	dingchan.Router(engine)
	// 盲盒模块
	blindbox.Router(engine)
}
