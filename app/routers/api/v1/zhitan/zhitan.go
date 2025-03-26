package zhitan

import (
	"cmart-service/server/app/controller/zhitanMETA"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ArtList 藏品列表
func ArtList(c *gin.Context) {
	reply := errdef.New(c)
	req := zhitanMETA.ArtListRequest{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		log.Log.Errorf("bind params fail,err:%s", err)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	svc := zhitanMETA.New(c)
	defer svc.Engine.Close()
	code, data := svc.ArtList(&req)
	if code == errdef.SUCCESS && len(data) == 0 {
		reply.ZhiTanResponse(http.StatusOK, code, []interface{}{})
		return
	}

	reply.ZhiTanResponse(http.StatusOK, code, data)
}

// TradeList 实时交易
func TradeList(c *gin.Context) {
	reply := errdef.New(c)
	req := zhitanMETA.TradeListRequest{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		log.Log.Errorf("bind params fail,err:%s", err)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}
	fmt.Printf("request:%#v\n", c.Request.URL)
	svc := zhitanMETA.New(c)
	defer svc.Engine.Close()
	code, data := svc.TradeList(&req)
	if code == errdef.SUCCESS && len(data) == 0 {
		reply.ZhiTanResponse(http.StatusOK, code, []interface{}{})
		return
	}

	reply.ZhiTanResponse(http.StatusOK, code, data)
}

// UserHoldList 用户持仓
func UserHoldList(c *gin.Context) {
	reply := errdef.New(c)
	req := zhitanMETA.UserHoldListRequest{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		log.Log.Errorf("bind params fail,err:%s", err)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	svc := zhitanMETA.New(c)
	defer svc.Engine.Close()
	code, data := svc.UserHoldList(&req)
	if code == errdef.SUCCESS && len(data) == 0 {
		reply.ZhiTanResponse(http.StatusOK, code, []interface{}{})
		return
	}

	reply.ZhiTanResponse(http.StatusOK, code, data)
}

// NoticList 公告列表
func NoticList(c *gin.Context) {
	reply := errdef.New(c)
	req := zhitanMETA.NoticListRequest{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		log.Log.Errorf("bind params fail,err:%s", err)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	svc := zhitanMETA.New(c)
	defer svc.Engine.Close()
	code, data := svc.NoticList(&req)
	if code == errdef.SUCCESS && len(data) == 0 {
		reply.ZhiTanResponse(http.StatusOK, code, []interface{}{})
		return
	}

	reply.ZhiTanResponse(http.StatusOK, code, data)
}

// QuickBuyList 快捷跳转
func QuickBuyList(c *gin.Context) {
	reply := errdef.New(c)
	req := zhitanMETA.QuickBuyListRequest{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		log.Log.Errorf("bind params fail,err:%s", err)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}
	svc := zhitanMETA.New(c)
	defer svc.Engine.Close()
	code, data := svc.QuickBuyList(&req)
	reply.ZhiTanResponse(http.StatusOK, code, data)
}
