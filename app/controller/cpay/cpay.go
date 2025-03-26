package cpay

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpay"
	"cmart-service/server/models/muser"
	"cmart-service/server/tools/alipay"
	"cmart-service/server/tools/epay"
	"cmart-service/server/tools/huifu"
	sandepay "cmart-service/server/tools/sande"
	"cmart-service/server/tools/wechat"
	"cmart-service/server/tools/yop"
	"cmart-service/server/util"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"github.com/yop-platform/yop-go-sdk/yop/client"
	"github.com/yop-platform/yop-go-sdk/yop/constants"
	"github.com/yop-platform/yop-go-sdk/yop/request"

	//"net/url"
	"time"
)

type PayModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	pay        *mpay.PayModel
	order      *morder.OrderModel
	collection *mcollection.CollectionModel
}

func New(c *gin.Context) PayModule {
	socket := dao.AppEngine.NewSession()
	return PayModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		pay:        mpay.NewPayModel(socket),
		order:      morder.NewOrderModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		Engine:     socket,
	}
}

func (svc *PayModule) InitiatePayment(param *mpay.PayReqParam) (int, interface{}) {
	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("pay_trace: user not found, userId:%s", param.UserId)
		return errdef.USER_NOT_EXISTS, nil
	}

	param.Telephone = user.MobileNum
	ok, err := svc.pay.GetPaymentChannelById(param.PayType)
	if !ok || err != nil {
		log.Log.Errorf("pay_trace: get payment channel fail, orderId:%s, ok:%v, err:%s", param.OrderId,
			ok, err)
		return errdef.PAY_CHANNEL_NOT_EXISTS, nil
	}
	extra := new(morder.OrderResp)
	orderInfo := &models.NftOrders{}
	res, err := svc.order.GetOrderInfoByRds(param.OrderId)
	extra = res
	if res == nil || err != nil {
		orderInfo, err = svc.order.GetOrder(param.OrderId)
		if orderInfo == nil || err != nil {
			log.Log.Errorf("pay_trace: order not found, orderId:%s", param.OrderId)
			return errdef.ORDER_NOT_EXISTS, nil
		}

		if orderInfo.PayStatus != consts.ORDER_TYPE_WAIT {
			if orderInfo.PayStatus == consts.ORDER_TYPE_UNPAID {
				log.Log.Errorf("pay_trace: order status fail, orderId:%s, status:%d", param.OrderId, orderInfo.PayStatus)
				return errdef.ORDER_ALREADY_TIME_OUT, nil
			}

			if orderInfo.PayStatus == consts.ORDER_TYPE_PAID {
				log.Log.Errorf("pay_trace: order status fail, orderId:%s, status:%d", param.OrderId, orderInfo.PayStatus)
				return errdef.ORDER_ALREADY_PAY, nil
			}
			return errdef.ERROR, nil
		}

		//if _, err := svc.UpdateOrderPayType(orderInfo); err != nil {
		//	log.Log.Errorf("pay_trace: update order payType fail, orderId:%s", orderInfo.OrderId)
		//	return errdef.ORDER_UPDATE_FAIL, nil
		//}

		param.Subject = "购买商品"
		param.Amount = orderInfo.PayAmount
		param.CreateAt = orderInfo.CreateAt
		json.Unmarshal([]byte(orderInfo.Extra), &extra)
		param.SalerAccountType = extra.SalerAccountType
	}

	if res != nil {
		param.Subject = "购买商品"
		param.Amount = res.PayAmount
		param.CreateAt = res.CreateAt
		orderInfo.OrderId = param.OrderId
		orderInfo.ProductType = res.ProductType
		param.SalerAccountType = res.SalerAccountType

	}
	param.Extra = extra
	param.ProductType = orderInfo.ProductType
	if _, err := svc.UpdateOrderPayType(orderInfo); err != nil {
		log.Log.Errorf("pay_trace: update order payType fail, orderId:%s", orderInfo.OrderId)
		return errdef.ORDER_UPDATE_FAIL, nil
	}

	return svc.GetPaymentParams(param)
}

// 更新订单支付类型
func (svc *PayModule) UpdateOrderPayType(order *models.NftOrders) (int64, error) {
	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)
	cols := "pay_channel_id, update_at"
	now := int(time.Now().Unix())
	order.UpdateAt = now
	order.PayChannelId = svc.pay.PayChannel.Id
	// 更新订单状态
	return svc.order.UpdateOrderInfo(condition, cols, order)
}

