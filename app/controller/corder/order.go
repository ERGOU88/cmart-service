package corder

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mblindbox"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/models/mdraw"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpay"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/mproxy"
	"cmart-service/server/models/msale"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/mwallet"
	"cmart-service/server/models/sms"
	"cmart-service/server/pulsarmq/protocol"
	"cmart-service/server/tools/epay"
	"cmart-service/server/tools/huifu"
	sandepay "cmart-service/server/tools/sande"
	"cmart-service/server/tools/yop"
	"encoding/json"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-pay/gopay"
	"github.com/go-xorm/xorm"
	"github.com/yop-platform/yop-go-sdk/yop/client"
	"github.com/yop-platform/yop-go-sdk/yop/constants"
	"github.com/yop-platform/yop-go-sdk/yop/request"
	"net/url"

	"cmart-service/server/models/avata"
	//mq "cmart-service/server/redismq/event"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/tools/alipay"
	"cmart-service/server/tools/apple"
	"cmart-service/server/tools/wechat"
	"cmart-service/server/util"
	utils "cmart-service/server/util"
	"errors"
	"strconv"
	"strings"
	"time"
)

type OrderModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	Order      *morder.OrderModel
	user       *muser.UserModel
	pay        *mpay.PayModel
	sms        *sms.SmsModel
	collection *mcollection.CollectionModel
	notify     *mnotify.NotifyModel
	draw       *mdraw.DrawModel
	promotion  *mpromotion.PromotionModel
	proxy      *mproxy.ProxyModel
	wallet     *mwallet.WalletModel
	sale       *msale.SaleModel
	//Wallet     *mwallet.WalletModel
	box    *mblindbox.BlindBoxModel
	coupon *mcoupon.CouponModel
	Redis  *dao.RedisDao
}

func New(c *gin.Context) OrderModule {
	socket := dao.AppEngine.NewSession()
	return OrderModule{
		context:    c,
		Order:      morder.NewOrderModel(socket),
		user:       muser.NewUserModel(socket),
		pay:        mpay.NewPayModel(socket),
		sms:        sms.NewSmsModel(),
		collection: mcollection.NewCollectionModel(socket),
		notify:     mnotify.NewNotifyModel(socket),
		draw:       mdraw.NewDrawModel(),
		promotion:  mpromotion.NewPromotionModel(socket),
		proxy:      mproxy.NewProxyModel(socket),
		wallet:     mwallet.NewWalletModel(socket),
		sale:       msale.NewSaleModel(socket),
		box:        mblindbox.NewBlindBoxModel(socket),
		coupon:     mcoupon.NewCouponModel(socket),
		//Wallet:     mwallet.NewWalletModel(socket),
		Engine: socket,
		Redis:  dao.NewRedisDao(),
	}
}

// 支付宝通知
func (svc *OrderModule) AliPayNotify(params url.Values) int {
	status := strings.Trim(params.Get("trade_status"), " ")
	if status != consts.TradeSuccess {
		return errdef.SUCCESS
	}

	orderId := params.Get("out_trade_no")
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("aliNotify_trace: get Order fail, orderId:%s, err:%s", orderId, err)
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			log.Log.Infof("aliNotify_trace: get Order by redis, orderId:%s", orderId)
			if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
				log.Log.Errorf("aliNotify_trace: set receive receipt status fail, orderId:%s, err:%s", orderId, err)
				return errdef.ERROR
			}

			svc.Order.RemoveOrderId(orderId)
		}

		return errdef.ERROR
	}

	payTime, _ := time.ParseInLocation("2006-01-02 15:04:05", params.Get("gmt_payment"), time.Local)
	tradeNo := params.Get("trade_no")

	switch status {
	case consts.TradeSuccess:
		switch order.PayStatus {
		// 待支付状态
		case consts.ORDER_TYPE_WAIT:
			//amount, err := strconv.ParseFloat(strings.Trim(params.Get("total_amount"), " "), 64)
			//if err != nil {
			//	log.Log.Errorf("aliNotify_trace: parse float fail, err:%s", err)
			//	return errdef.ERROR
			//}

			if strings.Trim(params.Get("total_amount"), " ") != fmt.Sprintf("%.2f", float64(order.PayAmount)/100) {
				log.Log.Errorf("aliNotify_trace: amount not match, orderAmount:%d, total_amount:%s",
					order.PayAmount, strings.Trim(params.Get("total_amount"), " "))
				return errdef.ERROR
			}

			if err := svc.Engine.Begin(); err != nil {
				return errdef.ERROR
			}

			// 1 支付宝
			order.PayChannelId = 1
			if code := svc.OrderSuccessProcess(order, tradeNo, int(payTime.Unix())); code != errdef.SUCCESS {
				svc.Engine.Rollback()
				return code
			}

			// 分润
			if err := svc.OrderProfit(order); err != nil {
				log.Log.Errorf("aliNotify_trace: Order profit fail, Order:%+v, err:%s", order, err)
			}

			svc.Engine.Commit()
		case consts.ORDER_TYPE_UNPAID:
			return errdef.SUCCESS

		default:
			return errdef.ERROR
		}

	case consts.TradeClosed:
		log.Log.Debug("trade closed, order_id:%v", orderId)
	case consts.WaitBuyerPay:
		log.Log.Debug("wait buyer pay, order_id:%v", orderId)
	case consts.TradeFinished:
		log.Log.Debug("trade finished, order_id:%v", orderId)
	}

	return errdef.SUCCESS
}

func (svc *OrderModule) WechatPayNotify(orderId, tradeNo, totalFee string, payTm int64) int {
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("wxNotify_trace: get Order fail, orderId:%s, err:%s", orderId, err)
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			log.Log.Infof("wxNotify_trace: get Order by redis, orderId:%s", orderId)
			if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
				log.Log.Errorf("wxNotify_trace: set receive receipt status fail, orderId:%s, err:%s", orderId, err)
				return errdef.ERROR
			}

			svc.Order.RemoveOrderId(orderId)
		}

		return errdef.ORDER_NOT_EXISTS
	}

	switch order.PayStatus {
	// 待支付状态
	case consts.ORDER_TYPE_WAIT:
		amount, err := strconv.Atoi(totalFee)
		if err != nil {
			log.Log.Errorf("wxNotify_trace: parse float fail, err:%s", err)
			return errdef.ERROR
		}

		if amount != order.PayAmount {
			log.Log.Error("wxNotify_trace: amount not match, orderAmount:%d, amount:%d",
				order.PayAmount, amount)
			return errdef.ERROR
		}

		if err := svc.Engine.Begin(); err != nil {
			return errdef.ERROR
		}

		// 2 微信
		order.PayChannelId = 2
		if code := svc.OrderSuccessProcess(order, tradeNo, int(payTm)); code != errdef.SUCCESS {
			svc.Engine.Rollback()
			return code
		}

		// 分润
		if err := svc.OrderProfit(order); err != nil {
			log.Log.Errorf("wxNotify_trace: Order profit fail, Order:%+v, err:%s", order, err)
		}

		svc.Engine.Commit()

	case consts.ORDER_TYPE_UNPAID:
		return errdef.SUCCESS
	default:
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *OrderModule) EPayNotify(params url.Values) int {
	status := strings.Trim(params.Get("order_status"), " ")
	log.Log.Infof("epay_trace: status:%s", status)
	if status != "3" {
		return errdef.SUCCESS
	}

	userId := params.Get("user_id")
	if userId != "" {
		user := svc.user.FindUserByUserid(userId)
		if user == nil {
			log.Log.Errorf("epay_trace: find user by userId fail, userId:%s", userId)
			return errdef.USER_NOT_EXISTS
		}
	}

	orderId := params.Get("order_no")
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("epayNotify_trace: get Order fail, orderId:%s, err:%s", orderId, err)
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			log.Log.Infof("epayNotify_trace: get Order by redis, orderId:%s", orderId)
			if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
				log.Log.Errorf("epayNotify_trace: set receive receipt status fail, orderId:%s, err:%s", orderId, err)
				return errdef.ERROR
			}

			if res.UserId != userId {
				log.Log.Errorf("epayNotify_trace: userId not match, res.UserId:%s, userId:%s", res.UserId, userId)
				return errdef.ERROR
			}
			svc.Order.RemoveOrderId(orderId)
		}

		return errdef.ERROR
	}

	if userId != "" {
		if order.UserId != userId {
			log.Log.Errorf("epayNotify_trace: userId not match, Order.UserId:%s, userId:%s", order.UserId, userId)
			return errdef.ERROR
		}
	}

	//payTime, _ := time.ParseInLocation("2006-01-02 15:04:05", params.Get("timestamp"), time.Local)
	payTime, err := util.StringToInt(params.Get("time"))
	if err != nil {
		log.Log.Errorf("epayNotify_trace: get pay time fail, timestamp:%s, err:%s", params.Get("time"), err)
	}

	tradeNo := orderId
	switch status {
	// 3 支付成功
	case "3":
		switch order.PayStatus {
		// 待支付状态
		case consts.ORDER_TYPE_WAIT:
			//amount, err := strconv.ParseFloat(strings.Trim(params.Get("amount"), " "), 64)
			//if err != nil {
			//	log.Log.Errorf("epayNotify_trace: parse float fail, err:%s", err)
			//	return errdef.ERROR
			//}

			if strings.Trim(params.Get("amount"), " ") != fmt.Sprintf("%.2f", float64(order.PayAmount)/100) {
				log.Log.Error("epayNotify_trace: amount not match, orderAmount:%d, amount:%s",
					order.PayAmount, strings.Trim(params.Get("amount"), " "))
				return errdef.ERROR
			}

			if err := svc.Engine.Begin(); err != nil {
				return errdef.ERROR
			}

			// 7 易联
			order.PayChannelId = consts.EPAY_ID
			if code := svc.OrderSuccessProcess(order, tradeNo, payTime); code != errdef.SUCCESS {
				svc.Engine.Rollback()
				return code
			}

			// 分润
			if err := svc.OrderProfit(order); err != nil {
				log.Log.Errorf("epayNotify_trace: Order profit fail, Order:%+v, err:%s", order, err)
			}

			svc.Engine.Commit()
		case consts.ORDER_TYPE_UNPAID, consts.ORDER_TYPE_PAID:
			return errdef.SUCCESS

		default:
			return errdef.ERROR
		}

	}

	return errdef.SUCCESS
}

// 批量购订单成功处理流程
func (svc *OrderModule) BulkOrderSuccessProcess(order *models.NftOrders, tradeNo string, payTm int) int {
	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)

	cols := "pay_status, transaction, pay_time, update_at,platform_commission, pay_channel_id,platform_fee"
	order.PayStatus = consts.ORDER_TYPE_PAID
	now := int(time.Now().Unix())
	order.UpdateAt = now
	order.Transaction = tradeNo
	order.PayTime = payTm

	products, err := svc.Order.GetOrderProducts(order.OrderId)
	if err != nil {
		log.Log.Errorf("bulk_trace: get Order products fail, orderId:%s, err:%s", order.OrderId, err)
		return errdef.ERROR
	}

	if products == nil {
		log.Log.Errorf("bulk_trace: get Order products fail, orderId:%s, err:%s", order.OrderId, err)
		return errdef.ERROR
	}

	for _, item := range products {
		order.PlatformCommission += item.PlatformCommission
	}

	// 更新订单状态
	affected, err := svc.Order.UpdateOrderInfo(condition, cols, order)
	if err != nil {
		log.Log.Errorf("bulk_trace: update Order info fail, orderId:%s, err:%v", order.OrderId, err)
		return errdef.ERROR
	}

	if affected != 1 {
		log.Log.Errorf("bulk_trace: update Order info fail, affected:%d", affected)
		return errdef.ERROR
	}

	if err := svc.PushBulkPurchaseEvent(order.OrderId, order.UserId, now); err != nil {
		log.Log.Errorf("bulk_trace: push bulk purchase event fail, orderId:%s, err:%s", order.OrderId, err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

// 批量购买发货
func (svc *OrderModule) BulkPurchaseDelivery(order *models.NftOrders) int {
	products, err := svc.Order.GetOrderProducts(order.OrderId)
	if err != nil {
		log.Log.Errorf("bulk_trace: get order products, orderId:%s", order.OrderId)
		return errdef.ERROR
	}

	buyer := svc.user.FindUserByUserid(order.UserId)
	if buyer == nil {
		log.Log.Errorf("bulk_trace: find user by userId fail, err:%s", err)
		return errdef.ERROR
	}

	collection, err := svc.collection.GetCollectionByItemId(order.ItemId)
	if collection == nil || err != nil {
		log.Log.Errorf("bulk_trace: get collection by itemId fail, itemId:%s, err:%s", order.ItemId, err)
		return errdef.ERROR
	}

	now := int(time.Now().Unix())
	for _, info := range products {
		switch order.OrderType {
		case 0:
			detail, err := svc.collection.GetCastingInfoById(fmt.Sprint(info.CastingId))
			if err != nil {
				log.Log.Errorf("bulk_trace: get casting info by id fail, id:%d, err:%s", info.CastingId, err)
				return errdef.ERROR
			}

			if detail == nil {
				log.Log.Errorf("bulk_trace: get casting info by id fail, id:%s, err:%s", info.CastingId, err)
				return errdef.ERROR
			}

			recordType := consts.TYPE_SECONDARY
			if order.ProductType == 0 {
				if detail.OwnerType != consts.OWNER_TYPE_DEV {
					log.Log.Errorf("bulk_trace: ownerType not developer, orderId:%s, userId:%s, casting_id:%s, itemId:%s, info:%+v",
						order.OrderId, order.UserId, detail.Id, detail.ItemId, detail)
					return errdef.ERROR
				}

				recordType = consts.TYPE_GRANT
			}

			opId := order.OrderId
			items, err := svc.collection.GetNotReqBlockchainItem()
			if err != nil {
				log.Log.Errorf("bulk_trace: get not req block chain item fail, err:%s", err)
			}
			if len(items) > 0 {
				for _, val := range items {
					if val == detail.ItemId {
						opId = ""
						break
					}
				}
			}

			if config.Global.CanReqBlockChain && opId != "" {
				// 请求区块链进行发放
				avataModel := avata.NewAvataModel()
				switch order.ProductType {
				//case 0:
				//	ownerId = blockchain.DEVELOP_USER_ID
				//	// 请求区块链进行转赠
				//	resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
				//		user.UserHash, detail.ItemHash, opId)
				//	if err != nil {
				//		log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				//			order.OrderId, config.Global.BlockChainDevUserHash, user.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
				//		//return errdef.ERROR
				//	}
				//
				//	if resp.StatusCode != 200 {
				//		log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Status)
				//		//return errdef.ERROR
				//	}

				case 1:
					user := svc.user.FindUserByUserid(detail.OwnerId)
					if user == nil {
						log.Log.Errorf("bulk_trace: user not found, userId:%s", detail.OwnerId)
						return errdef.USER_NOT_EXISTS
					}

					//ownerId = detail.OwnerId

					hashAddr := user.UserHash
					//toUser := svc.user.FindUserByUserid(order.UserId)
					//if toUser == nil {
					//	log.Log.Errorf("bulk_trace: user not found, ownerId:%s", order.UserId)
					//	return errdef.USER_NOT_EXISTS
					//}

					toUserHash := buyer.UserHash
					// 请求区块链进行转赠
					resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, hashAddr,
						toUserHash, detail.ItemHash, opId)
					if err != nil {
						log.Log.Errorf("bulk_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
							order.OrderId, hashAddr, toUserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
						//return errdef.ERROR
					}

					if resp.StatusCode != 200 {
						log.Log.Errorf("bulk_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Status)
						//return errdef.ERROR
					}

				}
			}

			tm := int(time.Now().Unix())
			record := &models.NftCirculationRecord{
				UserId:     detail.OwnerId,
				ToUserId:   order.UserId,
				RecordType: int(recordType),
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
				log.Log.Errorf("bulk_trace: add transfer record fail, userId:%s, id:%s, err:%s", order.UserId, detail.Id, err)
				return errdef.COLLECTION_TRANSFER_RECORD_FAIL
			}

			cols := "receive_at, owner_id, owner_type, status,sale_record_id,price"
			condition := fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, detail.OwnerId)
			detail.Status = consts.IN_USED
			detail.ReceiveAt = tm
			detail.OwnerId = order.UserId
			detail.OwnerType = buyer.AccountType
			detail.SaleRecordId = info.ConsignmentSaleId
			detail.Price = int64(info.CurPrice)
			// 修改铸造成功藏品的所有者
			if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
				log.Log.Errorf("bulk_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
					detail.Id, order.OrderId, err)
				return errdef.ERROR
			}
			//将售卖商品改成已售出
			if order.ProductType == 1 {
				if err := svc.sale.SaleOut(fmt.Sprint(info.ConsignmentSaleId)); err != nil {
					log.Log.Errorf("bulk_trace: update SaleOut  info fail, id:%d, orderId:%s, err:%s",
						detail.Id, order.OrderId, err)
					return errdef.ERROR
				}
			}

			if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
				order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName), "购买藏品"); err != nil {
				log.Log.Errorf("bulk_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
					collection.ItemId, err)
				return errdef.ERROR
			}

			log.Log.Infof("bulk_trace: Order success, orderId:%s", order.OrderId)
			// 成功购买藏品事件
			//mq.PushEventMsg(mq.NewEvent(Order.UserId, mq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now))
			if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(collection.ItemId),
				consts.EVENT_PURCHASED_COLLECTION, now), config.Global.PulsarPushTopic,
				config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
				log.Log.Errorf("bulk_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
			}

			//if order.ProductType == 0 {
			//	// 更新redis销量
			//	svc.collection.IncrCollectionSaleNumByRds(collection.ItemId, 1)
			//}

			//case 1:
			//	box, err := svc.box.GetBlindBoxByBlindId(info.ItemId)
			//	if box == nil || err != nil {
			//		log.Log.Errorf("order_trace: get collection by itemId fail, itemId:%s, err:%s", info.ItemId, err)
			//		return errdef.ERROR
			//	}
			//
			//	detail, err := svc.box.GetCastingInfoById(fmt.Sprint(info.CastingId))
			//	if err != nil {
			//		log.Log.Errorf("order_trace: get casting info by id fail, id:%d, err:%s", info.CastingId, err)
			//		return errdef.ERROR
			//	}
			//
			//	if detail == nil {
			//		log.Log.Errorf("order_trace: get casting info by id fail, id:%s, err:%s", info.CastingId, err)
			//		return errdef.ERROR
			//	}
			//
			//	recordType := consts.TYPE_SECONDARY
			//	if order.ProductType == 0 {
			//		if detail.OwnerType != consts.OWNER_TYPE_DEV {
			//			log.Log.Errorf("order_trace: ownerType not developer, orderId:%s, userId:%s, casting_id:%s, itemId:%s, info:%+v",
			//				order.OrderId, order.UserId, detail.Id, detail.BlindId, detail)
			//			return errdef.ERROR
			//		}
			//
			//		recordType = consts.TYPE_GRANT
			//	}
			//
			//	user := svc.user.FindUserByUserid(order.UserId)
			//	if user == nil {
			//		log.Log.Errorf("order_trace: find user by userId fail, err:%s", err)
			//		return errdef.ERROR
			//	}
			//
			//	opId := order.OrderId
			//
			//	tm := int(time.Now().Unix())
			//	record := &models.NftBlindCirculationRecord{
			//		UserId:     detail.OwnerId,
			//		ToUserId:   order.UserId,
			//		RecordType: int(recordType),
			//		CreateAt:   tm,
			//		UpdateAt:   tm,
			//		BlindId:    order.ItemId,
			//		// todo:
			//		//TransferHash: txHash,
			//		CastingId: detail.Id,
			//		OrderId:   order.OrderId,
			//		TaskId:    opId,
			//	}
			//
			//	// 添加转赠/交易记录
			//	if _, err := svc.box.AddTransferRecord(record); err != nil {
			//		log.Log.Errorf("order_trace: add transfer record fail, userId:%s, id:%s, err:%s", order.UserId, detail.Id, err)
			//		return errdef.COLLECTION_TRANSFER_RECORD_FAIL
			//	}
			//
			//	cols := "receive_at, owner_id, owner_type, status,sale_record_id,price"
			//	condition := fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, detail.OwnerId)
			//	detail.Status = consts.IN_USED
			//	detail.ReceiveAt = tm
			//	detail.OwnerId = order.UserId
			//	detail.OwnerType = user.AccountType
			//	detail.SaleRecordId = order.ConsignmentSaleId
			//	detail.Price = int64(order.PayAmount)
			//	// 修改铸造成功盲盒的所有者
			//	if _, err := svc.box.UpdateBlindBoxCastingInfo(cols, condition, detail); err != nil {
			//		log.Log.Errorf("order_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
			//			detail.Id, order.OrderId, err)
			//		return errdef.ERROR
			//	}
			//	//将售卖商品改成已售出
			//	if order.ProductType == 1 {
			//		if err := svc.box.SaleOut(fmt.Sprint(order.ConsignmentSaleId)); err != nil {
			//			log.Log.Errorf("order_trace: update SaleOut  info fail, id:%d, orderId:%s, err:%s",
			//				detail.Id, order.OrderId, err)
			//			return errdef.ERROR
			//		}
			//	}
			//
			//	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
			//		order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, box.BlindName), "购买盲盒"); err != nil {
			//		log.Log.Errorf("order_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
			//			info.ItemId, err)
			//		return errdef.ERROR
			//	}
			//
			//	// 删除预购信息
			//	if _, err := svc.Order.DelOrderPreInfo(order.UserId); err != nil {
			//		log.Log.Errorf("order_trace: del Order pre info fail, userId:%s, orderId:%s, err:%s",
			//			order.UserId, order.OrderId, err)
			//	}
			//
			//	// 删除redis缓存的订单信息
			//	if _, err := svc.Order.DelOrderInfoByRds(order.OrderId); err != nil {
			//		log.Log.Errorf("order_trace: del Order info by rds fail, userId:%s, orderId:%s, err:%s", order.UserId, order.OrderId, err)
			//	}
			//
			//	log.Log.Infof("order_trace: Order success, orderId:%s", order.OrderId)
			//	// 成功购买盲盒事件
			//	//mq.PushEventMsg(mq.NewEvent(Order.UserId, mq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now))
			//	if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(box.BlindId),
			//		consts.EVEMT_PURCHASE_BLIND_BOX, now), config.Global.PulsarPushTopic,
			//		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
			//		log.Log.Errorf("order_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
			//	}
			//
			//	if order.ProductType == 0 {
			//		// 更新redis销量
			//		svc.collection.IncrCollectionSaleNumByRds(box.BlindId, 1)
			//	}
		}

	}

	// 删除预购信息
	if _, err := svc.Order.DelOrderPreInfo(order.UserId); err != nil {
		log.Log.Errorf("bulk_trace: del Order pre info fail, userId:%s, orderId:%s, err:%s",
			order.UserId, order.OrderId, err)
	}

	// 删除redis缓存的订单信息
	if _, err := svc.Order.DelOrderInfoByRds(order.OrderId); err != nil {
		log.Log.Errorf("bulk_trace: del Order info by rds fail, userId:%s, orderId:%s, err:%s", order.UserId, order.OrderId, err)
	}

	svc.Order.RemoveOrderId(order.OrderId)

	// 清理记录的未支付次数
	if order.ProductType == 1 {
		dt := time.Now().Format(consts.FORMAT_DATE_HOUR)
		if _, err := svc.CleanNotPayTimes(order.UserId, dt); err != nil {
			log.Log.Errorf("forbid_trace: clean not pay times fail, userId:%s, err:%s", order.UserId, err)
		}

		if _, err := svc.DelForbidStatus(order.UserId); err != nil {
			log.Log.Errorf("forbid_trace: del forbid status fail, userId:%s, err:%s", order.UserId, err)
		}
	}

	return errdef.SUCCESS
}

