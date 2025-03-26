package main

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/muser"
	"cmart-service/server/tools/alipay"
	"cmart-service/server/tools/wechat"
	"errors"
	"flag"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"strconv"
	"strings"
	"time"
)

var (
	server    = flag.String("svr", "", "-svr 指定服务器(本地(local)/测试服(test)/qa服(qa)/自定义(custom))")
	masterDb  = flag.String("m", "", "-m 主数据库地址")
	exec      = flag.String("e", "", "-e query 执行订单query")
	redisHost = flag.String("redis", "", "-redis redis地址")
	redisPwd  = flag.String("pwd", "", "-pwd redis pwd")
)

var notEnoughOrder map[string][]string
var successOrder map[string][]string
var doubleSpending []string

func init() {
	//blockchain.Init("http://10.1.3.20:8081", "Jp8OTFKeqBa5", "JUQlbNVKjn8LE7Sp")
	blockchain.Init("https://chain-gateway.onsea.art", "Jp8OTFKeqBa5", "JUQlbNVKjn8LE7Sp")
	notEnoughOrder = make(map[string][]string, 0)
	successOrder = make(map[string][]string, 0)
	doubleSpending = make([]string, 0)
}

func main() {
	flag.Parse()
	now := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("当前时间点:%s\n", now)
	switch *server {
	case "local":
		//dao.AppEngine = dao.InitXorm("okart_app_api:ZPXWe5OjbAJmNBQk@tcp(10.10.4.3:3306)/okart-app-api?charset=utf8mb4", "", "", nil, 128, 128)
	// qa服
	case "qa":
		dao.AppEngine = dao.InitXorm("root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4", "", "", nil, 128, 128)
		dao.InitRedis("10.1.3.12:6378", "")
	// 正式
	case "release":
		dao.AppEngine = dao.InitXorm("okart_app_api:ZPXWe5OjbAJmNBQk@tcp(10.10.4.3:3306)/okart-app-api?charset=utf8mb4", "", "", nil, 128, 128)
		dao.InitRedis("10.10.1.14:6379", "eiMWaYbnNvT7sr5k")
	// 自定义
	case "custom":
		dao.AppEngine = dao.InitXorm(fmt.Sprintf("%s", *masterDb), "", "", nil, 128, 128)
		dao.InitRedis(*redisHost, *redisPwd)
	default:
		fmt.Printf("unsupport svr flag:%s\nUSAGE: -svr=local | test | release | custom\n", *server)
		return
	}

	if *exec != "query" {
		fmt.Printf("unsupport exec flag:%s\nUSAGE: -e=query\n", *exec)
		return
	}

	var list []*models.NftOrders
	if err := dao.AppEngine.Where("pay_status=0 OR pay_status=1").Find(&list); err != nil {
		//fmt.Printf("err:%s", err)
		return
	}

	for _, order := range list {
		if order.PayChannelId > 2 {
			//fmt.Printf("orderId:%s", order.OrderId)
			continue
		}

		//if order.PayChannelId > 0 {
		//	if err := QueryByChannel(order); err != nil {
		//		fmt.Printf("query by channel err:%s", err)
		//		continue
		//	}
		//}
		//
		//if order.PayChannelId == 0 {
		if err := QueryAllChannel(order); err != nil {
			fmt.Printf("query by all channel err:%s", err)
			continue
		}
		//}

		fmt.Printf("\r\n订单已支付～ 订单id:%s, 第三方(微信/支付宝)交易id:%s, 当前支付状态:%d", order.OrderId, order.Transaction, order.PayStatus)
		code, orderNum := SetOrderSuccess(order)
		if code != errdef.SUCCESS && orderNum > 0 {
			fmt.Printf("订单复核失败～ 订单id:%s, 第三方(微信/支付宝)交易id:%s, 当前支付状态:%d", order.OrderId, order.Transaction, order.PayStatus)
			continue
		}

	}
	log.Log.Infof("\r\n成功复核的订单信息：%+v", successOrder)
	log.Log.Infof("\r\n库存不足无法复核的订单号：%+v", notEnoughOrder)
	log.Log.Infof("\r\n重复支付的订单号: +v", doubleSpending)

	return
}

