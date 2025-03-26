package corder

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpay"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/mproxy"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/tools/alipay"
	"cmart-service/server/tools/epay"
	sandepay "cmart-service/server/tools/sande"
	"cmart-service/server/tools/wechat"
	"cmart-service/server/tools/yop"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strconv"
	"strings"
	"time"
)

type OrderModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	collection *mcollection.CollectionModel
	user       *muser.UserModel
	order      *morder.OrderModel
	pay        *mpay.PayModel
	notify     *mnotify.NotifyModel
	proxy      *mproxy.ProxyModel
	promotion  *mpromotion.PromotionModel
}

func New(c *gin.Context) OrderModule {
	socket := dao.AppEngine.NewSession()

	return OrderModule{
		context:    c,
		collection: mcollection.NewCollectionModel(socket),
		user:       muser.NewUserModel(socket),
		order:      morder.NewOrderModel(socket),
		pay:        mpay.NewPayModel(socket),
		notify:     mnotify.NewNotifyModel(socket),
		proxy:      mproxy.NewProxyModel(socket),
		promotion:  mpromotion.NewPromotionModel(socket),
		Engine:     socket,
	}
}

// GetOrderList 获取订单列表
func (svc *OrderModule) GetOrderList(page, size int, searchType string, keyword string, payChannelId string, payStatus string, startTime string, endTime string, orderType string, orderName string) (int, []*morder.NftOrderInfo) {
	offset := (page - 1) * size

	timeObj := util.TimeS{}

	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	list, err := svc.order.GetOrderListByBackend(offset, size, searchType, keyword, payChannelId, payStatus, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)), orderType, orderName)
	if err != nil {
		log.Log.Errorf("order_trace: get order list by backend fail, err:%s", err)
		return errdef.ORDER_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*morder.NftOrderInfo{}
	}

	for _, item := range list {
		item.Mobile = util.HideMobileNum(item.Mobile)
		condition := fmt.Sprintf("order_id='%s'", item.OrderId)
		total, err := svc.promotion.GetTotalProfitByCondition(condition)
		if err != nil {
			log.Log.Errorf("order_trace: get total profit fail, condition:%s, err:%s", condition, err)
		}

		item.Profit = total
	}
	return errdef.SUCCESS, list
}

/*// 获取订单列表
func (svc *OrderModule) GetOrderList(page, size int, orderId string) (int, []*morder.NftOrderInfo) {
	offset := (page - 1) * size
	list, err := svc.order.GetOrderListByBackend(offset, size, orderId)
	if err != nil {
		log.Log.Errorf("order_trace: get order list by backend fail, err:%s", err)
		return errdef.ORDER_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*morder.NftOrderInfo{}
	}

	for _, item := range list {
		resp := &morder.OrderResp{}
		if err := util.JsonFast.UnmarshalFromString(item.Extra, resp); err == nil {
			item.BlindNo = resp.BlindNo
			item.MobileNum = util.HideMobileNum(resp.Mobile)
			item.Name = resp.CollectionName
			item.Extra = ""
		}
	}

	return errdef.SUCCESS, list
}*/

// GetWaterOrderList 获取流水列表
func (svc *OrderModule) GetWaterOrderListBackend(page, size int, searchType string, keyword string, startTime string, endTime string, orderType string, orderName string) (int, []*morder.NftOrderInfo) {
	offset := (page - 1) * size

	timeObj := util.TimeS{}

	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	list, err := svc.order.GetWaterOrderListBackend(offset, size, searchType, keyword, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)), orderType, orderName)
	if err != nil {
		log.Log.Errorf("water_order_trace: get water order list by backend fail, err:%s", err)
		return errdef.ORDER_WATER_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*morder.NftOrderInfo{}
	}

	for _, item := range list {
		item.Mobile = util.HideMobileNum(item.Mobile)
		item.PayMethodStr = "购买"
	}

	return errdef.SUCCESS, list
}

// GetWaterOrderTotalPayAmount 获取流水总金额
func (svc *OrderModule) GetWaterOrderTotalPayAmount() int {
	list, err := svc.order.GetAllWaterOrderList("2")

	if err != nil {
		log.Log.Errorf("order_trace: get all water order list by backend fail, err:%s", err)
		return errdef.ORDER_WATER_LIST_FAIL
	}
	totalPayAmount := 0
	for _, item := range list {
		totalPayAmount += item.PayAmount
	}

	return totalPayAmount
}

func (svc *OrderModule) GetOrderTotal(searchType string, keyword string, payChannelId string, payStatus string, startTime string, endTime string) morder.OrderTotal {
	timeObj := util.TimeS{}
	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	total, err := svc.order.GetOrderTotal(searchType, keyword, payChannelId, payStatus, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)))
	if err != nil {
		log.Log.Errorf("order_trace: get order total fail, err:%s", err)
		return total
	}

	return total
}