func (svc *OrderModule) OrderSuccessProcess(order *models.NftOrders, tradeNo string, payTm int) int {
	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)

	cols := "pay_status, transaction, pay_time, update_at,platform_commission, pay_channel_id,platform_fee,extra"
	order.PayStatus = consts.ORDER_TYPE_PAID
	now := int(time.Now().Unix())
	order.UpdateAt = now
	order.Transaction = tradeNo
	order.PayTime = payTm
	extra := morder.OrderResp{}
	var tee int
	json.Unmarshal([]byte(order.Extra), &extra)
	if order.ProductType == 1 && extra.SalerAccountType == 1 {
		//如果是二级市场且售卖方是官方用户则手续费流水 为全部支付金额
		tee = order.PayAmount
	} else {
		//否则是普通用户购买 或者一级市场统一按照5%记录手续费
		tee = int(float64(order.PayAmount) * 0.05)
	}

	// 如果是二级市场订单 && 使用的杉德钱包支付
	if order.ProductType == 1 && order.PayChannelId == consts.WALLET_SANDE {
		cols = "pay_status, transaction, pay_time, update_at,platform_commission, pay_channel_id,platform_fee,divide_order_id,divide_status,divide_detail,extra"
	}

	order.PlatformCommission = tee
	// 更新订单状态
	affected, err := svc.Order.UpdateOrderInfo(condition, cols, order)
	if err != nil {
		log.Log.Errorf("order_trace: update Order info fail, orderId:%s, err:%v", order.OrderId, err)
		return errdef.ERROR
	}

	if affected != 1 {
		log.Log.Errorf("order_trace: update Order info fail, affected:%d", affected)
		return errdef.ERROR
	}

	info, err := svc.Order.GetOrderCollection(order.OrderId)
	if err != nil {
		log.Log.Errorf("order_trace: get Order product list fail, orderId:%s, err:%s", order.OrderId, err)
		return errdef.ERROR
	}

	if info == nil {
		return errdef.ERROR
	}

	// 更新销量
	//if _, err := svc.collection.UpdateCollectionSaleNum(collection.Id); err != nil {
	//	log.Log.Errorf("order_trace: update product info fail, id:%d, err:%s", collection.Id, err)
	//	return errdef.ERROR
	//}

	switch order.OrderType {
	case 0:
		collection, err := svc.collection.GetCollectionByItemId(info.ItemId)
		if collection == nil || err != nil {
			log.Log.Errorf("order_trace: get collection by itemId fail, itemId:%s, err:%s", info.ItemId, err)
			return errdef.ERROR
		}

		detail, err := svc.collection.GetCastingInfoById(fmt.Sprint(info.CastingId))
		if err != nil {
			log.Log.Errorf("order_trace: get casting info by id fail, id:%d, err:%s", info.CastingId, err)
			return errdef.ERROR
		}

		if detail == nil {
			log.Log.Errorf("order_trace: get casting info by id fail, id:%s, err:%s", info.CastingId, err)
			return errdef.ERROR
		}

		recordType := consts.TYPE_SECONDARY
		if order.ProductType == 0 {
			if detail.OwnerType != consts.OWNER_TYPE_DEV {
				log.Log.Errorf("appPayCheck_trace: ownerType not developer, orderId:%s, userId:%s, casting_id:%s, itemId:%s, info:%+v",
					order.OrderId, order.UserId, detail.Id, detail.ItemId, detail)
				return errdef.ERROR
			}

			recordType = consts.TYPE_GRANT
		}

		user := svc.user.FindUserByUserid(order.UserId)
		if user == nil {
			log.Log.Errorf("order_trace: find user by userId fail, err:%s", err)
			return errdef.ERROR
		}

		//txHash := ""
		//if config.Global.CanReqBlockChain {
		//	// 请求区块链进行发放
		//	resp, err := blockchain.BlockChain.Transfer(config.Global.BlockChainDevUserHash, user.UserHash, detail.BlindHash,
		//		config.Global.BlockChainDevSecret, time.Now().Unix())
		//	if err != nil {
		//		log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
		//			Order.OrderId, config.Global.BlockChainDevUserHash, user.UserHash, detail.BlindHash, config.Global.BlockChainDevSecret, err)
		//		//return errdef.ERROR
		//	}
		//
		//	if resp != nil {
		//		if resp.Code != 200 {
		//			log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, msg: %s", Order.OrderId, resp.Msg)
		//			//return errdef.ERROR
		//		}
		//
		//		txHash = resp.Data.TxHash
		//	}
		//}

		opId := order.OrderId
		items, err := svc.collection.GetNotReqBlockchainItem()
		if err != nil {
			log.Log.Errorf("collection_trace: get not req block chain item fail, err:%s", err)
		}
		if len(items) > 0 {
			for _, val := range items {
				if val == detail.ItemId {
					opId = ""
					break
				}
			}
		}

		ownerId := ""
		switch order.ProductType {
		case 0:
			ownerId = blockchain.DEVELOP_USER_ID
		case 1:
			ownerId = detail.OwnerId
		}
		if config.Global.CanReqBlockChain && opId != "" {
			// 请求区块链进行发放
			avataModel := avata.NewAvataModel()
			switch order.ProductType {
			case 0:
				ownerId = blockchain.DEVELOP_USER_ID
				// 请求区块链进行转赠
				resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
					user.UserHash, detail.ItemHash, opId)
				if err != nil {
					log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
						order.OrderId, config.Global.BlockChainDevUserHash, user.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
					//return errdef.ERROR
				}

				if resp != nil && resp.StatusCode != 200 {
					log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Status)
					//return errdef.ERROR
				}

			case 1:
				user := svc.user.FindUserByUserid(detail.OwnerId)
				if user == nil {
					log.Log.Errorf("order_trace: user not found, userId:%s", detail.OwnerId)
					return errdef.USER_NOT_EXISTS
				}

				ownerId = detail.OwnerId

				hashAddr := user.UserHash
				toUser := svc.user.FindUserByUserid(order.UserId)
				if toUser == nil {
					log.Log.Errorf("order_trace: user not found, ownerId:%s", order.UserId)
					return errdef.USER_NOT_EXISTS
				}

				toUserHash := toUser.UserHash
				// 请求区块链进行转赠
				resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, hashAddr,
					toUserHash, detail.ItemHash, opId)
				if err != nil {
					log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
						order.OrderId, hashAddr, toUserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
					//return errdef.ERROR
				}

				if resp.StatusCode != 200 {
					log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Status)
					//return errdef.ERROR
				}

			}
		}

		tm := int(time.Now().Unix())
		record := &models.NftCirculationRecord{
			UserId:     detail.OwnerId,
			ToUserId:   order.UserId,
			RecordType: int(recordType),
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
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL
		}

		cols = "receive_at, owner_id, owner_type, status,sale_record_id,price"
		condition = fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, ownerId)
		detail.Status = consts.IN_USED
		detail.ReceiveAt = tm
		detail.OwnerId = order.UserId
		detail.OwnerType = user.AccountType
		detail.SaleRecordId = order.ConsignmentSaleId
		detail.Price = int64(order.PayAmount)
		// 修改铸造成功藏品的所有者
		if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
			log.Log.Errorf("order_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
				detail.Id, order.OrderId, err)
			return errdef.ERROR
		}
		//将售卖商品改成已售出
		if order.ProductType == 1 {
			if err := svc.sale.SaleOut(fmt.Sprint(order.ConsignmentSaleId)); err != nil {
				log.Log.Errorf("order_trace: update SaleOut  info fail, id:%d, orderId:%s, err:%s",
					detail.Id, order.OrderId, err)
				return errdef.ERROR
			}
		}

		if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
			order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName), "购买藏品"); err != nil {
			log.Log.Errorf("order_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
				collection.ItemId, err)
			return errdef.ERROR
		}

		// 删除预购信息
		if _, err := svc.Order.DelOrderPreInfo(order.UserId); err != nil {
			log.Log.Errorf("order_trace: del Order pre info fail, userId:%s, orderId:%s, err:%s",
				order.UserId, order.OrderId, err)
		}

		// 删除redis缓存的订单信息
		if _, err := svc.Order.DelOrderInfoByRds(order.OrderId); err != nil {
			log.Log.Errorf("order_trace: del Order info by rds fail, userId:%s, orderId:%s, err:%s", order.UserId, order.OrderId, err)
		}

		log.Log.Infof("order_trace: Order success, orderId:%s", order.OrderId)
		// 成功购买藏品事件
		//mq.PushEventMsg(mq.NewEvent(Order.UserId, mq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now))
		if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(collection.ItemId),
			consts.EVENT_PURCHASED_COLLECTION, now), config.Global.PulsarPushTopic,
			config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
			log.Log.Errorf("order_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
		}

		if order.ProductType == 0 {
			// 更新redis销量
			svc.collection.IncrCollectionSaleNumByRds(collection.ItemId, 1)
		}

	case 1:
		box, err := svc.box.GetBlindBoxByBlindId(info.ItemId)
		if box == nil || err != nil {
			log.Log.Errorf("order_trace: get collection by itemId fail, itemId:%s, err:%s", info.ItemId, err)
			return errdef.ERROR
		}

		detail, err := svc.box.GetCastingInfoById(fmt.Sprint(info.CastingId))
		if err != nil {
			log.Log.Errorf("order_trace: get casting info by id fail, id:%d, err:%s", info.CastingId, err)
			return errdef.ERROR
		}

		if detail == nil {
			log.Log.Errorf("order_trace: get casting info by id fail, id:%s, err:%s", info.CastingId, err)
			return errdef.ERROR
		}

		recordType := consts.TYPE_SECONDARY
		if order.ProductType == 0 {
			if detail.OwnerType != consts.OWNER_TYPE_DEV {
				log.Log.Errorf("order_trace: ownerType not developer, orderId:%s, userId:%s, casting_id:%s, itemId:%s, info:%+v",
					order.OrderId, order.UserId, detail.Id, detail.BlindId, detail)
				return errdef.ERROR
			}

			recordType = consts.TYPE_GRANT
		}

		user := svc.user.FindUserByUserid(order.UserId)
		if user == nil {
			log.Log.Errorf("order_trace: find user by userId fail, err:%s", err)
			return errdef.ERROR
		}

		opId := order.OrderId

		tm := int(time.Now().Unix())
		record := &models.NftBlindCirculationRecord{
			UserId:     detail.OwnerId,
			ToUserId:   order.UserId,
			RecordType: int(recordType),
			CreateAt:   tm,
			UpdateAt:   tm,
			BlindId:    order.ItemId,
			// todo:
			//TransferHash: txHash,
			CastingId: detail.Id,
			OrderId:   order.OrderId,
			TaskId:    opId,
		}

		// 添加转赠/交易记录
		if _, err := svc.box.AddTransferRecord(record); err != nil {
			log.Log.Errorf("order_trace: add transfer record fail, userId:%s, id:%s, err:%s", order.UserId, detail.Id, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL
		}

		cols = "receive_at, owner_id, owner_type, status,sale_record_id,price"
		condition = fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, detail.OwnerId)
		detail.Status = consts.IN_USED
		detail.ReceiveAt = tm
		detail.OwnerId = order.UserId
		detail.OwnerType = user.AccountType
		detail.SaleRecordId = order.ConsignmentSaleId
		detail.Price = int64(order.PayAmount)
		// 修改铸造成功盲盒的所有者
		if _, err := svc.box.UpdateBlindBoxCastingInfo(cols, condition, detail); err != nil {
			log.Log.Errorf("order_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
				detail.Id, order.OrderId, err)
			return errdef.ERROR
		}
		//将售卖商品改成已售出
		if order.ProductType == 1 {
			if err := svc.box.SaleOut(fmt.Sprint(order.ConsignmentSaleId)); err != nil {
				log.Log.Errorf("order_trace: update SaleOut  info fail, id:%d, orderId:%s, err:%s",
					detail.Id, order.OrderId, err)
				return errdef.ERROR
			}
		}

		if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
			order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, box.BlindName), "购买盲盒"); err != nil {
			log.Log.Errorf("order_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
				info.ItemId, err)
			return errdef.ERROR
		}

		// 删除预购信息
		if _, err := svc.Order.DelOrderPreInfo(order.UserId); err != nil {
			log.Log.Errorf("order_trace: del Order pre info fail, userId:%s, orderId:%s, err:%s",
				order.UserId, order.OrderId, err)
		}

		// 删除redis缓存的订单信息
		if _, err := svc.Order.DelOrderInfoByRds(order.OrderId); err != nil {
			log.Log.Errorf("order_trace: del Order info by rds fail, userId:%s, orderId:%s, err:%s", order.UserId, order.OrderId, err)
		}

		log.Log.Infof("order_trace: Order success, orderId:%s", order.OrderId)
		// 成功购买盲盒事件
		//mq.PushEventMsg(mq.NewEvent(Order.UserId, mq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now))
		if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(box.BlindId),
			consts.EVEMT_PURCHASE_BLIND_BOX, now), config.Global.PulsarPushTopic,
			config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
			log.Log.Errorf("order_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
		}

		if order.ProductType == 0 && order.OrderType == 1 {
			// 更新redis销量
			svc.box.IncrBlindBoxSaleNumByRds(box.BlindId, 1)
		}
	}

	svc.Order.RemoveOrderId(order.OrderId)

	// 清理记录的未支付次数
	if order.ProductType == 1 {
		dt := time.Now().Format(consts.FORMAT_DATE_HOUR)
		if _, err := svc.CleanNotPayTimes(order.UserId, dt); err != nil {
			log.Log.Errorf("forbid_trace: clean not pay times fail, userId:%s, err:%s", order.UserId, err)
		}

		if _, err := svc.DelForbidStatus(order.UserId); err != nil {
			log.Log.Errorf("forbid_trace: del forbid status fail, userId:%s, err:%s", order.UserId, err)
		}
	}

	return errdef.SUCCESS
}

func (svc *OrderModule) OrderSettleSuccessProcess(order *models.NftOrders, tradeNo string, settleTm int) int {
	condition := fmt.Sprintf("(`pay_status`=%d OR `pay_status`=%d) AND `order_id`='%s' and divide_status=%d", consts.ORDER_TYPE_WAIT, consts.ORDER_TYPE_PAID, order.OrderId, consts.DIVIDE_UKNOWN)

	cols := "divide_status, settle_time, update_at"
	order.DivideStatus = consts.DIVIDE_SETTLE_SUCCESS
	now := int(time.Now().Unix())
	order.UpdateAt = now
	order.SettleTime = settleTm
	// 更新订单状态
	_, err := svc.Order.UpdateOrderInfo(condition, cols, order)
	if err != nil {
		log.Log.Errorf("order_trace: update Order info fail, orderId:%s, err:%v", order.OrderId, err)
		return errdef.ERROR
	}

	//if affected != 1 {
	//	log.Log.Errorf("order_trace: update Order info fail, affected:%d", affected)
	//	return errdef.ERROR
	//}
	return errdef.SUCCESS
}

// 订单分润
func (svc *OrderModule) OrderProfit(order *models.NftOrders) error {
	condition := fmt.Sprintf("invitee_id='%s' AND status=1", order.UserId)
	record, err := svc.user.GetInviteInfo(condition, 0, 1)
	if err != nil {
		log.Log.Errorf("order_trace: get invite info fail, Order:%+v, err:%s", order, err)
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

		//return svc.ProxyProfit(Order, record[0])
	default:
		return nil
	}

	//rate, err := svc.promotion.GetProfitRate()
	//if err != nil {
	//	log.Log.Errorf("order_trace: get profit rate fail, Order:%+v, err:%s", Order, err)
	//	return err
	//}
	//
	//if rate == nil {
	//	return nil
	//}
	//
	//// 分润
	//profit := Order.PayAmount * rate.Rate
	//affected, err := svc.promotion.AddProfitRecord(rate.Rate, profit, Order.PayAmount, Order.UserId, record[0].InviterId)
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

// 1692417600
// 1692460800
func (svc *OrderModule) UserProfit(order *models.NftOrders, record []*models.UserInviteRecord) error {
	if record[0].CreateAt >= 1692417600 && record[0].CreateAt <= 1692460800 {
		b, err := svc.user.HasExistsByInviteUser(record[0].InviteeId)
		if err != nil {
			log.Log.Errorf("rank_trace: has exists fail, record:%+v, err:%s", record[0], err)
		}

		if !b && err == nil {
			if _, err := svc.user.UpdateInviteRankByRds(1, record[0].InviterId); err != nil {
				log.Log.Errorf("rank_trace: update invite rank by rds fail, inviterId:%s, err:%s", record[0].InviterId, err)
			}

			if _, err := svc.user.RecordInviteUser(record[0].InviteeId); err != nil {
				log.Log.Errorf("rank_trace: record invite user fail, record:%+v, err:%s", record, err)
			}
		}
	}

	rate, err := svc.promotion.GetProfitRate()
	if err != nil {
		log.Log.Errorf("order_trace: get profit rate fail, Order:%+v, err:%s", order, err)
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
	order.PlatformFee = int(float64(order.PayAmount) * (float64(channelRate) / 10000))
	// 可计算分润的金额(分)
	divisibleAmount := int(float64(order.PayAmount) * (float64(platformRate) / 10000))
	if order.ProductType == 1 {
		//二级市场可分润的金额 为总金额的5%来分
		divisibleAmount = int(float64(order.PayAmount) * 0.05)
	}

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
	order.PlatformFee = int(float64(order.PayAmount) * (float64(channelRate) / 10000))
	// 可计算分润的金额(分)
	divisibleAmount := int(float64(order.PayAmount) * (float64(platformRate) / 10000))
	if order.ProductType == 1 {
		//二级市场可分润的金额 为总金额的5%来分
		divisibleAmount = int(float64(order.PayAmount) * 0.05)
	}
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

// 校验签名
func (svc *OrderModule) VerifySign(payChannel int, body, sign string, bm gopay.BodyMap) bool {
	ok, err := svc.GetPaymentChannel(payChannel)
	if !ok || err != nil {
		log.Log.Errorf("notify_trace: get payment channel fail, ok:%v, err:%s", ok, err)
		return false
	}

	switch payChannel {
	case consts.ALIPAY_ID:
		cli, err := alipay.NewAliPay(true, svc.pay.PayChannel.AppId, svc.pay.PayChannel.PrivateKey, "")
		if cli == nil || err != nil {
			log.Log.Errorf("notify_trace: new alipay fail, err:%s", err)
			return false
		}

		ok, err := cli.VerifyData(body, "RSA2", sign)
		if !ok || err != nil {
			log.Log.Errorf("notify_trace: verify ali data fail, err:%s", err)
			return false
		}

	case consts.WECHAT_ID:
		cli := wechat.NewWechatPay(true, svc.pay.PayChannel.AppId, svc.pay.PayChannel.AppKey, svc.pay.PayChannel.AppSecret)
		ok, err := cli.VerifySign(bm)
		if !ok || err != nil {
			log.Log.Error("notify_trace: wx sign not match, err:%s", err)
			return false
		}

	case consts.EPAY_ID:
		cli := epay.NewPayClient("", svc.pay.PayChannel.AppSecret, svc.pay.PayChannel.AppId)
		ok, err := cli.CheckSign(bm, sign)
		if !ok || err != nil {
			log.Log.Errorf("notify_trace: epay check sign fail, err:%s", err)
			return false
		}

	default:
		log.Log.Errorf("notify_trace: unsupported payChannel:%d", payChannel)
		return false
	}

	return true
}

// 获取支付渠道配置
func (svc *OrderModule) GetPaymentChannel(payChannelId int) (bool, error) {
	return svc.pay.GetPaymentChannelById(payChannelId)
}

// 取消订单
// 1 修改订单状态
// 2 返还相应库存
// 3 删除预购信息
// 4 将铸造成功的藏品 置为 可用
func (svc *OrderModule) OrderCancel(param *morder.ChangeOrderReq) int {

	log.Log.Infof("order_trace: Order cancel, param:%+v", param)
	order, err := svc.Order.GetOrder(param.OrderId)
	if err != nil {
		log.Log.Errorf("order_trace: Order not exists, orderId:%s", param.OrderId)
		return errdef.ORDER_NOT_EXISTS
	}

	switch order.PayChannelId {
	case consts.WALLET_YOP:
		cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
		res, err := cli.QueryOrder(param.OrderId)
		if nil != err {
			log.Log.Errorf("order_trace: get yop pay Request fail,orderId:%s, err:%v]", param.OrderId, err)
		}

		if res != nil {
			if res.Result.Code != "OPR00000" {
				log.Log.Errorf("order_trace: get yop pay params fail, orderId:%s, err:%s", param.OrderId, res.Result.Message)
			}

			if res.Result.Status == "SUCCESS" {
				return errdef.ORDER_ALREADY_SUCCESS
			}
		}
	}

	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}

	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("order_trace: user not exists, userId:%s", param.UserId)
		svc.Engine.Rollback()
		return errdef.USER_NOT_EXISTS
	}

	//Order, err := svc.Order.GetOrder(param.OrderId)
	//if err != nil {
	//	log.Log.Errorf("order_trace: Order not exists, orderId:%s", param.OrderId)
	//	svc.Engine.Rollback()
	//	return errdef.ORDER_NOT_EXISTS
	//}

	if order.UserId != user.UserId {
		log.Log.Errorf("order_trace: user not match, userId:%s, curUser:%s", order.UserId, user.UserId)
		svc.Engine.Rollback()
		return errdef.ORDER_CANCEL_FAIL
	}

	// 只有待支付状态订单可以取消
	if order.PayStatus != consts.ORDER_TYPE_WAIT {
		log.Log.Errorf("order_trace: Order not allow cancel, orderId:%s, status:%d", order.OrderId, order.PayStatus)
		svc.Engine.Rollback()
		return errdef.ORDER_NOT_ALLOW_CANCEL
	}

	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)
	cols := "pay_status, close_time, update_at"
	order.PayStatus = consts.ORDER_TYPE_UNPAID
	now := int(time.Now().Unix())
	order.UpdateAt = now
	order.CloseTime = now
	// 更新订单状态
	if _, err := svc.Order.UpdateOrderInfo(condition, cols, order); err != nil {
		log.Log.Errorf("shop_trace: update Order info fail, orderId:%s, err:%v", order.OrderId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_UPDATE_FAIL
	}

	if err := svc.CancelOrderProcess(order); err != nil {
		log.Log.Errorf("shop_trace: cancel Order fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ORDER_CANCEL_FAIL
	}

	svc.Engine.Commit()
	log.Log.Infof("order_trace: Order cancel success, orderId:%s", order.OrderId)

	//if Order.ProductType == 1 && user.AccountType == consts.OWNER_TYPE_USER {
	//	if err := svc.Order.ForbidPlaceOrder(Order.UserId); err != nil {
	//		log.Log.Errorf("order_trace: forbid place Order fail, userId:%s, err:%s", Order.UserId, err)
	//	}
	//}
	return errdef.SUCCESS
}

// 取消订单流程
func (svc *OrderModule) CancelOrderProcess(order *models.NftOrders) error {

	switch order.ProductType {
	case 0:
		switch order.OrderType {
		case 0:
			//一级市场
			// 获取订单对应的藏品
			item, err := svc.Order.GetOrderCollection(order.OrderId)
			if err != nil {
				log.Log.Errorf("order_trace: get Order products by orderId fail, orderId:%s, err:%s", order.OrderId, err)
				return err
			}
			if item != nil {
				if _, err := svc.collection.SAddCastingOrderNum(item.ItemId, int64(item.OrderNum)); err != nil {
					log.Log.Errorf("order_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
						item.ItemId, item.OrderNum, err)
					return err
				}
			}
		case 1:
			// 获取订单对应的藏品
			item, err := svc.Order.GetOrderCollection(order.OrderId)
			if err != nil {
				log.Log.Errorf("order_trace: get Order products by orderId fail, orderId:%s, err:%s", order.OrderId, err)
				return err
			}
			if item != nil {
				if _, err := svc.box.SAddCastingOrderNum(item.ItemId, int64(item.OrderNum)); err != nil {
					log.Log.Errorf("order_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
						item.ItemId, item.OrderNum, err)
					return err
				}
			}
			// todo: 盲盒同理
			//return errors.New("未开售")
		}

	case 1:
		switch order.OrderType {
		case 0:
			switch order.IsBulkPurchase {
			case 0:
				// 藏品二级市场
				_, err := svc.Engine.Table(new(models.NftCollectionConsignmentSaleProduct)).Where("id=? and is_lock=1", order.ConsignmentSaleId).Update(map[string]interface{}{
					"is_lock": 0,
				})
				if err != nil {
					log.Log.Errorf("update sale product fail err:%v", err)
					return err
				}
			// 批量购
			case 1:
				// 批量购买 则需要批量解锁商品
				products, err := svc.Order.GetOrderProducts(order.OrderId)
				if err != nil {
					log.Log.Errorf("order_trace: get order products fail, err:%s", err)
					return err
				}

				if products == nil {
					log.Log.Errorf("order_trace: orderId:%s, product is null", order.OrderId)
					return errors.New("product is null")
				}

				for _, item := range products {
					saleProduct := new(models.NftCollectionConsignmentSaleProduct)
					ok, err := svc.Engine.Where("id=?", item.ConsignmentSaleId).Get(saleProduct)
					if !ok || err != nil {
						log.Log.Errorf("order_trace: get consignment fail, id:%d, err:%s", item.ConsignmentSaleId, err)
						return errors.New("get consignment fail")
					}

					if saleProduct == nil {
						log.Log.Errorf("order_trace: id:%d, saleProduct is null", item.ConsignmentSaleId)
						return errors.New("sale product not found, id:" + fmt.Sprint(item.Id))
					}

					if saleProduct.SaleRecordId > 0 {
						//查询后台是否有撤单
						platformSaleRecord := new(models.NftPlatformSaleRecord)
						svc.Engine.Where("id=?", saleProduct.SaleRecordId).Get(platformSaleRecord)
						if platformSaleRecord.Id > 0 && platformSaleRecord.IsCancel == 1 {
							//售卖关闭
							_, err := svc.Engine.Where("id = ? and is_lock =1", item.ConsignmentSaleId).Delete(new(models.NftCollectionConsignmentSaleProduct))
							if err != nil {
								log.Log.Errorf("order_trace: db.Delete fail err:%v", err)
								return err
							}
						}
					}
					//查询寄卖配置表是否关闭售卖开关，关闭开关则下架删除 售卖商品
					saleCollection := new(models.NftCollectionConsignmentSale)
					_, err = svc.Engine.Where("item_id = ?", item.ItemId).Get(saleCollection)
					if err != nil {
						log.Log.Errorf("order_trace: db.get fail err:%v", err)
						return err
					}

					if saleCollection.IsConsignmentSale == 0 {
						//售卖关闭
						_, err := svc.Engine.Where("id = ? and is_lock =1", item.ConsignmentSaleId).Delete(new(models.NftCollectionConsignmentSaleProduct))
						if err != nil {
							log.Log.Errorf("order_trace: db.Delete fail err:%v", err)
							return err
						}
					} else {
						//其他情况将售卖商品解锁
						err := svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(item.ConsignmentSaleId))
						if err != nil {
							return err
						}
					}
				}

			}

		case 1:
			// 盲盒二级市场
			_, err := svc.Engine.Table(new(models.NftBlindConsignmentSaleProduct)).Where("id=? and is_lock=1", order.ConsignmentSaleId).Update(map[string]interface{}{
				"is_lock": 0,
			})

			if err != nil {
				log.Log.Errorf("update sale product fail err:%v", err)
				return err
			}
		}
	}

	// 删除预购信息
	if _, err := svc.Order.DelOrderPreInfo(order.UserId); err != nil {
		return err
	}

	// 删除需要处理超时的订单
	if _, err := svc.Order.RemoveOrderId(order.OrderId); err != nil {
		return err
	}

	// 删除缓存的订单信息
	if _, err := svc.Order.DelOrderInfoByRds(order.OrderId); err != nil {
		//return err
	}

	return nil
}

// 订单列表
func (svc *OrderModule) OrderList(userId, reqType, orderType string, page, size int) (int, []*morder.OrderResp) {
	if userId == "" {
		return errdef.USER_NOT_EXISTS, nil
	}

	if user := svc.user.FindUserByUserid(userId); user == nil {
		return errdef.USER_NOT_EXISTS, nil
	}

	condition := svc.GetQueryCondition(reqType, orderType, userId)
	if condition == "" {
		return errdef.INVALID_PARAMS, nil
	}

	offset := (page - 1) * size
	list, err := svc.Order.GetOrderList(condition, offset, size)
	if err != nil {
		log.Log.Errorf("shop_trace: get Order list fail, err:%s", err)
		return errdef.ORDER_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*morder.OrderResp{}
	}

	res := make([]*morder.OrderResp, len(list))
	for index, item := range list {
		info, err := svc.OrderInfo(item, 1)
		if err != nil {
			log.Log.Errorf("order_trace: get Order info fail, err:%s", err)
			return errdef.ORDER_LIST_FAIL, nil
		}

		res[index] = info
	}

	return errdef.SUCCESS, res
}

func (svc *OrderModule) OrderDetail(userId, orderId string) (int, *morder.OrderResp) {
	if userId == "" {
		return errdef.USER_NOT_EXISTS, nil
	}

	if user := svc.user.FindUserByUserid(userId); user == nil {
		return errdef.USER_NOT_EXISTS, nil
	}

	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			// 已过时长 =  当前时间戳 - 订单创建时间戳
			duration := time.Now().Unix() - int64(res.CreateAt)
			// 订单状态是待支付 且 已过时长 <= 总时差
			if duration < consts.PAYMENT_DURATION {
				log.Log.Debugf("order_trace: duration:%v", duration)
				// 剩余支付时长 = 总时长 - 已过时长
				res.PayDuration = consts.PAYMENT_DURATION - duration
			}

			if duration >= consts.PAYMENT_DURATION {
				res.PayStatus = consts.ORDER_TYPE_UNPAID
				res.PayDuration = 0
			}

			info, err := svc.Order.GetReceiveReceiptStatus(res.OrderId)
			if err == nil && info != "" {
				arr := strings.Split(info, "_")
				if len(arr) == 2 {
					if arr[0] == "1" {
						res.PayStatus = consts.ORDER_TYPE_COMPLETED
						tm, _ := strconv.Atoi(arr[1])
						res.PayTime = tm
					}
				}
			}

			return errdef.SUCCESS, res
		}

		return errdef.ORDER_NOT_EXISTS, nil
	}

	res, err := svc.OrderInfo(order, 0)
	if err != nil {
		log.Log.Errorf("order_trace: get Order info fail, err:%s", err)
		return errdef.ORDER_DETAIL_FAIL, nil
	}

	return errdef.SUCCESS, res

	//res, err := svc.Order.GetOrderInfoByRds(orderId)
	//if err != nil || res == nil {
	//	Order, err := svc.Order.GetOrder(orderId)
	//	if err != nil {
	//		return errdef.ORDER_NOT_EXISTS, nil
	//	}
	//
	//	res, err := svc.OrderInfo(Order)
	//	if err != nil {
	//		log.Log.Errorf("order_trace: get Order info fail, err:%s", err)
	//		return errdef.ORDER_LIST_FAIL, nil
	//	}
	//
	//	return errdef.SUCCESS, res
	//}

	//return errdef.SUCCESS, res
}