func QueryAllChannel(order *models.NftOrders) error {
	aliPay := new(models.NftPaymentChannel)
	ok, err := dao.AppEngine.Where("status=0 AND id=1").Get(aliPay)
	if !ok || err != nil {
		return errors.New("fail")
	}

	if err := QueryAliPay(aliPay, order); err != nil {
		wxpay := new(models.NftPaymentChannel)
		ok, err = dao.AppEngine.Where("status=0 AND id=2").Get(wxpay)
		if !ok || err != nil {
			return errors.New("fail")
		}

		if err := QueryWxPay(wxpay, order); err != nil {
			return err
		} else {
			return nil
		}
	}

	wxpay := new(models.NftPaymentChannel)
	ok, err = dao.AppEngine.Where("status=0 AND id=2").Get(wxpay)
	if !ok || err != nil {
		return errors.New("fail")
	}

	if err := QueryWxPay(wxpay, order); err == nil {
		doubleSpending = append(doubleSpending, order.OrderId)
	}

	return nil

}

func QueryByChannel(order *models.NftOrders) error {
	payChannel := new(models.NftPaymentChannel)
	ok, err := dao.AppEngine.Where("status=0 AND id=?", order.PayChannelId).Get(payChannel)
	if !ok || err != nil {
		return errors.New("fail")
	}

	switch payChannel.Identifier {
	case "alipay":
		if err := QueryAliPay(payChannel, order); err != nil {
			return err
		}

	case "weixin":
		if err := QueryWxPay(payChannel, order); err != nil {
			return err
		}

	default:
		//fmt.Printf("order_trace: invalid payChannel，identify:%s", payChannel.Identifier)
	}

	return nil

}

func QueryAliPay(payChannel *models.NftPaymentChannel, order *models.NftOrders) error {
	alipayCli, err := alipay.NewAliPay(true, payChannel.AppId, payChannel.PrivateKey, "")
	if err != nil {
		return err
	}

	alipayCli.OutTradeNo = order.OrderId
	rsp, err := alipayCli.TradeQuery()
	if err != nil {
		//fmt.Printf("rsp:%+v", rsp)
		return errors.New("fail")
	}

	//amount, err := strconv.ParseFloat(strings.Trim(rsp.Response.TotalAmount, " "), 64)
	//if err != nil {
	//	//fmt.Printf("order_trace: parse float fail, err:%s", err)
	//	return errors.New("fail")
	//}

	if strings.Trim(rsp.Response.TotalAmount, " ") != fmt.Sprintf("%.2f", float64(order.PayAmount)/100) {
		//fmt.Printf("order_trace: amount not match, orderAmount:%d, amount:%d",
		//	order.PayAmount, amount * 100)
		return errors.New("fail")
	}

	if rsp.Response.Code != "10000" {
		//fmt.Printf("order_trace: request fail, orderId:%s, response:%+v", order.OrderId, rsp.Response)
		return errors.New("fail")
	}

	if rsp.Response.TradeStatus != consts.TradeSuccess {
		fmt.Printf("\r\n支付宝订单未支付～ 订单id:%s", order.OrderId)
		return errors.New("fail")
	}

	fmt.Printf("\r\n支付宝订单已付款~订单id:%s", order.OrderId)
	order.Transaction = rsp.Response.TradeNo
	payTime, _ := time.ParseInLocation("2006-01-02 15:04:05", rsp.Response.SendPayDate, time.Local)
	order.PayTime = int(payTime.Unix())
	return nil
}

