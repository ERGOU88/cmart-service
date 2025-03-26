package event

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/mproxy"

	//"cmart-service/server/app/controller/corder"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpay"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/pulsarmq/protocol"
	"cmart-service/server/tools/apple"
	"cmart-service/server/util"
	"context"
	"errors"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"
	//"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	//"net/http/httptest"
	"time"
)

const (
	ANIMETA_BUNDLE_ID = "com.goldenfin.animeta"
	DD_BUNDLE_ID      = "com.ddnft.art"
)

// 苹果支付 票据校验
func ApplePayEvent() error {
	// 创建pulsar客户端
	client, err := pulsar.NewClient(pulsar.ClientOptions{
		// 服务接入地址
		URL: config.Global.PulsarServiceUrl,
		// 授权角色密钥
		Authentication:    pulsar.NewAuthenticationToken(config.Global.PulsarAuthentication),
		OperationTimeout:  30 * time.Second,
		ConnectionTimeout: 30 * time.Second,
	})

	if err != nil {
		return err
	}
	defer client.Close()
	// 使用客户端创建消费者
	consumer, err := client.Subscribe(pulsar.ConsumerOptions{
		// topic完整路径，格式为persistent://集群（租户）ID/命名空间/Topic名称
		Topic: config.Global.PulsarApplePayTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarApplePayTopicName,
		// 订阅模式
		Type:                pulsar.Shared,
		NackRedeliveryDelay: 3 * time.Second,
	})
	if err != nil {
		return err
	}
	defer consumer.Close()

	for !closing {
		// 获取消息
		msg, err := consumer.Receive(context.Background())
		if err != nil {
			log.Log.Errorf("appPayCheck_trace: consumer receive fail, err:%s", err)
			continue
		}

		//log.Log.Infof("Received message msgId: %#v -- content: '%s'\n",
		//	msg.ID(), string(msg.Payload()))
		// 处理苹果支付票据校验
		if err := applePayCheck(msg.Payload()); err != nil {
			//log.Log.Errorf("appPayCheck_trace: casting event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Errorf("appPayCheck_trace: applePay event consumer success,  msg:%s", string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("appPayCheck_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

func applePayCheck(bts []byte) error {
	event := &protocol.ApplePayEvent{}
	if err := util.JsonFast.Unmarshal(bts, event); err != nil {
		log.Log.Errorf("appPayCheck_trace: proto unmarshal event err:%s", err)
		return err
	}

	if err := VerifyReceipt(event.Mode, event.UserId, event.OrderId, event.ProductId, event.TransactionId, event.Receipt); err != nil {
		log.Log.Errorf("appPayCheck_trace: verify receipt fail, userId:%s, orderId:%s, err:%s", event.UserId, event.OrderId, err)
		return err
	}

	return nil
}

//// 苹果内购 校验交易
//func VerifyReceipt(mode, userId, orderId, productId, transactionId, receipt string) error {
//	session := dao.AppEngine.NewSession()
//	defer session.Close()
//	uModel := muser.NewUserModel(session)
//	user := uModel.FindUserByUserid(userId)
//	if user == nil {
//		log.Log.Errorf("appPayCheck_trace: user not found, userId:%s", userId)
//		return errors.New("user not found")
//	}
//
//	oModel := morder.NewOrderModel(session)
//	order, err := oModel.GetOrder(orderId)
//	if err != nil {
//		log.Log.Errorf("appPayCheck_trace: get order info fail, orderId:%s, err:%s", orderId, err)
//		return err
//	}
//
//	if order.UserId != userId {
//		return errors.New("user not match")
//	}
//
//	if order.PayStatus != consts.ORDER_TYPE_WAIT {
//		log.Log.Errorf("appPayCheck_trace: invalid orderType, payStatus:%s", order.PayStatus)
//		return nil
//	}
//
//	now := int(time.Now().Unix())
//	//if now - order.CreateAt > consts.PAYMENT_DURATION {
//	//	log.Log.Errorf("appPayCheck_trace: order already time out, orderId:%s, transactionId:%s", orderId, transactionId)
//	//	session.Rollback()
//	//	return errors.New("order time out")
//	//}
//
//	client := apple.NewApple(mode)
//	res, err := client.VerifyReceipt(receipt)
//	if err != nil {
//		log.Log.Errorf("appPayCheck_trace: verify receipt fail, orderId:%s, transactionId:%s, err:%s",
//			orderId, transactionId, err)
//		return err
//	}
//
//	// 收据信息是测试用（sandbox），但却被发送到产品环境中验证
//	if res.Status == 21007 {
//		log.Log.Errorf("appPayCheck_trace: applePay, status:21007, orderId:%s, transactionId:%s", orderId, transactionId)
//		client := apple.NewApple("dev")
//		res, err = client.VerifyReceipt(receipt)
//		if err != nil {
//			log.Log.Errorf("appPayCheck_trace: verify receipt fail, orderId:%s, transactionId:%s, err:%s",
//				orderId, transactionId, err)
//			return err
//		}
//	}
//
//	// todo: bundleId 判断 com.dawa.jinghua
//	if res.Status != 0 || res.Receipt.BundleId != "com.wormhole.jhart"  {
//		log.Log.Errorf("appPayCheck_trace: apple pay verify fail, orderId:%s, transactionId:%s, res:%+v", orderId, transactionId, res)
//		return errors.New("verify fail")
//	}
//
//	log.Log.Infof("appPayCheck_trace: verify receipt true, res:%+v", res)
//	var (
//		tid, pid string
//	)
//
//	for _, v := range res.Receipt.InApp {
//		log.Log.Infof("appPayCheck_trace: transactionId:%s, orderId:%s, item:%q", transactionId, orderId, v)
//		if v.TransactionId == transactionId && v.ProductId == productId {
//			tid = v.TransactionId
//			pid = v.ProductId
//		}
//	}
//
//	if tid == "" || pid == "" {
//		log.Log.Errorf("appPayCheck_trace: apple info fail, tid:%s, pid:%s", tid, pid)
//		return errors.New("verify fail")
//	}
//
//	//collection, err := svc.collection.GetCollectionByIapProductId(pid)
//	//if err != nil {
//	//	log.Log.Errorf("pay_trace: get collection by iap productId fail, pid:%s, err:%s", pid, err)
//	//	svc.engine.Rollback()
//	//	return errdef.COLLECTION_INFO_FAIL
//	//}
//	//
//	//if collection == nil {
//	//	log.Log.Errorf("pay_trace: collection is nil, pid:%s", pid)
//	//	svc.engine.Rollback()
//	//	return errdef.COLLECTION_NOT_EXISTS
//	//}
//
//	pModel := mpay.NewPayModel(session)
//	transaction, err := pModel.GetApplePayTransaction(transactionId)
//	if err != nil {
//		log.Log.Errorf("appPayCheck_trace: get apple pay transaction fail, err:%s", err)
//		return err
//	}
//
//	if transaction == nil {
//		log.Log.Errorf("appPayCheck_trace: transaction not exists，orderId:%s, transactionId:%s", orderId, transactionId)
//		return errors.New("verify fail")
//	}
//	//
//	// todo: transactionId 唯一索引
//	if transaction.Status == 1 {
//		log.Log.Errorf("appPayCheck_trace: transactionId already process, orderId:%s, transactionId:%s", orderId, transactionId)
//		return nil
//	}
//
//	//purchaseTm, err := strconv.Atoi(res.Receipt.OriginalPurchaseDateTimestamp)
//	//if err != nil {
//	//	log.Log.Errorf("pay_trace: strconv.Atoi() fail, tm:%s, err:%s", res.Receipt.OriginalPurchaseDateTimestamp, err)
//	//	session.Rollback()
//	//	return err
//	//}
//
//	//payTime := purchaseTm/1000
//
//	detail, err := oModel.GetOrderCollection(order.OrderId)
//	if err != nil {
//		log.Log.Errorf("appPayCheck_trace: get order product list fail, orderId:%s, err:%s", order.OrderId, err)
//		return err
//	}
//
//	if detail == nil {
//		log.Log.Errorf("appPayCheck_trace: order collection not found, orderId:%s", order.OrderId)
//		return errors.New("order product not found")
//	}
//
//	cModel := mcollection.NewCollectionModel(session)
//	collection, err := cModel.GetBlindBoxByItemId(detail.BlindId)
//	if err != nil {
//		log.Log.Errorf("appPayCheck_trace: get collection by itemId fail, itemId:%s, err:%s", detail.BlindId, err)
//		return errors.New("get collection fail")
//	}
//
//	if collection == nil {
//		log.Log.Errorf("appPayCheck_trace: collection not found, itemId:%s", detail.BlindId)
//		return errors.New("collection not found")
//	}
//
//	// 更新销量 todo: redis更新销量
//	//if _, err := cModel.UpdateCollectionSaleNum(collection.Id); err != nil {
//	//	log.Log.Errorf("appPayCheck_trace: update product info fail, id:%d, err:%s", collection.Id, err)
//	//	session.Rollback()
//	//	return err
//	//}
//	//
//	castInfo, err := cModel.GetCastingInfoById(fmt.Sprint(detail.CastingId))
//	if err != nil {
//		log.Log.Errorf("appPayCheck_trace: get casting info by id fail, id:%d, err:%s", detail.CastingId, err)
//		return err
//	}
//
//	if castInfo == nil {
//		log.Log.Errorf("appPayCheck_trace: get casting info by id fail, id:%s, err:%s", detail.CastingId, err)
//		return errors.New("cast info not found")
//	}
//
//	//if castInfo.OwnerType != consts.OWNER_TYPE_DEV {
//	//	log.Log.Errorf("appPayCheck_trace: ownerType not developer, orderId:%s, userId:%s, casting_id:%s, itemId:%s, info:%+v",
//	//		order.OrderId, user.UserId, detail.CastingId, detail.BlindId, castInfo)
//	//	return errors.New("fail")
//	//}
//
//
//	txHash := ""
//	opId := fmt.Sprint(util.GetXID())
//	if config.Global.CanReqBlockChain {
//		if config.Global.CanReqBlockChain {
//			// 请求区块链进行发放
//			avataModel := avata.NewAvataModel()
//			// 请求区块链进行转赠
//			resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
//				user.UserHash, detail.BlindHash, opId)
//			if err != nil {
//				log.Log.Errorf("appPayCheck_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
//					order.OrderId, config.Global.BlockChainDevUserHash, user.UserHash, detail.BlindHash, config.Global.BlockChainClassId, err)
//				return nil
//			}
//
//			if resp.StatusCode != 200 {
//				log.Log.Errorf("appPayCheck_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Status)
//				return nil
//			}
//		}
//	}
//
//	record := &models.NftCirculationRecord{
//		UserId: castInfo.OwnerId,
//		ToUserId: order.UserId,
//		RecordType: int(consts.TYPE_GRANT),
//		CreateAt: now,
//		UpdateAt: now,
//		// todo:
//		TransferHash: txHash,
//		CastingId: detail.CastingId,
//		OrderId: order.OrderId,
//		TaskId: opId,
//	}
//
//	// 添加转赠/交易记录
//	if _, err := cModel.AddTransferRecord(record); err != nil {
//		log.Log.Errorf("appPayCheck_trace: add transfer record fail, userId:%s, id:%s, err:%s", order.UserId, detail.Id, err)
//		return err
//	}
//
//	order.PayChannelId = consts.APPLE_ID
//	order.Transaction = transactionId
//	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)
//
//	cols := "pay_status, transaction, pay_time, update_at, pay_channel_id"
//	order.PayStatus = consts.ORDER_TYPE_PAID
//	order.UpdateAt = now
//	order.PayTime = now
//	// 更新订单状态
//	affected, err := oModel.UpdateOrderInfo(condition, cols, order)
//	if err != nil {
//		log.Log.Errorf("appPayCheck_trace: update order info fail, orderId:%s, err:%v", order.OrderId, err)
//		return err
//	}
//
//	if affected != 1 {
//		log.Log.Errorf("appPayCheck_trace: update order info fail, affected:%d", affected)
//		return err
//	}
//
//	cols = "receive_at, owner_id, owner_type, status"
//	condition = fmt.Sprintf("id=%d AND owner_id=%s", detail.CastingId, blockchain.DEVELOP_USER_ID)
//	castInfo.Status = consts.IN_USED
//	castInfo.ReceiveAt = now
//	castInfo.OwnerId = order.UserId
//	castInfo.OwnerType = consts.OWNER_TYPE_USER
//	// 修改铸造成功藏品的所有者
//	if _, err := cModel.UpdateCollectionCastingInfo(cols, condition, castInfo); err != nil {
//		log.Log.Errorf("appPayCheck_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
//			detail.Id, order.OrderId,err)
//		return err
//	}
//
//	nModel := mnotify.NewNotifyModel(session)
//	if _, err := nModel.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
//		order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName), "购买藏品"); err != nil {
//		log.Log.Errorf("appPayCheck_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
//			collection.BlindId, err)
//		return err
//	}
//
//	transaction.UpdateAt = now
//	transaction.Status = 1
//	// 更新苹果内购交易记录为已处理
//	affected, err = pModel.UpdateApplePayTransactionStatus(transaction)
//	if err != nil {
//		log.Log.Errorf("appPayCheck_trace: update apple pay transaction fail, orderId:%s, transactionId:%s, err:%s", orderId, transactionId, err)
//		return err
//	}
//
//	if affected != 1 {
//		log.Log.Errorf("appPayCheck_trace: update apple pay transaction fail, orderId:%s, transactionId:%s, affected:%d", orderId, transactionId, affected)
//		return errors.New("update fail")
//	}
//
//	// 删除预购信息
//	if _, err := oModel.DelOrderPreInfo(order.UserId); err != nil {
//		log.Log.Errorf("appPayCheck_trace: del order pre info fail, userId:%s, orderId:%s, err:%s",
//			order.UserId, order.OrderId, err)
//	}
//
//	// 删除redis缓存的订单信息
//	if _, err := oModel.DelOrderInfoByRds(order.OrderId); err != nil {
//		log.Log.Errorf("order_trace: del order info by rds fail, userId:%s, orderId:%s, err:%s", order.UserId, order.OrderId, err)
//	}
//
//	// 更新redis销量
//	cModel.IncrCollectionSaleNumByRds(collection.BlindId, 1)
//	// 删除redis缓存的订单信息
//	//oModel.DelOrderInfoByRds(order.OrderId)
//	oModel.RemoveOrderId(order.OrderId)
//	log.Log.Infof("appPayCheck_trace: order success, orderId:%s", order.OrderId)
//	// 成功购买藏品事件
//	//redisMq.PushEventMsg(redisMq.NewEvent(order.UserId, redisMq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now))
//	if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now),
//		config.Global.PulsarPushTopic, config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
//		log.Log.Errorf("appPayCheck_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
//	}
//
//	return nil
//}

// 苹果内购 校验交易
func VerifyReceipt(mode, userId, orderId, productId, transactionId, receipt string) error {
	//c, _ := gin.CreateTestContext(httptest.NewRecorder())
	//svc := corder.New(c)
	//defer svc.Engine.Close()
	//
	//svc.OrderSuccessProcess()

	session := dao.AppEngine.NewSession()
	defer session.Close()
	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("appPayCheck_trace: user not found, userId:%s", userId)
		return errors.New("user not found")
	}

	oModel := morder.NewOrderModel(session)
	order, err := oModel.GetOrder(orderId)
	if err != nil {
		log.Log.Errorf("appPayCheck_trace: get order info fail, orderId:%s, err:%s", orderId, err)
		return err
	}

	if order.UserId != userId {
		return errors.New("user not match")
	}

	if order.PayStatus != consts.ORDER_TYPE_WAIT {
		log.Log.Errorf("appPayCheck_trace: invalid orderType, payStatus:%s", order.PayStatus)
		return nil
	}

	now := int(time.Now().Unix())
	//if now - order.CreateAt > consts.PAYMENT_DURATION {
	//	log.Log.Errorf("appPayCheck_trace: order already time out, orderId:%s, transactionId:%s", orderId, transactionId)
	//	session.Rollback()
	//	return errors.New("order time out")
	//}

	client := apple.NewApple(mode)
	res, err := client.VerifyReceipt(receipt)
	if err != nil {
		log.Log.Errorf("appPayCheck_trace: verify receipt fail, orderId:%s, transactionId:%s, err:%s",
			orderId, transactionId, err)
		return err
	}

	// 收据信息是测试用（sandbox），但却被发送到产品环境中验证
	if res.Status == 21007 {
		log.Log.Errorf("appPayCheck_trace: applePay, status:21007, orderId:%s, transactionId:%s", orderId, transactionId)
		client := apple.NewApple("dev")
		res, err = client.VerifyReceipt(receipt)
		if err != nil {
			log.Log.Errorf("appPayCheck_trace: verify receipt fail, orderId:%s, transactionId:%s, err:%s",
				orderId, transactionId, err)
			return err
		}
	}

	// todo: bundleId 判断 com.dawa.jinghua
	if res.Status != 0 || res.Receipt.BundleId != ANIMETA_BUNDLE_ID {
		log.Log.Errorf("appPayCheck_trace: apple pay verify fail, orderId:%s, transactionId:%s, res:%+v", orderId, transactionId, res)
		return errors.New("verify fail")
	}

	log.Log.Infof("appPayCheck_trace: verify receipt true, res:%+v", res)
	var (
		tid, pid string
	)

	for _, v := range res.Receipt.InApp {
		log.Log.Infof("appPayCheck_trace: transactionId:%s, orderId:%s, item:%q", transactionId, orderId, v)
		if v.TransactionId == transactionId && v.ProductId == productId {
			tid = v.TransactionId
			pid = v.ProductId
		}
	}

	if tid == "" || pid == "" {
		log.Log.Errorf("appPayCheck_trace: apple info fail, tid:%s, pid:%s", tid, pid)
		return errors.New("verify fail")
	}

	//collection, err := svc.collection.GetCollectionByIapProductId(pid)
	//if err != nil {
	//	log.Log.Errorf("pay_trace: get collection by iap productId fail, pid:%s, err:%s", pid, err)
	//	svc.engine.Rollback()
	//	return errdef.COLLECTION_INFO_FAIL
	//}
	//
	//if collection == nil {
	//	log.Log.Errorf("pay_trace: collection is nil, pid:%s", pid)
	//	svc.engine.Rollback()
	//	return errdef.COLLECTION_NOT_EXISTS
	//}

	pModel := mpay.NewPayModel(session)
	transaction, err := pModel.GetApplePayTransaction(transactionId)
	if err != nil {
		log.Log.Errorf("appPayCheck_trace: get apple pay transaction fail, err:%s", err)
		return err
	}

	if transaction == nil {
		log.Log.Errorf("appPayCheck_trace: transaction not exists，orderId:%s, transactionId:%s", orderId, transactionId)
		return errors.New("verify fail")
	}
	//
	// todo: transactionId 唯一索引
	if transaction.Status == 1 {
		log.Log.Errorf("appPayCheck_trace: transactionId already process, orderId:%s, transactionId:%s", orderId, transactionId)
		return nil
	}

	//purchaseTm, err := strconv.Atoi(res.Receipt.OriginalPurchaseDateTimestamp)
	//if err != nil {
	//	log.Log.Errorf("pay_trace: strconv.Atoi() fail, tm:%s, err:%s", res.Receipt.OriginalPurchaseDateTimestamp, err)
	//	session.Rollback()
	//	return err
	//}

	//payTime := purchaseTm/1000

	detail, err := oModel.GetOrderCollection(order.OrderId)
	if err != nil {
		log.Log.Errorf("appPayCheck_trace: get order product list fail, orderId:%s, err:%s", order.OrderId, err)
		return err
	}

	if detail == nil {
		log.Log.Errorf("appPayCheck_trace: order collection not found, orderId:%s", order.OrderId)
		return errors.New("order product not found")
	}

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByItemId(detail.ItemId)
	if err != nil {
		log.Log.Errorf("appPayCheck_trace: get collection by itemId fail, itemId:%s, err:%s", detail.ItemId, err)
		return errors.New("get collection fail")
	}

	if collection == nil {
		log.Log.Errorf("appPayCheck_trace: collection not found, itemId:%s", detail.ItemId)
		return errors.New("collection not found")
	}

	// 更新销量 todo: redis更新销量
	//if _, err := cModel.UpdateCollectionSaleNum(collection.Id); err != nil {
	//	log.Log.Errorf("appPayCheck_trace: update product info fail, id:%d, err:%s", collection.Id, err)
	//	session.Rollback()
	//	return err
	//}
	//
	castInfo, err := cModel.GetCastingInfoById(fmt.Sprint(detail.CastingId))
	if err != nil {
		log.Log.Errorf("appPayCheck_trace: get casting info by id fail, id:%d, err:%s", detail.CastingId, err)
		return err
	}

	if castInfo == nil {
		log.Log.Errorf("appPayCheck_trace: get casting info by id fail, id:%s, err:%s", detail.CastingId, err)
		return errors.New("cast info not found")
	}

	//if castInfo.OwnerType != consts.OWNER_TYPE_DEV {
	//	log.Log.Errorf("appPayCheck_trace: ownerType not developer, orderId:%s, userId:%s, casting_id:%s, itemId:%s, info:%+v",
	//		order.OrderId, user.UserId, detail.CastingId, detail.BlindId, castInfo)
	//	return errors.New("fail")
	//}

	txHash := ""
	opId := order.OrderId
	if config.Global.CanReqBlockChain {
		if config.Global.CanReqBlockChain {
			// 请求区块链进行发放
			avataModel := avata.NewAvataModel()
			// 请求区块链进行转赠
			resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
				user.UserHash, detail.ItemHash, opId)
			if err != nil {
				log.Log.Errorf("appPayCheck_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
					order.OrderId, config.Global.BlockChainDevUserHash, user.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
				return nil
			}

			if resp.StatusCode != 200 {
				log.Log.Errorf("appPayCheck_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Status)
				return nil
			}
		}
	}

	record := &models.NftCirculationRecord{
		UserId:     castInfo.OwnerId,
		ToUserId:   order.UserId,
		RecordType: int(consts.TYPE_GRANT),
		CreateAt:   now,
		UpdateAt:   now,
		// todo:
		TransferHash: txHash,
		CastingId:    detail.CastingId,
		OrderId:      order.OrderId,
		TaskId:       opId,
	}

	// 添加转赠/交易记录
	if _, err := cModel.AddTransferRecord(record); err != nil {
		log.Log.Errorf("appPayCheck_trace: add transfer record fail, userId:%s, id:%s, err:%s", order.UserId, detail.Id, err)
		return err
	}

	order.PayChannelId = consts.APPLE_ID
	order.Transaction = transactionId
	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)

	cols := "pay_status, transaction, pay_time, update_at, pay_channel_id"
	order.PayStatus = consts.ORDER_TYPE_PAID
	order.UpdateAt = now
	order.PayTime = now
	// 更新订单状态
	affected, err := oModel.UpdateOrderInfo(condition, cols, order)
	if err != nil {
		log.Log.Errorf("appPayCheck_trace: update order info fail, orderId:%s, err:%v", order.OrderId, err)
		return err
	}

	if affected != 1 {
		log.Log.Errorf("appPayCheck_trace: update order info fail, affected:%d", affected)
		return err
	}

	cols = "receive_at, owner_id, owner_type, status"
	condition = fmt.Sprintf("id=%d AND owner_id=%s", detail.CastingId, blockchain.DEVELOP_USER_ID)
	castInfo.Status = consts.IN_USED
	castInfo.ReceiveAt = now
	castInfo.OwnerId = order.UserId
	castInfo.OwnerType = user.AccountType
	// 修改铸造成功藏品的所有者
	if _, err := cModel.UpdateCollectionCastingInfo(cols, condition, castInfo); err != nil {
		log.Log.Errorf("appPayCheck_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
			detail.Id, order.OrderId, err)
		return err
	}

	nModel := mnotify.NewNotifyModel(session)
	if _, err := nModel.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
		order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName), "购买藏品"); err != nil {
		log.Log.Errorf("appPayCheck_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
			collection.ItemId, err)
		return err
	}

	transaction.UpdateAt = now
	transaction.Status = 1
	// 更新苹果内购交易记录为已处理
	affected, err = pModel.UpdateApplePayTransactionStatus(transaction)
	if err != nil {
		log.Log.Errorf("appPayCheck_trace: update apple pay transaction fail, orderId:%s, transactionId:%s, err:%s", orderId, transactionId, err)
		return err
	}

	if affected != 1 {
		log.Log.Errorf("appPayCheck_trace: update apple pay transaction fail, orderId:%s, transactionId:%s, affected:%d", orderId, transactionId, affected)
		return errors.New("update fail")
	}

	if err := orderProfit(uModel, order, session); err != nil {
		log.Log.Errorf("appPayCheck_trace: order profit fail, orderId:%s, orderInfo:%+v,  err:%s", order.OrderId, order, err)
	}

	// 删除预购信息
	if _, err := oModel.DelOrderPreInfo(order.UserId); err != nil {
		log.Log.Errorf("appPayCheck_trace: del order pre info fail, userId:%s, orderId:%s, err:%s",
			order.UserId, order.OrderId, err)
	}

	// 删除redis缓存的订单信息
	if _, err := oModel.DelOrderInfoByRds(order.OrderId); err != nil {
		log.Log.Errorf("order_trace: del order info by rds fail, userId:%s, orderId:%s, err:%s", order.UserId, order.OrderId, err)
	}

	// 更新redis销量
	cModel.IncrCollectionSaleNumByRds(collection.ItemId, 1)
	// 删除redis缓存的订单信息
	//oModel.DelOrderInfoByRds(order.OrderId)
	oModel.RemoveOrderId(order.OrderId)
	log.Log.Infof("appPayCheck_trace: order success, orderId:%s", order.OrderId)
	// 成功购买藏品事件
	//redisMq.PushEventMsg(redisMq.NewEvent(order.UserId, redisMq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now))
	if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(collection.ItemId), consts.EVENT_PURCHASED_COLLECTION, now),
		config.Global.PulsarPushTopic, config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("appPayCheck_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
	}

	return nil
}