func (svc *OrderModule) GetWaterOrderTotal(searchType string, keyword string, startTime string, endTime string) int64 {
	timeObj := util.TimeS{}
	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	total, err := svc.order.GetWaterOrderTotal(searchType, keyword, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)))
	if err != nil {
		log.Log.Errorf("order_trace: get order total fail, err:%s", err)
		return 0
	}

	return total
}

// 后台复核订单
func (svc *OrderModule) OrderCallback(orderId string, payChannel int) int {
	//if payChannel != consts.ALIPAY_ID && payChannel != consts.WECHAT_ID && payChannel != consts.APPLE_ID {
	//	log.Log.Errorf("order_trace: invalid payChannel, payChannel:%d, orderId:%s", payChannel, orderId)
	//	return errdef.INVALID_PARAMS
	//}

	order, err := svc.order.GetOrder(orderId)
	if err != nil || order == nil {
		return errdef.ORDER_NOT_EXISTS
	}

	if order.PayStatus != consts.ORDER_TYPE_UNPAID {
		log.Log.Errorf("order_trace: order can not review, payStatus:%d", order.PayStatus)
		return errdef.ORDER_CAN_NOT_REVIEW
	}

	//ok, err := svc.pay.GetPaymentChannelById(order.PayChannelId)
	//if !ok || err != nil {
	//	log.Log.Errorf("order_trace: get payment channel fail, orderId:%s, ok:%v, err:%s", order.OrderId,
	//		ok, err)
	//	return errdef.ORDER_CAN_NOT_REVIEW
	//}
	//
	//switch svc.pay.PayChannel.Identifier {
	//case "alipay":
	//	alipayCli, err := alipay.NewAliPay(true, svc.pay.PayChannel.AppId, svc.pay.PayChannel.PrivateKey, "")
	//	if err != nil {
	//		log.Log.Errorf("order_trace: new alipay fail, err:%s", err)
	//		return errdef.ORDER_REQ_ALI_FAIL
	//	}
	//
	//	alipayCli.OutTradeNo = order.OrderId
	//	rsp, err := alipayCli.TradeQuery()
	//	if err != nil {
	//		log.Log.Errorf("order_trace: alipay trade query fail, orderId:%s, err:%s", order.OrderId, err)
	//		return errdef.ORDER_REQ_ALI_FAIL
	//	}
	//
	//	amount, err := strconv.ParseFloat(strings.Trim(rsp.Response.TotalAmount, " "), 64)
	//	if err != nil {
	//		log.Log.Errorf("order_trace: parse float fail, err:%s", err)
	//		return errdef.ORDER_REQ_ALI_FAIL
	//	}
	//
	//	if int(amount * 100) != order.PayAmount {
	//		log.Log.Error("order_trace: amount not match, orderAmount:%d, amount:%d",
	//			order.PayAmount, amount * 100)
	//		return errdef.ORDER_REQ_ALI_FAIL
	//	}
	//
	//	if rsp.Response.Code != "10000" {
	//		log.Log.Errorf("order_trace: request fail, orderId:%s, response:%+v", order.OrderId, rsp.Response)
	//		return errdef.ORDER_REQ_ALI_FAIL
	//	}
	//
	//	if rsp.Response.TradeStatus != consts.TradeSuccess {
	//		log.Log.Errorf("order_trace: alipay order not pay, orderId:%s", order.OrderId)
	//		return errdef.ORDER_ALI_NOT_PAY
	//	}
	//
	//	order.Transaction = rsp.Response.TradeNo
	//	payTime, _ := time.ParseInLocation("2006-01-02 15:04:05", rsp.Response.SendPayDate, time.Local)
	//	order.PayTime = int(payTime.Unix())
	//
	//case "weixin":
	//	wxCli := wechat.NewWechatPay(true, svc.pay.PayChannel.AppId, svc.pay.PayChannel.AppKey, svc.pay.PayChannel.AppSecret)
	//	wxCli.OutTradeNo = order.OrderId
	//	rsp, _, err := wxCli.TradeQuery()
	//	if err != nil {
	//		log.Log.Errorf("order_trace: wx trade query fail, orderId:%s, err:%s", order.OrderId, err)
	//		return errdef.ORDER_REQ_WX_FAIL
	//	}
	//
	//	totalFee, err := strconv.Atoi(rsp.TotalFee)
	//	if err != nil {
	//		return errdef.ORDER_REQ_WX_FAIL
	//	}
	//
	//	if order.PayAmount != totalFee {
	//		log.Log.Error("order_trace: amount not match, orderAmount:%d, amount:%d",
	//			order.PayAmount, rsp.TotalFee)
	//		return errdef.ORDER_REQ_WX_FAIL
	//	}
	//
	//	if rsp.ReturnCode != "SUCCESS" || rsp.ResultCode != "SUCCESS" {
	//		log.Log.Errorf("order_trace: request fail, orderId:%s, response:%+v", order.OrderId, rsp)
	//		return errdef.ORDER_REQ_WX_FAIL
	//	}
	//
	//	if rsp.TradeState != "SUCCESS" {
	//		log.Log.Errorf("order_trace: order not pay, orderId:%s", order.OrderId)
	//		return errdef.ORDER_WX_NOT_PAY
	//	}
	//
	//	order.Transaction = rsp.TransactionId
	//	payTime, _ := time.ParseInLocation("20060102150405", rsp.TimeEnd, time.Local)
	//	order.PayTime = int(payTime.Unix())
	//
	//default:
	//	log.Log.Errorf("order_trace: invalid payChannel，identify:%s", svc.pay.PayChannel.Identifier)
	//	return errdef.INVALID_PARAMS
	//}

	order.PayChannelId = payChannel
	if payChannel == consts.ALIPAY_ID || payChannel == consts.WECHAT_ID || payChannel == consts.EPAY_ID {
		if pCode := svc.QueryPaidStatus(order); pCode != errdef.SUCCESS {
			return pCode
		}
	}

	if payChannel == consts.WALLET_SANDE {
		sande := sandepay.NewSandePayClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
			config.Global.SandePay.Mid, config.Global.SandePay.IsProd)
		err, status, payTm := sande.QueryOrder(order.OrderId)
		if err != nil {
			log.Log.Errorf("order_trace: query sande order fail, orderId:%s, err:%s", order.OrderId, err)
			return errdef.ORDER_SANDE_FAIL
		}

		if status != "00" {
			log.Log.Errorf("order_trace: sande order not pay, orderId:%s, status:%s", order.OrderId, status)
			return errdef.ORDER_SANDE_NOT_PAY
		}

		payTime, _ := time.ParseInLocation(consts.FORMAT_WX_TM, payTm, time.Local)
		order.PayTime = int(payTime.Unix())
	} else if payChannel == consts.WALLET_YOP {
		//yop logic 一级订单逻辑处理
		cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
		res, err := cli.QueryOrder(order.OrderId)
		//var priKey = request.IsvPriKey{Value: cli.PrivateKey, CertType: request.RSA2048}
		//var yopRequest = &request.YopRequest{}
		//yopRequest.AppId = cli.AppID
		//yopRequest.ApiUri = "/rest/v1.0/trade/order/query"
		//yopRequest.HttpMethod = constants.GET_HTTP_METHOD
		//yopRequest.IsvPriKey = priKey
		//yopRequest.AddParam("parentMerchantNo", cli.Mid)
		//yopRequest.AddParam("merchantNo", cli.Mid)
		//yopRequest.AddParam("orderId", order.OrderId)
		//yopResp, err := client.DefaultClient.Request(yopRequest)
		if nil != err {
			// request failed
			log.Log.Errorf("pay_trace: get yop pay Request fail,orderId:%s, err:%v]", order.OrderId, err)
			return errdef.ORDER_YOP_FAIL
		}
		//yopResp.Result为请求结果
		//res := &yop.QueryOrderResp{}
		//if err := json.Unmarshal(yopResp.Content, res); err != nil {
		//	log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message,string(yopResp.Content))
		//	return errdef.ORDER_YOP_FAIL
		//}
		//log.Log.Infof("divide resp=%s",yopResp.Content)
		if res.Result.Code != "OPR00000" {
			log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s", order.OrderId, res.Result.Message)
			return errdef.ORDER_YOP_FAIL
		}

		if res.Result.Status != "SUCCESS" {
			log.Log.Errorf("order_trace: sande order not pay, orderId:%s, status:%s", order.OrderId, res.Result.Status)
			return errdef.ORDER_YOP_NOT_PAY
		}

		payTime, _ := time.ParseInLocation(consts.FORMAT_WX_TM, res.Result.PaySuccessDate, time.Local)
		order.PayTime = int(payTime.Unix())
	}

	code, orderNum, itemId := svc.SetOrderSuccess(order)
	if code != errdef.SUCCESS && orderNum > 0 {
		if _, err := svc.collection.SAddCastingOrderNum(itemId, int64(orderNum)); err != nil {
			log.Log.Errorf("order_trace: sadd casting order num fail, itemId:%s, orderNum:%d, err:%s",
				itemId, int64(orderNum), err)
		}
	}

	if code == errdef.SUCCESS {
		// 计算收益
		if err := svc.OrderProfit(order); err != nil {
			log.Log.Errorf("order_race: order profit fail, order:%+v, err:%s", order, err)
		}
	}

	return code
}