// 订单信息
func (svc *OrderModule) OrderInfo(item *models.NftOrders, queryType int) (*morder.OrderResp, error) {
	info := &morder.OrderResp{}
	if err := util.JsonFast.UnmarshalFromString(item.Extra, &info); err != nil {
		log.Log.Errorf("order_trace: unmarshal fail, orderId:%s, err:%s", item.OrderId, err)
		return nil, err
	}

	info.Mobile = util.HideMobileNum(info.Mobile)
	info.SalerMobileNum = util.HideMobileNum(info.SalerMobileNum)
	info.PayDuration = 0
	info.PayStatus = item.PayStatus
	// 待支付订单 剩余支付时长
	if item.PayStatus == consts.ORDER_TYPE_WAIT {
		// 已过时长 =  当前时间戳 - 订单创建时间戳
		duration := time.Now().Unix() - int64(item.CreateAt)
		// 订单状态是待支付 且 已过时长 <= 总时差
		if duration < consts.PAYMENT_DURATION {
			// 剩余支付时长 = 总时长 - 已过时长
			info.PayDuration = consts.PAYMENT_DURATION - duration
		}

		appleInfo, err := svc.Order.GetReceiveReceiptStatus(item.OrderId)
		if err == nil && appleInfo != "" {
			arr := strings.Split(appleInfo, "_")
			if len(arr) == 2 {
				if arr[0] == "1" {
					info.PayStatus = consts.ORDER_TYPE_COMPLETED
					tm, _ := strconv.Atoi(arr[1])
					info.PayTime = tm
				}
			}

		}
	}

	if info.PayDuration <= 0 {
		info.PayStatus = consts.ORDER_TYPE_UNPAID
		appleInfo, err := svc.Order.GetReceiveReceiptStatus(item.OrderId)
		if err == nil && appleInfo != "" {
			arr := strings.Split(appleInfo, "_")
			if len(arr) == 2 {
				if arr[0] == "1" {
					info.PayStatus = consts.ORDER_TYPE_COMPLETED
					tm, _ := strconv.Atoi(arr[1])
					info.PayTime = tm

					if int(time.Now().Unix())-info.CreateAt > 5*60*60 {
						info.PayStatus = consts.ORDER_TYPE_UNPAID
					}
				}
			}

		}
	}

	if item.PayStatus == consts.ORDER_TYPE_PAID {
		info.PayTime = item.PayTime
		info.PayStatus = item.PayStatus
	}

	if info.PayStatus == consts.ORDER_TYPE_REFUND {
		info.PayStatus = item.PayStatus
	}

	if item.ProductType == 1 {
		switch item.OrderType {
		case 0:
			switch item.IsBulkPurchase {
			case 0:
				saleInfo, err := svc.sale.GetConsignmentRecordById(fmt.Sprint(item.ConsignmentSaleId))
				if err != nil || saleInfo == nil {
					log.Log.Errorf("order_trace: create Order fail, saleInfo not found, saleId:%d, orderId:%s, err:%s", item.ConsignmentSaleId, item.OrderId, err)

				}

				if saleInfo != nil {
					walletIds := make([]int, 0)
					json.Unmarshal([]byte(saleInfo.WalletIds), &walletIds)

					info.WalletIds = walletIds
				}

			case 1:
				// 列表查询
				if queryType == 0 {
					products, err := svc.Order.GetOrderProducts(item.OrderId)
					if err != nil {
						log.Log.Errorf("order_trace: get order products fail, err:%s", err)
					}

					if products != nil {
						info.Products = products
					}
				}
			}

		case 1:
			saleInfo, err := svc.box.GetConsignmentRecordById(fmt.Sprint(item.ConsignmentSaleId))
			if err != nil || saleInfo == nil {
				log.Log.Errorf("order_trace: create Order fail, saleInfo not found, saleId:%d, orderId:%s, err:%s", item.ConsignmentSaleId, item.OrderId, err)

			}

			if saleInfo != nil {
				walletIds := make([]int, 0)
				json.Unmarshal([]byte(saleInfo.WalletIds), &walletIds)

				info.WalletIds = walletIds
			}
		}
	}

	info.PayType = item.PayChannelId
	info.PayChannelName = svc.GenPayChannelName(item.PayChannelId)

	//info.PayStatus = item.PayStatus

	info.Amount = fmt.Sprintf("%.2f", float64(item.PayAmount)/100)
	return info, nil
}

func (svc *OrderModule) GenPayChannelName(payChannelId int) string {
	switch payChannelId {
	case 1:
		return "支付宝"
	case 2:
		return "微信"
	case 3:
		return "苹果内购(In-App Purchase)"
	case 7:
		return "快捷支付"
	case 10:
		return "支付宝"
	case 1001:
		return "杉德钱包"
	case 1002:
		return "易宝钱包"
	case 1003:
		return "汇付钱包"
	}

	return ""
}

func (svc *OrderModule) GetQueryCondition(reqType, orderType, userId string) string {
	var condition string
	switch reqType {
	// 查看全部订单
	case "1":
		condition = fmt.Sprintf("user_id='%s' AND is_delete=0 AND order_type=%s", userId, orderType)
	// 待付款订单
	case "2":
		condition = fmt.Sprintf("user_id='%s' AND is_delete=0 AND pay_status=0 AND order_type=%s", userId, orderType)
	// 已完成订单
	case "3":
		condition = fmt.Sprintf("user_id='%s' AND is_delete=0 AND pay_status=2 AND order_type=%s", userId, orderType)
	default:
		return ""
	}

	return condition
}

// 删除订单
//func (svc *OrderModule) DeleteOrder(param *morder.ChangeOrderReq) int {
//	user := svc.user.FindUserByUserid(param.UserId)
//	if user == nil {
//		log.Log.Errorf("order_trace: user not exists, userId:%s", param.UserId)
//		return errdef.USER_NOT_EXISTS
//	}
//
//	Order, err := svc.Order.GetOrder(param.OrderId)
//	if err != nil {
//		log.Log.Errorf("order_trace: Order not exists, orderId:%s", param.OrderId)
//		return errdef.ORDER_NOT_EXISTS
//	}
//
//	if Order.UserId != user.UserId {
//		log.Log.Errorf("order_trace: user not match, userId:%s, curUser:%s", Order.UserId, user.UserId)
//		return errdef.ORDER_DELETE_FAIL
//	}
//
//	// 已支付 且 未完成的订单 不能删除
//	if Order.PayStatus == consts.ORDER_TYPE_PAID {
//		return errdef.ORDER_DELETE_FAIL
//	}
//
//	condition := fmt.Sprintf("order_id='%s'", Order.OrderId)
//	Order.IsDelete = 1
//	Order.UpdateAt = int(time.Now().Unix())
//	cols := "is_delete, update_at"
//	affected, err := svc.Order.UpdateOrderInfo(condition, cols, Order)
//	if affected != 1 || err != nil {
//		log.Log.Errorf("order_trace: update Order info fail, err:%s, affected:%d", err, affected)
//		return errdef.ORDER_DELETE_FAIL
//	}
//
//	return errdef.SUCCESS
//}

//func (svc *OrderModule) PlaceOrderV2(param *morder.PlaceOrderReq) (int, *morder.OrderResp) {
//	defer svc.Engine.Close()
//	info, err := svc.Order.GetOrderPreInfo(param.UserId)
//	if err != nil && err != redis.ErrNil {
//		log.Log.Errorf("placeOrder_trace: get Order pre info fail, userId:%s, itemId:%s, err:%s",
//			param.UserId, param.BlindId, err)
//		return errdef.COLLECTION_PURCHASE_FAIL, nil
//	}
//
//	infoArr := strings.Split(info, "_")
//	log.Log.Errorf("order_trace: info arr:%+v", infoArr)
//	if len(infoArr) == 2 {
//		orderId := infoArr[0]
//		tm, _ := strconv.Atoi(infoArr[1])
//		// orderId不为空 且 未超时 表示已预购 订单还在付款时间内
//		if orderId != "" && tm > int(time.Now().Unix()) {
//			// 从redis获取订单信息
//			orderCache, err := svc.Order.GetOrderInfoByRds(orderId)
//			// redis无 取数据库
//			if orderCache == nil || err != nil {
//				return svc.GetOrderInfo(orderId)
//			}
//
//			orderCache.HasPreOrder = true
//			return errdef.SUCCESS, orderCache
//		}
//	}
//	user := svc.user.FindUserByUserid(param.UserId)
//	if user.HasRealAuth != 1 {
//		log.Log.Errorf("placeOrder_trace: user not real auth, userId:%s", user.UserId)
//		return errdef.ORDER_USER_NOT_REAL_AUTH, nil
//	}
//
//	collection, err := svc.collection.GetBlindBoxByItemId(param.BlindId)
//	if collection == nil || err != nil {
//		log.Log.Errorf("placeOrder_trace: get collection by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.BlindId, err)
//		return errdef.COLLECTION_NOT_EXISTS, nil
//	}
//
//	if collection.SaleTime > int(time.Now().Unix()) {
//		log.Log.Errorf("placeOrder_trace: collection not sold, userId:%s, itemId:%s", param.UserId, param.BlindId)
//		return errdef.COLLECTION_NOT_SOLD, nil
//	}
//
//	// 需要预约购买 查看是否预约
//	if collection.BuyType == 0 {
//		info, err := svc.collection.GetUserAppointmentInfo(param.UserId, param.BlindId)
//		if err != nil {
//			log.Log.Errorf("placeOrder_trace: get user appointment info fail,itemId:%s, userId:%s, err:%s",
//				param.BlindId, param.UserId, err)
//			return errdef.COLLECTION_GET_APPOINTMENT_FAIL, nil
//		}
//
//		if info == nil {
//			log.Log.Errorf("placeOrder_trace: collection not appointment, can not purchase, itemId:%s, userId:%s",
//				param.BlindId, param.UserId)
//			return errdef.COLLECTION_NOT_APPOINTMENT, nil
//		}
//	}
//
//	resp := &morder.OrderResp{}
//	resp.IsEnough = true
//	orderNum, err := svc.collection.SPopCastingOrderNum(param.BlindId)
//	if err != nil {
//		if err == redis.ErrNil {
//			log.Log.Errorf("placeOrder_trace: itemId:%s, userId:%s, collection sold out", param.BlindId, param.UserId)
//			resp.IsEnough = false
//			return errdef.COLLECTION_PURCHASE_FAIL, nil
//		}
//
//		log.Log.Errorf("placeOrder_trace: spop casting orderNum fail, userId:%s, itemId:%s, err:%s", param.UserId, param.BlindId, err)
//		return errdef.COLLECTION_PURCHASE_FAIL, nil
//	}
//
//	resp.UserId = param.UserId
//	resp.ClientIp = param.ClientIp
//	resp.OrderId = util.NewOrderId()
//	resp.PayDuration = consts.PAYMENT_DURATION
//	now := time.Now()
//	tm := int(now.Unix())
//	resp.CreateAt = tm
//	resp.CreateTm = now.Format(consts.FORMAT_TM)
//	resp.BackgroundImage = collection.BackgroundImage
//	resp.Display3d = collection.Display3d
//	resp.YMin = collection.YMin
//	resp.YMax = collection.YMax
//	resp.CurPrice = collection.CurPrice
//	resp.SaleTime = collection.SaleTime
//	resp.CollectionDetail = collection.CollectionDetail
//	resp.MarketPrice = collection.MarketPrice
//	resp.MediaUrl = collection.MediaUrl
//	resp.MediaType = collection.MediaType
//	resp.IapProductId = collection.IapProductId
//	resp.AfterService = collection.AfterService
//	resp.CollectionCreateAt = collection.CreateAt
//	resp.Keywords = collection.Keywords
//	resp.CollectionSort = collection.CollectionSort
//	resp.CollectionName = collection.CollectionName
//	resp.CollectionImage = collection.CollectionImage
//	resp.CreatorId = collection.CreatorId
//	resp.UserId = param.UserId
//	resp.ClientIp = param.ClientIp
//	resp.ChannelId = param.Channel
//	resp.BlindId = param.BlindId
//	resp.Total = 1
//	resp.Mobile = user.MobileNum
//	resp.SeriesId = collection.SeriesId
//	resp.TagId = collection.TagId
//	resp.OrderNum = orderNum
//	resp.Id = collection.Id
//	resp.PayAmount = collection.CurPrice
//	resp.Amount = fmt.Sprintf("%.2f", float64(resp.PayAmount)/100)
//	if resp.PayAmount == 0 {
//		resp.PayStatus = 2
//	}
//
//	creatorInfo, err := svc.collection.GetCreatorInfo(fmt.Sprint(collection.CreatorId))
//	if creatorInfo != nil && err == nil {
//		resp.CreatorName = creatorInfo.CreatorName
//		resp.CreatorAvatar = creatorInfo.CreatorAvatar
//	}
//
//	resp.CreateAt = int(time.Now().Unix())
//	bts, _ := util.JsonFast.Marshal(resp)
//
//	if err := svc.Order.RecordOrderInfoByRds(resp.OrderId, string(bts)); err != nil {
//		log.Log.Errorf("placeOrder_trace: record Order info by rds fail, orderId:%s, userId:%s, info:%s, err:%s",
//			resp.OrderId, resp.UserId, string(bts), err)
//		svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
//		return errdef.COLLECTION_PURCHASE_FAIL, nil
//	}
//
//	if err := svc.Order.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration+int64(tm)); err != nil {
//		log.Log.Errorf("placeOrder_trace: record Order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
//			resp.OrderId, err)
//		svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
//		return errdef.COLLECTION_PURCHASE_FAIL, nil
//	}
//
//	//if _, err := svc.Order.RecordOrderId(resp.OrderId); err != nil {
//	//	log.Log.Errorf("placeOrder_trace: record orderId fail, itemId:%s, userId:%s, orderId:%s, err:%s",
//	//		resp.BlindId, resp.UserId, resp.OrderId, err)
//	//	svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
//	//	return errdef.COLLECTION_PURCHASE_FAIL, nil
//	//}
//
//	// 异步走兜底逻辑
//	//if err := mq.PushOrderEvent(bts); err != nil {
//	//	svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
//	//	return errdef.COLLECTION_PURCHASE_FAIL, nil
//	//}
//
//	//if err := redisMq.PushOrderEvent(bts); err != nil {
//	//	log.Log.Errorf("placeOrder_trace: push event msg fail, userId:%s, orderId:%s, orderNum:%d, err:%s",
//	//		param.UserId, param.BlindId, orderNum, err)
//	//	svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
//	//	svc.Order.RemoveOrderId(resp.OrderId)
//	//	svc.Order.DelOrderPreInfo(resp.UserId)
//	//	svc.Order.DelOrderInfoByRds(resp.OrderId)
//	//	return errdef.COLLECTION_PURCHASE_FAIL, nil
//	//}
//
//	//go func() {
//	if err := mq.PushEventMsg(bts, config.Global.PulsarOrderTopic, config.Global.PulsarServiceUrl,
//		config.Global.PulsarAuthentication); err != nil {
//		log.Log.Errorf("placeOrder_trace: push event msg fail, userId:%s, orderId:%s, orderNum:%d, err:%s",
//			param.UserId, param.BlindId, orderNum, err)
//		svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
//		//svc.Order.RemoveOrderId(resp.OrderId)
//		svc.Order.DelOrderPreInfo(resp.UserId)
//		svc.Order.DelOrderInfoByRds(resp.OrderId)
//		return errdef.COLLECTION_PURCHASE_FAIL, nil
//	}
//	//}()
//
//	log.Log.Infof("placeOrder_trace: rush to buy success, userId:%s, itemId:%s, orderNum:%d", param.UserId, param.BlindId, orderNum)
//
//	return errdef.SUCCESS, resp
//}

// 从mysql获取订单信息 并设置到redis缓存
func (svc *OrderModule) GetOrderInfo(orderId string) (int, *morder.OrderResp) {
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get Order fail, orderId:%s", orderId)
		return errdef.ORDER_NOT_EXISTS, nil
	}

	res, err := svc.OrderInfo(order, 0)
	if res == nil || err != nil {
		log.Log.Errorf("order_trace: Order info fail, orderId:%s, err:%s", order.OrderId, err)
		return errdef.ORDER_DETAIL_FAIL, nil
	}

	res.HasPreOrder = true

	//bts, _ := util.JsonFast.Marshal(res)
	//svc.Order.RecordOrderInfoByRds(orderId, string(bts))
	return errdef.SUCCESS, res
}

// 用户是否中签
func (svc *OrderModule) UserHasWinLottery(nowTm, hasActivity, advancePurchaseTm, activityId int, userId, itemId string) int {
	if hasActivity != 1 || activityId == 0 {
		log.Log.Errorf("placeOrder_trace: not has activity, hasActivity:%d, activityId:%d, itemId:%s",
			hasActivity, activityId, itemId)
		return errdef.COLLECTION_NOT_SOLD
	}

	// 开启了抽签优先购活动
	// 如果优先购时间 > 当前时间 表示优先购还未开启
	if advancePurchaseTm > nowTm {
		log.Log.Errorf("placeOrder_trace: advance purchase not begin, userId:%s, itemId:%s, now:%d, advanceTm:%d",
			userId, itemId, nowTm, advancePurchaseTm)
		return errdef.COLLECTION_NOT_SOLD
	}

	// 查看用户是否中签
	ok, err := svc.draw.HasWinLottery(activityId, itemId, userId)
	if err != nil {
		log.Log.Errorf("placeOrder_trace: get draw result fail, userId:%s, itemId:%s, activityId:%s, err:%s",
			userId, itemId, activityId, err)
		return errdef.COLLECTION_NOT_SOLD
	}

	// 未中签
	if !ok {
		log.Log.Infof("placeOrder_trace: user not win lottery, userId:%s, itemId:%s, activityId:%s", userId,
			itemId, activityId)
		return errdef.COLLECTION_USER_NOT_WIN_LOTTERY
	}

	activity, err := svc.draw.GetDrawLotsActivityById(fmt.Sprint(activityId))
	if err != nil || activity == nil {
		log.Log.Errorf("placeOrder_trace: get draw lots activity fail, acId:%d, err:%s", activityId, err)
		return errdef.COLLECTION_NOT_SOLD
	}

	// 是否有限购
	if activity.LimitPurchase > 0 {
		count, err := svc.Order.GetUserSuccessOrderByItemId(userId, itemId)
		if err != nil {
			log.Log.Errorf("placeOrder_trace: get success Order by itemId fail, userId:%s, itemId:%s, acId:%d, err:%s", userId, itemId, activityId, err)
			return errdef.COLLECTION_NOT_SOLD
		}

		if count >= activity.LimitPurchase {
			log.Log.Errorf("placeOrder_trace: purchase limit, count:%d, limitPurchase:%d, userId:%s, itemId:%s", count, activity.LimitPurchase, userId, itemId)
			return errdef.COLLECTION_LIMIT_PURCHASE
		}
	}

	return errdef.SUCCESS
}

