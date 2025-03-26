package dingchan

import (
	"cmart-service/server/app/controller/dingchan"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// FirmOffer 交易实盘
func FirmOffer(c *gin.Context) {
	svc := dingchan.New(c)
	defer svc.Engine.Close()
	code, data := svc.FirmOffer()
	if code == errdef.SUCCESS && len(data) == 0 {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusOK, map[string]interface{}{
		"data": data,
	})
}

// 交易记录
func OrderList(c *gin.Context) {
	req := dingchan.OrderListRequest{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		log.Log.Errorf("bind params fail,err:%s", err)
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	svc := dingchan.New(c)
	defer svc.Engine.Close()
	code, data := svc.OrderList(&req)
	if code == errdef.SUCCESS && len(data) == 0 {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"data": data,
	})
}

// NoticeList 公告接入
func NoticeList(c *gin.Context) {
	svc := dingchan.New(c)
	defer svc.Engine.Close()
	code, data := svc.NoticeList()
	if code == errdef.SUCCESS && len(data) == 0 {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusOK, map[string]interface{}{
		"data": data,
	})
}

func UserOrders(c *gin.Context) {
	req := dingchan.UserOrdersRequest{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		log.Log.Errorf("bind params fail,err:%s", err)
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"err": true,
			"msg": "参数错误",
		})
		return
	}
	svc := dingchan.New(c)
	defer svc.Engine.Close()
	code, data := svc.UserOrders(&req)
	if code == errdef.SUCCESS && len(data) == 0 {
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"err": true,
			"msg": "系统错误",
		})
		return
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"err":  false,
		"data": data,
	})
}