// 订单分润
func (svc *OrderModule) OrderProfit(order *models.NftOrders) error {
	condition := fmt.Sprintf("invitee_id=%s AND status=1", order.UserId)
	record, err := svc.user.GetInviteInfo(condition, 0, 1)
	if err != nil {
		log.Log.Errorf("order_trace: get invite info fail, order:%+v, err:%s", order, err)
		return err
	}

	if record == nil {
		return nil
	}

	switch record[0].InviteType {
	// 用户拉新
	case 0:
		return svc.UserProfit(order, record)

	// 代理拉新
	case 1:

		return svc.ProxyProfit(order, record[0])
	default:
		return nil
	}

	//rate, err := svc.promotion.GetProfitRate()
	//if err != nil {
	//	log.Log.Errorf("order_trace: get profit rate fail, order:%+v, err:%s", order, err)
	//	return err
	//}
	//
	//if rate == nil {
	//	return nil
	//}
	//
	//// 分润
	//profit := order.PayAmount * rate.Rate
	//affected, err := svc.promotion.AddProfitRecord(rate.Rate, profit, order.PayAmount, order.UserId, record[0].InviterId)
	//if affected != 1 || err != nil {
	//	log.Log.Errorf("order_trace: add profit record fail, inviterId:%s, err:%s", record[0].InviterId, err)
	//	return errors.New("add profit record fail")
	//}
	//
	//affected, err = svc.promotion.UpdateUserBalance(profit, profit, record[0].InviterId)
	//if affected != 1 || err != nil {
	//	log.Log.Errorf("order_trace: update user balance fail, inviterId:%s, err:%s", record[0].InviterId, err)
	//	return errors.New("update user balance fail")
	//}

	return nil
}