// 藏品下单
func (svc *OrderModule) PlaceOrder(param *morder.PlaceOrderReq) (int, *morder.OrderResp) {
	info, err := svc.Order.GetOrderPreInfo(param.UserId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("placeOrder_trace: get Order pre info fail, userId:%s, itemId:%s, err:%s",
			param.UserId, param.ItemId, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if info != "" {
		infoArr := strings.Split(info, "_")
		if len(infoArr) == 2 {
			orderId := infoArr[0]
			orderResp := &morder.OrderResp{
				OrderId: orderId,
				UserId:  param.UserId,
			}

			orderResp.HasPreOrder = true
			return errdef.SUCCESS, orderResp
		}
	}

	//infoArr := strings.Split(info, "_")
	//if len(infoArr) == 2 {
	//	orderId := infoArr[0]
	//	tm, _ := strconv.Atoi(infoArr[1])
	//	// orderId不为空 且 未超时 表示已预购 订单还在付款时间内
	//	if orderId != "" && tm > int(time.Now().Unix()) {
	//		// 从redis获取订单信息
	//		orderCache, err := svc.Order.GetOrderInfoByRds(orderId)
	//		// redis无 取数据库
	//		if orderCache == nil || err != nil {
	//			return svc.GetOrderInfo(orderId)
	//		}
	//
	//		orderCache.HasPreOrder = true
	//		return errdef.SUCCESS, orderCache
	//	}
	//}

	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("placeOrder_trace: user not found, userId:%s", param.UserId)
		return errdef.USER_NOT_EXISTS, nil
	}

	auth := new(models.UserRealAuth)
	svc.Engine.Where("user_id = ?", param.UserId).Get(auth)

	if user.HasRealAuth != 1 {
		log.Log.Errorf("placeOrder_trace: user not real auth, userId:%s", user.UserId)
		return errdef.ORDER_USER_NOT_REAL_AUTH, nil
	}

	collection, err := svc.collection.GetCollectionByItemId(param.ItemId)
	if collection == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get collection by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.ItemId, err)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}

	// 藏品类型是否为售卖 todo: 暂不支持0元购
	if collection.CollectionType != consts.COLLECTION_TYPE_SALE || collection.CurPrice == 0 {
		log.Log.Errorf("placeOrder_trace: invalid collection type, itemId:%s, userId:%s, type:%d, curPrice:%d",
			collection.ItemId, user.UserId, collection.CollectionType, collection.CurPrice)
		return errdef.COLLECTION_INVALID_TYPE, nil
	}

	nowTm := int(time.Now().Unix())
	if collection.SaleTime > nowTm && collection.HasActivity == 0 {
		log.Log.Errorf("placeOrder_trace: collection not sold, userId:%s, itemId:%s", param.UserId, param.ItemId)
		return errdef.COLLECTION_NOT_SOLD, nil
	}

	status, err := svc.collection.GetSoldOutStatus(param.ItemId)
	if status == 1 && err == nil {
		log.Log.Infof("placeOrder_trace: collection sold out, itemId:%s, status:%d", param.ItemId, status)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 发售时间 > 当前时间 并且 开启了抽签优先购活动 则判断用户是否中签
	// 如果 发售时间 < 当前时间 则表示正式发售了 无需判断是否中签
	if collection.SaleTime > nowTm && collection.HasActivity == 1 {
		// 判断是否中签
		if code := svc.UserHasWinLottery(nowTm, collection.HasActivity, collection.AdvancePurchaseTm, collection.ActivityId,
			param.UserId, collection.ItemId); code != errdef.SUCCESS {
			return code, nil
		}

	}

	// 需要预约购买 查看是否预约
	if collection.BuyType == 0 {
		info, err := svc.collection.GetUserAppointmentInfo(param.UserId, param.ItemId)
		if err != nil {
			log.Log.Errorf("placeOrder_trace: get user appointment info fail,itemId:%s, userId:%s, err:%s",
				param.ItemId, param.UserId, err)
			return errdef.COLLECTION_GET_APPOINTMENT_FAIL, nil
		}

		if info == nil {
			log.Log.Errorf("placeOrder_trace: collection not appointment, can not purchase, itemId:%s, userId:%s",
				param.ItemId, param.UserId)
			return errdef.COLLECTION_NOT_APPOINTMENT, nil
		}
	}

	//orderSvc := morder.NewOrderModel(svc.Engine)
	//purchaseCount, err := orderSvc.GetUserSuccessOrderByItemId(param.UserId, param.BlindId)
	//if err != nil {
	//	log.Log.Errorf("GetSaleCount err: %v", err)
	//	//return errdef.ERROR, nil
	//}
	purchaseCount, err := svc.Engine.Where("user_id=? and pay_status=2 and item_id=? and product_type=0", param.UserId, param.ItemId).Count(new(models.NftOrders))
	if err != nil {
		log.Log.Errorf("db.count fail err:%v, userId:%s", err, param.UserId)
	}

	// 是否限制新人购买
	if collection.NewUseLimitPurchase == 1 {
		//判断是否新人
		if time.Now().Unix() > int64(user.CreateAt+3600*24*3) {
			return errdef.NEW_USER_LIMIT_PURCHASE, nil
		}
	}
	// 判断用户是否限购
	if collection.IsLimitPurchase == 1 && collection.LimitPurchaseNum > 0 {
		if collection.NewUseLimitPurchase == 1 {
			if time.Now().Unix() <= int64(user.CreateAt+3600*24*3) && int(purchaseCount) >= collection.LimitPurchaseNum {
				log.Log.Errorf("placeOrder_trace: saleConfig sale limit purchase count:%d,user purchase count:%d, sale_config_id:%s", param.UserId, collection.LimitPurchaseNum, purchaseCount, collection.Id)
				return errdef.SALE_COLLECTION_Limit_PURCHASE, nil
			}
		} else {
			if int(purchaseCount) >= collection.LimitPurchaseNum {
				log.Log.Errorf("placeOrder_trace: saleConfig sale limit purchase count:%d,user purchase count:%d, sale_config_id:%s", param.UserId, collection.LimitPurchaseNum, purchaseCount, collection.Id)
				return errdef.SALE_COLLECTION_Limit_PURCHASE, nil
			}
		}
	}
	isDiscountPrice := 0

	discountCount, err := svc.Engine.Where("user_id=? and pay_status=2 and item_id=? and product_type=0 and is_discount_price=1", param.UserId, param.ItemId).Count(new(models.NftOrders))
	if err != nil {
		log.Log.Errorf("db.count fail err:%v, userId:%s", err, param.UserId)
	}
	// 是否有优惠购
	if collection.IsFirstDiscount == 1 && collection.FirstDiscountPrice > 0 && discountCount == 0 {
		//判断是否新人
		//if time.Now().Unix() <= int64(user.CreateAt+3600*24*3) {
		collection.CurPrice = collection.FirstDiscountPrice
		isDiscountPrice = 1
		//}
	}

	resp := &morder.OrderResp{}
	resp.IsEnough = true
	orderNum, err := svc.collection.SPopCastingOrderNum(param.ItemId)
	if err != nil {
		if err == redis.ErrNil {
			log.Log.Errorf("placeOrder_trace: itemId:%s, userId:%s, collection sold out", param.ItemId, param.UserId)
			resp.IsEnough = false
			return errdef.COLLECTION_PURCHASE_FAIL, nil
		}

		log.Log.Errorf("placeOrder_trace: spop casting orderNum fail, userId:%s, itemId:%s, err:%s", param.UserId, param.ItemId, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.OrderId = util.NewOrderId()
	resp.PayDuration = consts.PAYMENT_DURATION
	now := time.Now()
	tm := int(now.Unix())
	resp.CreateAt = tm
	resp.CreateTm = now.Format(consts.FORMAT_TM)
	resp.BackgroundImage = collection.BackgroundImage
	resp.Display3d = collection.Display3d
	resp.YMin = collection.YMin
	resp.YMax = collection.YMax
	resp.CurPrice = collection.CurPrice
	resp.SaleTime = collection.SaleTime
	resp.CollectionDetail = collection.CollectionDetail
	resp.MarketPrice = collection.MarketPrice
	resp.MediaUrl = collection.MediaUrl
	resp.MediaType = collection.MediaType
	resp.IapProductId = collection.IapProductId
	resp.AfterService = collection.AfterService
	resp.CollectionCreateAt = collection.CreateAt
	resp.Keywords = collection.Keywords
	resp.CollectionSort = collection.CollectionSort
	resp.CollectionName = collection.CollectionName
	resp.CollectionImage = collection.CollectionImage
	resp.CreatorId = collection.CreatorId
	resp.UserId = param.UserId
	resp.IdCard = auth.IdCard
	resp.ClientIp = param.ClientIp
	resp.ChannelId = param.Channel
	resp.ItemId = param.ItemId
	resp.Total = 1
	resp.Mobile = user.MobileNum
	resp.RegisterAt = user.CreateAt
	resp.RegIp = user.RegIp
	resp.SeriesId = collection.SeriesId
	resp.TagId = collection.TagId
	resp.OrderNum = orderNum
	resp.Id = collection.Id
	resp.PayAmount = resp.CurPrice
	resp.ProductType = 0
	resp.Amount = fmt.Sprintf("%.2f", float64(resp.PayAmount)/100)
	resp.IsDiscountPrice = isDiscountPrice
	if resp.PayAmount == 0 {
		resp.PayStatus = 2
	}

	creatorInfo, err := svc.collection.GetCreatorInfo(fmt.Sprint(collection.CreatorId))
	if creatorInfo != nil && err == nil {
		resp.CreatorName = creatorInfo.CreatorName
		resp.CreatorAvatar = creatorInfo.CreatorAvatar
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(collection.TagId))
	if tag != nil && err == nil {
		resp.TagName = tag.TagName
	}

	series, err := svc.collection.GetSeriesById(fmt.Sprint(collection.SeriesId))
	if series != nil && err == nil {
		resp.SeriesName = series.SeriesName
	}

	// 获取藏品铸造信息
	detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("collection_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("collection_trace: invalid casting ownerType, itemId:%s, orderNum:%d, ownerId:%s", collection.ItemId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	resp.CastingId = detail.Id
	resp.OrderNum = detail.OrderNum
	resp.ItemNo = detail.ItemNo
	resp.ItemHash = detail.ItemHash

	resp.CreateAt = int(time.Now().Unix())
	log.Log.Infof("placeOrder_trace: 订单信息, resp:%+v", resp)
	if code := svc.OrderProcessV2(resp); code != errdef.SUCCESS {
		if resp.OrderNum > 0 {
			svc.collection.SAddCastingOrderNum(param.ItemId, int64(resp.OrderNum))
		}

		return code, nil
	}

	bts, _ := util.JsonFast.Marshal(resp)
	// 记录订单缓存信息
	if err := svc.Order.RecordOrderInfoByRds(resp.OrderId, string(bts)); err != nil {
		log.Log.Errorf("placeOrder_trace: record Order info by rds fail, orderId:%s, userId:%s, info:%s, err:%s",
			resp.OrderId, resp.UserId, string(bts), err)
		svc.collection.SAddCastingOrderNum(param.ItemId, int64(orderNum))
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 记录订单预购信息
	if err := svc.Order.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration+int64(tm)); err != nil {
		log.Log.Errorf("placeOrder_trace: record Order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
			resp.OrderId, err)
		svc.collection.SAddCastingOrderNum(param.ItemId, int64(orderNum))
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 记录需超时订单id
	if _, err := svc.Order.RecordOrderId(resp.OrderId); err != nil {
		svc.collection.SAddCastingOrderNum(param.ItemId, int64(orderNum))
		svc.Order.DelOrderPreInfo(resp.UserId)
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	return errdef.SUCCESS, resp
}

// 二级市场批量下单
func (svc *OrderModule) SaleBulkPurchase(param *morder.PlaceOrderReq) (int, string, bool) {
	info, err := svc.Order.GetOrderPreInfo(param.UserId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("placeOrder_trace: get Order pre info fail, userId:%s, itemId:%s, err:%s",
			param.UserId, param.ItemId, err)
		return errdef.COLLECTION_PURCHASE_FAIL, "", false
	}

	if info != "" {
		infoArr := strings.Split(info, "_")
		if len(infoArr) == 2 {
			orderId := infoArr[0]
			orderResp := &morder.OrderResp{
				OrderId: orderId,
				UserId:  param.UserId,
			}

			orderResp.HasPreOrder = true
			return errdef.SUCCESS, orderResp.OrderId, orderResp.HasPreOrder
		}
	}

	total, err := svc.coupon.GetTotalCoupon(param.UserId, "0", 4)
	if err != nil {
		log.Log.Errorf("sale_trace: get total coupon fail, userId:%s, err:%s", param.UserId, err)
	}

	if total == 0 {
		log.Log.Errorf("sale_trace: bulk coupon not enough, userId:%s", param.UserId)
		return errdef.SALE_BULK_COUPON_NOT_ENOUGH, "", false
	}

	collection, err := svc.collection.GetCollectionByItemId(param.ItemId)
	if collection == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get collection by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.ItemId, err)
		return errdef.COLLECTION_NOT_EXISTS, "", false
	}

	//infoArr := strings.Split(info, "_")
	//if len(infoArr) == 2 {
	//	orderId := infoArr[0]
	//	tm, _ := strconv.Atoi(infoArr[1])
	//	// orderId不为空 且 未超时 表示已预购 订单还在付款时间内
	//	if orderId != "" && tm > int(time.Now().Unix()) {
	//		// 从redis获取订单信息
	//		orderCache, err := svc.Order.GetOrderInfoByRds(orderId)
	//		// redis无 取数据库
	//		if orderCache == nil || err != nil {
	//			return svc.GetOrderInfo(orderId)
	//		}
	//
	//		orderCache.HasPreOrder = true
	//		return errdef.SUCCESS, orderCache
	//	}
	//}

	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("placeOrder_trace: user not found, userId:%s", param.UserId)
		return errdef.USER_NOT_EXISTS, "", false
	}
	auth := new(models.UserRealAuth)
	svc.Engine.Where("user_id = ?", param.UserId).Get(auth)

	if user.HasRealAuth != 1 {
		log.Log.Errorf("placeOrder_trace: user not real auth, userId:%s", user.UserId)
		return errdef.ORDER_USER_NOT_REAL_AUTH, "", false
	}
	saleConfig, err := svc.sale.GetNftCollectionConsignmentSale(param.ItemId)
	if saleConfig == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get collection by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.ItemId, err)
		return errdef.COLLECTION_NOT_EXISTS, "", false
	}

	//判断是否开启售卖
	if saleConfig.IsConsignmentSale == 0 {
		log.Log.Errorf("placeOrder_trace: saleConfig sale switch not open, userId:%s, sale_config_id:%s", param.UserId, saleConfig.Id)
		return errdef.SALE_COLLECTION_NOT_OPEN, "", false
	}
	//判断是否开启售卖
	if !(time.Now().Unix() >= saleConfig.ConsignmentSaleBegin && saleConfig.ConsignmentSaleEnd >= time.Now().Unix()) {
		log.Log.Errorf("collection time range is not start sale_config_id:%d,ConsignmentSaleBegin:%d,ConsignmentSaleEnd:%d,now:%d", saleConfig.Id, saleConfig.ConsignmentSaleBegin, saleConfig.ConsignmentSaleEnd, time.Now().Unix())
		return errdef.SALE_COLLECTION_TIME_RANGE_NOT_START, "", false
	}

	//if config.Global.Mode == string(consts.ModeProd) {
	//	forbidStatus, err := svc.Order.GetForbidStatus(user.UserId)
	//	if err != nil && err != redis.ErrNil {
	//		log.Log.Errorf("placeOrder_trace: get forbid status fail, userId:%s, err:%s", user.UserId, err)
	//	}
	//
	//	if forbidStatus == "1" {
	//		log.Log.Errorf("placeOrder_trace: user forbid place Order, userId:%s", user.UserId)
	//		return errdef.ORDER_NOT_PAY_MORE_TIMES, nil
	//	}
	//}

	//var saleProduct *models.NftCollectionConsignmentSaleProduct

	b, err := svc.sale.SetBulkPurchaseLock(param.UserId)
	if !b || err != nil {
		log.Log.Errorf("bulk_trace: set lock fail, userId:%s, acId:%s, b:%v, err:%s", param.UserId, b, err)
		return errdef.SALE_BULK_REPEAT_OP, "", false
	}

	if _, err := svc.sale.SetBulkPurchaseLockExpire(param.UserId); err != nil {
		log.Log.Errorf("bulk_trace: set lock expire fail, userId:%s, b:%v, err:%s", param.UserId, b, err)
	}

	defer func() {
		if _, err = svc.sale.DelBulkPurchaseLock(param.UserId); err != nil {
			log.Log.Errorf("bulk_trace: del lock fail,userId:%s, acId:%s, err:%s", param.UserId, err)
		}
	}()

	//自动锁定商品
	saleProducts, err := svc.sale.BulkPurchaseConsignmentSaleProduct(param.ItemId, user.UserId, param.WalletId, param.MinPrice, param.MaxPrice, param.Count)
	if saleProducts == nil || err != nil {
		log.Log.Errorf("SalePlaceOrder_trace: collection not sold, userId:%s, itemId:%s,err:%v", param.UserId, param.ItemId, err)
		return errdef.SALE_NOT_HAS_CAN_BUY, "", false
	}

	if len(saleProducts) < 2 || len(saleProducts) > 100 {
		log.Log.Errorf("SalePlaceOrder_trace: lock num not enough, len:%d, count:%d, userId:%s", len(saleProducts), param.Count, param.UserId)
		return errdef.SALE_BULK_NOT_ENOIGH, "", false
	}

	//不能购买自己寄售的藏品
	//log.Log.Debug("not allow to buy owner product, owner: %s  userid: %s", saleProduct.OwnerId, param.UserId)
	//if saleProduct.OwnerId == param.UserId {
	//	return errdef.NOT_ALLOW_BUY_OWNER_PRODUCT, nil
	//}

	//orderNum := saleProduct.OrderNum

	resp := &morder.OrderResp{}
	resp.IsEnough = true
	resp.IsBulkPurchase = 1
	resp.ItemId = param.ItemId
	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.OrderId = util.NewOrderId()
	resp.PayDuration = consts.PAYMENT_DURATION
	now := time.Now()
	tm := int(now.Unix())
	resp.CreateAt = tm
	resp.CreateTm = now.Format(consts.FORMAT_TM)
	resp.BackgroundImage = collection.BackgroundImage
	resp.Display3d = collection.Display3d
	resp.YMin = collection.YMin
	resp.YMax = collection.YMax
	//resp.CurPrice = saleProduct.SalePrice
	resp.SaleTime = collection.SaleTime
	resp.CollectionDetail = collection.CollectionDetail
	resp.MarketPrice = collection.MarketPrice
	resp.MediaUrl = collection.MediaUrl
	resp.MediaType = collection.MediaType
	resp.IapProductId = collection.IapProductId
	resp.AfterService = collection.AfterService
	resp.CollectionCreateAt = collection.CreateAt
	resp.Keywords = collection.Keywords
	resp.CollectionSort = collection.CollectionSort
	resp.CollectionName = collection.CollectionName
	resp.CollectionImage = collection.CollectionImage
	resp.CreatorId = collection.CreatorId
	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.ChannelId = param.Channel
	resp.ItemId = param.ItemId
	resp.Mobile = user.MobileNum
	resp.RegIp = user.RegIp
	resp.IdCard = auth.IdCard
	resp.RegisterAt = user.CreateAt
	resp.SeriesId = collection.SeriesId
	resp.TagId = collection.TagId
	//resp.OrderNum = orderNum
	resp.Id = collection.Id
	//resp.PayAmount = resp.CurPrice
	resp.ProductType = 1
	resp.Amount = fmt.Sprintf("%.2f", float64(resp.PayAmount)/100)
	//resp.SaleId = saleProduct.Id
	resp.WalletIds = make([]int, 0)
	util.JsonFast.Unmarshal([]byte(saleProducts[0].WalletIds), &resp.WalletIds)
	//if resp.PayAmount == 0 {
	//	resp.PayStatus = 2
	//}

	log.Log.Infof("bulk_trace: saleProducts:%+v", saleProducts)

	syscode, products, saleIds := svc.GenOrderProductInfo(collection, user.UserId, resp, saleProducts)
	if syscode != errdef.SUCCESS {
		log.Log.Errorf("SalePlaceOrder_trace: collection not sold, userId:%s, itemId:%s,err:%v", param.UserId, param.ItemId, err)
		// 将锁定的售卖订单放回去
		svc.sale.UnLockConsignmentSaleProductByIDS(saleIds)
		return errdef.SALE_COLLECTION_LOCK, "", false
	}

	if resp.SalerAccountType == 1 {
		resp.DivideStatus = 4
	}

	resp.Total = len(products)
	//resp.Products = products
	resp.PayAmount = resp.CurPrice

	log.Log.Infof("bulk_trace: products:%+v", products)

	//resp.CastingId = detail.Id
	//resp.OrderNum = detail.OrderNum
	//resp.ItemNo = detail.ItemNo
	//resp.ItemHash = detail.ItemHash
	//resp.SalerUserId = detail.OwnerId
	//resp.SalerMobileNum = saleUser.MobileNum // 手机号
	//resp.SalerAccountType = saleUser.AccountType
	resp.CreateAt = int(time.Now().Unix())
	log.Log.Infof("placeOrder_trace: 订单信息, resp:%+v", resp)
	if code := svc.BulkOrderProcess(resp, products); code != errdef.SUCCESS {
		if code > 0 {
			// 将锁定的售卖订单放回去
			svc.sale.UnLockConsignmentSaleProductByIDS(saleIds)
		}

		return code, "", false
	}

	b, err = svc.coupon.HasPermanentUseBulkCoupon(4, param.UserId)
	if err != nil {
		log.Log.Errorf("sale_trace: get user permanent use bulk coupon fail, userId:%s, err:%s", param.UserId, err)
	}

	if !b {
		// 未拥有永久批量券 则 消耗一张单次批量券
		affected, err := svc.coupon.UpdateBulkCouponInfo(param.UserId, 4, tm, 1)
		if affected != 1 || err != nil {
			log.Log.Errorf("sale_trace: update bulk coupon info fail, err:%s", err)
		}
	}

	bts, _ := util.JsonFast.Marshal(resp)
	// 记录订单缓存信息
	if err := svc.Order.RecordOrderInfoByRds(resp.OrderId, string(bts)); err != nil {
		log.Log.Errorf("placeOrder_trace: record Order info by rds fail, orderId:%s, userId:%s, info:%s, err:%s",
			resp.OrderId, resp.UserId, string(bts), err)
		// 将锁定的售卖订单放回去
		svc.sale.UnLockConsignmentSaleProductByIDS(saleIds)
		return errdef.COLLECTION_PURCHASE_FAIL, "", false
	}

	// 记录订单预购信息
	if err := svc.Order.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration+int64(tm)); err != nil {
		log.Log.Errorf("placeOrder_trace: record Order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
			resp.OrderId, err)
		// 将锁定的售卖订单放回去
		svc.sale.UnLockConsignmentSaleProductByIDS(saleIds)
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, "", false
	}

	// 记录需超时订单id
	if _, err := svc.Order.RecordOrderId(resp.OrderId); err != nil {
		// 将锁定的售卖订单放回去
		svc.sale.UnLockConsignmentSaleProductByIDS(saleIds)
		svc.Order.DelOrderPreInfo(resp.UserId)
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, "", false
	}

	if resp.ProductType == 1 && user.AccountType == consts.OWNER_TYPE_USER {
		if err := svc.Order.ForbidPlaceOrder(resp.UserId); err != nil {
			log.Log.Errorf("order_trace: forbid place Order fail, userId:%s, err:%s", resp.UserId, err)
		}
	}

	return errdef.SUCCESS, resp.OrderId, resp.HasPreOrder
}

// 批量购买异步发货
func (svc *OrderModule) PushBulkPurchaseEvent(orderId, userId string, now int) error {
	err := mq.PushEventMsg(mq.NewEvent(userId, mq.BulkPurchaseSuccessEvent(orderId), int32(consts.MSG_TYPE_BULK_PURCHASE_NOTIFY), now), config.Global.PulsarBulkPurchaseTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication)
	if err != nil {
		log.Log.Errorf("bulk_trace: push bulk purchase event fail, userId:%s, orderId:%s, err:%s", userId, orderId, err)
	}

	return err
}

// 批量购买 订单商品信息
func (svc *OrderModule) GenOrderProductInfo(collection *models.NftCollection, userId string, resp *morder.OrderResp, sales []*models.NftCollectionConsignmentSaleProduct) (int, []*models.NftOrderProduct, []int64) {
	creatorInfo, err := svc.collection.GetCreatorInfo(fmt.Sprint(collection.CreatorId))
	if creatorInfo != nil && err == nil {
		resp.CreatorName = creatorInfo.CreatorName
		resp.CreatorAvatar = creatorInfo.CreatorAvatar
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(collection.TagId))
	if tag != nil && err == nil {
		resp.TagName = tag.TagName
	}

	series, err := svc.collection.GetSeriesById(fmt.Sprint(collection.SeriesId))
	if series != nil && err == nil {
		resp.SeriesName = series.SeriesName
	}

	// 默认无普通用户寄售
	resp.SalerAccountType = 1
	now := int(time.Now().Unix())
	products := make([]*models.NftOrderProduct, 0)
	saleIds := make([]int64, 0)
	for _, item := range sales {
		saleIds = append(saleIds, item.Id)
		// 获取藏品铸造信息
		detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, item.OrderNum)
		if detail == nil || err != nil {
			log.Log.Errorf("collection_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
				collection.ItemId, item.OrderNum, err)
			continue
		}

		if detail.OwnerType == consts.OWNER_TYPE_DEV {
			log.Log.Errorf("collection_trace: invalid casting ownerType is 2 , itemId:%s, orderNum:%d, ownerId:%s", collection.ItemId, detail.OrderNum, err)
			continue
		}

		saleUser := svc.user.FindUserByUserid(detail.OwnerId)
		if saleUser == nil {
			log.Log.Errorf("placeOrder_trace: saleUSER not found, userId:%s", detail.OwnerId)
			continue
		}

		resp.CurPrice += item.SalePrice
		resp.SalerMobileNum = saleUser.MobileNum // 手机号
		// 如果售卖有普通用户的藏品 则记录类型 分账需用到
		if saleUser.AccountType == consts.OWNER_TYPE_USER {
			resp.SalerAccountType = saleUser.AccountType
		}

		product := &models.NftOrderProduct{
			OrderId:            resp.OrderId,
			CurPrice:           item.SalePrice,
			CollectionDetail:   collection.CollectionDetail,
			CollectionImage:    collection.CollectionImage,
			CollectionName:     collection.CollectionName,
			BackgroundImage:    collection.BackgroundImage,
			UserId:             userId,
			TagName:            tag.TagName,
			Keywords:           collection.Keywords,
			YMin:               collection.YMin,
			YMax:               collection.YMax,
			MarketPrice:        item.SalePrice,
			ItemId:             item.ItemId,
			SaleTime:           collection.SaleTime,
			CreatorId:          collection.CreatorId,
			Display3d:          collection.Display3d,
			CollectionSort:     collection.CollectionSort,
			CollectionCreateAt: collection.CreateAt,
			CreatorName:        creatorInfo.CreatorName,
			CreatorAvatar:      creatorInfo.CreatorAvatar,
			SeriesName:         series.SeriesName,
			ItemHash:           detail.ItemHash,
			ItemNo:             detail.ItemNo,
			CreateAt:           now,
			MediaUrl:           collection.MediaUrl,
			OrderNum:           detail.OrderNum,
			CastingId:          detail.Id,
			MediaType:          collection.MediaType,
			ClientIp:           resp.ClientIp,
			Mobile:             resp.Mobile,
			AccountType:        saleUser.AccountType,
			ConsignmentSaleId:  item.Id,
			PlatformCommission: int(float64(item.SalePrice) * 0.05),
			SaleUserId:         saleUser.UserId,
		}

		// 如果是官方出货
		if saleUser.AccountType == 1 {
			// 官方出货 不需要分账 默认成功
			product.PlatformCommission = item.SalePrice
			//product.DivideStatus = 4
		}

		products = append(products, product)
	}

	return errdef.SUCCESS, products, saleIds
}

