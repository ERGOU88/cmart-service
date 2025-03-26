package pay

import (
	"bytes"
	"cmart-service/server/app/config"
	"cmart-service/server/app/controller/corder"
	"cmart-service/server/app/controller/cpay"
	"cmart-service/server/app/controller/cwallet"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models/mpay"
	"cmart-service/server/tools/huifu"
	"cmart-service/server/tools/sande/util"
	"cmart-service/server/tools/yop"
	appUtil "cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"github.com/go-pay/gopay"
	"github.com/yop-platform/yop-go-sdk/yop/utils"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
)

// app发起支付
func AppPay(c *gin.Context) {
	reply := errdef.New(c)
	payType := c.PostForm("payType")
	orderId := c.PostForm("orderId")
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	param := &mpay.PayReqParam{}
	param.UserId = userId
	param.PayType, _ = strconv.Atoi(payType)
	param.OrderId = orderId
	svc := cpay.New(c)
	defer svc.Engine.Close()
	code, payParam := svc.InitiatePayment(param)
	if code == errdef.SUCCESS {
		reply.Data["pay_param"] = payParam
	}

	reply.Response(http.StatusOK, code)
}

// 支付宝回调通知
func AliPayNotify(c *gin.Context) {
	req := c.Request
	body, err := ioutil.ReadAll(req.Body)
	if err != nil {
		log.Log.Errorf("aliNotify_trace: err:%s", err.Error())
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Debug("aliNotify_trace: info %s", string(body))
	params, err := url.ParseQuery(string(body))
	if err != nil {
		log.Log.Errorf("aliNotify_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	sign := params.Get("sign")
	params.Del("sign")
	params.Del("sign_type")
	query := params.Encode()
	msg, err := url.QueryUnescape(query)
	if err != nil {
		log.Log.Error("aliNotify_trace: QueryUnescape failed: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	sign, _ = url.PathUnescape(sign)
	log.Log.Debug("aliNotify_trace: msg:%s, sign:%v", msg, sign)

	svc := corder.New(c)
	defer svc.Engine.Close()
	if b := svc.VerifySign(consts.ALIPAY_ID, msg, sign, nil); !b {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	// todo: 暂时没有支付宝通道
	if code := svc.AliPayNotify(params); code != errdef.SUCCESS {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "success")
}

type WXPayNotify struct {
	ReturnCode    string `json:"return_code"`
	ReturnMsg     string `json:"return_msg"`
	Appid         string `json:"appid"`
	MchID         string `json:"mch_id"`
	DeviceInfo    string `json:"device_info"`
	NonceStr      string `json:"nonce_str"`
	Sign          string `json:"sign"`
	ResultCode    string `json:"result_code"`
	ErrCode       string `json:"err_code"`
	ErrCodeDes    string `json:"err_code_des"`
	Openid        string `json:"openid"`
	IsSubscribe   string `json:"is_subscribe"`
	TradeType     string `json:"trade_type"`
	BankType      string `json:"bank_type"`
	TotalFee      int64  `json:"total_fee"`
	FeeType       string `json:"fee_type"`
	CashFee       int64  `json:"cash_fee"`
	CashFeeType   string `json:"cash_fee_type"`
	CouponFee     int64  `json:"coupon_fee"`
	CouponCount   int64  `json:"coupon_count"`
	CouponID0     string `json:"coupon_id_0"`
	CouponFee0    int64  `json:"coupon_fee_0"`
	TransactionID string `json:"transaction_id"`
	OutTradeNo    string `json:"out_trade_no"`
	Attach        string `json:"attach"`
	TimeEnd       string `json:"time_end"`
}

// 微信回调通知 todo: 暂时没有微信通道
func WechatNotify(c *gin.Context) {
	//bm, err := wxCli.ParseNotifyToBodyMap(c.Request)
	//if err != nil {
	//	log.Log.Errorf("wxNotify_trace: parse notify to bodyMap fail, err:%s", err.Error())
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}
	//
	//body, _ := util.JsonFast.Marshal(bm)
	//log.Log.Infof("wxNotify_trace: body:%s, bm:%+v", string(body), bm)
	//svc := corder.New(c)
	//defer svc.Engine.Close()
	//if b := svc.VerifySign(consts.WECHAT_ID, "", "", bm); !b {
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}
	//
	//if hasExist := util.MapExistBySlice(bm, []string{"return_code", "result_code", "out_trade_no", "total_fee",
	//	"time_end", "transaction_id"}); !hasExist {
	//	log.Log.Error("wxNotify_trace: map key not exists")
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}
	//
	//if bm["return_code"].(string) != "SUCCESS" || bm["result_code"].(string) != "SUCCESS" {
	//	log.Log.Errorf("wxNotify_trace: trade not success")
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}
	//
	//orderId := bm["out_trade_no"].(string)
	//rsp := new(wxCli.NotifyResponse)
	//rsp.ReturnCode = gopay.SUCCESS
	//rsp.ReturnMsg = "OK"
	//totalFee := bm["total_fee"].(string)
	//
	//payTime, _ := time.ParseInLocation("20060102150405", bm["time_end"].(string), time.Local)
	//if code := svc.WechatPayNotify(orderId, bm["transaction_id"].(string), totalFee, payTime.Unix()); code != errdef.SUCCESS {
	//	log.Log.Errorf("wxNotify_trace: order process fail, err:%s", err)
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}

	//c.String(http.StatusOK, rsp.ToXmlString())
	c.String(http.StatusOK, "404 NOT FOUND")
}

func AppletPay(c *gin.Context) {
	reply := errdef.New(c)
	orderId := c.PostForm("order_id")
	// 微信公众号 openId
	openId := c.PostForm("open_id")
	param := &mpay.PayReqParam{}
	param.OpenId = openId
	param.PayType = 2
	param.OrderId = orderId
	if orderId == "" || openId == "" {
		log.Log.Errorf("pay_trace: invalid param, params:%+v", param)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	param.UserId = userId
	param.Platform = 1
	svc := cpay.New(c)
	defer svc.Engine.Close()

	sysCode, payParam := svc.InitiatePayment(param)
	if sysCode == errdef.SUCCESS {
		reply.Data["pay_param"] = payParam
	}

	reply.Response(http.StatusOK, sysCode)
}

func H5Pay(c *gin.Context) {
	reply := errdef.New(c)
	payType, _ := strconv.Atoi(c.PostForm("payType"))
	orderId := c.PostForm("orderId")
	param := &mpay.PayReqParam{}
	param.PayType = payType
	param.OrderId = orderId
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	param.UserId = userId
	param.Platform = 2
	svc := cpay.New(c)
	defer svc.Engine.Close()
	code, payParam := svc.InitiatePayment(param)
	if code == errdef.SUCCESS {
		reply.Data["pay_param"] = payParam
	}

	reply.Response(http.StatusOK, code)
}

func ApplePayCheck(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	orderId := c.PostForm("order_id")
	receipt := c.PostForm("receipt_data")
	productId := c.PostForm("product_id")
	transactionId := c.PostForm("transaction_id")
	if receipt == "" || orderId == "" || transactionId == "" || productId == "" {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := corder.New(c)
	defer svc.Engine.Close()
	code := svc.VerifyReceiptV2(config.Global.Mode, userId, orderId, productId, transactionId, receipt)
	reply.Response(http.StatusOK, code)
}

func EPayNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("epay_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("epay_trace: bs %s", string(bs))
	//bm := make(gopay.BodyMap)
	//if err = util.JsonFast.Unmarshal(bs, &bm); err != nil {
	//	log.Log.Errorf("epay_trace: json unmarshal fail, err:%s", err)
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}
	//sign := c.Param("sign")

	//body, _ := util.JsonFast.Marshal(string(bs))
	log.Log.Debugf("epay_trace: info %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("epay_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	sign := params.Get("sign")
	query := params.Encode()
	msg, err := url.QueryUnescape(query)
	if err != nil {
		log.Log.Error("epay_trace: QueryUnescape failed: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	params.Del("sign")
	bm := make(gopay.BodyMap)
	bm["amount"] = params.Get("amount")
	bm["merchant_id"] = params.Get("merchant_id")
	bm["order_no"] = params.Get("order_no")
	bm["order_status"] = params.Get("order_status")
	bm["time"] = params.Get("time")

	reason := params.Get("failure_reason")
	if reason != "" {
		bm["failure_reason"] = reason
	}

	//sign, _ = url.PathUnescape(sign)
	log.Log.Infof("epay_trace: asyncNotify, msg:%s, sign:%v, bm:%+v", msg, sign, bm)

	svc := corder.New(c)
	defer svc.Engine.Close()

	if ok := svc.VerifySign(consts.EPAY_ID, msg, sign, bm); !ok {
		log.Log.Error("epay_trace: verify sign failed: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Debugf("epay_trace: verify success info %s", string(bs))
	if code := svc.EPayNotify(params); code != errdef.SUCCESS {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "ok")
}

func PayChannel(c *gin.Context) {
	reply := errdef.New(c)
	svc := cpay.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetPayChannelList()
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func EPaySyncNotify(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	if userId == "" {
		log.Log.Errorf("epay_trace: userId not found, userId:%s", userId)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}

	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("epay_trace: ioutil readall fail, err:%s", err)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}

	log.Log.Infof("epay_trace: bs %s", string(bs))
	log.Log.Debugf("epay_trace: info %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("epay_trace: err:%s, params:%v", err.Error(), params)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}

	sign := params.Get("sign")
	query := params.Encode()
	msg, err := url.QueryUnescape(query)
	if err != nil {
		log.Log.Error("epay_trace: QueryUnescape failed: %s", err)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}

	params.Del("sign")
	bm := make(gopay.BodyMap)
	bm["amount"] = params.Get("amount")
	bm["merchant_id"] = params.Get("merchant_id")
	bm["order_no"] = params.Get("order_no")
	bm["order_status"] = params.Get("order_status")
	bm["time"] = params.Get("time")

	reason := params.Get("failure_reason")
	if reason != "" {
		bm["failure_reason"] = reason
	}

	//sign, _ = url.PathUnescape(sign)
	log.Log.Infof("epay_trace: syncNotify, msg:%s, sign:%v, bm:%+v", msg, sign, bm)

	svc := corder.New(c)
	defer svc.Engine.Close()

	if ok := svc.VerifySign(consts.EPAY_ID, msg, sign, bm); !ok {
		log.Log.Error("epay_trace: verify sign failed: %s", err)
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}

	params.Set("user_id", userId)
	log.Log.Debugf("epay_trace: verify success info %s", string(bs))
	if code := svc.EPayNotify(params); code != errdef.SUCCESS {
		reply.Response(http.StatusOK, errdef.ERROR)
		return
	}

	reply.Response(http.StatusOK, errdef.SUCCESS)
}

func SandPayNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("sandeNotify_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sandeNotify_trace: bs %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("sandeNotify_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sandeNotify_trace: params:%+v", params)

	//svc := cwallet.New(c)
	//defer svc.Engine.Close()
	//sign := params.Get("sign")
	//data := params.Get("data")

	query := params.Encode()
	msg, err := url.QueryUnescape(query)
	if err != nil {
		log.Log.Error("sandeNotify_trace: QueryUnescape failed: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	//svc := cwallet.New(c)
	//defer svc.Engine.Close()
	sign := params.Get("sign")
	data := params.Get("data")

	log.Log.Infof("sandeNotify_trace: sign:%s, data:%s", sign, data)
	//if b := svc.VerifySandeSign(data, sign); !b {
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}

	oSvc := corder.New(c)
	defer oSvc.Engine.Close()
	if b := oSvc.VerifySandeNotify(data, sign); !b {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	//if b := oSvc.VerifySandeNotifySign(params); !b {
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}

	code := oSvc.SandeNotify(params, msg)
	if code != errdef.SUCCESS {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "respCode=000000")
}

func SandConsignmentNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("sandeNotify2_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sandeNotify2_trace: bs %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("sandeNotify2_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sandeNotify2_trace: params:%+v", params)

	//svc := cwallet.New(c)
	//defer svc.Engine.Close()
	//sign := params.Get("sign")
	//data := params.Get("data")

	query := params.Encode()
	msg, err := url.QueryUnescape(query)
	if err != nil {
		log.Log.Error("sandeNotify2_trace: QueryUnescape failed: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	//svc := cwallet.New(c)
	//defer svc.Engine.Close()
	sign := params.Get("sign")
	data := params.Get("data")

	log.Log.Infof("sandeNotify2_trace: sign:%s, data:%s", sign, data)
	//if b := svc.VerifySandeSign(data, sign); !b {
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}

	oSvc := corder.New(c)
	defer oSvc.Engine.Close()
	if b := oSvc.VerifySandeSign(data, sign); !b {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	//if b := oSvc.VerifySandeNotifySign(params); !b {
	//	c.String(http.StatusBadRequest, "fail")
	//	return
	//}

	code := oSvc.SandeConsignmentNotify(params, msg)
	if code != errdef.SUCCESS {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "respCode=000000")
}

func SandAliPayNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("sandeAli_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sandeAli_trace: bs %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("sandeAli_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sandeAli_trace: params:%+v", params)

	query := params.Encode()
	msg, err := url.QueryUnescape(query)
	if err != nil {
		log.Log.Error("sandeAli_trace: QueryUnescape failed: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	sign := params.Get("sign")
	data := params.Get("data")

	log.Log.Infof("sandeAli_trace: sign:%s, data:%s", sign, data)

	oSvc := corder.New(c)
	defer oSvc.Engine.Close()
	if b := oSvc.VerifySandeNotify(data, sign); !b {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	code := oSvc.SandeAliPayNotify(params, msg)
	if code != errdef.SUCCESS {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "respCode=000000")
}

func YopPayNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("sande_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("YopPayNotify: data:%s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("sande_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sande_trace: params:%+v", params)

	//svc := cwallet.New(c)
	//defer svc.Engine.Close()
	cipher := params.Get("response")

	prvKey := util.LoadPrivateKeyBody(config.Global.YopPay.PrivateKey)
	pubKey := util.LoadPublicKeyBody(config.Global.YopPay.PublicKey)

	data, err := utils.DecryptCallback(pubKey, prvKey, cipher)
	if err != nil {
		log.Log.Errorf("DecryptCallback: err:%s, cipher:%v", err.Error(), cipher)
		c.String(http.StatusBadRequest, "fail")
		return
	}
	log.Log.Infof("------------------yop pay notify data:%s--------", data)

	oSvc := corder.New(c)
	defer oSvc.Engine.Close()
	code := oSvc.YopPayNotify(data)
	if code != errdef.SUCCESS {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "SUCCESS")

}

func YopCSPayNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("yopCSNotify_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("yopCSNotify_trace: bs %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("yopCSNotify_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("yopCSNotify_trace: yop cs yop_trace: params:%+v", params)

	svc := cwallet.New(c)
	defer svc.Engine.Close()
	cipher := params.Get("response")

	prvKey := util.LoadPrivateKeyBody(config.Global.YopPay.PrivateKey)
	pubKey := util.LoadPublicKeyBody(config.Global.YopPay.PublicKey)

	data, err := utils.DecryptCallback(pubKey, prvKey, cipher)
	if err != nil {
		log.Log.Errorf("yopCSNotify_trace: DecryptCallback: err:%s, cipher:%v", err.Error(), cipher)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	info := &yop.CSNotify{}
	if err := appUtil.JsonFast.Unmarshal([]byte(data), info); err != nil {
		log.Log.Errorf("yopCSNotify_trace: unmarshal data fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("yopCSNotify_trace: orderId:%s, info:%+v", info.OrderId, info)
	if info.Status != "SUCCESS" {
		log.Log.Errorf("yopCSNotify_trace: Order not success, data:%+v", info)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	oSvc := corder.New(c)
	defer oSvc.Engine.Close()

	orderId := info.OrderId
	order, err := oSvc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("yopCSNotify_trace: Order not exists, orderId:%s, err:%s, info:%+v", orderId, err, info)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("yopCSNotify_trace: orderId:%s, order.PayStatus:%d", order.OrderId, order.PayStatus)

	if order.DivideStatus == 3 || order.DivideStatus == 4 {
		c.String(http.StatusOK, "SUCCESS")
		return
	}

	if order.ProductType == 1 && order.OrderType == 0 && order.IsBulkPurchase == 1 {
		// todo: 定时任务完成即可
		//code := oSvc.YopCSNotifyByBulkPurchase(info, order)
		//if code != errdef.SUCCESS {
		//	c.String(http.StatusBadRequest, "fail")
		//	return
		//}
	} else {
		code := oSvc.YopCSNotify(info, order)
		if code != errdef.SUCCESS {
			c.String(http.StatusBadRequest, "fail")
			return
		}
	}

	c.String(http.StatusOK, "SUCCESS")

}
func HuiFuPayNotify(c *gin.Context) {
	bs, err := io.ReadAll(c.Request.Body)
	defer c.Request.Body.Close()
	if err != nil {
		log.Log.Errorf("huifu_trace: [pay notify] read body fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}
	log.Log.Info("huifu_trace [pay notify] read body :", string(bs))
	c.Request.Body = io.NopCloser(bytes.NewReader(bs))
	var req huifu.HuiFuNotify
	err = c.ShouldBind(&req)
	if err != nil {
		log.Log.Errorf("huifu_trace: [pay notify] bind params fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}
	log.Log.Infof("huifu_trace [pay notify] notify: %#v", req)
	huiFuService := huifu.NewHuifuPay(config.Global.HuiFu.Host, config.Global.HuiFu.MerCustID, config.Global.HuiFu.PfxFileName, config.Global.HuiFu.PfxPass, config.Global.HuiFu.CertFile)
	var response huifu.WalletPayNotify
	err = huiFuService.Verify(req.CheckValue, &response)
	if err != nil {
		log.Log.Errorf("huifu_trace: [pay notify] verify check_value fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}
	oSvc := corder.New(c)
	defer oSvc.Engine.Close()
	code := oSvc.HuiFuPayNotify(&response)
	if code != errdef.SUCCESS {
		c.String(http.StatusBadRequest, "fail")
		return
	}
	c.String(http.StatusOK, "SUCCESS")
}