func (svc *OrderModule) UserProfit(order *models.NftOrders, record []*models.UserInviteRecord) error {
	rate, err := svc.promotion.GetProfitRate()
	if err != nil {
		log.Log.Errorf("order_trace: get profit rate fail, order:%+v, err:%s", order, err)
		return err
	}

	if rate == nil {
		return nil
	}

	ok, err := svc.pay.GetPaymentChannelById(order.PayChannelId)
	if !ok || err != nil {
		log.Log.Errorf("order_trace: get payment channel fail, channelId:%d, err:%s", order.PayChannelId, err)
	}

	channelRate := 0
	if ok && err == nil {
		channelRate = svc.pay.PayChannel.Rate
	}

	// 平台可得比例 = 10000 - 支付通道费率 同时计算可分润金额
	platformRate := 10000 - channelRate
	// 可计算分润的金额(分)
	divisibleAmount := int(float64(order.PayAmount) * (float64(platformRate) / 10000))
	// 分润
	profit := divisibleAmount * rate.Rate
	affected, err := svc.promotion.AddProfitRecord(divisibleAmount, channelRate, order.PayChannelId, rate.Rate, profit, order.PayAmount, 0, 0,
		order.OrderId, order.UserId, record[0].InviterId)
	if affected != 1 || err != nil {
		log.Log.Errorf("order_trace: add profit record fail, inviterId:%s, err:%s", record[0].InviterId, err)
		return errors.New("add profit record fail")
	}

	affected, err = svc.promotion.UpdateUserBalance(profit, profit, record[0].InviterId)
	if affected != 1 || err != nil {
		log.Log.Errorf("order_trace: update user balance fail, inviterId:%s, orderId:%s, err:%s", record[0].InviterId, order.OrderId, err)
		return errors.New("update user balance fail")
	}

	return nil
}

