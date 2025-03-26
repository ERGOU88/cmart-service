package zhitan

import (
	"cmart-service/server/app/config"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"crypto/md5"
	"encoding/hex"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 用户账户模块路由
func Router(engine *gin.Engine) {
	api := engine.Group("/api")
	ztan := api.Group("/ztan")
	// todo: 先不校验签名
	ztan.Use(zhiTanCheckSign)
	{
		ztan.GET("/art-list", ArtList)
		ztan.GET("/trade-list", TradeList)
		ztan.GET("/user-hold-list", UserHoldList)
		ztan.GET("/notice-list", NoticList)
		ztan.GET("/quick-buy-list", QuickBuyList)
	}
}

//const secretKey = "123456"

func zhiTanCheckSign(c *gin.Context) {
	time := c.Query("time")
	sign := c.Query("sign")
	hash := md5.Sum([]byte(config.Global.ZhiTanSecretKey + time))
	localSign := hex.EncodeToString(hash[:])
	log.Log.Infof("zhitan sign check, remote sign:%s, local sign: %s\n", sign, localSign)
	if sign != localSign {
		reply := errdef.New(c)
		reply.ZhiTanResponse(http.StatusOK, errdef.ERROR, nil)
		c.Abort()
		return
	}
	c.Next()
}