// 获取支付参数
func (svc *PayModule) GetPaymentParams(param *mpay.PayReqParam) (int, interface{}) {
	switch svc.pay.PayChannel.Identifier {
	case consts.ALIPAY:
		// 支付宝
		payParam, err := svc.AliPay(svc.pay.PayChannel.AppId, svc.pay.PayChannel.PrivateKey, param)
		if err != nil {
			log.Log.Errorf("pay_trace: get alipay params fail, orderId:%s, err:%s", param.OrderId, err)
			return errdef.PAY_ALI_PARAM_FAIL, nil
		}

		info := make(map[string]interface{}, 0)
		info["sign"] = payParam

		return errdef.SUCCESS, info

	case consts.WECHAT:
		openId := ""
		switch param.Platform {
		// app
		case 0, 2:

			// 微信
			mp, err := svc.WechatPay(svc.pay.PayChannel.AppId, svc.pay.PayChannel.AppKey, svc.pay.PayChannel.AppSecret, openId, param)
			if err != nil {
				log.Log.Errorf("pay_trace: get wechatPay params fail, orderId:%s, err:%s", param.OrderId, err)
				return errdef.PAY_WX_PARAM_FAIL, nil
			}

			return errdef.SUCCESS, mp

		case 1:
			if param.OpenId != "" {
				openId = param.OpenId
			}

			log.Log.Infof("pay_trace: openId:%s", openId)
			// 微信
			mp, err := svc.WechatPay(wechat.OFFICIAL_ACCOUNT_APPID, svc.pay.PayChannel.AppKey, svc.pay.PayChannel.AppSecret, openId, param)
			if err != nil {
				log.Log.Errorf("pay_trace: get wechatPay params fail, orderId:%s, err:%s", param.OrderId, err)
				return errdef.PAY_WX_PARAM_FAIL, nil
			}

			return errdef.SUCCESS, mp

			//case 2:
			//	// h5
			//	mp, err := svc.WechatPay(svc.pay.PayChannel.AppId, svc.pay.PayChannel.AppKey, svc.pay.PayChannel.AppSecret, openId, params)
			//	if err != nil {
			//		log.Log.Errorf("pay_trace: get wechatPay params fail, orderId:%s, err:%s", params.OrderId, err)
			//		return errdef.PAY_WX_PARAM_FAIL, nil
			//	}
			//
			//	return errdef.SUCCESS, mp
		}
	case consts.EPAY:
		payUrl, err := svc.order.GetEPayUrl(param.OrderId)
		if err != nil && err != redis.ErrNil {
			log.Log.Errorf("pay_trace: get epay url fail, orderId:%s, err:%s", param.OrderId, err)
		}

		if payUrl != "" {
			info := make(map[string]interface{}, 0)
			info["pay_url"] = payUrl
			return errdef.SUCCESS, info
		}

		cli := epay.NewPayClient("", svc.pay.PayChannel.AppSecret, svc.pay.PayChannel.AppId)
		params := epay.TradePreCreate{
			Amount:      fmt.Sprintf("%.2f", float64(param.Amount)/100),
			CardNo:      param.CardNo,
			IdNo:        param.IdNo,
			RealName:    param.RealName,
			Telephone:   param.Telephone,
			MerchantId:  svc.pay.PayChannel.AppId,
			NotifyUrl:   config.Global.EpayNotifyUrl,
			ReturnUrl:   config.Global.EpayReturnUrl,
			Timestamp:   fmt.Sprint(param.CreateAt),
			PaymentType: 6,
			OrderNo:     param.OrderId,
		}

		realInfo, err := svc.user.GetRealAuthInfoByUserId(param.UserId)
		if err != nil {
			log.Log.Errorf("user_trace: get real auth info fail, userId:%s, err:%s", param.UserId, err)
		}

		if realInfo != nil {
			params.IdNo = realInfo.IdCard
			params.RealName = realInfo.RealName
			params.Telephone = param.Telephone
		}

		//if config.Global.Mode == string(consts.ModeDev) {
		//	params.Telephone = "13552535506"
		//	params.CardNo = "5200831111111113"
		//	params.RealName = "全渠道"
		//	params.IdNo = "341126197709218366"
		//}

		log.Log.Infof("epay_trace: params:%+v", params)
		result, err := cli.TradePreCreate(params)
		if result == nil || err != nil {
			log.Log.Errorf("epay_trace: trade pre create fail, err:%s, result:%+v", err, result)
			return errdef.PAY_EPAY_PARAM_FAIL, nil
		}

		if result.Code != 200 {
			log.Log.Errorf("epay_trace: trade pre create fail, code not 200, result:%+v", result)
			return errdef.PAY_EPAY_PARAM_FAIL, nil
		}

		if result.Data == nil {
			log.Log.Errorf("epay_trace: trade pre create fail, data is null, result:%+v", result)
			return errdef.PAY_EPAY_PARAM_FAIL, nil
		}

		bts, _ := util.JsonFast.Marshal(result.Data)
		res := &epay.Data{}
		if err := util.JsonFast.Unmarshal(bts, res); err != nil {
			log.Log.Errorf("epay_trace: unmarshal data fail, err:%s, result:%+v", err, result)
			return errdef.PAY_EPAY_PARAM_FAIL, nil
		}

		info := make(map[string]interface{}, 0)
		info["pay_url"] = res.PayUrl

		if err := svc.order.SaveEPayUrl(params.OrderNo, res.PayUrl); err != nil {
			log.Log.Errorf("pay_trace: save epay url fail, orderId:%s, err:%s", params.OrderNo, err)
		}

		return errdef.SUCCESS, info

	case consts.SANDE_ALIPAY:
		cli := sandepay.NewSandeCashClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
			config.Global.SandePay.Mid, config.Global.SandePay.IsProd)
		ps := make(map[string]string, 0)
		ps["mer_order_no"] = param.OrderId
		ps["create_time"] = time.Unix(int64(param.CreateAt), 0).Format(consts.FORMAT_WX_TM)
		ps["order_amt"] = fmt.Sprintf("%.2f", float64(param.Amount)/100)
		ps["notify_url"] = config.Global.SandePay.AliNotifyUrl
		ps["return_url"] = fmt.Sprintf(config.Global.SandePay.AliReturnUrl, param.OrderId)
		ps["create_ip"] = svc.context.ClientIP()
		ps["accsplit_flag"] = "NO"
		ps["expire_time"] = time.Unix(int64(param.CreateAt+consts.PAYMENT_DURATION), 0).Format(consts.FORMAT_WX_TM)
		ps["goods_name"] = "购买商品"
		ps["product_code"] = "02020002"
		ps["clear_cycle"] = "3"
		ps["pay_extra"] = `{}`

		result, err := cli.DoRequest("/pay/h5/alipay", ps)
		if err != nil {
			log.Log.Errorf("pay_trace: get sande alipay params fail, orderId:%s, err:%s", param.OrderId, err)
			return errdef.PAY_ALI_PARAM_FAIL, nil
		}

		info := make(map[string]interface{}, 0)
		info["pay_url"] = result

		return errdef.SUCCESS, info
	case consts.YOP_PAY:
		cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
		var priKey = request.IsvPriKey{Value: cli.PrivateKey, CertType: request.RSA2048}
		var yopRequest = &request.YopRequest{}
		yopRequest.AppId = cli.AppID
		yopRequest.ApiUri = "/rest/v1.0/cashier/unified/order"
		yopRequest.HttpMethod = constants.POST_HTTP_METHOD
		yopRequest.IsvPriKey = priKey
		yopRequest.AddParam("parentMerchantNo", cli.Mid)
		yopRequest.AddParam("merchantNo", cli.Mid)

		yopRequest.AddParam("orderId", param.OrderId)
		yopRequest.AddParam("orderAmount", fmt.Sprintf("%.2f", float64(param.Amount)/100))
		yopRequest.AddParam("goodsName", "购买商品")
		/*
			分账标识可选项如下:
			REAL_TIME:不需要分账
			DELAY_SETTLE:分账
		*/
		marketType := "首发"
		fundProcessType := "REAL_TIME"
		//二级分账且普通用户才参与分账
		if param.ProductType == 1 && param.SalerAccountType == 0 {
			fundProcessType = "DELAY_SETTLE"
			yopRequest.AddParam("csNotifyUrl", config.Global.YopPay.CSNotifyUrl)
			marketType = "转卖"
		}
		yopRequest.AddParam("fundProcessType", fundProcessType)
		yopRequest.AddParam("notifyUrl", config.Global.YopPay.PayNotifyUrl)
		yopRequest.AddParam("returnUrl", fmt.Sprintf(config.Global.YopPay.PayFrontUrl, param.OrderId))
		extra := param.Extra
		if extra != nil {
			businessInfo := yop.BusinessInfo{
				CollectionSeries:   fmt.Sprint(extra.SeriesId),
				CollectionName:     extra.CollectionName,
				CollectionId:       extra.ItemId,
				MarketType:         marketType,
				UserRegisterMobile: extra.Mobile,
				RegistTime:         time.Unix(int64(extra.RegisterAt), 0).Format(consts.FORMAT_TM),
				RegistIp:           extra.RegIp,
				UserRegisterIdNo:   extra.IdCard,
				RegistId:           extra.UserId,
			}
			businessInfoBytes, _ := json.Marshal(businessInfo)
			yopRequest.AddParam("businessInfo", string(businessInfoBytes))
		}

		//yopRequest.AddParam("businessInfo", cli.Mid)
		b, _ := json.Marshal(yopRequest)
		log.Log.Infof("yopRequest:%s", string(b))
		yopResp, err := client.DefaultClient.Request(yopRequest)
		if nil != err {
			// request failed
			log.Log.Errorf("pay_trace: get yop pay Request fail,orderId:%s, err:%v]", param.OrderId, err)
			return errdef.PAY_Yop_PARAM_FAIL, nil
		}
		//yopResp.Result为请求结果
		res := &yop.PayResp{}
		if err := json.Unmarshal(yopResp.Content, res); err != nil {
			log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", param.OrderId, res.Result.Message, string(yopResp.Content))
			return errdef.PAY_Yop_PARAM_FAIL, nil
		}
		if res.Result.Code != "00000" {
			log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", param.OrderId, res.Result.Message, string(yopResp.Content))
			return errdef.PAY_Yop_PARAM_FAIL, nil
		}
		fmt.Printf("unmarshal info:%+v", res)
		info := make(map[string]interface{}, 0)
		info["pay_url"] = res.Result.CashierUrl

		return errdef.SUCCESS, info
	case consts.HUIFU_PAY: //汇付支付
		cli := huifu.NewHuifuPay(config.Global.HuiFu.Host, config.Global.HuiFu.MerCustID, config.Global.HuiFu.PfxFileName, config.Global.HuiFu.PfxPass, config.Global.HuiFu.CertFile)
		var userWallet models.UserBindWallet
		exist, err := svc.Engine.Where("user_id = ?", param.UserId).Where("identifier = ?", consts.HUIFU_PAY).Get(&userWallet)
		if err != nil {
			log.Log.Errorf("汇付支付获取用户钱包失败", err)
			return errdef.WALLET_USER_NOT_BIND, nil
		}
		if !exist {
			return errdef.WALLET_USER_NOT_BIND, nil
		}

		payUrl, err := cli.WalletPay(param, &userWallet, config.Global.HuiFu.PayFrontUrl, config.Global.HuiFu.PayNotify)
		if err != nil {
			log.Log.Errorf("获取汇付支付链接失败", err)
			return errdef.ERROR, nil
		}
		return errdef.SUCCESS, payUrl
	//case consts.SANDE_H5_QUICK:
	//	cli := sandepay.NewSandeCashClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
	//		config.Global.SandePay.Mid, config.Global.SandePay.IsProd)
	//	ps := make(map[string]string, 0)
	//	ps["mer_order_no"] = param.OrderId
	//	ps["create_time"] = time.Unix(int64(param.CreateAt), 0).Format(consts.FORMAT_WX_TM)
	//	ps["order_amt"] = fmt.Sprintf("%.2f", float64(param.Amount)/100)
	//	ps["notify_url"] = config.Global.SandePay.AliNotifyUrl
	//	ps["return_url"] = fmt.Sprintf(config.Global.SandePay.AliReturnUrl, param.OrderId)
	//	ps["create_ip"] = svc.context.ClientIP()
	//	ps["accsplit_flag"] = "NO"
	//	ps["expire_time"] = time.Unix(int64(param.CreateAt + consts.PAYMENT_DURATION), 0).Format(consts.FORMAT_WX_TM)
	//	ps["goods_name"] = "购买商品"
	//	ps["product_code"] = "06030001"
	//	ps["clear_cycle"] = "3"
	//	ps["pay_extra"] = "{}"
	//
	//	result, err := cli.DoRequest("/pay/h5/unionpayh5", ps)
	//	if err != nil {
	//		log.Log.Errorf("pay_trace: get sande unionpayh5 params fail, orderId:%s, err:%s", param.OrderId, err)
	//		return errdef.PAY_ALI_PARAM_FAIL, nil
	//	}
	//
	//	info := make(map[string]interface{}, 0)
	//	info["pay_url"] = result
	//
	//	return errdef.SUCCESS, info

	default:
		log.Log.Errorf("pay_trace: unsupported payType:%d", param.PayType)
	}

	return errdef.PAY_INVALID_TYPE, nil
}