func (svc *OrderModule) ProxyProfit(order *models.NftOrders, record *models.UserInviteRecord) error {
	condition := fmt.Sprintf("account='%s'", record.InviterId)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		log.Log.Errorf("order_trace: get proxy info fail, account:%s, err:%s", record.InviterId, err)
		return err
	}

	if proxy == nil {
		log.Log.Errorf("order_trace: proxy not exists, account:%s", record.InviterId)
		return errors.New("proxy not exists")
	}

	ok, err := svc.pay.GetPaymentChannelById(order.PayChannelId)
	if !ok || err != nil {
		log.Log.Errorf("order_trace: get payment channel fail, channelId:%d, err:%s", order.PayChannelId, err)
	}

	channelRate := 0
	if ok && err == nil {
		channelRate = svc.pay.PayChannel.Rate
	}

	// 平台可得比例 = 10000 - 支付通道费率 同时计算可分润金额
	platformRate := 10000 - channelRate
	// 可计算分润的金额(分)
	divisibleAmount := int(float64(order.PayAmount) * (float64(platformRate) / 10000))
	switch proxy.Level {
	case 1:
		// 总代分润
		profit := divisibleAmount * proxy.Rate
		affected, err := svc.promotion.AddProfitRecord(divisibleAmount, channelRate, order.PayChannelId, proxy.Rate,
			profit, order.PayAmount, 0, 1, order.OrderId, order.UserId, proxy.Account)
		if affected != 1 || err != nil {
			log.Log.Errorf("order_trace: add profit record fail, account:%s, err:%s", proxy.Account, err)
			return errors.New("add profit record fail")
		}

		affected, err = svc.proxy.UpdateProxyBalance(profit, profit, proxy.Account)
		if affected != 1 || err != nil {
			log.Log.Errorf("order_trace: update user balance fail, inviterId:%s, err:%s", proxy.Account, err)
			return errors.New("update user balance fail")
		}

	case 2:
		condition := fmt.Sprintf("account='%s'", proxy.ParentAccount)
		parent, err := svc.proxy.GetProxyInfo(condition)
		if err != nil {
			log.Log.Errorf("order_trace: get proxy info fail, account:%s, err:%s", proxy.ParentAccount, err)
			return err
		}

		if parent == nil {
			log.Log.Errorf("order_trace: get parent proxy fail, account:%s, err:%s", proxy.ParentAccount, err)
			return errors.New("proxy not exists")
		}

		// 总代可分成点数
		rate := parent.Rate - proxy.Rate
		// 当前代理分润
		profit := divisibleAmount * proxy.Rate
		// 总代分润
		topProfit := divisibleAmount * rate
		// 当前代理分润记录
		if err := svc.RecordProxyProfit(divisibleAmount, channelRate, order.PayChannelId, proxy.Rate, profit,
			order.PayAmount, 0, 1, order.OrderId, order.UserId, proxy.Account); err != nil {
			return err
		}

		// 总代分润记录
		if err := svc.RecordProxyProfit(divisibleAmount, channelRate, order.PayChannelId, rate, topProfit, order.PayAmount,
			1, 1, order.OrderId, order.UserId,
			parent.Account); err != nil {
			return err
		}

	case 3:
		condition := fmt.Sprintf("account='%s'", proxy.ParentAccount)
		parent, err := svc.proxy.GetProxyInfo(condition)
		if err != nil {
			log.Log.Errorf("order_trace: get proxy info fail, account:%s, err:%s", proxy.ParentAccount, err)
			return err
		}

		if parent == nil {
			log.Log.Errorf("order_trace: get parent proxy fail, account:%s, err:%s", proxy.ParentAccount, err)
			return errors.New("proxy not exists")
		}

		condition = fmt.Sprintf("account='%s'", parent.ParentAccount)
		topProxy, err := svc.proxy.GetProxyInfo(condition)
		if err != nil {
			log.Log.Errorf("order_trace: get proxy info fail, account:%s, err:%s", parent.ParentAccount, err)
			return err
		}

		if topProxy == nil {
			log.Log.Errorf("order_trace: get top proxy fail, account:%s, err:%s", parent.ParentAccount, err)
			return errors.New("proxy not exists")
		}

		// 上级代理可分成点数
		//rate := parent.Rate - proxy.Rate
		// todo: 2级和3级代理都是拿直接设置的点位分润
		// 当前代理分润
		profit := divisibleAmount * proxy.Rate
		// 上级代理分润
		parentProfit := divisibleAmount * parent.Rate
		// 总代可分比例 = 总代总比例 - 二级分润点 - 三级分润点
		topRate := topProxy.Rate - parent.Rate - proxy.Rate
		// 总代理分润
		topProfit := divisibleAmount * topRate
		// 当前代理分润记录
		if err := svc.RecordProxyProfit(divisibleAmount, channelRate, order.PayChannelId, proxy.Rate, profit, order.PayAmount,
			0, 1, order.OrderId, order.UserId,
			proxy.Account); err != nil {
			return err
		}

		// 上级代理分润记录
		if err := svc.RecordProxyProfit(divisibleAmount, channelRate, order.PayChannelId, parent.Rate, parentProfit,
			order.PayAmount, 1, 1, order.OrderId, order.UserId, parent.Account); err != nil {
			return err
		}

		// 总代理分润记录
		if err := svc.RecordProxyProfit(divisibleAmount, channelRate, order.PayChannelId, topRate, topProfit, order.PayAmount,
			2, 1, order.OrderId, order.UserId,
			topProxy.Account); err != nil {
			return err
		}
	}

	return nil
}