func orderProfit(uModel *muser.UserModel, order *models.NftOrders, session *xorm.Session) error {
	condition := fmt.Sprintf("invitee_id=%s AND status=1", order.UserId)
	record, err := uModel.GetInviteInfo(condition, 0, 1)
	if err != nil {
		log.Log.Errorf("order_trace: get invite info fail, order:%+v, err:%s", order, err)
		return err
	}

	if record == nil {
		return nil
	}

	pModel := mpromotion.NewPromotionModel(session)
	pyModel := mproxy.NewProxyModel(session)
	switch record[0].InviteType {
	// 用户拉新
	case 0:
		log.Log.Infof("order_trace: begin user profit process, orderId:%s", order.OrderId)
		if record[0].CreateAt >= 1692417600 && record[0].CreateAt <= 1692460800 {
			b, err := uModel.HasExistsByInviteUser(record[0].InviteeId)
			if err != nil {
				log.Log.Errorf("rank_trace: has exists fail, record:%+v, err:%s", record[0], err)
			}

			if !b && err == nil {
				if _, err := uModel.UpdateInviteRankByRds(1, record[0].InviterId); err != nil {
					log.Log.Errorf("rank_trace: update invite rank by rds fail, inviterId:%s, err:%s", record[0].InviterId, err)
				}

				if _, err := uModel.RecordInviteUser(record[0].InviteeId); err != nil {
					log.Log.Errorf("rank_trace: record invite user fail, record:%+v, err:%s", record, err)
				}
			}
		}

		return UserProfit(order, pModel, record)

	// 代理拉新
	case 1:
		return ProxyProfit(pModel, pyModel, order, record[0])
	default:
		log.Log.Errorf("order_trace: invalid invite type:%d", record[0].InviteType)
	}

	return nil
}