// 寄售藏品下单
func (svc *OrderModule) SalePlaceOrder(param *morder.PlaceOrderReq) (int, *morder.OrderResp) {
	info, err := svc.Order.GetOrderPreInfo(param.UserId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("placeOrder_trace: get Order pre info fail, userId:%s, itemId:%s, err:%s",
			param.UserId, param.ItemId, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if info != "" {
		infoArr := strings.Split(info, "_")
		if len(infoArr) == 2 {
			orderId := infoArr[0]
			orderResp := &morder.OrderResp{
				OrderId: orderId,
				UserId:  param.UserId,
			}

			orderResp.HasPreOrder = true
			return errdef.SUCCESS, orderResp
		}
	}

	collection, err := svc.collection.GetCollectionByItemId(param.ItemId)
	if err != nil || collection == nil {
		log.Log.Errorf("placeOrder_trace: collectio not found, userId:%s, itemId:%s, err:%s", param.UserId, param.ItemId, err)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}
	//infoArr := strings.Split(info, "_")
	//if len(infoArr) == 2 {
	//	orderId := infoArr[0]
	//	tm, _ := strconv.Atoi(infoArr[1])
	//	// orderId不为空 且 未超时 表示已预购 订单还在付款时间内
	//	if orderId != "" && tm > int(time.Now().Unix()) {
	//		// 从redis获取订单信息
	//		orderCache, err := svc.Order.GetOrderInfoByRds(orderId)
	//		// redis无 取数据库
	//		if orderCache == nil || err != nil {
	//			return svc.GetOrderInfo(orderId)
	//		}
	//
	//		orderCache.HasPreOrder = true
	//		return errdef.SUCCESS, orderCache
	//	}
	//}

	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("placeOrder_trace: user not found, userId:%s", param.UserId)
		return errdef.USER_NOT_EXISTS, nil
	}
	auth := new(models.UserRealAuth)
	svc.Engine.Where("user_id = ?", param.UserId).Get(auth)

	if user.HasRealAuth != 1 {
		log.Log.Errorf("placeOrder_trace: user not real auth, userId:%s", user.UserId)
		return errdef.ORDER_USER_NOT_REAL_AUTH, nil
	}
	saleConfig, err := svc.sale.GetNftCollectionConsignmentSale(param.ItemId)
	if saleConfig == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get collection by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.ItemId, err)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}

	//判断是否开启售卖
	if saleConfig.IsConsignmentSale == 0 {
		log.Log.Errorf("placeOrder_trace: saleConfig sale switch not open, userId:%s, sale_config_id:%s", param.UserId, saleConfig.Id)
		return errdef.SALE_COLLECTION_NOT_OPEN, nil
	}
	//判断是否开启售卖
	if !(time.Now().Unix() >= saleConfig.ConsignmentSaleBegin && saleConfig.ConsignmentSaleEnd >= time.Now().Unix()) {
		log.Log.Errorf("collection time range is not start sale_config_id:%d,ConsignmentSaleBegin:%d,ConsignmentSaleEnd:%d,now:%d", saleConfig.Id, saleConfig.ConsignmentSaleBegin, saleConfig.ConsignmentSaleEnd, time.Now().Unix())
		return errdef.SALE_COLLECTION_TIME_RANGE_NOT_START, nil
	}

	//if config.Global.Mode == string(consts.ModeProd) {
	//	forbidStatus, err := svc.Order.GetForbidStatus(user.UserId)
	//	if err != nil && err != redis.ErrNil {
	//		log.Log.Errorf("placeOrder_trace: get forbid status fail, userId:%s, err:%s", user.UserId, err)
	//	}
	//
	//	if forbidStatus == "1" {
	//		log.Log.Errorf("placeOrder_trace: user forbid place Order, userId:%s", user.UserId)
	//		return errdef.ORDER_NOT_PAY_MORE_TIMES, nil
	//	}
	//}

	var saleProduct *models.NftCollectionConsignmentSaleProduct

	if param.SaleId != "" {
		saleProduct, err = svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(param.SaleId))
		if saleProduct == nil || err != nil {
			log.Log.Errorf("SalePlaceOrder_trace: get sale product fail, saleId:%s, err:%s", param.SaleId, err)
			return errdef.SALE_PRODUCT_NOT_EXISTS, nil
		}

		if saleProduct.OwnerId == param.UserId {
			log.Log.Debug("SalePlaceOrder_trace: not allow to buy owner product, owner: %s  userid: %s", saleProduct.OwnerId, param.UserId)
			return errdef.NOT_ALLOW_BUY_OWNER_PRODUCT, nil
		}
	}

	// 查询藏品寄售表，锁定藏品
	switch param.IsAutoLock {
	case 0:
		//通过售卖id 锁定
		saleProduct, err = svc.sale.GetNftCollectionConsignmentSaleProductByID(param.SaleId, user.UserId)
	case 1:
		//自动锁定商品
		saleProduct, err = svc.sale.AutoLockCollectionConsignmentSaleProduct(param.ItemId, user.UserId, param.WalletId)
	}

	if saleProduct == nil || err != nil {
		log.Log.Errorf("SalePlaceOrder_trace: collection not sold, userId:%s, itemId:%s,err:%v", param.UserId, param.ItemId, err)
		return errdef.SALE_COLLECTION_LOCK, nil
	}

	//不能购买自己寄售的藏品
	//log.Log.Debug("not allow to buy owner product, owner: %s  userid: %s", saleProduct.OwnerId, param.UserId)
	//if saleProduct.OwnerId == param.UserId {
	//	return errdef.NOT_ALLOW_BUY_OWNER_PRODUCT, nil
	//}

	orderNum := saleProduct.OrderNum
	resp := &morder.OrderResp{}
	resp.IsEnough = true

	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.OrderId = util.NewOrderId()
	resp.PayDuration = consts.PAYMENT_DURATION
	now := time.Now()
	tm := int(now.Unix())
	resp.CreateAt = tm
	resp.CreateTm = now.Format(consts.FORMAT_TM)
	resp.BackgroundImage = collection.BackgroundImage
	resp.Display3d = collection.Display3d
	resp.YMin = collection.YMin
	resp.YMax = collection.YMax
	resp.CurPrice = saleProduct.SalePrice
	resp.SaleTime = collection.SaleTime
	resp.CollectionDetail = collection.CollectionDetail
	resp.MarketPrice = collection.MarketPrice
	resp.MediaUrl = collection.MediaUrl
	resp.MediaType = collection.MediaType
	resp.IapProductId = collection.IapProductId
	resp.AfterService = collection.AfterService
	resp.CollectionCreateAt = collection.CreateAt
	resp.Keywords = collection.Keywords
	resp.CollectionSort = collection.CollectionSort
	resp.CollectionName = collection.CollectionName
	resp.CollectionImage = collection.CollectionImage
	resp.CreatorId = collection.CreatorId
	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.ChannelId = param.Channel
	resp.ItemId = param.ItemId
	resp.Total = 1
	resp.Mobile = user.MobileNum
	resp.RegIp = user.RegIp
	resp.IdCard = auth.IdCard
	resp.RegisterAt = user.CreateAt
	resp.SeriesId = collection.SeriesId
	resp.TagId = collection.TagId
	resp.OrderNum = orderNum
	resp.Id = collection.Id
	resp.PayAmount = resp.CurPrice
	resp.ProductType = 1
	resp.Amount = fmt.Sprintf("%.2f", float64(resp.PayAmount)/100)
	resp.SaleId = saleProduct.Id
	resp.WalletIds = make([]int, 0)

	util.JsonFast.Unmarshal([]byte(saleProduct.WalletIds), &resp.WalletIds)
	if resp.PayAmount == 0 {
		resp.PayStatus = 2
	}

	creatorInfo, err := svc.collection.GetCreatorInfo(fmt.Sprint(collection.CreatorId))
	if creatorInfo != nil && err == nil {
		resp.CreatorName = creatorInfo.CreatorName
		resp.CreatorAvatar = creatorInfo.CreatorAvatar
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(collection.TagId))
	if tag != nil && err == nil {
		resp.TagName = tag.TagName
	}

	series, err := svc.collection.GetSeriesById(fmt.Sprint(collection.SeriesId))
	if series != nil && err == nil {
		resp.SeriesName = series.SeriesName
	}

	// 获取藏品铸造信息
	detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("collection_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if detail.OwnerType == consts.OWNER_TYPE_DEV {
		log.Log.Errorf("collection_trace: invalid casting ownerType is 2 , itemId:%s, orderNum:%d, ownerId:%s", collection.ItemId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}
	saleUser := svc.user.FindUserByUserid(detail.OwnerId)
	if saleUser == nil {
		log.Log.Errorf("placeOrder_trace: saleUSER not found, userId:%s", detail.OwnerId)
		return errdef.USER_NOT_EXISTS, nil
	}
	resp.CastingId = detail.Id
	resp.OrderNum = detail.OrderNum
	resp.ItemNo = detail.ItemNo
	resp.ItemHash = detail.ItemHash
	resp.SalerUserId = detail.OwnerId
	resp.SalerMobileNum = saleUser.MobileNum // 手机号
	resp.SalerAccountType = saleUser.AccountType
	resp.CreateAt = int(time.Now().Unix())
	log.Log.Infof("placeOrder_trace: 订单信息, resp:%+v", resp)
	if code := svc.OrderProcessV2(resp); code != errdef.SUCCESS {
		if code > 0 {
			// 将锁定的售卖订单放回去
			svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		}

		return code, nil
	}

	bts, _ := util.JsonFast.Marshal(resp)
	// 记录订单缓存信息
	if err := svc.Order.RecordOrderInfoByRds(resp.OrderId, string(bts)); err != nil {
		log.Log.Errorf("placeOrder_trace: record Order info by rds fail, orderId:%s, userId:%s, info:%s, err:%s",
			resp.OrderId, resp.UserId, string(bts), err)
		// 将锁定的售卖订单放回去
		svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 记录订单预购信息
	if err := svc.Order.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration+int64(tm)); err != nil {
		log.Log.Errorf("placeOrder_trace: record Order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
			resp.OrderId, err)
		// 将锁定的售卖订单放回去
		svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 记录需超时订单id
	if _, err := svc.Order.RecordOrderId(resp.OrderId); err != nil {
		// 将锁定的售卖订单放回去
		svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		svc.Order.DelOrderPreInfo(resp.UserId)
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if resp.ProductType == 1 && user.AccountType == consts.OWNER_TYPE_USER {
		if err := svc.Order.ForbidPlaceOrder(resp.UserId); err != nil {
			log.Log.Errorf("order_trace: forbid place Order fail, userId:%s, err:%s", resp.UserId, err)
		}
	}

	return errdef.SUCCESS, resp
}

// 盲盒下单
func (svc *OrderModule) PlaceOrderByBlindBox(param *morder.PlaceBlindBoxReq) (int, *morder.OrderResp) {
	info, err := svc.Order.GetOrderPreInfo(param.UserId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("placeOrder_trace: get Order pre info fail, userId:%s, itemId:%s, err:%s",
			param.UserId, param.BlindId, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if info != "" {
		infoArr := strings.Split(info, "_")
		if len(infoArr) == 2 {
			orderId := infoArr[0]
			orderResp := &morder.OrderResp{
				OrderId: orderId,
				UserId:  param.UserId,
			}

			orderResp.HasPreOrder = true
			return errdef.SUCCESS, orderResp
		}
	}

	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("placeOrder_trace: user not found, userId:%s", param.UserId)
		return errdef.USER_NOT_EXISTS, nil
	}

	auth := new(models.UserRealAuth)
	svc.Engine.Where("user_id = ?", param.UserId).Get(auth)

	if user.HasRealAuth != 1 {
		log.Log.Errorf("placeOrder_trace: user not real auth, userId:%s", user.UserId)
		return errdef.ORDER_USER_NOT_REAL_AUTH, nil
	}

	blindbox, err := svc.box.GetBlindBoxByItemId(param.BlindId)
	if blindbox == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get blindbox by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.BlindId, err)
		return errdef.BLINDBOX_NOT_EXISTS, nil
	}

	// 盲盒类型是否为售卖 todo: 暂不支持0元购
	if blindbox.BlindType != consts.COLLECTION_TYPE_SALE || blindbox.CurPrice == 0 {
		log.Log.Errorf("placeOrder_trace: invalid blindbox type, itemId:%s, userId:%s, type:%d, curPrice:%d",
			blindbox.BlindId, user.UserId, blindbox.BlindType, blindbox.CurPrice)
		return errdef.BLINDBOX_INVALID_TYPE, nil
	}

	nowTm := int(time.Now().Unix())
	if blindbox.SaleTime > nowTm && blindbox.HasActivity == 0 {
		log.Log.Errorf("placeOrder_trace: blindbox not sold, userId:%s, itemId:%s", param.UserId, param.BlindId)
		return errdef.BLINDBOX_NOT_SOLD, nil
	}

	status, err := svc.box.GetSoldOutStatus(param.BlindId)
	if status == 1 && err == nil {
		log.Log.Infof("placeOrder_trace: blindbox sold out, itemId:%s, status:%d", param.BlindId, status)
		return errdef.BLINDBOX_PURCHASE_FAIL, nil
	}

	// 发售时间 > 当前时间 并且 开启了抽签优先购活动 则判断用户是否中签
	// 如果 发售时间 < 当前时间 则表示正式发售了 无需判断是否中签
	if blindbox.SaleTime > nowTm && blindbox.HasActivity == 1 {
		// 判断是否中签
		if code := svc.UserHasWinLottery(nowTm, blindbox.HasActivity, blindbox.AdvancePurchaseTm, blindbox.ActivityId,
			param.UserId, blindbox.BlindId); code != errdef.SUCCESS {
			return code, nil
		}
	}

	// 需要预约购买 查看是否预约
	//if blindbox.BuyType == 0 {
	//	info, err := svc.collection.GetUserAppointmentInfo(param.UserId, param.ItemId)
	//	if err != nil {
	//		log.Log.Errorf("placeOrder_trace: get user appointment info fail,itemId:%s, userId:%s, err:%s",
	//			param.ItemId, param.UserId, err)
	//		return errdef.COLLECTION_GET_APPOINTMENT_FAIL, nil
	//	}
	//
	//	if info == nil {
	//		log.Log.Errorf("placeOrder_trace: blindbox not appointment, can not purchase, itemId:%s, userId:%s",
	//			param.ItemId, param.UserId)
	//		return errdef.COLLECTION_NOT_APPOINTMENT, nil
	//	}
	//}

	//purchaseCount, err := svc.Engine.Where("user_id=? and pay_status=2 and item_id=? and product_type=0", param.UserId, param.ItemId).Count(new(models.NftOrders))
	//if err != nil {
	//	log.Log.Errorf("db.count fail err:%v, userId:%s", err, param.UserId)
	//}
	//
	//// 是否限制新人购买
	//if blindbox.NewUseLimitPurchase == 1 {
	//	//判断是否新人
	//	if time.Now().Unix() > int64(user.CreateAt+3600*24*3) {
	//		return errdef.NEW_USER_LIMIT_PURCHASE, nil
	//	}
	//}
	//// 判断用户是否限购
	//if blindbox.IsLimitPurchase == 1 && blindbox.LimitPurchaseNum > 0 {
	//	if blindbox.NewUseLimitPurchase == 1 {
	//		if time.Now().Unix() <= int64(user.CreateAt+3600*24*3) && int(purchaseCount) >= blindbox.LimitPurchaseNum {
	//			log.Log.Errorf("placeOrder_trace: saleConfig sale limit purchase count:%d,user purchase count:%d, sale_config_id:%s", param.UserId, blindbox.LimitPurchaseNum, purchaseCount, blindbox.Id)
	//			return errdef.SALE_COLLECTION_Limit_PURCHASE, nil
	//		}
	//	} else {
	//		if int(purchaseCount) >= blindbox.LimitPurchaseNum {
	//			log.Log.Errorf("placeOrder_trace: saleConfig sale limit purchase count:%d,user purchase count:%d, sale_config_id:%s", param.UserId, blindbox.LimitPurchaseNum, purchaseCount, blindbox.Id)
	//			return errdef.SALE_COLLECTION_Limit_PURCHASE, nil
	//		}
	//	}
	//}
	//isDiscountPrice := 0
	//
	//discountCount, err := svc.Engine.Where("user_id=? and pay_status=2 and item_id=? and product_type=0 and is_discount_price=1", param.UserId, param.ItemId).Count(new(models.NftOrders))
	//if err != nil {
	//	log.Log.Errorf("db.count fail err:%v, userId:%s", err, param.UserId)
	//}
	//// 是否有优惠购
	//if blindbox.IsFirstDiscount == 1 && blindbox.FirstDiscountPrice > 0 && discountCount == 0 {
	//	//判断是否新人
	//	//if time.Now().Unix() <= int64(user.CreateAt+3600*24*3) {
	//	blindbox.CurPrice = blindbox.FirstDiscountPrice
	//	isDiscountPrice = 1
	//	//}
	//}

	resp := &morder.OrderResp{}
	resp.IsEnough = true
	orderNum, err := svc.box.SPopCastingOrderNum(param.BlindId)
	if err != nil {
		if err == redis.ErrNil {
			log.Log.Errorf("placeOrder_trace: itemId:%s, userId:%s, blindbox sold out", param.BlindId, param.UserId)
			resp.IsEnough = false
			return errdef.COLLECTION_PURCHASE_FAIL, nil
		}

		log.Log.Errorf("placeOrder_trace: spop casting orderNum fail, userId:%s, itemId:%s, err:%s", param.UserId, param.BlindId, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.OrderId = util.NewOrderId()
	resp.PayDuration = consts.PAYMENT_DURATION
	now := time.Now()
	tm := int(now.Unix())
	resp.CreateAt = tm
	resp.CreateTm = now.Format(consts.FORMAT_TM)
	resp.BackgroundImage = blindbox.BackgroundImage
	resp.Display3d = blindbox.Display3d
	resp.YMin = blindbox.YMin
	resp.YMax = blindbox.YMax
	resp.CurPrice = blindbox.CurPrice
	resp.SaleTime = blindbox.SaleTime
	resp.CollectionDetail = blindbox.BlindDetail
	resp.MarketPrice = blindbox.MarketPrice
	resp.MediaUrl = blindbox.MediaUrl
	resp.MediaType = blindbox.MediaType
	resp.IapProductId = blindbox.IapProductId
	resp.AfterService = blindbox.AfterService
	resp.CollectionCreateAt = blindbox.CreateAt
	resp.Keywords = blindbox.Keywords
	resp.CollectionSort = blindbox.BlindSort
	resp.CollectionName = blindbox.BlindName
	resp.CollectionImage = blindbox.BlindImage
	resp.CreatorId = blindbox.CreatorId
	resp.UserId = param.UserId
	resp.IdCard = auth.IdCard
	resp.ClientIp = param.ClientIp
	resp.ChannelId = param.Channel
	resp.ItemId = param.BlindId
	resp.Total = 1
	resp.Mobile = user.MobileNum
	resp.RegisterAt = user.CreateAt
	resp.RegIp = user.RegIp
	resp.SeriesId = blindbox.SeriesId
	resp.TagId = blindbox.TagId
	resp.OrderNum = orderNum
	resp.Id = blindbox.Id
	resp.PayAmount = resp.CurPrice
	resp.ProductType = 0
	resp.OrderType = 1
	resp.Amount = fmt.Sprintf("%.2f", float64(resp.PayAmount)/100)
	//resp.IsDiscountPrice = isDiscountPrice
	if resp.PayAmount == 0 {
		resp.PayStatus = 2
	}

	creatorInfo, err := svc.collection.GetCreatorInfo(fmt.Sprint(blindbox.CreatorId))
	if creatorInfo != nil && err == nil {
		resp.CreatorName = creatorInfo.CreatorName
		resp.CreatorAvatar = creatorInfo.CreatorAvatar
	}

	tag, err := svc.box.GetTagInfo(fmt.Sprint(blindbox.TagId))
	if tag != nil && err == nil {
		resp.TagName = tag.TagName
	}

	series, err := svc.box.GetSeriesById(fmt.Sprint(blindbox.SeriesId))
	if series != nil && err == nil {
		resp.SeriesName = series.SeriesName
	}

	// 获取盲盒铸造信息
	detail, err := svc.box.GetCastingInfoByOrderNum(blindbox.BlindId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			blindbox.BlindId, orderNum, err)
		return errdef.BLINDBOX_PURCHASE_FAIL, nil
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("placeOrder_trace: invalid casting ownerType, itemId:%s, orderNum:%d, ownerId:%s", blindbox.BlindId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	resp.CastingId = detail.Id
	resp.OrderNum = detail.OrderNum
	resp.ItemNo = detail.BlindNo
	resp.ItemHash = detail.BlindHash

	resp.CreateAt = int(time.Now().Unix())
	log.Log.Infof("placeOrder_trace: 订单信息, resp:%+v", resp)
	if code := svc.OrderProcessV2(resp); code != errdef.SUCCESS {
		if resp.OrderNum > 0 {
			svc.box.SAddCastingOrderNum(param.BlindId, int64(resp.OrderNum))
		}

		return code, nil
	}

	bts, _ := util.JsonFast.Marshal(resp)
	// 记录订单缓存信息
	if err := svc.Order.RecordOrderInfoByRds(resp.OrderId, string(bts)); err != nil {
		log.Log.Errorf("placeOrder_trace: record Order info by rds fail, orderId:%s, userId:%s, info:%s, err:%s",
			resp.OrderId, resp.UserId, string(bts), err)
		svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 记录订单预购信息
	if err := svc.Order.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration+int64(tm)); err != nil {
		log.Log.Errorf("placeOrder_trace: record Order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
			resp.OrderId, err)
		svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 记录需超时订单id
	if _, err := svc.Order.RecordOrderId(resp.OrderId); err != nil {
		svc.collection.SAddCastingOrderNum(param.BlindId, int64(orderNum))
		svc.Order.DelOrderPreInfo(resp.UserId)
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	return errdef.SUCCESS, resp
}

func (svc *OrderModule) SalePlaceBlindBoxOrder(param *morder.PlaceBlindBoxReq) (int, *morder.OrderResp) {
	info, err := svc.Order.GetOrderPreInfo(param.UserId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("placeBlindBox_trace: get Order pre info fail, userId:%s, itemId:%s, err:%s",
			param.UserId, param.BlindId, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if info != "" {
		infoArr := strings.Split(info, "_")
		if len(infoArr) == 2 {
			orderId := infoArr[0]
			orderResp := &morder.OrderResp{
				OrderId: orderId,
				UserId:  param.UserId,
			}

			orderResp.HasPreOrder = true
			return errdef.SUCCESS, orderResp
		}
	}

	//infoArr := strings.Split(info, "_")
	//if len(infoArr) == 2 {
	//	orderId := infoArr[0]
	//	tm, _ := strconv.Atoi(infoArr[1])
	//	// orderId不为空 且 未超时 表示已预购 订单还在付款时间内
	//	if orderId != "" && tm > int(time.Now().Unix()) {
	//		// 从redis获取订单信息
	//		orderCache, err := svc.Order.GetOrderInfoByRds(orderId)
	//		// redis无 取数据库
	//		if orderCache == nil || err != nil {
	//			return svc.GetOrderInfo(orderId)
	//		}
	//
	//		orderCache.HasPreOrder = true
	//		return errdef.SUCCESS, orderCache
	//	}
	//}

	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("placeBlindBox_trace: user not found, userId:%s", param.UserId)
		return errdef.USER_NOT_EXISTS, nil
	}
	auth := new(models.UserRealAuth)
	svc.Engine.Where("user_id = ?", param.UserId).Get(auth)

	if user.HasRealAuth != 1 {
		log.Log.Errorf("placeBlindBox_trace: user not real auth, userId:%s", user.UserId)
		return errdef.ORDER_USER_NOT_REAL_AUTH, nil
	}
	saleConfig, err := svc.box.GetNftBlindConsignmentSale(param.BlindId)
	if saleConfig == nil || err != nil {
		log.Log.Errorf("placeBlindBox_trace: get blindBox by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.BlindId, err)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}

	//判断是否开启售卖
	if saleConfig.IsConsignmentSale == 0 {
		log.Log.Errorf("placeBlindBox_trace: saleConfig sale switch not open, userId:%s, sale_config_id:%s", param.UserId, saleConfig.Id)
		return errdef.SALE_COLLECTION_NOT_OPEN, nil
	}
	//判断是否开启售卖
	if !(time.Now().Unix() >= saleConfig.ConsignmentSaleBegin && saleConfig.ConsignmentSaleEnd >= time.Now().Unix()) {
		log.Log.Errorf("placeBlindBox_trace: blindBox time range is not start sale_config_id:%d,ConsignmentSaleBegin:%d,ConsignmentSaleEnd:%d,now:%d", saleConfig.Id, saleConfig.ConsignmentSaleBegin, saleConfig.ConsignmentSaleEnd, time.Now().Unix())
		return errdef.SALE_COLLECTION_TIME_RANGE_NOT_START, nil
	}

	//if config.Global.Mode == string(consts.ModeProd) {
	//	forbidStatus, err := svc.Order.GetForbidStatus(user.UserId)
	//	if err != nil && err != redis.ErrNil {
	//		log.Log.Errorf("placeOrder_trace: get forbid status fail, userId:%s, err:%s", user.UserId, err)
	//	}
	//
	//	if forbidStatus == "1" {
	//		log.Log.Errorf("placeOrder_trace: user forbid place Order, userId:%s", user.UserId)
	//		return errdef.ORDER_NOT_PAY_MORE_TIMES, nil
	//	}
	//}

	var saleProduct *models.NftBlindConsignmentSaleProduct

	if param.SaleId != "" {
		saleProduct, err = svc.box.GetBaseNftBlindConsignmentSaleProductByID(fmt.Sprint(param.SaleId))
		if saleProduct == nil || err != nil {
			log.Log.Errorf("placeBlindBox_trace: get sale product fail, saleId:%s, err:%s", param.SaleId, err)
			return errdef.SALE_PRODUCT_NOT_EXISTS, nil
		}

		if saleProduct.OwnerId == param.UserId {
			log.Log.Debug("placeBlindBox_trace: not allow to buy owner product, owner: %s  userid: %s", saleProduct.OwnerId, param.UserId)
			return errdef.NOT_ALLOW_BUY_OWNER_PRODUCT, nil
		}
	}

	// 查询藏品寄售表，锁定藏品
	switch param.IsAutoLock {
	case 0:
		//通过售卖id 锁定
		saleProduct, err = svc.box.GetNftBlindConsignmentSaleProductByID(param.SaleId, user.UserId)
	case 1:
		//自动锁定商品
		saleProduct, err = svc.box.AutoLockBlindBoxConsignmentSaleProduct(param.BlindId, user.UserId)
	}

	if saleProduct == nil || err != nil {
		log.Log.Errorf("placeBlindBox_trace: blindBox not sold, userId:%s, itemId:%s,err:%v", param.UserId, param.BlindId, err)
		return errdef.SALE_COLLECTION_LOCK, nil
	}

	//不能购买自己寄售的藏品
	//log.Log.Debug("not allow to buy owner product, owner: %s  userid: %s", saleProduct.OwnerId, param.UserId)
	//if saleProduct.OwnerId == param.UserId {
	//	return errdef.NOT_ALLOW_BUY_OWNER_PRODUCT, nil
	//}

	orderNum := saleProduct.OrderNum
	blindBox, err := svc.box.GetBlindBoxByBlindId(param.BlindId)
	if blindBox == nil || err != nil {
		log.Log.Errorf("placeBlindBox_trace: get blindBox by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.BlindId, err)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}
	resp := &morder.OrderResp{}
	resp.IsEnough = true

	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.OrderId = util.NewOrderId()
	resp.PayDuration = consts.PAYMENT_DURATION
	now := time.Now()
	tm := int(now.Unix())
	resp.CreateAt = tm
	resp.CreateTm = now.Format(consts.FORMAT_TM)
	resp.BackgroundImage = blindBox.BackgroundImage
	resp.Display3d = blindBox.Display3d
	resp.YMin = blindBox.YMin
	resp.YMax = blindBox.YMax
	resp.CurPrice = saleProduct.SalePrice

	resp.SaleTime = blindBox.SaleTime
	resp.CollectionDetail = blindBox.BlindDetail
	resp.MarketPrice = blindBox.MarketPrice
	resp.MediaUrl = blindBox.MediaUrl
	resp.MediaType = blindBox.MediaType
	resp.AfterService = blindBox.AfterService
	resp.CollectionCreateAt = blindBox.CreateAt
	resp.Keywords = blindBox.Keywords
	resp.CollectionSort = blindBox.BlindSort
	resp.CollectionName = blindBox.BlindName
	resp.CollectionImage = blindBox.BlindImage
	resp.CreatorId = blindBox.CreatorId

	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.ChannelId = param.Channel
	resp.ItemId = param.BlindId
	resp.Total = 1
	resp.Mobile = user.MobileNum
	resp.RegIp = user.RegIp
	resp.IdCard = auth.IdCard
	resp.RegisterAt = user.CreateAt
	resp.SeriesId = blindBox.SeriesId
	resp.TagId = blindBox.TagId
	resp.OrderNum = orderNum
	resp.Id = blindBox.Id
	resp.PayAmount = resp.CurPrice
	resp.ProductType = 1
	resp.Amount = fmt.Sprintf("%.2f", float64(resp.PayAmount)/100)
	resp.SaleId = saleProduct.Id
	// 1 盲盒
	resp.OrderType = 1
	resp.WalletIds = make([]int, 0)

	util.JsonFast.Unmarshal([]byte(saleProduct.WalletIds), &resp.WalletIds)
	if resp.PayAmount == 0 {
		resp.PayStatus = 2
	}

	creatorInfo, err := svc.collection.GetCreatorInfo(fmt.Sprint(blindBox.CreatorId))
	if creatorInfo != nil && err == nil {
		resp.CreatorName = creatorInfo.CreatorName
		resp.CreatorAvatar = creatorInfo.CreatorAvatar
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(blindBox.TagId))
	if tag != nil && err == nil {
		resp.TagName = tag.TagName
	}

	series, err := svc.collection.GetSeriesById(fmt.Sprint(blindBox.SeriesId))
	if series != nil && err == nil {
		resp.SeriesName = series.SeriesName
	}

	// 获取藏品铸造信息
	detail, err := svc.box.GetCastingInfoByOrderNum(blindBox.BlindId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("placeBlindBox_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			blindBox.BlindId, orderNum, err)
	}

	if detail.OwnerType == consts.OWNER_TYPE_DEV {
		log.Log.Errorf("placeBlindBox_trace: invalid casting ownerType is 2 , itemId:%s, orderNum:%d, ownerId:%s", blindBox.BlindId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}
	saleUser := svc.user.FindUserByUserid(detail.OwnerId)
	if saleUser == nil {
		log.Log.Errorf("placeBlindBox_trace: saleUSER not found, userId:%s", detail.OwnerId)
		return errdef.USER_NOT_EXISTS, nil
	}
	resp.CastingId = detail.Id
	resp.OrderNum = detail.OrderNum
	resp.ItemNo = detail.BlindNo
	resp.ItemHash = detail.BlindHash
	resp.SalerUserId = detail.OwnerId
	resp.SalerMobileNum = saleUser.MobileNum // 手机号
	resp.SalerAccountType = saleUser.AccountType
	resp.CreateAt = int(time.Now().Unix())
	log.Log.Infof("placeBlindBox_trace: 订单信息, resp:%+v", resp)
	if code := svc.OrderProcessV2(resp); code != errdef.SUCCESS {
		if code > 0 {
			// 将锁定的售卖订单放回去
			svc.box.UnLockBlindBoxConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		}

		return code, nil
	}

	bts, _ := util.JsonFast.Marshal(resp)
	// 记录订单缓存信息
	if err := svc.Order.RecordOrderInfoByRds(resp.OrderId, string(bts)); err != nil {
		log.Log.Errorf("placeBlindBox_trace: record Order info by rds fail, orderId:%s, userId:%s, info:%s, err:%s",
			resp.OrderId, resp.UserId, string(bts), err)
		// 将锁定的售卖订单放回去
		svc.box.UnLockBlindBoxConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 记录订单预购信息
	if err := svc.Order.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration+int64(tm)); err != nil {
		log.Log.Errorf("placeBlindBox_trace: record Order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
			resp.OrderId, err)
		// 将锁定的售卖订单放回去
		svc.box.UnLockBlindBoxConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	// 记录需超时订单id
	if _, err := svc.Order.RecordOrderId(resp.OrderId); err != nil {
		// 将锁定的售卖订单放回去
		svc.box.UnLockBlindBoxConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		svc.Order.DelOrderPreInfo(resp.UserId)
		svc.Order.DelOrderInfoByRds(resp.OrderId)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if resp.ProductType == 1 && user.AccountType == consts.OWNER_TYPE_USER {
		if err := svc.Order.ForbidPlaceOrder(resp.UserId); err != nil {
			log.Log.Errorf("placeBlindBox_trace: forbid place Order fail, userId:%s, err:%s", resp.UserId, err)
		}
	}

	return errdef.SUCCESS, resp
}

// 添加订单
func (svc *OrderModule) AddOrder(resp *morder.OrderResp) (int64, error) {
	str, _ := util.JsonFast.MarshalToString(resp)

	order := &models.NftOrders{
		OrderId:           resp.OrderId,
		Extra:             str,
		UserId:            resp.UserId,
		PayAmount:         resp.PayAmount,
		OrderTypeName:     fmt.Sprintf("购买《%s》", resp.CollectionName),
		ChannelId:         resp.ChannelId,
		CreateAt:          resp.CreateAt,
		UpdateAt:          resp.CreateAt,
		Count:             1,
		PayStatus:         resp.PayStatus,
		ProductType:       resp.ProductType,
		ConsignmentSaleId: resp.SaleId,
		ItemId:            resp.ItemId,
		ItemNo:            resp.ItemNo,
		IsDiscountPrice:   resp.IsDiscountPrice,
		OrderType:         resp.OrderType,
		IsBulkPurchase:    resp.IsBulkPurchase,
	}

	if resp.Total > 1 {
		order.Count = resp.Total
	}

	if resp.DivideStatus > 0 {
		order.DivideStatus = resp.DivideStatus
	}

	if resp.ChannelId == consts.PLT_TYPE_IOS {
		order.ChannelId = consts.APPLE_ID
	}

	return svc.Order.AddOrder(order)
}

// 添加订单藏品信息
func (svc *OrderModule) AddOrderProduct(resp *morder.OrderResp) (int64, error) {
	return svc.Order.AddOrderCollection(resp)
}

// 批量下单
func (svc *OrderModule) BulkOrderProcess(resp *morder.OrderResp, products []*models.NftOrderProduct) int {
	affected, err := svc.Order.AddOrderProducts(products)
	if int(affected) != len(products) || err != nil {
		log.Log.Errorf("placeOrder_trace: add Order product fail, affected:%d, err:%s", affected, err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	resp.Products = nil

	if _, err := svc.AddOrder(resp); err != nil {
		log.Log.Errorf("placeOrder_trace: add Order fail, err:%s", err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	return errdef.SUCCESS
}

// 同步下单流程v2版
func (svc *OrderModule) OrderProcessV2(resp *morder.OrderResp) int {
	//stockInfo, err := svc.collection.GetCollectionStockInfo(resp.BlindId)
	//if err != nil {
	//	log.Log.Errorf("order_trace: get collection stock info fail, itemId:%s, err:%s", resp.BlindId, err)
	//}
	//
	//if stockInfo != nil {
	//	resp.Stock = stockInfo.Stock
	//}

	if _, err := svc.AddOrder(resp); err != nil {
		log.Log.Errorf("placeOrder_trace: add Order fail, err:%s", err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	resp.GiftDurationLimit = config.Global.GiftDurationLimit
	affected, err := svc.AddOrderProduct(resp)
	if int(affected) != 1 || err != nil {
		log.Log.Errorf("placeOrder_trace: add Order product fail, affected:%d, err:%s", affected, err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	return errdef.SUCCESS
}

// 下单流程
func (svc *OrderModule) OrderProcess(resp *morder.OrderResp) int {
	collection, err := svc.collection.GetCollectionByItemId(resp.ItemId)
	if collection == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get collection by itemId fail, itemId:%s, err:%s", resp.ItemId, err)
		return errdef.COLLECTION_NOT_EXISTS
	}

	// 需要预约购买 查看是否预约
	if collection.BuyType == 0 {
		info, err := svc.collection.GetUserAppointmentInfo(resp.UserId, resp.ItemId)
		if err != nil {
			log.Log.Errorf("placeOrder_trace: get user appointment info fail,itemId:%s, userId:%s, err:%s",
				resp.ItemId, resp.UserId, err)
			return errdef.COLLECTION_GET_APPOINTMENT_FAIL
		}

		if info == nil {
			log.Log.Errorf("placeOrder_trace: collection not appointment, can not purchase, itemId:%s, userId:%s",
				resp.ItemId, resp.UserId)
			return errdef.COLLECTION_NOT_APPOINTMENT
		}
	}

	resp.BackgroundImage = collection.BackgroundImage
	resp.Display3d = collection.Display3d
	resp.YMin = collection.YMin
	resp.YMax = collection.YMax
	resp.CurPrice = collection.CurPrice
	resp.SaleTime = collection.SaleTime
	resp.CollectionDetail = collection.CollectionDetail
	resp.MarketPrice = collection.MarketPrice
	resp.MediaUrl = collection.MediaUrl
	resp.MediaType = collection.MediaType
	resp.IapProductId = collection.IapProductId

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(collection.TagId))
	if tag != nil && err == nil {
		resp.TagName = tag.TagName
	}

	resp.AfterService = collection.AfterService
	resp.CollectionCreateAt = collection.CreateAt
	resp.Keywords = collection.Keywords
	resp.CollectionSort = collection.CollectionSort

	series, err := svc.collection.GetSeriesById(fmt.Sprint(collection.SeriesId))
	if series != nil && err == nil {
		resp.SeriesName = series.SeriesName
	}

	resp.CollectionName = collection.CollectionName
	resp.CollectionImage = collection.CollectionImage
	resp.CreatorId = collection.CreatorId
	creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(resp.CreatorId))
	if err != nil {
		log.Log.Errorf("placeOrder_trace: get creator info fail, creatorId:%d, err:%s", resp.CreatorId, err)
	}

	if creator != nil {
		resp.CreatorName = creator.CreatorName
		resp.CreatorAvatar = creator.CreatorAvatar
	}

	// TODO: 并发情况从数据库取会有问题
	// 获取未售卖的藏品
	//detail, err := svc.collection.GetUnsoldCollection(resp.BlindId)
	//if err != nil {
	//	log.Log.Errorf("order_trace: get unsold collection fail, itemId:%s, err:%s", resp.BlindId, err)
	//}
	//
	//if detail == nil {
	//	log.Log.Errorf("order_trace: get unsold collection fai~, itemId:%s", resp.BlindId)
	//	return errdef.ORDER_UNSOLD_COLLECTION_FAIL
	//}

	// 从redis随机获取一个藏品序号
	orderNum, err := svc.collection.SPopCastingOrderNum(collection.ItemId)
	if err != nil {
		log.Log.Errorf("placeOrder_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
		// todo: 意外情况 从数据库load到缓存
		//if collection.HasCast == 4 {
		//	log.Log.Errorf("collection_trace: spop casting Order num fail, itemId:%s, err:%s", collection.BlindId, err)
		//	go svc.GetAllUnsoldCollection(svc.collection.Box.BlindId)
		//	return errdef.COLLECTION_PURCHASE_FAIL
		//}

		// redis无 从数据库获取 todo: 读快照 并发时会有问题
		//detail, err := svc.collection.GetUnsoldCollection(resp.BlindId)
		//if err != nil {
		//	log.Log.Errorf("order_trace: get unsold collection fail, itemId:%s, err:%s", resp.BlindId, err)
		//	return errdef.COLLECTION_PURCHASE_FAIL
		//}
		//
		//if detail != nil {
		//	orderNum = detail.OrderNum
		//}
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	// 获取藏品铸造信息
	detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	stockInfo, err := svc.collection.GetCollectionStockInfo(resp.ItemId)
	if err != nil {
		log.Log.Errorf("placeOrder_trace: get collection stock info fail, itemId:%s, err:%s", resp.ItemId, err)
	}

	if stockInfo != nil {
		resp.Stock = stockInfo.Stock
	}

	resp.CastingId = detail.Id
	resp.OrderNum = detail.OrderNum
	resp.ItemNo = detail.ItemNo
	resp.ItemHash = detail.ItemHash

	now := time.Now()
	tm := int(now.Unix())
	resp.CreateAt = tm
	resp.CreateTm = now.Format(consts.FORMAT_TM)
	resp.PayDuration = consts.PAYMENT_DURATION
	resp.PayAmount = collection.CurPrice
	resp.GiftDurationLimit = config.Global.GiftDurationLimit

	// 默认库存足够
	resp.IsEnough = true
	// 更新库存
	//affected, err := svc.Order.UpdateCollectionStock(resp.BlindId, 1)
	//if err != nil {
	//	log.Log.Errorf("order_trace: update collection stock fail, skuId:%s, err:%s", resp.BlindId, err)
	//	return errdef.COLLECTION_PURCHASE_FAIL
	//}
	//
	//if affected != 1 {
	//	resp.IsEnough = false
	//}

	// 如果需支付金额为0 则订单可直接置为成功 无需走支付流程
	if resp.PayAmount == 0 {
		resp.PayStatus = consts.ORDER_TYPE_PAID
		tm := int(time.Now().Unix())
		record := &models.NftCirculationRecord{
			UserId:     detail.OwnerId,
			ToUserId:   resp.UserId,
			RecordType: int(consts.TYPE_GRANT),
			CreateAt:   tm,
			UpdateAt:   tm,
			CastingId:  detail.Id,
		}

		// 添加转赠记录
		if _, err := svc.collection.AddTransferRecord(record); err != nil {
			log.Log.Errorf("placeOrder_trace: add transfer record fail, userId:%s, id:%s, err:%s", resp.UserId, detail.Id, err)
			return errdef.COLLECTION_PURCHASE_FAIL
		}

		cols := "receive_at, owner_id, owner_type, status"
		condition := fmt.Sprintf("id=%d", detail.Id)
		detail.Status = consts.IN_USED
		detail.ReceiveAt = tm
		detail.OwnerId = resp.UserId
		detail.OwnerType = consts.OWNER_TYPE_USER
		// 修改铸造成功藏品的所有者
		if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
			log.Log.Errorf("order_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
				detail.Id, resp.OrderId, err)
			return errdef.COLLECTION_PURCHASE_FAIL
		}

		// 更新销量
		//if _, err := svc.collection.UpdateCollectionSaleNum(collection.Id); err != nil {
		//	log.Log.Errorf("order_trace: update product info fail, id:%d, err:%s", collection.Id, err)
		//	return errdef.COLLECTION_PURCHASE_FAIL
		//}
		svc.collection.IncrCollectionSaleNumByRds(collection.ItemId, 1)

		if config.Global.CanReqBlockChain {
			// 请求区块链进行转赠
			res, err := blockchain.BlockChain.Transfer(config.Global.BlockChainDevUserHash, svc.user.User.UserHash, detail.ItemHash,
				config.Global.BlockChainDevSecret, time.Now().Unix())
			if err != nil {
				log.Log.Errorf("collection_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
					config.Global.BlockChainDevUserHash, svc.user.User.UserHash, detail.ItemHash, svc.user.User.UserSecret, err)
				return errdef.COLLECTION_PURCHASE_FAIL
			}

			if res.Code != 200 {
				log.Log.Errorf("collection_trace: blockChain transfer fail, msg: %s", res.Msg)
				return errdef.COLLECTION_PURCHASE_FAIL
			}
		}

	} else {
		cols := "status"
		condition := fmt.Sprintf("id=%d", detail.Id)
		detail.Status = consts.IN_USED
		// 将选中的铸造后的藏品 置为 已使用
		if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
			log.Log.Errorf("order_trace: update unsold collection status fail, itemId:%s, detailId:%d, err:%s",
				resp.ItemId, detail.Id, err)
			return errdef.COLLECTION_PURCHASE_FAIL
		}
	}

	if !resp.IsEnough {
		return errdef.ORDER_STOCK_NOT_ENOUGH
	}

	if _, err := svc.AddOrder(resp); err != nil {
		log.Log.Errorf("order_trace: add Order fail, err:%s", err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	resp.GiftDurationLimit = config.Global.GiftDurationLimit
	affected, err := svc.AddOrderProduct(resp)
	if int(affected) != 1 || err != nil {
		log.Log.Errorf("order_trace: add Order product fail, affected:%d, err:%s", affected, err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	if resp.PayAmount > 0 {
		if _, err := svc.Order.RecordOrderId(resp.OrderId); err != nil {
			log.Log.Errorf("order_trace: record orderId fail, orderId:%s, err:%s", resp.OrderId, err)
			return errdef.COLLECTION_PURCHASE_FAIL
		}

		if err := svc.Order.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration+time.Now().Unix()); err != nil {
			log.Log.Errorf("order_trace: record Order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
				resp.OrderId, err)
			return errdef.COLLECTION_PURCHASE_FAIL
		}
	}

	return errdef.SUCCESS
}

// 获取所有未售卖的藏品
func (svc *OrderModule) GetAllUnsoldCollection(itemId string) {
	list, err := svc.collection.GetAllUnsoldCollection(itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get all unsold collection fail, err:%s", err)
		return
	}

	for _, item := range list {
		if _, err := svc.collection.SAddCastingOrderNum(itemId, int64(item.OrderNum)); err != nil {
			log.Log.Errorf("collection_trace: sadd casting Order num fail, itemId:%s, err:%s", item.ItemId, err)
		}
	}

	return
}

func (svc *OrderModule) VerifyReceiptV2(mode, userId, orderId, productId, transactionId, receipt string) int {
	log.Log.Infof("appPayCheck_trace: mode:%s, userId:%s, orderId:%s, productId:%s, transactionId:%s, receipt:%s", mode,
		userId, orderId, productId, transactionId, receipt)
	if receipt == "" || userId == "" || orderId == "" || productId == "" || transactionId == "" {
		log.Log.Error("order_trace: invalid param")
		return errdef.INVALID_PARAMS
	}

	txInfo, err := svc.pay.GetApplePayTransaction(transactionId)
	if txInfo != nil && err == nil {
		log.Log.Errorf("pay_trace: transactionId already exists, transactionId:%s, info:%+v", transactionId, txInfo)
		return errdef.SUCCESS
	}

	// 优先记录票据状态
	if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
		return errdef.ERROR
	}

	now := int(time.Now().Unix())
	info := &models.ApplePayTranscation{
		OrderId:       orderId,
		UserId:        userId,
		TransactionId: transactionId,
		Transaction:   receipt,
		Status:        0,
		CreateAt:      now,
		UpdateAt:      now,
	}

	//user := svc.user.FindUserByUserid(userId)
	//if user == nil {
	//	log.Log.Errorf("pay_trace: user not found, userId:%s", userId)
	//	return errdef.USER_NOT_EXISTS
	//}

	order, err := svc.Order.GetOrder(orderId)
	if err != nil {
		log.Log.Errorf("pay_trace: get Order info fail, orderId:%s, err:%s", orderId, err)
		return errdef.ORDER_INFO_FAIL
	}

	// 添加苹果内购交易记录
	if _, err := svc.pay.AddApplePayTransaction(info); err != nil {
		log.Log.Errorf("pay_trace: add apple pay transaction fail, orderId:%s, transactionId:%s, err:%s", orderId, transactionId, err)
		return errdef.ERROR
	}
	//if Order.UserId != userId {
	//	return errdef.ORDER_USER_NOT_MATCH
	//}
	//
	//if Order.PayStatus != consts.ORDER_TYPE_WAIT {
	//	return errdef.ORDER_ALREADY_PAY
	//}
	//
	//now := int(time.Now().Unix())
	//if now - Order.CreateAt > consts.PAYMENT_DURATION {
	//	log.Log.Errorf("pay_trace: Order already time out, orderId:%s", orderId)
	//	return errdef.ORDER_ALREADY_TIME_OUT
	//}

	// redis list
	//if err := mq.PushApplePayEvent(mq.ApplePayEventInfo(mode, userId, orderId, productId, transactionId, receipt)); err != nil {
	//	log.Log.Errorf("order_trace: push apple pay event fail, orderId:%s, receipt:%s, err:%s", orderId, receipt, err)
	//	return errdef.ERROR
	//}

	// pulsar
	// 订单未超时 且 还是待支付状态
	if now-order.CreateAt <= consts.PAYMENT_DURATION && order.PayStatus == consts.ORDER_TYPE_WAIT && order.UserId == userId {
		if err := mq.PushEventMsg(mq.ApplePayEventInfo(mode, userId, orderId, productId, transactionId, receipt),
			config.Global.PulsarApplePayTopic, config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
			log.Log.Errorf("order_trace: push apple pay event fail, orderId:%s, receipt:%s, err:%s", orderId, receipt, err)
			return errdef.ERROR
		}

		svc.Order.RemoveOrderId(orderId)
	}

	return errdef.SUCCESS
}

// 苹果内购 校验交易
func (svc *OrderModule) VerifyReceipt(mode, userId, orderId, productId, transactionId, receipt string) int {
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}

	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("pay_trace: user not found, userId:%s", userId)
		svc.Engine.Rollback()
		return errdef.USER_NOT_EXISTS
	}

	order, err := svc.Order.GetOrder(orderId)
	if err != nil {
		log.Log.Errorf("pay_trace: get Order info fail, orderId:%s, err:%s", orderId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_INFO_FAIL
	}

	if order.UserId != userId {
		svc.Engine.Rollback()
		return errdef.ORDER_USER_NOT_MATCH
	}

	if order.PayStatus != consts.ORDER_TYPE_WAIT {
		svc.Engine.Rollback()
		return errdef.ORDER_ALREADY_PAY
	}

	now := int(time.Now().Unix())
	if now-order.CreateAt > consts.PAYMENT_DURATION {
		log.Log.Errorf("pay_trace: Order already time out, orderId:%s", orderId)
		svc.Engine.Rollback()
		return errdef.ORDER_ALREADY_TIME_OUT
	}

	client := apple.NewApple(mode)
	res, err := client.VerifyReceipt(receipt)
	if err != nil {
		log.Log.Errorf("pay_trace: verify receipt fail, orderId:%s, err:%s", orderId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_APPLE_CHECK_FAIL
	}

	// todo: bundleId 判断
	if res.Status != 0 || res.Receipt.BundleId != "com.bluetrans.okart" {
		// 收据信息是测试用（sandbox），但却被发送到产品环境中验证
		if res.Status == 21007 {
			log.Log.Errorf("pay_trace: applePay, status:21007, orderId:%s", orderId)
			svc.Engine.Rollback()
			return svc.VerifyReceipt("dev", userId, orderId, productId, transactionId, receipt)
		}

		svc.Engine.Rollback()
		return errdef.ORDER_APPLE_CHECK_FAIL
	}

	log.Log.Infof("pay_trace: verify receipt true, res:%+v", res)
	var (
		tid, pid string
	)

	for _, v := range res.Receipt.InApp {
		log.Log.Infof("pay_trace: item:%q", v)
		if v.TransactionId == transactionId && v.ProductId == productId {
			tid = v.TransactionId
			pid = v.ProductId
		}
	}

	if tid == "" || pid == "" {
		log.Log.Errorf("pay_trace: apple info fail, tid:%s, pid:%s", tid, pid)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	//collection, err := svc.collection.GetCollectionByIapProductId(pid)
	//if err != nil {
	//	log.Log.Errorf("pay_trace: get collection by iap productId fail, pid:%s, err:%s", pid, err)
	//	svc.Engine.Rollback()
	//	return errdef.COLLECTION_INFO_FAIL
	//}
	//
	//if collection == nil {
	//	log.Log.Errorf("pay_trace: collection is nil, pid:%s", pid)
	//	svc.Engine.Rollback()
	//	return errdef.COLLECTION_NOT_EXISTS
	//}

	transaction, err := svc.pay.GetApplePayTransaction(transactionId)
	if err != nil {
		log.Log.Errorf("pay_trace: get apple pay transaction fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	if transaction != nil {
		log.Log.Errorf("pay_trace: transaction already process，orderId:%s, transactionId:%s", orderId, transactionId)
		svc.Engine.Rollback()
		return errdef.PAY_APPLE_ALREADY_PROCESS
	}

	info := &models.ApplePayTranscation{
		OrderId:       orderId,
		UserId:        userId,
		TransactionId: tid,
		Transaction:   receipt,
		Status:        1,
		CreateAt:      now,
		UpdateAt:      now,
	}

	// 添加苹果内购交易记录
	if _, err := svc.pay.AddApplePayTransaction(info); err != nil {
		log.Log.Errorf("pay_trace: add apple pay transaction fail, orderId:%s, transactionId:%s, err:%s", orderId, tid, err)
		svc.Engine.Rollback()
		return errdef.PAY_ADD_APPLE_TRANSACTION_FAIL
	}

	purchaseTm, err := strconv.Atoi(res.Receipt.OriginalPurchaseDateTimestamp)
	if err != nil {
		log.Log.Errorf("pay_trace: strconv.Atoi() fail, tm:%s, err:%s", res.Receipt.OriginalPurchaseDateTimestamp, err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	payTime := purchaseTm / 1000
	order.PayChannelId = consts.APPLE_ID
	order.Transaction = tid
	if code := svc.OrderSuccessProcess(order, tid, payTime); code != errdef.SUCCESS {
		svc.Engine.Rollback()
		return code
	}

	svc.Engine.Commit()
	return errdef.SUCCESS
}

// 校验杉德支付回调签名
//func (svc *OrderModule) VerifySandeNotifySign(vals url.Values) bool {
//	sande := sandepay.NewSandePayClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
//		config.Global.SandePay.Mid, config.Global.SandePay.IsProd)
//	_, err := sande.VerifySandeNotifySign(vals)
//	if err != nil {
//		log.Log.Errorf("sandeNotify_trace: verify notify sign fail, vals:%+v, err:%s", vals, err)
//		return false
//	}
//
//	return true
//}

func (svc *OrderModule) VerifySandeNotify(data, sign string) bool {
	sande := sandepay.NewSandeAccountClient(config.Global.SandePay.PayPublicKey, config.Global.SandePay.PrivateKey,
		config.Global.SandePay.Mid, config.Global.SandePay.IsProd)
	if err := sande.VerifyNotifySign(data, sign); err != nil {
		log.Log.Errorf("wallet_trace: verify sign fail, err:%s", err)
		return false
	}

	return true
}

func (svc *OrderModule) VerifySandeSign(data, sign string) bool {
	sande := sandepay.NewSandeAccountClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
		config.Global.SandePay.Mid, config.Global.SandePay.IsProd)
	if err := sande.VerifySign(data, sign); err != nil {
		log.Log.Errorf("wallet_trace: verify sign fail, err:%s", err)
		return false
	}

	return true
}

func (svc *OrderModule) SandeConsignmentNotify(params url.Values, msg string) int {
	data := params.Get("data")
	if data == "" {
		log.Log.Errorf("sandeNotify_trace: get data err, data is null, data:%s", data)
		return errdef.ERROR
	}

	info := &sandepay.SandeTransNotify{}
	if err := util.JsonFast.Unmarshal([]byte(data), info); err != nil {
		log.Log.Errorf("sandeNotify_trace: unmarshal data fail, err:%s", err)
		return errdef.ERROR
	}

	if info.RespMsg != "成功" {
		log.Log.Errorf("sandeNotify_trace: not success, data:%+v", info)
		return errdef.ERROR
	}

	if info.TransType != "C2C_TRANSFER" {
		log.Log.Errorf("sandeNotify_trace: Order not success, invalid transType data:%+v", info)
		return errdef.ERROR
	}

	if info.OrderStatus != "00" {
		log.Log.Errorf("sandeNotify_trace: Order not success, orderStatus not 00, data:%+v", info)
		return errdef.ERROR
	}

	masterAccount := info.PayerInfo.PayerAccNo
	// todo: 多钱包的情况下 需增加查询条件 避免不同渠道的master_account重复
	condition := fmt.Sprintf("master_account=%s", masterAccount)
	binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
	if err != nil {
		log.Log.Errorf("sandeNotify_trace: query user bind wallet fail, masterAccount:%s", masterAccount)
		return errdef.ERROR
	}

	if binding == nil {
		log.Log.Errorf("sandeNotify_trace: user not bind sande wallet, masterAccount:%s", masterAccount)
		return errdef.ERROR
	}

	//user := svc.user.FindUserByUserid(binding.UserId)
	//if user == nil {
	//	log.Log.Errorf("sande_trace: find user by userId fail, userId:%s", binding.UserId)
	//	return errdef.USER_NOT_EXISTS
	//}

	orderId := info.OrderNo
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("sandeNotify_trace: Order not exists, orderId:%s, err:%s, info:%+v", info.OrderNo, err, info)
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			log.Log.Infof("sandeNotify_trace: get Order by redis, orderId:%s", orderId)
			if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
				log.Log.Errorf("sandeNotify_trace: set receive receipt status fail, orderId:%s, err:%s", orderId, err)
				return errdef.ERROR
			}

			if res.UserId != binding.UserId {
				log.Log.Errorf("sandeNotify_trace: userId not match, res.UserId:%s, userId:%s", res.UserId, binding.UserId)
				return errdef.ERROR
			}
			svc.Order.RemoveOrderId(orderId)
		}

		return errdef.ERROR
	}

	if order.UserId != binding.UserId {
		log.Log.Errorf("sandeNotify_trace: userId not match, Order.UserId:%s, userId:%s", order.UserId, binding.UserId)
		return errdef.ERROR
	}

	payTime, _ := time.ParseInLocation(consts.FORMAT_WX_TM, info.RespTime, time.Local)

	tm := int(payTime.Unix())
	tradeNo := info.SandSerialNo

	switch order.PayStatus {
	// 待支付状态
	case consts.ORDER_TYPE_WAIT:
		if int(info.Amount*100) != order.PayAmount {
			log.Log.Error("sandeNotify_trace: amount not match, orderAmount:%d, amount:%d",
				order.PayAmount, info.Amount)
			return errdef.ERROR
		}

		if err := svc.Engine.Begin(); err != nil {
			return errdef.ERROR
		}

		// 分润
		if err := svc.OrderProfit(order); err != nil {
			log.Log.Errorf("sandeNotify_trace: Order profit fail, Order:%+v, err:%s", order, err)
		}

		// 1001 杉德钱包
		order.PayChannelId = consts.WALLET_SANDE

		// 如果是二级市场订单 && 使用的杉德钱包支付
		if order.ProductType == 1 && order.PayChannelId == consts.WALLET_SANDE {
			order.DivideOrderId = tradeNo
			order.DivideStatus = consts.DIVIDE_SUCCESS
			divideDetail, _ := util.JsonFast.Marshal(data)
			order.DivideDetail = string(divideDetail)
		}

		if code := svc.OrderSuccessProcess(order, tradeNo, tm); code != errdef.SUCCESS {
			svc.Engine.Rollback()
			return code
		}

		svc.Engine.Commit()

		detail := &models.SandeAccountEvents{
			UserId:    binding.UserId,
			EventType: "WALLET_PAY_NOTIFY",
			Event:     msg,
			CreateAt:  tm,
		}

		affected, err := svc.wallet.AddSandeAccountEvent(detail)
		if affected != 1 || err != nil {
			log.Log.Errorf("sandeNotify_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, data, err)
			//return errdef.ERROR
		}

	}

	return errdef.SUCCESS
}

func (svc *OrderModule) SandeNotify(params url.Values, msg string) int {
	data := params.Get("data")
	if data == "" {
		log.Log.Errorf("sandeNotify_trace: get data err, data is null, data:%s", data)
		return errdef.ERROR
	}

	info := &sandepay.SandePayNotify{}
	if err := util.JsonFast.Unmarshal([]byte(data), info); err != nil {
		log.Log.Errorf("sandeNotify_trace: unmarshal data fail, err:%s", err)
		return errdef.ERROR
	}

	if info.Head.RespMsg != "成功" {
		log.Log.Errorf("sandeNotify_trace: not success, data:%+v", info)
		return errdef.ERROR
	}

	if info.Body.OrderStatus != "1" {
		log.Log.Errorf("sandeNotify_trace: Order not success, data:%+v", info)
		return errdef.ERROR
	}

	masterAccount := info.Body.MasterAccount
	// todo: 多钱包的情况下 需增加查询条件 避免不同渠道的master_account重复
	condition := fmt.Sprintf("master_account=%s", masterAccount)
	binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
	if err != nil {
		log.Log.Errorf("sandeNotify_trace: query user bind wallet fail, masterAccount:%s", masterAccount)
		return errdef.ERROR
	}

	if binding == nil {
		log.Log.Errorf("sandeNotify_trace: user not bind sande wallet, masterAccount:%s", masterAccount)
		return errdef.ERROR
	}

	//user := svc.user.FindUserByUserid(binding.UserId)
	//if user == nil {
	//	log.Log.Errorf("sande_trace: find user by userId fail, userId:%s", binding.UserId)
	//	return errdef.USER_NOT_EXISTS
	//}

	orderId := info.Body.OrderCode
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("sandeNotify_trace: Order not exists, orderId:%s, err:%s, info:%+v", info.Body.OrderCode, err, info)
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			log.Log.Infof("sandeNotify_trace: get Order by redis, orderId:%s", orderId)
			if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
				log.Log.Errorf("sandeNotify_trace: set receive receipt status fail, orderId:%s, err:%s", orderId, err)
				return errdef.ERROR
			}

			if res.UserId != binding.UserId {
				log.Log.Errorf("sandeNotify_trace: userId not match, res.UserId:%s, userId:%s", res.UserId, binding.UserId)
				return errdef.ERROR
			}
			svc.Order.RemoveOrderId(orderId)
		}

		return errdef.ERROR
	}

	if order.UserId != binding.UserId {
		log.Log.Errorf("sandeNotify_trace: userId not match, Order.UserId:%s, userId:%s", order.UserId, binding.UserId)
		return errdef.ERROR
	}

	payTime, _ := time.ParseInLocation(consts.FORMAT_WX_TM, info.Head.RespTime, time.Local)

	tm := int(payTime.Unix())
	tradeNo := info.Body.PayOrderCode

	switch order.PayStatus {
	// 待支付状态
	case consts.ORDER_TYPE_WAIT:
		amount, err := util.StringToInt(strings.TrimLeft(info.Body.TotalAmount, "0"))
		if err != nil {
			log.Log.Errorf("sandeNotify_trace: parse amount fail, err:%s", err)
			return errdef.ERROR
		}

		log.Log.Errorf("sandeNotify_trace: Order amount:%d", amount)
		if amount != order.PayAmount {
			log.Log.Error("sandeNotify_trace: amount not match, orderAmount:%d, amount:%d",
				order.PayAmount, amount)
			return errdef.ERROR
		}

		if err := svc.Engine.Begin(); err != nil {
			return errdef.ERROR
		}

		// 1001 杉德钱包
		order.PayChannelId = consts.WALLET_SANDE
		if code := svc.OrderSuccessProcess(order, tradeNo, tm); code != errdef.SUCCESS {
			svc.Engine.Rollback()
			return code
		}

		// 分润
		if err := svc.OrderProfit(order); err != nil {
			log.Log.Errorf("sandeNotify_trace: Order profit fail, Order:%+v, err:%s", order, err)
		}

		detail := &models.SandeAccountEvents{
			UserId:    binding.UserId,
			EventType: "WALLET_PAY_NOTIFY",
			Event:     msg,
			CreateAt:  tm,
		}

		affected, err := svc.wallet.AddSandeAccountEvent(detail)
		if affected != 1 || err != nil {
			log.Log.Errorf("sandeNotify_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, data, err)
			//return errdef.ERROR
		}

		svc.Engine.Commit()
	}

	return errdef.SUCCESS
}

// 杉德支付宝回调
func (svc *OrderModule) SandeAliPayNotify(params url.Values, msg string) int {
	data := params.Get("data")
	if data == "" {
		log.Log.Errorf("sandeAli_trace: get data err, data is null, data:%s", data)
		return errdef.ERROR
	}

	info := &sandepay.SandePayNotify{}
	if err := util.JsonFast.Unmarshal([]byte(data), info); err != nil {
		log.Log.Errorf("sandeAli_trace: unmarshal data fail, err:%s", err)
		return errdef.ERROR
	}

	if info.Head.RespMsg != "成功" {
		log.Log.Errorf("sandeAli_trace: not success, data:%+v", info)
		return errdef.ERROR
	}

	if info.Body.OrderStatus != "1" {
		log.Log.Errorf("sandeAli_trace: Order not success, data:%+v", info)
		return errdef.ERROR
	}

	//user := svc.user.FindUserByUserid(binding.UserId)
	//if user == nil {
	//	log.Log.Errorf("sande_trace: find user by userId fail, userId:%s", binding.UserId)
	//	return errdef.USER_NOT_EXISTS
	//}

	orderId := info.Body.OrderCode
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("sandeAli_trace: Order not exists, orderId:%s, err:%s, info:%+v", info.Body.OrderCode, err, info)
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			log.Log.Infof("sandeAli_trace: get Order by redis, orderId:%s", orderId)
			if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
				log.Log.Errorf("sandeAli_trace: set receive receipt status fail, orderId:%s, err:%s", orderId, err)
				return errdef.ERROR
			}

			svc.Order.RemoveOrderId(orderId)
		}

		return errdef.ERROR
	}

	payTime, _ := time.ParseInLocation(consts.FORMAT_WX_TM, info.Head.RespTime, time.Local)

	tm := int(payTime.Unix())
	tradeNo := info.Body.PayOrderCode

	switch order.PayStatus {
	// 待支付状态
	case consts.ORDER_TYPE_WAIT:
		amount, err := util.StringToInt(strings.TrimLeft(info.Body.TotalAmount, "0"))
		if err != nil {
			log.Log.Errorf("sandeAli_trace: parse amount fail, err:%s", err)
			return errdef.ERROR
		}

		log.Log.Errorf("sandeAli_trace: Order amount:%d", amount)
		if amount != order.PayAmount {
			log.Log.Error("sandeAli_trace: amount not match, orderAmount:%d, amount:%d",
				order.PayAmount, amount)
			return errdef.ERROR
		}

		if err := svc.Engine.Begin(); err != nil {
			return errdef.ERROR
		}

		// 10 杉德支付宝
		order.PayChannelId = consts.SANDE_ALIPAY_ID
		if code := svc.OrderSuccessProcess(order, tradeNo, tm); code != errdef.SUCCESS {
			svc.Engine.Rollback()
			return code
		}

		// 分润
		if err := svc.OrderProfit(order); err != nil {
			log.Log.Errorf("sandeAli_trace: Order profit fail, Order:%+v, err:%s", order, err)
		}

		detail := &models.SandeAccountEvents{
			UserId:    order.UserId,
			EventType: "ALIPAY_PAY_NOTIFY",
			Event:     msg,
			CreateAt:  tm,
		}

		affected, err := svc.wallet.AddSandeAccountEvent(detail)
		if affected != 1 || err != nil {
			log.Log.Errorf("sandeAli_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, data, err)
			return errdef.ERROR
		}

		svc.Engine.Commit()
	}

	return errdef.SUCCESS
}

func (svc *OrderModule) YopPayNotify(data string) int {

	info := &yop.PayNotify{}
	if err := util.JsonFast.Unmarshal([]byte(data), info); err != nil {
		log.Log.Errorf("yopNotify_trace: unmarshal data fail, err:%s", err)
		return errdef.ERROR
	}

	if info.FailCode != "" {
		log.Log.Errorf("yopNotify_trace: not success, data:%+v", info)
		return errdef.ERROR
	}

	if info.Status != "SUCCESS" {
		log.Log.Errorf("yopNotify_trace: Order not success, data:%+v", info)
		return errdef.ERROR
	}

	b, _ := json.Marshal(info)
	log.Log.Infof("------------------yop pay notify data:%s", string(b))

	//masterAccount := info.Body.MasterAccount
	//// todo: 多钱包的情况下 需增加查询条件 避免不同渠道的master_account重复
	//condition := fmt.Sprintf("master_account=%s", masterAccount)
	//binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
	//if err != nil {
	//	log.Log.Errorf("yopNotify_trace: query user bind wallet fail, masterAccount:%s", masterAccount)
	//	return errdef.ERROR
	//}
	//
	//if binding == nil {
	//	log.Log.Errorf("yopNotify_trace: user not bind sande wallet, masterAccount:%s", masterAccount)
	//	return errdef.ERROR
	//}

	//user := svc.user.FindUserByUserid(binding.UserId)
	//if user == nil {
	//	log.Log.Errorf("sande_trace: find user by userId fail, userId:%s", binding.UserId)
	//	return errdef.USER_NOT_EXISTS
	//}

	orderId := info.OrderId
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("yopNotify_trace: Order not exists, orderId:%s, err:%s, info:%+v", orderId, err, info)
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			log.Log.Infof("yopNotify_trace: get Order by redis, orderId:%s", orderId)
			if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
				log.Log.Errorf("yopNotify_trace: set receive receipt status fail, orderId:%s, err:%s", orderId, err)
				return errdef.ERROR
			}

			//if res.UserId != binding.UserId {
			//	log.Log.Errorf("yopNotify_trace: userId not match, res.UserId:%s, userId:%s", res.UserId, binding.UserId)
			//	return errdef.ERROR
			//}
			svc.Order.RemoveOrderId(orderId)
		}

		return errdef.ERROR
	}

	//if Order.UserId != binding.UserId {
	//	log.Log.Errorf("yopNotify_trace: userId not match, Order.UserId:%s, userId:%s", Order.UserId, binding.UserId)
	//	return errdef.ERROR
	//}

	payTime, _ := time.ParseInLocation(consts.FORMAT_TM, info.PaySuccessDate, time.Local)

	tm := int(payTime.Unix())
	tradeNo := info.UniqueOrderNo

	switch order.PayStatus {
	// 待支付状态
	case consts.ORDER_TYPE_WAIT:
		//amountFloat, err := strconv.ParseFloat(info.OrderAmount, 64)
		//if err != nil {
		//	log.Log.Errorf("yopNotify_trace: parse OrderAmount fail, err:%s", err)
		//	return errdef.ERROR
		//}
		//amount := int(amountFloat * float64(100))

		log.Log.Errorf("yopNotify_trace: Order amount:%d", info.OrderAmount)
		if info.OrderAmount != fmt.Sprintf("%.2f", float64(order.PayAmount)/100) {
			log.Log.Error("yopNotify_trace: amount not match, orderAmount:%d, amount:%d",
				order.PayAmount, info.OrderAmount)
			return errdef.ERROR
		}

		if err := svc.Engine.Begin(); err != nil {
			return errdef.ERROR
		}

		// 1002 易宝钱包
		order.PayChannelId = consts.WALLET_YOP
		// 是否为批量购买
		switch order.IsBulkPurchase {
		// 0 否
		case 0:

			if code := svc.OrderSuccessProcess(order, tradeNo, tm); code != errdef.SUCCESS {
				log.Log.Errorf("order_trace: OrderSuccessProcess fail, orderId:%s, err:%v,code:%d", order.OrderId, err, code)
				svc.Engine.Rollback()
				return code
			}
		// 1 批量
		case 1:

			if code := svc.BulkOrderSuccessProcess(order, tradeNo, tm); code != errdef.SUCCESS {
				log.Log.Errorf("bulk_trace: bulkOrderSuccessProcess fail, orderId:%s, err:%v,code:%d", order.OrderId, err, code)
				svc.Engine.Rollback()
				return code
			}
		}

		// 分润
		if err := svc.OrderProfit(order); err != nil {
			log.Log.Errorf("yopNotify_trace: Order profit fail, Order:%+v, err:%s", order, err)
		}

		detail := &models.YopAccountEvents{
			UserId:    order.UserId,
			EventType: "WALLET_PAY_NOTIFY",
			CreateAt:  tm,
		}

		affected, err := svc.wallet.AddYopAccountEvent(detail)
		if affected != 1 || err != nil {
			log.Log.Errorf("yopNotify_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, data, err)
		}

		svc.Engine.Commit()
	}

	return errdef.SUCCESS
}

func (svc *OrderModule) YopCSNotify(info *yop.CSNotify, order *models.NftOrders) int {
	csTime, _ := time.ParseInLocation(consts.FORMAT_TM, info.CsSuccessDate, time.Local)

	tm := int(csTime.Unix())
	tradeNo := info.UniqueOrderNo

	switch order.PayStatus {
	// 结算成功处理
	case consts.ORDER_TYPE_PAID:
		//amountFloat, err := strconv.ParseFloat(info.OrderAmount, 64)
		//if err != nil {
		//	log.Log.Errorf("yopCSNotify_trace: parse OrderAmount fail, err:%s", err)
		//	return errdef.ERROR
		//}
		//amount := int(amountFloat * float64(100))
		//log.Log.Errorf("yopCSNotify_trace: Order amount:%d", amount)
		if info.OrderAmount != fmt.Sprintf("%.2f", float64(order.PayAmount)/100) {
			//if amount != Order.PayAmount {
			log.Log.Error("yopCSNotify_trace: amount not match, orderAmount:%d, info.OrderAmount:%s",
				order.PayAmount, info.OrderAmount)
			return errdef.ERROR
		}

		if err := svc.Engine.Begin(); err != nil {
			return errdef.ERROR
		}

		// 1002 易宝钱包  此处处理结算参数保存逻辑
		order.PayChannelId = consts.WALLET_YOP
		if code := svc.OrderSettleSuccessProcess(order, tradeNo, tm); code != errdef.SUCCESS {
			svc.Engine.Rollback()
			return code
		}
		svc.Engine.Commit()
		if order.ProductType == 1 {
			ownerId := ""
			switch order.OrderType {
			case 0:
				log.Log.Infof("divide Order......................")
				// 查询touser 的钱包id
				saleProduct, err := svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
				if err != nil {
					log.Log.Errorf("yopCSNotify_trace: get sale product fail, err:%s", err)
					return errdef.ERROR
				}

				if saleProduct == nil {
					log.Log.Errorf("yopCSNotify_trace: sale product is nil, orderId:%s", order.OrderId)
					return errdef.ERROR
				}

				ownerId = saleProduct.OwnerId
			case 1:
				log.Log.Infof("divide Order......................")
				// 查询touser 的钱包id
				saleProduct, err := svc.box.GetBaseNftBlindConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
				if err != nil {
					log.Log.Errorf("yopCSNotify_trace: get sale product fail, err:%s", err)
					return errdef.ERROR
				}

				if saleProduct == nil {
					log.Log.Errorf("yopCSNotify_trace: sale product is nil, orderId:%s", order.OrderId)
					return errdef.ERROR
				}

				ownerId = saleProduct.OwnerId
			}

			divideOrderId := utils.NewOrderId()
			toUser := svc.user.FindUserByUserid(ownerId)
			if toUser == nil {
				log.Log.Errorf("yopCSNotify_trace: user not found, sale_userId:%s", ownerId)
				return errdef.ERROR
			}
			condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, ownerId)
			binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
			if err != nil {
				log.Log.Errorf("wallet_trace: query user bind wallet fail, userId:%s, err:%+v", ownerId, err)
				return errdef.ERROR
			}

			ledgerNo := ""
			if binding != nil {
				ledgerNo = binding.MasterAccount
			}

			// 可分账的金额
			totalAmount := order.PayAmount - order.PlatformCommission
			// 拼接分账参数
			divideDetail := new(yop.DivideParam)
			divideDetail.AddDivideDetail(yop.DivideDetail{
				LedgerNo:   ledgerNo,
				LedgerType: "MERCHANT2MEMBER",
				Amount:     fmt.Sprintf("%.2f", float64(totalAmount)/100),
			})
			divideDetailJson := divideDetail.Encode()
			// 更新状态为分账发起状态
			rowEffectNum, err := svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_SETTLE_SUCCESS).
				Update(map[string]interface{}{
					"divide_status": consts.DIVIDE_INIT,
					"divide_detail": divideDetailJson,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return errdef.ERROR
			}
			if rowEffectNum == 1 {
				// 发起分账申请
				cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
				var priKey = request.IsvPriKey{Value: cli.PrivateKey, CertType: request.RSA2048}
				var yopRequest = &request.YopRequest{}
				yopRequest.AppId = cli.AppID
				yopRequest.ApiUri = "/rest/v1.0/divide/apply"
				yopRequest.HttpMethod = constants.POST_HTTP_METHOD
				yopRequest.IsvPriKey = priKey
				yopRequest.AddParam("parentMerchantNo", cli.Mid)
				yopRequest.AddParam("merchantNo", cli.Mid)
				yopRequest.AddParam("orderId", order.OrderId)
				yopRequest.AddParam("uniqueOrderNo", order.Transaction)
				yopRequest.AddParam("divideRequestId", divideOrderId)
				yopRequest.AddParam("divideDetail", divideDetailJson)
				yopResp, err := client.DefaultClient.Request(yopRequest)
				if nil != err {
					// request failed
					log.Log.Errorf("yopCSNotify_trace: get yop pay Request fail,orderId:%s, err:%v]", order.OrderId, err)
					return errdef.PAY_Yop_PARAM_FAIL
				}
				//yopResp.Result为请求结果
				res := &yop.DivideResp{}
				if err := json.Unmarshal(yopResp.Content, res); err != nil {
					log.Log.Errorf("yopCSNotify_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
					return errdef.PAY_Yop_PARAM_FAIL
				}
				log.Log.Infof("divide resp=%s", yopResp.Content)
				if res.Result.Code != "OPR00000" {
					log.Log.Errorf("yopCSNotify_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
					return errdef.PAY_Yop_PARAM_FAIL
				}
				//更新分账状态  处理中通过后台补单处理，处理成功更新状态为分账成功
				switch res.Result.Status {
				case "SUCCESS":
					//分账成功
					_, err := svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
						Update(map[string]interface{}{
							"divide_status":   consts.DIVIDE_SUCCESS,
							"divide_order_id": res.Result.UniqueDivideNo,
						})
					if err != nil {
						log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
						return errdef.ERROR
					}
				case "PROCESSING":
					//分账处理中
					_, err = svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
						Update(map[string]interface{}{
							"divide_status":   consts.DIVIDE_PROCESS,
							"divide_order_id": res.Result.UniqueDivideNo,
						})
					if err != nil {
						log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
						return errdef.ERROR
					}
				default:

				}
			}
		}
	}
	return errdef.SUCCESS
}

// HFDelayedAccounting 汇付延迟分账
func (svc *OrderModule) HFDelayedAccounting(info *protocol.PushHFDelayedAccountingEvent, order *models.NftOrders) int {
	// 抢锁
	key := fmt.Sprintf(rdskey.JOB_HF_DELAYED_ACCOUNTING_LOCK, info.OrderId)
	setSuccess, err := svc.Redis.SETNX(key)
	if err != nil {
		log.Log.Errorf("HFDelayedAccounting SETNX fail err:%v", err)
		return errdef.ERROR
	}
	svc.Redis.EXPIRE64(key, 120) //2分账到期
	if !setSuccess {
		log.Log.Errorf("HFDelayedAccounting SETNX 抢锁失败, orderID:%s", info.OrderId)
		return errdef.ERROR
	}
	tm := int(info.PayTime.Unix())
	switch order.PayStatus {
	// 结算成功处理
	case consts.ORDER_TYPE_PAID:
		//amountFloat, err := strconv.ParseFloat(info.OrderAmount, 64)
		//if err != nil {
		//	log.Log.Errorf("yopCSNotify_trace: parse OrderAmount fail, err:%s", err)
		//	return errdef.ERROR
		//}
		//amount := int(amountFloat * float64(100))
		//log.Log.Errorf("yopCSNotify_trace: Order amount:%d", amount)
		//todo 暂时忽略此校验
		//if info.Amount != order.PayAmount {
		//	log.Log.Error("HFDelayedAccounting: amount not match, orderAmount:%d, info.OrderAmount:%s",
		//		order.PayAmount, info.Amount)
		//	return errdef.ERROR
		//}

		if err := svc.Engine.Begin(); err != nil {
			return errdef.ERROR
		}

		// 1003 汇付钱包  此处处理结算参数保存逻辑
		order.PayChannelId = consts.WALLET_HF
		if code := svc.OrderSettleSuccessProcess(order, order.Transaction, tm); code != errdef.SUCCESS {
			svc.Engine.Rollback()
			return code
		}
		svc.Engine.Commit()
		// 拼接分账参数
		divideDetail := new(huifu.DivideParam)

		if order.ProductType == 1 { //二级市场还需要追加卖家分账
			ownerId := ""
			switch order.OrderType {
			case 0:
				log.Log.Infof("divide Order......................")
				// 查询touser 的钱包id
				saleProduct, err := svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
				if err != nil {
					log.Log.Errorf("HFDelayedAccounting: get sale product fail, err:%s", err)
					return errdef.ERROR
				}

				if saleProduct == nil {
					log.Log.Errorf("HFDelayedAccounting: sale product is nil, orderId:%s", order.OrderId)
					return errdef.ERROR
				}

				ownerId = saleProduct.OwnerId
			case 1:
				log.Log.Infof("HFDelayedAccounting divide Order......................")
				// 查询touser 的钱包id
				saleProduct, err := svc.box.GetBaseNftBlindConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
				if err != nil {
					log.Log.Errorf("HFDelayedAccounting: get sale product fail, err:%s", err)
					return errdef.ERROR
				}

				if saleProduct == nil {
					log.Log.Errorf("HFDelayedAccounting: sale product is nil, orderId:%s", order.OrderId)
					return errdef.ERROR
				}

				ownerId = saleProduct.OwnerId
			}

			//divideOrderId := utils.NewOrderId()
			toUser := svc.user.FindUserByUserid(ownerId)
			if toUser == nil {
				log.Log.Errorf("HFDelayedAccounting: user not found, sale_userId:%s", ownerId)
				return errdef.ERROR
			}
			if toUser.AccountType == 0 { //普通用户分账
				condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.HUIFU_WALLET, ownerId)
				binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
				if err != nil {
					log.Log.Errorf("HFDelayedAccounting: query user bind wallet fail, userId:%s, err:%+v", ownerId, err)
					return errdef.ERROR
				}

				//平台分账
				divideDetail.AddDivideDetail(huifu.DivDetails{
					DivCustId:   config.Global.HuiFu.MerchantCustId,
					DivAcctId:   config.Global.HuiFu.MerchantAcctId,
					DivAmt:      fmt.Sprintf("%.2f", float64(order.PlatformCommission)/100),
					RiskDivType: "1",
				})
				//卖家分账
				// 可分账的金额
				totalAmount := order.PayAmount - order.PlatformCommission
				divideDetail.AddDivideDetail(huifu.DivDetails{
					DivCustId:   binding.BizUserNo,
					DivAcctId:   binding.MasterAccount,
					DivAmt:      fmt.Sprintf("%.2f", float64(totalAmount)/100),
					RiskDivType: "1",
				})
			} else { //卖家是官方子账号或者发行商则全部分给平台
				//平台分账
				divideDetail.AddDivideDetail(huifu.DivDetails{
					DivCustId:   config.Global.HuiFu.MerchantCustId,
					DivAcctId:   config.Global.HuiFu.MerchantAcctId,
					DivAmt:      fmt.Sprintf("%.2f", float64(order.PayAmount)/100),
					RiskDivType: "1",
				})
			}

		} else { //一级市场全部分账给平台
			//平台分账
			divideDetail.AddDivideDetail(huifu.DivDetails{
				DivCustId:   config.Global.HuiFu.MerchantCustId,
				DivAcctId:   config.Global.HuiFu.MerchantAcctId,
				DivAmt:      fmt.Sprintf("%.2f", float64(order.PayAmount)/100),
				RiskDivType: "1",
			})
		}
		divideDetailJson := divideDetail.Encoding()
		// 更新状态为分账发起状态
		rowEffectNum, err := svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_SETTLE_SUCCESS).
			Update(map[string]interface{}{
				"divide_status": consts.DIVIDE_INIT,
				"divide_detail": divideDetailJson,
			})
		if err != nil {
			log.Log.Errorf("HFDelayedAccounting: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
			return errdef.ERROR
		}
		if rowEffectNum == 1 {
			// 发起分账申请
			cli := huifu.NewHuifuPay(config.Global.HuiFu.Host, config.Global.HuiFu.MerCustID, config.Global.HuiFu.PfxFileName, config.Global.HuiFu.PfxPass, config.Global.HuiFu.CertFile)
			res, err := cli.DelayedAccounting(order, divideDetailJson)
			if err != nil {
				log.Log.Errorf("汇付延迟分账失败", "原因", res.RespDesc)
				return errdef.ERROR
			}
			//更新分账状态  处理中通过后台补单处理，处理成功更新状态为分账成功
			switch res.RespCode {
			case "C00000":
				//分账成功
				_, err := svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
					Update(map[string]interface{}{
						"divide_status":   consts.DIVIDE_SUCCESS,
						"divide_order_id": res.PlatformSeqId,
					})
				if err != nil {
					log.Log.Errorf("HFDelayedAccounting: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
					return errdef.ERROR
				}
			//case "PROCESSING":
			//	//分账处理中
			//	_, err = svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
			//		Update(map[string]interface{}{
			//			"divide_status":   consts.DIVIDE_PROCESS,
			//			"divide_order_id": res.Result.UniqueDivideNo,
			//		})
			//	if err != nil {
			//		log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
			//		return errdef.ERROR
			//	}
			default:

			}
		}
	}
	return errdef.SUCCESS
}
func (svc *OrderModule) BulkPurchaseDivideOrder(item *models.NftOrderProduct, order models.NftOrders) error {
	if item.DivideStatus == 3 || item.DivideStatus == 4 {
		return nil
	}
	// 查询touser 的钱包id
	saleProduct, err := svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(item.ConsignmentSaleId))
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: get sale product fail, err:%s,orderId:%s", err, item.OrderId)
		return err
	}

	if saleProduct == nil {
		log.Log.Errorf("saleProduct is nil  orderId:%s", item.OrderId)
		return fmt.Errorf("saleProduct is nil")
	}
	toUser := svc.user.FindUserByUserid(saleProduct.OwnerId)
	if toUser == nil {
		log.Log.Infof("yopCSNotifyJob_trace: divide order11 ......................orderId:%s", item.OrderId)
		log.Log.Errorf("yopCSNotifyJob_trace: user not found, sale_userId:%s", saleProduct.OwnerId)
		return err
	}

	divideOrderId := utils.NewOrderId()
	divideDetail := new(yop.DivideParam)

	//ledgerNo := binding.MasterAccount
	// 可分账的金额
	//totalAmount := item.CurPrice - item.PlatformCommission

	switch toUser.AccountType {
	case 0:
		condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, saleProduct.OwnerId)
		binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", saleProduct.OwnerId, err)
			return err
		}
		log.Log.Infof("yopCSNotifyJob_trace: divide order13......................orderId:%s", item.OrderId)
		if binding == nil {
			return errors.New("yopCSNotifyJob_trace:  user not bind wallet, userId:" + saleProduct.OwnerId)
		}

		// 可分账的金额
		amount := item.CurPrice - item.PlatformCommission
		totalAmount := fmt.Sprintf("%.2f", float64(amount)/100)
		ledgerType := "MERCHANT2MEMBER"
		ledgerNo := binding.MasterAccount
		if ledgerNo == "" {
			log.Log.Errorf("yopCSNotifyJob_trace: ledgerNo is null")
			return errors.New("ledgerNo is nil")
		}

		if ledgerType == "" {
			log.Log.Errorf("yopCSNotifyJob_trace: ledgerType is null")
			return errors.New("ledgerType is nil")
		}

		if totalAmount == "" {
			log.Log.Errorf("yopCSNotifyJob_trace: total amount is empty")
			return errors.New("total amount is empty")
		}

		// 拼接分账参数
		divideDetail.AddDivideDetail(yop.DivideDetail{
			LedgerNo:   ledgerNo,
			LedgerType: ledgerType,
			//Amount:     fmt.Sprintf("%.2f", float64(totalAmount)/100),
			Amount: totalAmount,
		})

		// 扣除千6.5支付渠道手续费
		ledgerNo = config.Global.YopPay.Mid
		ledgerType = "MERCHANT2MERCHANT"
		fee := float64(item.CurPrice) / 100 * 0.0435
		totalAmount = fmt.Sprintf("%.2f", util.RoundWithPrecision(fee, 2))
		divideDetail.AddDivideDetail(yop.DivideDetail{
			LedgerNo:   config.Global.YopPay.Mid,
			LedgerType: "MERCHANT2MERCHANT",
			Amount:     totalAmount,
		})

	case 1:
		// 官方账户出的货 手续费及出货95%分给商户 扣除千6.5手续费
		amount := float64(item.CurPrice) / 100 * 0.9935
		totalAmount := fmt.Sprintf("%.2f", util.RoundWithPrecision(amount, 2))
		divideDetail.AddDivideDetail(yop.DivideDetail{
			LedgerNo:   config.Global.YopPay.Mid,
			LedgerType: "MERCHANT2MERCHANT",
			Amount:     totalAmount,
		})

	}

	//if toUser.AccountType == 1 {
	//	return nil
	//}

	//condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, saleProduct.OwnerId)
	//binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
	//if err != nil {
	//	log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", saleProduct.OwnerId, err)
	//	return err
	//}
	//log.Log.Infof("yopCSNotifyJob_trace: divide order13......................orderId:%s", item.OrderId)
	//if binding == nil {
	//	return errors.New("yopCSNotifyJob_trace:  user not bind wallet, userId:" + saleProduct.OwnerId)
	//}

	divideDetailJson := divideDetail.Encode()
	item.DivideOrderId = divideOrderId
	item.DivideDetail = divideDetailJson
	// 更新状态为分账发起状态
	rowEffectNum, err := svc.Engine.Table(new(models.NftOrderProduct)).Where("id=?", item.Id).
		Update(map[string]interface{}{
			"divide_status": consts.DIVIDE_INIT,
			"divide_detail": item.DivideDetail,
		})
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, item.OrderId)
		return err
	}
	if rowEffectNum == 1 {
		if err := svc.SendDivide(order, item.Id, item.DivideDetail); err != nil {
			return err
		}
	} else {
		log.Log.Error("yopCSNotifyJob_trace: order.DivideStatus:%d rowEffectNum ==0,orderId:%s", item.DivideStatus, item.OrderId)
		return err
	}

	return nil
}

func (svc *OrderModule) SendDivide(order models.NftOrders, productId int64, divideInfo string) error {
	divideDetail := new(yop.DivideParam)
	if productId == 0 && order.IsBulkPurchase == 0 {
		err := divideDetail.Decode(order.DivideDetail)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: divideDetail decode fail err:%v,data:%s,orderId:%s", err, order.DivideDetail, order.OrderId)
			return err
		}
	}

	if order.IsBulkPurchase == 1 {
		err := divideDetail.Decode(divideInfo)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: divideDetail decode fail err:%v,data:%s,orderId:%s", err, order.DivideDetail, order.OrderId)
			return err
		}
	}

	for index, _ := range divideDetail.List {
		if divideDetail.List[index].LedgerNo == "" && order.IsBulkPurchase == 0 {
			extra := morder.OrderResp{}
			if err := util.JsonFast.Unmarshal([]byte(order.Extra), &extra); err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: unmarshal extra fail:%s,data:%s,orderId:%s", err, order.DivideDetail, order.OrderId)
				continue
			}

			condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, extra.SalerUserId)
			binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", extra.SalerUserId, err)
				continue
			}

			if binding == nil {
				log.Log.Infof("yopCSNotifyJob_trace:  user not bind wallet, userId:" + extra.SalerUserId)
				continue
			}

			divideDetail.List[index].LedgerNo = binding.MasterAccount
		}
	}
	divideDetailJson := divideDetail.Encode()

	// 生成分账订单号
	divideOrderId := util.NewOrderId()
	// 发起分账申请
	cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
	var priKey = request.IsvPriKey{Value: cli.PrivateKey, CertType: request.RSA2048}
	var yopRequest = &request.YopRequest{}
	yopRequest.AppId = cli.AppID
	yopRequest.ApiUri = "/rest/v1.0/divide/apply"
	yopRequest.HttpMethod = constants.POST_HTTP_METHOD
	yopRequest.IsvPriKey = priKey
	yopRequest.AddParam("parentMerchantNo", cli.Mid)
	yopRequest.AddParam("merchantNo", cli.Mid)
	yopRequest.AddParam("orderId", order.OrderId)
	yopRequest.AddParam("uniqueOrderNo", order.Transaction)
	yopRequest.AddParam("divideRequestId", divideOrderId)
	yopRequest.AddParam("divideDetail", divideDetailJson)
	yopResp, err := client.DefaultClient.Request(yopRequest)
	if nil != err {
		// request failed
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail,orderId:%s, err:%v]", order.OrderId, err)
		return err
	}
	//yopResp.Result为请求结果
	res := &yop.DivideResp{}
	if err := json.Unmarshal(yopResp.Content, res); err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
		return err
	}
	log.Log.Infof("divide resp=%s", yopResp.Content)
	if res.Result.Code != "OPR00000" {
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
		return err
	}
	//更新分账状态  处理中通过后台补单处理，处理成功更新状态为分账成功

	switch res.Result.Status {
	case "SUCCESS":
		//分账成功
		switch order.IsBulkPurchase {
		case 0:
			_, err := svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_SUCCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return err
			}
		case 1:
			_, err := svc.Engine.Table(new(models.NftOrderProduct)).Where("id=?", productId).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_SUCCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: db.Update product fail err:%v, sale_userId:%s", err, order.OrderId)
				return err
			}
		}
	case "PROCESSING":
		//分账处理中
		/*_, err = svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
			Update(map[string]interface{}{
				"divide_status":   consts.DIVIDE_PROCESS,
				"divide_order_id": res.Result.UniqueDivideNo,
			})
		if err != nil {
			log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
			return err
		}*/

		//分账成功
		switch order.IsBulkPurchase {
		case 0:
			//分账处理中
			_, err = svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_PROCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return err
			}

		case 1:
			//分账处理中
			_, err = svc.Engine.Table(new(models.NftOrderProduct)).Where("id=?", productId).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_PROCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return err
			}
		}
	default:
	}

	return nil
}
func (svc *OrderModule) HuiFuPayNotify(info *huifu.WalletPayNotify) int {

	if info.TransStat != "S" {
		log.Log.Errorf("huifu_Notify_trace: order not success, data:%+v", info)
		return errdef.ERROR
	}

	b, _ := json.Marshal(info)
	log.Log.Infof("------------------huifu_Notify_trace notify data:%s", string(b))

	orderId := info.OrderId
	order, err := svc.Order.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("yopNotify_trace: order not exists, orderId:%s, err:%s, info:%+v", orderId, err, info)
		res, err := svc.Order.GetOrderInfoByRds(orderId)
		if res != nil && err == nil {
			log.Log.Infof("yopNotify_trace: get order by redis, orderId:%s", orderId)
			if err := svc.Order.SetReceiveReceiptStatus(orderId, time.Now().Unix()); err != nil {
				log.Log.Errorf("yopNotify_trace: set receive receipt status fail, orderId:%s, err:%s", orderId, err)
				return errdef.ERROR
			}

			//if res.UserId != binding.UserId {
			//	log.Log.Errorf("yopNotify_trace: userId not match, res.UserId:%s, userId:%s", res.UserId, binding.UserId)
			//	return errdef.ERROR
			//}
			svc.Order.RemoveOrderId(orderId)
		}

		return errdef.ERROR
	}

	//if order.UserId != binding.UserId {
	//	log.Log.Errorf("yopNotify_trace: userId not match, order.UserId:%s, userId:%s", order.UserId, binding.UserId)
	//	return errdef.ERROR
	//}

	//payTime, _ := time.ParseInLocation(consts.FORMAT_TM, info.PaySuccessDate, time.Local)
	//没有返回支付时间，以当前时间作为回调时间
	tm := int(time.Now().Unix())
	tradeNo := info.PlatformSeqId

	switch order.PayStatus {
	// 待支付状态
	case consts.ORDER_TYPE_WAIT:
		//amountFloat, err := strconv.ParseFloat(info.OrderAmount, 64)
		//if err != nil {
		//	log.Log.Errorf("yopNotify_trace: parse OrderAmount fail, err:%s", err)
		//	return errdef.ERROR
		//}
		//amount := int(amountFloat * float64(100))

		log.Log.Debugf("huifu_Notify_trace: order amount:%s", info.TransAmt)
		if info.TransAmt != fmt.Sprintf("%.2f", float64(order.PayAmount)/100) {
			log.Log.Error("huifu_Notify_trace: amount not match, orderAmount:%d, amount:%d",
				order.PayAmount, info.TransStat)
			return errdef.ERROR
		}

		if err := svc.Engine.Begin(); err != nil {
			return errdef.ERROR
		}
		// 分润
		if err := svc.OrderProfit(order); err != nil {
			log.Log.Errorf("huifu_Notify_trace: order profit fail, order:%+v, err:%s", order, err)
		}
		//追加支付类型
		extra := morder.OrderResp{}
		json.Unmarshal([]byte(order.Extra), &extra)
		extra.RealPayMethod = info.PayType
		extraBt, _ := json.Marshal(&extra)
		order.Extra = string(extraBt)
		// 1002 易宝钱包
		order.PayChannelId = consts.WALLET_HF
		if code := svc.OrderSuccessProcess(order, tradeNo, tm); code != errdef.SUCCESS {
			log.Log.Errorf("OrderSuccessProcess fail err:%v,code:%d", err, code)
			svc.Engine.Rollback()
			return code
		}

		detail := &models.HuifuAccountEvents{
			UserId:    order.UserId,
			EventType: "WALLET_PAY_NOTIFY",
			CreateAt:  tm,
		}

		affected, err := svc.wallet.AddHuiFuAccountEvent(detail)
		if affected != 1 || err != nil {
			log.Log.Errorf("huifu_Notify_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, info, err)
		}

		svc.Engine.Commit()
	}
	//done 发送消息队列处理分账
	err = mq.PushEventMsg(mq.NewEvent(order.UserId, mq.HFDelayedAccounting(orderId, order.UserId, "", time.Now()), int32(consts.MSG_TYPE_HF_DELAYED_ACCOUNTING_NOTIFY), tm), config.Global.PulsarHFDelayedAccountingTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication)
	if err != nil {
		log.Log.Errorf("huifu_Notify_trace: push delayed accounting purchase event fail, userId:%s, orderId:%s, err:%s", order.UserId, orderId, err)
	}
	return errdef.SUCCESS
}

// 批量购买结算
func (svc *OrderModule) YopCSNotifyByBulkPurchase(info *yop.CSNotify, order *models.NftOrders) int {
	csTime, _ := time.ParseInLocation(consts.FORMAT_TM, info.CsSuccessDate, time.Local)

	tm := int(csTime.Unix())
	tradeNo := info.UniqueOrderNo

	switch order.PayStatus {
	// 结算成功处理
	case consts.ORDER_TYPE_PAID:
		//amountFloat, err := strconv.ParseFloat(info.OrderAmount, 64)
		//if err != nil {
		//	log.Log.Errorf("yopCSNotify_trace: parse OrderAmount fail, err:%s", err)
		//	return errdef.ERROR
		//}
		//amount := int(amountFloat * float64(100))
		//log.Log.Errorf("yopCSNotify_trace: Order amount:%d", amount)
		if info.OrderAmount != fmt.Sprintf("%.2f", float64(order.PayAmount)/100) {
			//if amount != Order.PayAmount {
			log.Log.Error("yopCSNotifyJob_trace: amount not match, orderAmount:%d, info.OrderAmount:%s",
				order.PayAmount, info.OrderAmount)
			return errdef.ERROR
		}

		// 1002 易宝钱包  此处处理结算参数保存逻辑
		order.PayChannelId = consts.WALLET_YOP
		if code := svc.OrderSettleSuccessProcess(order, tradeNo, tm); code != errdef.SUCCESS {
			return code
		}

		switch order.OrderType {
		case 0:
			products, err := svc.Order.GetOrderProducts(order.OrderId)
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: get order products fail, orderId:%s, err:%s", order.OrderId, err)
				return errdef.ERROR
			}

			if len(products) == 0 {
				log.Log.Errorf("yopCSNotifyJob_trace: order products is nil, orderId:%s, err:%s", order.OrderId, err)
				return errdef.ERROR
			}
			for _, item := range products {
				svc.BulkPurchaseDivideOrder(item, *order)
			}

			condition := fmt.Sprintf("order_id='%s' and divide_status=4", order.OrderId)
			total, err := svc.Order.GetOrderProductsByCondition(condition)
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: get order product by condition fail, condition:%s, err:%s", condition, err)
			} else {
				if int(total) == len(products) {
					_, err := svc.Engine.Table(new(models.NftOrders)).Where("order_id=?", order.OrderId).
						Update(map[string]interface{}{
							"divide_status":          consts.DIVIDE_SUCCESS,
							"merchant_divide_status": 1,
						})
					if err != nil {
						log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
						return errdef.ERROR
					}
				}
			}

		}

		//log.Log.Infof("divide Order......................")
		//// 查询touser 的钱包id
		//saleProduct, err := svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
		//if err != nil {
		//	log.Log.Errorf("yopCSNotify_trace: get sale product fail, err:%s", err)
		//	return errdef.ERROR
		//}
		//
		//if saleProduct == nil {
		//	log.Log.Errorf("yopCSNotify_trace: sale product is nil, orderId:%s", order.OrderId)
		//	return errdef.ERROR
		//}
		//
		//ownerId = saleProduct.OwnerId
		// 查询touser 的钱包id
		/*products, err := svc.Order.GetOrderProducts(order.OrderId)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: get order products fail, orderId:%s, err:%s", order.OrderId, err)
			return errdef.ERROR
		}

		if len(products) == 0 {
			log.Log.Errorf("yopCSNotifyJob_trace: order products is nil, orderId:%s, err:%s", order.OrderId, err)
			return errdef.ERROR
		}

		for _, item := range products {

			// 查询touser 的钱包id
			saleProduct, err := svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(item.ConsignmentSaleId))
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: get sale product fail, err:%s,orderId:%s", err, order.OrderId)
				return errdef.ERROR
			}

			if saleProduct == nil {
				log.Log.Errorf("saleProduct is nil  orderId:%s", order.OrderId)
				return errdef.ERROR
			}
			toUser := svc.user.FindUserByUserid(saleProduct.OwnerId)
			if toUser == nil {
				log.Log.Infof("yopCSNotifyJob_trace: divide order11 ......................orderId:%s", order.OrderId)
				log.Log.Errorf("yopCSNotifyJob_trace: user not found, sale_userId:%s", saleProduct.OwnerId)
				return errdef.ERROR
			}

			if toUser.AccountType == 1 {
				continue
			}

			condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, saleProduct.OwnerId)
			binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", saleProduct.OwnerId, err)
				return errdef.ERROR
			}
			log.Log.Infof("yopCSNotifyJob_trace: divide order13......................orderId:%s", order.OrderId)
			if binding == nil {
				return errdef.ERROR
			}

			ledgerNo := binding.MasterAccount
			// 可分账的金额
			totalAmount := item.CurPrice - item.PlatformCommission
			// 拼接分账参数
			divideDetail.AddDivideDetail(yop.DivideDetail{
				LedgerNo:   ledgerNo,
				LedgerType: "MERCHANT2MEMBER",
				Amount:     fmt.Sprintf("%.2f", float64(totalAmount)/100),
			})

		}

		divideDetailJson := divideDetail.Encode()
		order.DivideOrderId = divideOrderId
		order.DivideDetail = divideDetailJson*/

		//case 1:
		//	log.Log.Infof("divide Order......................")
		//	// 查询touser 的钱包id
		//	saleProduct, err := svc.box.GetBaseNftBlindConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
		//	if err != nil {
		//		log.Log.Errorf("yopCSNotify_trace: get sale product fail, err:%s", err)
		//		return errdef.ERROR
		//	}
		//
		//	if saleProduct == nil {
		//		log.Log.Errorf("yopCSNotify_trace: sale product is nil, orderId:%s", order.OrderId)
		//		return errdef.ERROR
		//	}
		//
	}

	// 更新状态为分账发起状态
	/*rowEffectNum, err := svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_SETTLE_SUCCESS).
		Update(map[string]interface{}{
			"divide_status": consts.DIVIDE_INIT,
			"divide_detail": order.DivideDetail,
		})
	if err != nil {
		log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
		return errdef.ERROR
	}*/
	/*if rowEffectNum == 1 {
		// 发起分账申请
		cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
		var priKey = request.IsvPriKey{Value: cli.PrivateKey, CertType: request.RSA2048}
		var yopRequest = &request.YopRequest{}
		yopRequest.AppId = cli.AppID
		yopRequest.ApiUri = "/rest/v1.0/divide/apply"
		yopRequest.HttpMethod = constants.POST_HTTP_METHOD
		yopRequest.IsvPriKey = priKey
		yopRequest.AddParam("parentMerchantNo", cli.Mid)
		yopRequest.AddParam("merchantNo", cli.Mid)
		yopRequest.AddParam("orderId", order.OrderId)
		yopRequest.AddParam("uniqueOrderNo", order.Transaction)
		yopRequest.AddParam("divideRequestId", divideOrderId)
		yopRequest.AddParam("divideDetail", order.DivideDetail)
		yopResp, err := client.DefaultClient.Request(yopRequest)
		if nil != err {
			// request failed
			log.Log.Errorf("pay_trace: get yop pay Request fail,orderId:%s, err:%v]", order.OrderId, err)
			return errdef.PAY_Yop_PARAM_FAIL
		}
		//yopResp.Result为请求结果
		res := &yop.DivideResp{}
		if err := json.Unmarshal(yopResp.Content, res); err != nil {
			log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
			return errdef.PAY_Yop_PARAM_FAIL
		}
		log.Log.Infof("divide resp=%s", yopResp.Content)
		if res.Result.Code != "OPR00000" {
			log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
			return errdef.PAY_Yop_PARAM_FAIL
		}
		//更新分账状态  处理中通过后台补单处理，处理成功更新状态为分账成功
		switch res.Result.Status {
		case "SUCCESS":
			//分账成功
			_, err := svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_SUCCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return errdef.ERROR
			}
		case "PROCESSING":
			//分账处理中
			_, err = svc.sale.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_PROCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return errdef.ERROR
			}
		default:

		}
	}*/

	return errdef.SUCCESS
}

func (svc *OrderModule) CleanNotPayTimes(userId, dt string) (int, error) {
	times, err := svc.Order.GetNotPayTimes(userId, dt)
	if times > 0 && err == nil {
		return svc.Order.CleanNotPayTimes(userId, dt)
	}

	return 0, nil
}

func (svc *OrderModule) DelForbidStatus(userId string) (int, error) {
	return svc.Order.DelForbidStatus(userId)
}
