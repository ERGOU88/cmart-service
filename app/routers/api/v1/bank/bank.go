package bank

import (
	"cmart-service/server/app/controller/cbank"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/app/config"
)

func UserBindBankCard(c *gin.Context) {
	reply := errdef.New(c)
	svc := cbank.New(c)
	defer svc.Engine.Close()
	
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	bankCard := c.PostForm("bank_card")
	mobileNum := c.PostForm("mobile_num")
	smsCode := c.PostForm("code")
	if code := svc.UserBindBankCard(userId, bankCard, mobileNum, smsCode); code != errdef.SUCCESS {
		reply.Response(http.StatusOK, code)
		return
	}
	
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

func UserBindBankCardList(c *gin.Context) {
	reply := errdef.New(c)
	svc := cbank.New(c)
	defer svc.Engine.Close()
	
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	
	page, size := util.PageInfo(c.PostForm("page"), c.PostForm("size"))
	code, list := svc.GetUserBindBankCardList(userId, page, size)
	if code != errdef.SUCCESS {
		reply.Response(http.StatusOK, code)
		return
	}
	
	reply.Data["list"] = list
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

func UserWithdrawal(c *gin.Context) {
	reply := errdef.New(c)
	amount := c.PostForm("amount")
	id := c.PostForm("id")
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	if amount == "" || id == "" || userId == "" {
		log.Log.Errorf("bank_trace: invalid param, amount:%s, id:%s, userId:%s", amount, id, userId)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	
	amountInt, err := util.StringToInt(amount)
	if err != nil || amountInt <= 0 {
		log.Log.Errorf("bank_trace: invalid amount, amount:%s, id:%s, userId:%s", amount, id, userId)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	
	if config.Global.Mode == string(consts.ModeProd) {
		if amountInt < 10000 {
			log.Log.Errorf("bank_trace: invalid amount, amount:%d, userId:%s", amountInt, userId)
			reply.Response(http.StatusOK, errdef.BANK_INVALID_AMOUNT)
			return
		}
	}
	
	idInt, err := util.StringToInt(id)
	if err != nil || idInt <= 0 {
		log.Log.Errorf("bank_trace: invalid amount, amount:%s, id:%s, userId:%s", amount, id, userId)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	
	svc := cbank.New(c)
	defer svc.Engine.Close()
	
	code := svc.UserWithdrawal(userId, id, amountInt)
	reply.Response(http.StatusOK, code)
}