func UserProfit(order *models.NftOrders, pmodel *mpromotion.PromotionModel, record []*models.UserInviteRecord) error {
	rate, err := pmodel.GetProfitRate()
	if err != nil {
		log.Log.Errorf("order_trace: get profit rate fail, order:%+v, err:%s", order, err)
		return err
	}

	if rate == nil {
		return nil
	}

	// 苹果支付 30% 手续费 平台可得70% 计算可分润金额
	channelRate := consts.APPLE_FEE_RATE
	platformRate := 10000 - channelRate
	// 可计算分润的金额(分)
	divisibleAmount := int(float64(order.PayAmount) * (float64(platformRate) / 10000))
	// 分润
	profit := divisibleAmount * rate.Rate
	log.Log.Infof("order_trace: orderId:%s, rate:%+v, channelRate:%d, platformRate:%d, divisibleAmount:%d, profit:%d", order.OrderId, rate, channelRate, platformRate, divisibleAmount, profit)
	affected, err := pmodel.AddProfitRecord(divisibleAmount, channelRate, order.PayChannelId, rate.Rate, profit, order.PayAmount, 0, 0, order.OrderId, order.UserId, record[0].InviterId)
	if affected != 1 || err != nil {
		log.Log.Errorf("order_trace: add profit record fail, inviterId:%s, err:%s", record[0].InviterId, err)
		return errors.New("add profit record fail")
	}

	affected, err = pmodel.UpdateUserBalance(profit, profit, record[0].InviterId)
	if affected != 1 || err != nil {
		log.Log.Errorf("order_trace: update user balance fail, inviterId:%s, err:%s", record[0].InviterId, err)
		return errors.New("update user balance fail")
	}

	return nil
}