func QueryWxPay(payChannel *models.NftPaymentChannel, order *models.NftOrders) error {
	wxCli := wechat.NewWechatPay(true, payChannel.AppId, payChannel.AppKey, payChannel.AppSecret)
	wxCli.OutTradeNo = order.OrderId
	rsp, _, err := wxCli.TradeQuery()
	if err != nil {
		//fmt.Printf("order_trace: wx trade query fail, orderId:%s, err:%s", order.OrderId, err)
		return err
	}

	fmt.Printf("\r\n%+v", rsp)
	totalFee, err := strconv.Atoi(rsp.TotalFee)
	if err != nil {
		return err
	}

	if order.PayAmount != totalFee {
		//fmt.Printf("order_trace: amount not match, orderAmount:%d, amount:%d",
		//	order.PayAmount, rsp.TotalFee)
		return errors.New("fail")
	}

	if rsp.ReturnCode != "SUCCESS" || rsp.ResultCode != "SUCCESS" {
		//fmt.Printf("order_trace: request fail, orderId:%s, response:%+v", order.OrderId, rsp)
		return errors.New("fail")
	}

	if rsp.TradeState != "SUCCESS" {
		fmt.Printf("\r\n微信订单未支付～订单id:%s", order.OrderId)
		return errors.New("fail")
	}

	fmt.Printf("\r\n微信订单已付款~订单id:%s", order.OrderId)
	order.Transaction = rsp.TransactionId
	payTime, _ := time.ParseInLocation("20060102150405", rsp.TimeEnd, time.Local)
	order.PayTime = int(payTime.Unix())
	return nil
}

