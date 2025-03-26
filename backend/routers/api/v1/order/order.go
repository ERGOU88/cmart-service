package order

import (
	"cmart-service/server/backend/controller/corder"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models/morder"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
)

func OrderList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	searchType := c.Query("search_type")
	keyword := c.Query("keyword")
	payChannelId := c.Query("pay_channel_id")
	payStatus := c.Query("pay_status")
	orderName := c.Query("order_name")
	orderType := c.Query("order_type")
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	svc := corder.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetOrderList(page, size, searchType, keyword, payChannelId, payStatus, startTime, endTime, orderType, orderName)
	reply.Data["list"] = list

	info := svc.GetOrderTotal(searchType, keyword, payChannelId, payStatus, startTime, endTime)
	reply.Data["total"] = info.Count
	if payStatus == "2" {
		reply.Data["sum_amount"] = info.TotalAmount
		reply.Data["user_total"] = info.TotalUser
	}
	reply.Response(http.StatusOK, code)
}

func OrderCallback(c *gin.Context) {
	reply := errdef.New(c)
	param := &morder.ChangeOrderReq{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("order_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := corder.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.OrderCallback(param.OrderId, param.PayChannel))
}

func SetRefundStatus(c *gin.Context) {
	reply := errdef.New(c)
	param := &morder.SetOrderRefundStatus{}
	if err := c.BindJSON(&param); err != nil {
		log.Log.Errorf("order_trace: set refund status:%s")
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := corder.New(c)
	defer svc.Engine.Close()
	code := svc.SetOrderRefundStatus(param)
	reply.Response(http.StatusOK, code)
}

func WaterOrderList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	searchType := c.Query("search_type")
	keyword := c.Query("keyword")
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	orderName := c.Query("order_name")
	orderType := c.Query("order_type")
	svc := corder.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetWaterOrderListBackend(page, size, searchType, keyword, startTime, endTime, orderType, orderName)

	reply.Data["total_pay_amount"] = svc.GetWaterOrderTotalPayAmount()
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetWaterOrderTotal(searchType, keyword, startTime, endTime)

	reply.Response(http.StatusOK, code)
}