// app支付
func (svc *PayModule) AliPay(appId, privateKey string, param *mpay.PayReqParam) (string, error) {
	cstSh, _ := time.LoadLocation("Asia/Shanghai")
	// 0 app支付 2 手机网站支付
	switch param.Platform {
	case 0:
		client, err := alipay.NewAliPay(true, appId, privateKey, "")
		if client == nil || err != nil {
			log.Log.Errorf("pay_trace: new alipay fail, err:%s", err)
			return "", err
		}

		client.OutTradeNo = param.OrderId
		client.TotalAmount = fmt.Sprintf("%.2f", float64(param.Amount)/100)
		client.Subject = param.Subject
		client.TimeExpire = time.Unix(int64(param.CreateAt+consts.PAYMENT_DURATION), 0).In(cstSh).Format(consts.FORMAT_TM)
		// todo: 可配置
		//client.QuitUrl = config.Global.AlipayQuitUrl
		return client.TradeAppPay()
	case 2:
		client, err := alipay.NewAliPay(true, appId, privateKey, fmt.Sprintf(config.Global.AlipayReturnUrl, param.OrderId))
		if client == nil || err != nil {
			log.Log.Errorf("pay_trace: new alipay fail, err:%s", err)
			return "", err
		}

		client.OutTradeNo = param.OrderId
		client.TotalAmount = fmt.Sprintf("%.2f", float64(param.Amount)/100)
		client.Subject = param.Subject
		client.TimeExpire = time.Unix(int64(param.CreateAt+consts.PAYMENT_DURATION), 0).In(cstSh).Format(consts.FORMAT_TM)
		// todo: 可配置
		client.QuitUrl = fmt.Sprintf(config.Global.AlipayQuitUrl, param.OrderId)
		return client.TradeWapPay()
	}

	return "", errors.New("invalid platform")
}

