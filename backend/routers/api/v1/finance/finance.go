package finance

import (
	"cmart-service/server/backend/controller/cfinance"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/models/mfinance"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
)

func RevenueFlow(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	minDate := c.Query("min_date")
	maxDate := c.Query("max_date")
	svc := cfinance.New(c)
	defer svc.Engine.Close()

	code, totalAmount, total, list := svc.GetNewRevenueFlow(minDate, maxDate, c.Query("order_id"), page, size)
	userCash := svc.GetTotalWithdrawal(minDate, maxDate, "", "", "0")
	proxyCash := svc.GetTotalWithdrawal(minDate, maxDate, "", "", "1")
	reply.Data["list"] = list
	reply.Data["total_revenue"] = totalAmount
	reply.Data["total"] = total
	reply.Data["user_cash"] = userCash
	reply.Data["proxy_cash"] = proxyCash
	reply.Response(http.StatusOK, code)
}

func WithdrawalList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	searchType := c.Query("search_type")
	keyword := c.Query("keyword")
	status := c.Query("status")
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	cashType := c.DefaultQuery("cash_type", "0")
	svc := cfinance.New(c)
	defer svc.Engine.Close()

	list, total, code := svc.WithdrawalList(page, size, searchType, keyword, status, startTime, endTime, cashType)
	totalAmount := svc.GetTotalWithdrawal(startTime, endTime, searchType, keyword, cashType)
	reply.Data["total_amount"] = totalAmount
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func WithdrawalApprove(c *gin.Context) {
	reply := errdef.New(c)

	params := &mfinance.CashApproveParam{}
	if err := c.BindJSON(params); err != nil {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cfinance.New(c)
	defer svc.Engine.Close()

	reply.Response(http.StatusOK, svc.WithdrawalApprove(params))
}
