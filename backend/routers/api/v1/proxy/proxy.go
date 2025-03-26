package proxy

import (
	"cmart-service/server/backend/controller/cproxy"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/mproxy"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
)

func AddProxy(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.Proxy{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("proxy_trace: invalid params, err:%s", err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cproxy.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddProxy(params))
}

func ProxyLogin(c *gin.Context) {
	reply := errdef.New(c)
	params := &mproxy.ProxyLoginParam{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("proxy_trace: invalid params, err:%s", err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cproxy.New(c)
	defer svc.Engine.Close()

	code, token, proxy := svc.ProxyLogin(params)
	reply.Data["token"] = token
	reply.Data["proxy"] = proxy
	reply.Response(http.StatusOK, code)
}

func ProxyProfit(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	orderUid := c.Query("order_uid")
	minDate := c.Query("min_date")
	maxDate := c.Query("max_date")
	orderId := c.Query("order_id")
	profitType := c.DefaultQuery("profit_type", "1")
	account := jwt.GetUserInfo(c, consts.USER_NAME)
	svc := cproxy.New(c)
	defer svc.Engine.Close()

	list, total, totalProfit, code := svc.GetProxyProfitList(account, orderUid, orderId, minDate, maxDate, profitType, page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Data["total_profit"] = totalProfit
	reply.Response(http.StatusOK, code)
}

func ProxyWithdrawal(c *gin.Context) {
	reply := errdef.New(c)
	params := &mproxy.ProxyWithdrawal{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("proxy_trace: invalid params, err:%s", err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cproxy.New(c)
	defer svc.Engine.Close()

	if params.Amount <= 0 {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	account := jwt.GetUserInfo(c, consts.USER_NAME)
	reply.Response(http.StatusOK, svc.ProxyWithdrawal(account, params))
}

func ProxyChangePwd(c *gin.Context) {
	reply := errdef.New(c)
	params := &mproxy.ChangePwdParam{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("proxy_trace: invalid params, err:%s", err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cproxy.New(c)
	defer svc.Engine.Close()

	account := jwt.GetUserInfo(c, consts.USER_NAME)
	reply.Response(http.StatusOK, svc.ProxyChangePwd(account, params))
}


func ProxyProfitList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	orderUid := c.Query("order_uid")
	orderId := c.Query("order_id")
	minDate := c.Query("min_date")
	maxDate := c.Query("max_date")

	account := jwt.GetUserInfo(c, consts.USER_NAME)
	svc := cproxy.New(c)
	defer svc.Engine.Close()

	code, total, list := svc.ProxyProfitList(account, orderUid, orderId, minDate, maxDate, page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func ProxyUserList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	uid := c.Query("uid")
	minDate := c.Query("min_date")
	maxDate := c.Query("max_date")
	inviteType := c.DefaultQuery("invite_type", "1")

	account := jwt.GetUserInfo(c, consts.USER_NAME)
	svc := cproxy.New(c)
	defer svc.Engine.Close()

	code, total, list := svc.ProxyUserList(account, uid, minDate, maxDate, inviteType, page, size)
	reply.Data["total"] = total
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func ProxyList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	searchType := c.Query("search_type")
	keyword := c.Query("keyword")
	level := jwt.GetUserInfo(c, consts.PROXY_LEVEL)
	account := jwt.GetUserInfo(c, consts.USER_NAME)

	svc := cproxy.New(c)
	defer svc.Engine.Close()

	code, total, list := svc.GetProxyList(account, level, searchType, keyword, page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func ProxyStat(c *gin.Context) {
	reply := errdef.New(c)
	level := jwt.GetUserInfo(c, consts.PROXY_LEVEL)
	account := jwt.GetUserInfo(c, consts.USER_NAME)

	svc := cproxy.New(c)
	defer svc.Engine.Close()

	code, detail := svc.GetProxyStat(account, level)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func ProxyStatCurve(c *gin.Context) {
	reply := errdef.New(c)
	level := jwt.GetUserInfo(c, consts.PROXY_LEVEL)
	account := jwt.GetUserInfo(c, consts.USER_NAME)
	minDate := c.Query("min_date")
	maxDate := c.Query("max_date")
	svc := cproxy.New(c)
	defer svc.Engine.Close()

	code, stat := svc.GetProxyStatCurve(account, level, minDate, maxDate)
	reply.Data["detail"] = stat
	reply.Response(http.StatusOK, code)
}

func AllProxy(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	account := c.Query("account")
	level := c.Query("level")

	searchType := c.Query("search_type")
	keyword := c.Query("keyword")

	if account == "" {
		log.Log.Errorf("proxy_trace: invalid account, account:%s", account)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cproxy.New(c)
	defer svc.Engine.Close()
	code, total, list := svc.GetProxyList(account, level, searchType, keyword, page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func SmsCode(c *gin.Context) {
	reply := errdef.New(c)
	account := jwt.GetUserInfo(c, consts.USER_NAME)

	svc := cproxy.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.ProxyWithdrawalSmsCode(account, consts.PROXY_WITHDRAWAL_TYPE))
}

func SetProxyRate(c *gin.Context) {
	reply := errdef.New(c)
	account := jwt.GetUserInfo(c, consts.USER_NAME)
	params := &mproxy.SetProxyRateParam{}
	if err := c.BindJSON(params); err != nil {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cproxy.New(c)
	defer svc.Engine.Close()
	code, rate := svc.SetProxyRate(account, params)
	reply.Data["rate"] = rate
	reply.Response(http.StatusOK, code)
}

func WithoutRateProxy(c *gin.Context) {
	reply := errdef.New(c)
	account := jwt.GetUserInfo(c, consts.USER_NAME)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	searchType := c.Query("search_type")
	keyword := c.Query("keyword")

	svc := cproxy.New(c)
	defer svc.Engine.Close()
	code, total, list := svc.WithoutRateList(account, searchType, keyword, page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}