func SetOrderSuccess(order *models.NftOrders) (int, int) {
	session := dao.AppEngine.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return errdef.ERROR, 0
	}
	condition := fmt.Sprintf("`order_id`='%s'", order.OrderId)

	cols := "pay_status, transaction, pay_time, update_at, pay_channel_id"
	order.PayStatus = consts.ORDER_TYPE_PAID
	now := int(time.Now().Unix())
	order.UpdateAt = now
	oModel := morder.NewOrderModel(session)
	// 更新订单状态
	affected, err := oModel.UpdateOrderInfo(condition, cols, order)
	if err != nil {
		fmt.Printf("order_trace: update order info fail, orderId:%s, err:%v", order.OrderId, err)
		session.Rollback()
		return errdef.ORDER_UPDATE_STATUS_FAIL, 0
	}

	if affected != 1 {
		fmt.Printf("order_trace: update order info fail, affected:%d", affected)
		session.Rollback()
		return errdef.ORDER_UPDATE_STATUS_FAIL, 0
	}

	info, err := oModel.GetOrderCollection(order.OrderId)
	if err != nil {
		fmt.Printf("order_trace: get order product list fail, orderId:%s, err:%s", order.OrderId, err)
		session.Rollback()
		return errdef.ORDER_PRODUCT_FAIL, 0
	}

	if info == nil {
		session.Rollback()
		return errdef.COLLECTION_NOT_EXISTS, 0
	}

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByItemId(info.ItemId)
	if collection == nil || err != nil {
		fmt.Printf("order_trace: get collection by itemId fail, itemId:%s, err:%s", info.ItemId, err)
		session.Rollback()
		return errdef.COLLECTION_INFO_FAIL, 0
	}

	// 更新销量
	//if _, err := cModel.UpdateCollectionSaleNum(collection.Id); err != nil {
	//	fmt.Printf("order_trace: update product info fail, id:%d, err:%s", collection.Id, err)
	//	session.Rollback()
	//	return errdef.ORDER_REVIEW_FAIL, 0
	//}
	orderNum, err := cModel.SPopSysCastingOrderNum(info.ItemId)
	if err != nil && err != redis.ErrNil {
		fmt.Printf("order_trace: pop casting order num fail, orderId:%s, err:%s", order.OrderId, err)
		session.Rollback()
		return errdef.ORDER_REVIEW_FAIL, 0
	}

	if err == redis.ErrNil {
		fmt.Printf("order_trace: stock not enough, orderId:%s, itemId:%s", order.OrderId, info.ItemId)
		notEnoughOrder[info.ItemId] = append(notEnoughOrder[info.ItemId], order.OrderId)
		session.Rollback()
		return errdef.ORDER_REVIEW_FAIL, 0
	}

	detail, err := cModel.GetCastingInfoByOrderNum(info.ItemId, orderNum)
	if err != nil {
		fmt.Printf("order_trace: get casting info by id fail, id:%d, err:%s", info.CastingId, err)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ORDER_REVIEW_FAIL, orderNum
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		fmt.Printf("order_trace: invalid ownerType, ownerType:%d", detail.OwnerType)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ERROR, orderNum
	}

	col := "order_num, casting_id, create_at"
	info.CastingId = detail.Id
	info.OrderNum = detail.OrderNum
	info.CreateAt = int(time.Now().Unix())
	if _, err := oModel.UpdateOrderCollection(col, info); err != nil {
		fmt.Printf("order_trace: update order collection fail, id:%d, err:%s", detail.Id, err)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ORDER_REVIEW_FAIL, orderNum
	}

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(order.UserId)
	if user == nil {
		fmt.Printf("order_trace: find user by userId fail, err:%s", err)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ORDER_REVIEW_FAIL, orderNum
	}

	tm := int(time.Now().Unix())
	record := &models.NftCirculationRecord{
		UserId:     detail.OwnerId,
		ToUserId:   order.UserId,
		RecordType: int(consts.TYPE_GRANT),
		CreateAt:   tm,
		UpdateAt:   tm,
		// todo:
		//TransferHash: util.GenSecret(util.MIX_MODE, 18),
		CastingId: detail.Id,
		OrderId:   order.OrderId,
	}

	// 添加转赠/交易记录
	if _, err := cModel.AddTransferRecord(record); err != nil {
		fmt.Printf("order_trace: add transfer record fail, userId:%s, id:%s, err:%s", order.UserId, detail.Id, err)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ORDER_REVIEW_FAIL, orderNum
	}

	cols = "receive_at, owner_id, owner_type, status"
	condition = fmt.Sprintf("id=%d", detail.Id)
	detail.Status = consts.IN_USED
	detail.ReceiveAt = tm
	detail.OwnerId = order.UserId
	detail.OwnerType = consts.OWNER_TYPE_USER
	// 修改铸造成功藏品的所有者
	if _, err := cModel.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
		fmt.Printf("order_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
			detail.Id, order.OrderId, err)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ORDER_REVIEW_FAIL, orderNum
	}

	//if _, err := cModel.UpdateCollectionSaleNum(collection.Id); err != nil {
	//	fmt.Printf("appPayCheck_trace: update product info fail, id:%d, err:%s", collection.Id, err)
	//	session.Rollback()
	//	cModel.SAddCastingOrderNum(info.BlindId, int64(orderNum))
	//	return errdef.ERROR, orderNum
	//}

	nModel := mnotify.NewNotifyModel(session)
	if _, err := nModel.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
		order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName), "购买藏品"); err != nil {
		fmt.Printf("order_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
			collection.ItemId, err)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ORDER_REVIEW_FAIL, orderNum
	}

	// 请求区块链进行发放
	resp, err := blockchain.BlockChain.Transfer("SHU8e5852c580a7575189de0e4f3e4d9a573c70b52124d7e64be550414cdf135838", user.UserHash, detail.ItemHash,
		"Wezgitw94hvltZEv", time.Now().Unix())
	if err != nil {
		fmt.Printf("order_trace: blockChain transfer fail, orderId:%s, toUserHash:%s, itemHash:%s, err:%s",
			order.OrderId, user.UserHash, detail.ItemHash, err)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ORDER_REVIEW_FAIL, orderNum
	}

	if resp.Code != 200 {
		fmt.Printf("order_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Msg)
		session.Rollback()
		cModel.SAddSysCastingOrderNum(info.ItemId, int64(orderNum))
		return errdef.ORDER_REVIEW_FAIL, orderNum
	}

	fmt.Printf("order_trace: order success, orderId:%s", order.OrderId)
	// 成功购买藏品事件
	//redisMq.PushEventMsg(redisMq.NewEvent(order.UserId, redisMq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now))

	//if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now), config.Global.PulsarPushTopic); err != nil {
	//	fmt.Printf("order_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
	//}
	if _, err := cModel.IncrCollectionSaleNumByRds(collection.ItemId, 1); err != nil {
		log.Log.Errorf("orderAsync_trace: update product info fail, itemId:%d, err:%s", info.ItemId, err)
	}

	successOrder[info.ItemId] = append(successOrder[info.ItemId], order.OrderId)
	session.Commit()
	return errdef.SUCCESS, orderNum
}