func (svc *PayModule) WechatPay(appId, merchantId, secret, openId string, param *mpay.PayReqParam) (map[string]interface{}, error) {
	cstSh, _ := time.LoadLocation("Asia/Shanghai")
	client := wechat.NewWechatPay(true, appId, merchantId, secret)
	client.OutTradeNo = param.OrderId
	client.TotalAmount = param.Amount
	client.Subject = param.Subject
	client.NotifyUrl = config.Global.WechatNotifyUrl
	client.OpenId = openId
	client.CreateIp = svc.context.ClientIP()
	client.TimeStart = time.Unix(int64(param.CreateAt), 0).In(cstSh).Format(consts.FORMAT_WX_TM)
	client.TimeExpire = time.Unix(int64(param.CreateAt+consts.PAYMENT_DURATION), 0).In(cstSh).Format(consts.FORMAT_WX_TM)

	log.Log.Infof("pay_trace: platform:%d", param.Platform)
	// 小程序支付
	switch param.Platform {
	case 0:
		return client.TradeAppPay()
	case 1:
		return client.TradeJsAPIPay()
	case 2:
		return client.TradeH5Pay()
	}

	return nil, errors.New("invalid platform")
}

func (svc *PayModule) GetPayChannelList() (int, []*mpay.PayChannel) {
	list, err := svc.pay.GetPayChannelList()
	if err != nil {
		log.Log.Errorf("pay_trace: get pay channels fail, err:%s", err)
		return errdef.PAY_CHANNEL_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mpay.PayChannel{}
	}

	return errdef.SUCCESS, list
}