func (svc *OrderModule) RecordProxyProfit(divisibleAmount, channelRate, payChannelId, rate, profit, orderAmount, devideType, profitType int, orderId, userId, account string) error {
	affected, err := svc.promotion.AddProfitRecord(divisibleAmount, channelRate, payChannelId, rate, profit, orderAmount, devideType, profitType, orderId, userId, account)
	if affected != 1 || err != nil {
		log.Log.Errorf("order_trace: add profit record fail, account:%s, err:%s", account, err)
		return errors.New("add profit record fail")
	}

	affected, err = svc.proxy.UpdateProxyBalance(profit, profit, account)
	if affected != 1 || err != nil {
		log.Log.Errorf("order_trace: update user balance fail, inviterId:%s, err:%s", account, err)
		return errors.New("update user balance fail")
	}

	return nil
}

func (svc *OrderModule) SetOrderSuccess(order *models.NftOrders) (int, int, string) {
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR, 0, ""
	}

	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_UNPAID, order.OrderId)

	cols := "pay_status, transaction, pay_time, update_at, pay_channel_id"
	order.PayStatus = consts.ORDER_TYPE_PAID
	now := int(time.Now().Unix())
	order.UpdateAt = now
	// 更新订单状态
	affected, err := svc.order.UpdateOrderInfo(condition, cols, order)
	if err != nil {
		log.Log.Errorf("order_trace: update order info fail, orderId:%s, err:%v", order.OrderId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_UPDATE_STATUS_FAIL, 0, ""
	}

	if affected != 1 {
		log.Log.Errorf("order_trace: update order info fail, affected:%d", affected)
		svc.Engine.Rollback()
		return errdef.ORDER_UPDATE_STATUS_FAIL, 0, ""
	}

	info, err := svc.order.GetOrderCollection(order.OrderId)
	if err != nil {
		log.Log.Errorf("order_trace: get order product list fail, orderId:%s, err:%s", order.OrderId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_PRODUCT_FAIL, 0, ""
	}

	if info == nil {
		svc.Engine.Rollback()
		return errdef.COLLECTION_NOT_EXISTS, 0, ""
	}

	collection, err := svc.collection.GetCollectionByItemId(info.ItemId)
	if collection == nil || err != nil {
		log.Log.Errorf("order_trace: get collection by itemId fail, itemId:%s, err:%s", info.ItemId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INFO_FAIL, 0, ""
	}

	// 更新销量
	//if _, err := svc.collection.UpdateCollectionSaleNum(collection.Id); err != nil {
	//	log.Log.Errorf("order_trace: update product info fail, id:%d, err:%s", collection.Id, err)
	//	svc.Engine.Rollback()
	//	return errdef.ORDER_REVIEW_FAIL, 0
	//}

	orderNum, err := svc.collection.SPopCastingOrderNum(info.ItemId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("order_trace: pop casting order num fail, orderId:%s, err:%s", order.OrderId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_REVIEW_FAIL, 0, ""
	}

	if err == redis.ErrNil {
		log.Log.Errorf("order_trace: stock not enough, orderId:%s, itemId:%s", order.OrderId, info.ItemId)
		svc.Engine.Rollback()
		return errdef.ORDER_REVIEW_FAIL, 0, ""
	}

	detail, err := svc.collection.GetCastingInfoByOrderNum(info.ItemId, orderNum)
	if err != nil {
		log.Log.Errorf("order_trace: get casting info by id fail, id:%d, err:%s", info.CastingId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_REVIEW_FAIL, orderNum, collection.ItemId
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		fmt.Printf("order_trace: invalid ownerType, ownerType:%d", detail.OwnerType)
		svc.Engine.Rollback()
		return errdef.ORDER_REVIEW_FAIL, orderNum, collection.ItemId
	}

	col := "casting_id, item_hash, item_no, order_num, create_at"
	info.CastingId = detail.Id
	info.OrderNum = detail.OrderNum
	info.ItemNo = detail.ItemNo
	info.ItemHash = detail.ItemHash
	info.CreateAt = int(time.Now().Unix())
	if _, err := svc.order.UpdateOrderCollection(col, info); err != nil {
		log.Log.Errorf("order_trace: update order collection fail, id:%d, err:%s", detail.Id, err)
		svc.Engine.Rollback()
		return errdef.ORDER_REVIEW_FAIL, orderNum, collection.ItemId
	}

	user := svc.user.FindUserByUserid(order.UserId)
	if user == nil {
		log.Log.Errorf("order_trace: find user by userId fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ORDER_REVIEW_FAIL, orderNum, collection.ItemId
	}

	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
		order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName), "购买藏品"); err != nil {
		log.Log.Errorf("order_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
			collection.ItemId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_REVIEW_FAIL, orderNum, collection.ItemId
	}

	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))
	if config.Global.CanReqBlockChain {
		// 请求区块链进行发放
		avataModel := avata.NewAvataModel()
		// 请求区块链进行转赠
		resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
			user.UserHash, detail.ItemHash, opId)
		if err != nil {
			log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				order.OrderId, config.Global.BlockChainDevUserHash, user.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
			//return errdef.ERROR
		}

		if resp.StatusCode != 200 {
			log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Status)
			//return errdef.ERROR
		}
	}

	tm := int(time.Now().Unix())
	record := &models.NftCirculationRecord{
		UserId:     detail.OwnerId,
		ToUserId:   order.UserId,
		RecordType: int(consts.TYPE_GRANT),
		CreateAt:   tm,
		UpdateAt:   tm,
		// todo:
		//TransferHash: txHash,
		CastingId: detail.Id,
		OrderId:   order.OrderId,
		TaskId:    opId,
	}

	// 添加转赠/交易记录
	if _, err := svc.collection.AddTransferRecord(record); err != nil {
		log.Log.Errorf("order_trace: add transfer record fail, userId:%s, id:%s, err:%s", order.UserId, detail.Id, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, collection.ItemId
	}

	cols = "receive_at, owner_id, owner_type, status"
	condition = fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, blockchain.DEVELOP_USER_ID)
	detail.Status = consts.IN_USED
	detail.ReceiveAt = tm
	detail.OwnerId = order.UserId
	detail.OwnerType = consts.OWNER_TYPE_USER
	// 修改铸造成功藏品的所有者
	if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
		log.Log.Errorf("order_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
			detail.Id, order.OrderId, err)
		svc.Engine.Rollback()
		return errdef.ERROR, orderNum, collection.ItemId
	}

	// 更新销量
	svc.collection.IncrCollectionSaleNumByRds(collection.ItemId, 1)
	log.Log.Infof("order_trace: order success, orderId:%s", order.OrderId)
	// 成功购买藏品事件
	//redisMq.PushEventMsg(redisMq.NewEvent(order.UserId, redisMq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now))

	if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(collection.ItemId),
		consts.EVENT_PURCHASED_COLLECTION, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("order_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
	}
	svc.Engine.Commit()

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("订单【%s】已补单藏品【%s】", order.OrderId, collection.CollectionName))
	return errdef.SUCCESS, orderNum, collection.ItemId
}