func ProxyProfit(pmodel *mpromotion.PromotionModel, pyModel *mproxy.ProxyModel, order *models.NftOrders, record *models.UserInviteRecord) error {
	condition := fmt.Sprintf("account='%s'", record.InviterId)
	proxy, err := pyModel.GetProxyInfo(condition)
	if err != nil {
		log.Log.Errorf("order_trace: get proxy info fail, account:%s, err:%s", record.InviterId, err)
		return err
	}

	if proxy == nil {
		log.Log.Errorf("order_trace: proxy not exists, account:%s", record.InviterId)
		return errors.New("proxy not exists")
	}

	// 苹果支付 30% 手续费 平台可得70% 计算可分润金额
	channelRate := consts.APPLE_FEE_RATE
	platformRate := 10000 - channelRate
	// 可计算分润的金额(分)
	divisibleAmount := int(float64(order.PayAmount) * (float64(platformRate) / 10000))
	switch proxy.Level {
	case 1:
		// 总代
		// 分润
		profit := divisibleAmount * proxy.Rate
		affected, err := pmodel.AddProfitRecord(divisibleAmount, channelRate, order.PayChannelId, proxy.Rate, profit,
			order.PayAmount, 0, 1, order.OrderId, order.UserId, proxy.Account)
		if affected != 1 || err != nil {
			log.Log.Errorf("order_trace: add profit record fail, account:%s, err:%s", proxy.Account, err)
			return errors.New("add profit record fail")
		}

		affected, err = pyModel.UpdateProxyBalance(profit, profit, proxy.Account)
		if affected != 1 || err != nil {
			log.Log.Errorf("order_trace: update user balance fail, inviterId:%s, err:%s", proxy.Account, err)
			return errors.New("update user balance fail")
		}

	case 2:
		condition := fmt.Sprintf("account='%s'", proxy.ParentAccount)
		parent, err := pyModel.GetProxyInfo(condition)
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
		if err := RecordProxyProfit(pmodel, pyModel, divisibleAmount, channelRate, order.PayChannelId, proxy.Rate, profit, order.PayAmount, 0, 1, order.OrderId, order.UserId,
			proxy.Account); err != nil {
			return err
		}

		// 总代分润记录
		if err := RecordProxyProfit(pmodel, pyModel, divisibleAmount, channelRate, order.PayChannelId, rate, topProfit, order.PayAmount, 1, 1, order.OrderId, order.UserId,
			parent.Account); err != nil {
			return err
		}

	case 3:
		condition := fmt.Sprintf("account='%s'", proxy.ParentAccount)
		parent, err := pyModel.GetProxyInfo(condition)
		if err != nil {
			log.Log.Errorf("order_trace: get proxy info fail, account:%s, err:%s", proxy.ParentAccount, err)
			return err
		}

		if parent == nil {
			log.Log.Errorf("order_trace: get parent proxy fail, account:%s, err:%s", proxy.ParentAccount, err)
			return errors.New("proxy not exists")
		}

		condition = fmt.Sprintf("account='%s'", parent.ParentAccount)
		topProxy, err := pyModel.GetProxyInfo(condition)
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
		// 当前代理分润
		profit := divisibleAmount * proxy.Rate
		// 上级代理分润
		parentProfit := divisibleAmount * parent.Rate
		// 总代可分比例
		topRate := topProxy.Rate - parent.Rate - proxy.Rate
		// 总代理分润
		topProfit := divisibleAmount * topRate
		// 当前代理分润记录
		if err := RecordProxyProfit(pmodel, pyModel, divisibleAmount, channelRate, order.PayChannelId, proxy.Rate, profit, order.PayAmount, 0, 1, order.OrderId, order.UserId,
			proxy.Account); err != nil {
			return err
		}

		// 上级代理分润记录
		if err := RecordProxyProfit(pmodel, pyModel, divisibleAmount, channelRate, order.PayChannelId, parent.Rate, parentProfit,
			order.PayAmount, 1, 1, order.OrderId, order.UserId,
			parent.Account); err != nil {
			return err
		}

		// 总代理分润记录
		if err := RecordProxyProfit(pmodel, pyModel, divisibleAmount, channelRate, order.PayChannelId, topRate, topProfit,
			order.PayAmount, 2, 1, order.OrderId, order.UserId,
			topProxy.Account); err != nil {
			return err
		}
	}

	return nil
}

func RecordProxyProfit(pModel *mpromotion.PromotionModel, pyModel *mproxy.ProxyModel, divisibleAmount, channelRate, payChannelId,
	rate, profit, orderAmount, devideType, profitType int, orderId, userId, account string) error {
	affected, err := pModel.AddProfitRecord(divisibleAmount, channelRate, payChannelId, rate, profit, orderAmount, devideType, profitType, orderId, userId, account)
	if affected != 1 || err != nil {
		log.Log.Errorf("order_trace: add profit record fail, account:%s, err:%s", account, err)
		return errors.New("add profit record fail")
	}

	affected, err = pyModel.UpdateProxyBalance(profit, profit, account)
	if affected != 1 || err != nil {
		log.Log.Errorf("order_trace: update user balance fail, inviterId:%s, err:%s", account, err)
		return errors.New("update user balance fail")
	}

	return nil
}