// 设置订单为退款状态
func (svc *OrderModule) SetOrderRefundStatus(param *morder.SetOrderRefundStatus) int {
	order, err := svc.order.GetOrder(param.OrderId)
	if err != nil {
		return errdef.ORDER_INFO_FAIL
	}

	if order == nil {
		return errdef.ORDER_NOT_EXISTS
	}

	if pCode := svc.QueryPaidStatus(order); pCode != errdef.SUCCESS {
		return pCode
	}

	condition := fmt.Sprintf("`order_id`='%s'", order.OrderId)
	cols := "pay_status, update_at"
	order.UpdateAt = int(time.Now().Unix())
	// 4 为已退款
	order.PayStatus = 4
	if _, err := svc.order.UpdateOrderInfo(condition, cols, order); err != nil {
		return errdef.ORDER_UPDATE_STATUS_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("将订单【%s】设置为已退款", order.OrderId))
	return errdef.SUCCESS
}

// 支付宝/微信 查询支付状态
func (svc *OrderModule) QueryPaidStatus(order *models.NftOrders) int {
	ok, err := svc.pay.GetPaymentChannelById(order.PayChannelId)
	if !ok || err != nil {
		log.Log.Errorf("order_trace: get payment channel fail, orderId:%s, ok:%v, err:%s", order.OrderId,
			ok, err)
		return errdef.ORDER_CAN_NOT_REVIEW
	}

	switch svc.pay.PayChannel.Identifier {
	case "alipay":
		alipayCli, err := alipay.NewAliPay(true, svc.pay.PayChannel.AppId, svc.pay.PayChannel.PrivateKey, "")
		if err != nil {
			log.Log.Errorf("order_trace: new alipay fail, err:%s", err)
			return errdef.ORDER_REQ_ALI_FAIL
		}

		alipayCli.OutTradeNo = order.OrderId
		rsp, errs := alipayCli.TradeQuery()
		if errs != nil {
			if rsp != nil {
				if rsp.Response.SubCode == "ACQ.TRADE_NOT_EXIST" {
					return errdef.ORDER_ALI_NOT_PAY
				}
			}

			log.Log.Errorf("order_trace: alipay trade query fail, orderId:%s, err:%s", order.OrderId, errs)
			return errdef.ORDER_REQ_ALI_FAIL
		}

		amount, err := strconv.ParseFloat(strings.Trim(rsp.Response.TotalAmount, " "), 64)
		if err != nil {
			log.Log.Errorf("order_trace: parse float fail, err:%s", err)
			return errdef.ORDER_REQ_ALI_FAIL
		}

		if int(amount*100) != order.PayAmount {
			log.Log.Error("order_trace: amount not match, orderAmount:%d, amount:%d",
				order.PayAmount, amount*100)
			return errdef.ORDER_REQ_ALI_FAIL
		}

		if rsp.Response.Code != "10000" {
			log.Log.Errorf("order_trace: request fail, orderId:%s, response:%+v", order.OrderId, rsp.Response)
			return errdef.ORDER_REQ_ALI_FAIL
		}

		if rsp.Response.TradeStatus != consts.TradeSuccess {
			log.Log.Errorf("order_trace: alipay order not pay, orderId:%s", order.OrderId)
			return errdef.ORDER_ALI_NOT_PAY
		}

		order.Transaction = rsp.Response.TradeNo
		payTime, _ := time.ParseInLocation("2006-01-02 15:04:05", rsp.Response.SendPayDate, time.Local)
		order.PayTime = int(payTime.Unix())

	case "weixin":
		wxCli := wechat.NewWechatPay(true, svc.pay.PayChannel.AppId, svc.pay.PayChannel.AppKey, svc.pay.PayChannel.AppSecret)
		wxCli.OutTradeNo = order.OrderId
		rsp, _, err := wxCli.TradeQuery()
		if err != nil {
			log.Log.Errorf("order_trace: wx trade query fail, orderId:%s, err:%s", order.OrderId, err)
			return errdef.ORDER_REQ_WX_FAIL
		}

		log.Log.Infof("order_trace: wx rsp:%+v", rsp)
		if rsp.ReturnCode != "SUCCESS" || rsp.ResultCode != "SUCCESS" {
			if rsp.ErrCode == "ORDERNOTEXIST" {
				return errdef.ORDER_WX_NOT_PAY
			}

			log.Log.Errorf("order_trace: request fail, orderId:%s, response:%+v", order.OrderId, rsp)
			return errdef.ORDER_REQ_WX_FAIL
		}

		totalFee, err := strconv.Atoi(rsp.TotalFee)
		if err != nil {
			return errdef.ORDER_REQ_WX_FAIL
		}

		if order.PayAmount != totalFee {
			log.Log.Error("order_trace: amount not match, orderAmount:%d, amount:%d",
				order.PayAmount, rsp.TotalFee)
			return errdef.ORDER_REQ_WX_FAIL
		}

		if rsp.TradeState != "SUCCESS" {
			log.Log.Errorf("order_trace: order not pay, orderId:%s", order.OrderId)
			return errdef.ORDER_WX_NOT_PAY
		}

		order.Transaction = rsp.TransactionId
		payTime, _ := time.ParseInLocation("20060102150405", rsp.TimeEnd, time.Local)
		order.PayTime = int(payTime.Unix())
	case "epay":
		cli := epay.NewPayClient("", svc.pay.PayChannel.AppSecret, svc.pay.PayChannel.AppId)
		param := epay.TradeQuery{
			MerchantId: svc.pay.PayChannel.AppId,
			OrderNo:    order.OrderId,
			Timestamp:  fmt.Sprint(time.Now().Unix()),
		}

		result, err := cli.TradeQuery(param)
		if err != nil {
			log.Log.Errorf("epay_trace: trade query fail, err:%s, result:%+v", err, result)
			return errdef.ORDER_REQ_EPAY_FAIL
		}

		if result.Code != 200 {
			log.Log.Errorf("epay_trace: trade query fail, code not 200, result:%+v", result)
			return errdef.ORDER_REQ_EPAY_FAIL
		}

		if result.Data == nil {
			log.Log.Errorf("epay_trace: trade query fail, data is null, result:%+v", result)
			return errdef.ORDER_REQ_EPAY_FAIL
		}

		bts, _ := util.JsonFast.Marshal(result.Data)
		res := &epay.QueryResp{}
		if err := util.JsonFast.Unmarshal(bts, res); err != nil {
			log.Log.Errorf("epay_trace: unmarshal query resp fail, err:%s, result:%+v", err, result)
			return errdef.ORDER_REQ_EPAY_FAIL
		}

		if res.OrderStatus != 3 {
			log.Log.Errorf("epay_trace: order not pay, orderId:%s", order.OrderId)
			return errdef.ORDER_EPAY_NOT_PAY
		}

	default:
		log.Log.Errorf("order_trace: invalid payChannel，identify:%s", svc.pay.PayChannel.Identifier)
		return errdef.INVALID_PARAMS
	}

	return errdef.SUCCESS
}
