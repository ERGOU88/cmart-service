package event

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpay"
	"cmart-service/server/models/muser"
	"fmt"
	"github.com/garyburd/redigo/redis"
	//redisMq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/app/config"
	producer "cmart-service/server/redismq/event"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/tools/apple"
	"cmart-service/server/util"
	"errors"
	"time"
)

// 苹果支付 票据校验
func LoopAppPayEvent() {
	for !closing {
		conn := dao.RedisPool().Get()
		values, err := redis.Values(conn.Do("BRPOP", rdskey.MSG_APPLE_PAY_EVENT_KEY, 0))
		conn.Close()
		if err != nil {
			log.Log.Errorf("casting_trace: loopPop event fail, err:%s", err)
			// 防止出现错误时 频繁刷日志
			time.Sleep(time.Second)
			continue
		}

		if len(values) < 2 {
			log.Log.Errorf("casting_trace: invalid values, len:%d, values:%+v", len(values), values)
		}

		bts, ok := values[1].([]byte)
		if !ok {
			log.Log.Errorf("casting_trace: value[1] unSupport type")
			continue
		}

		if err := applePayCheck(bts); err != nil {
			log.Log.Errorf("casting_trace: event consumer fail, err:%s, msg:%s", err, string(bts))
			// 重新投递消息
			producer.PushApplePayEvent(bts)
		}

	}
}

func applePayCheck(bts []byte) error {
	event := &protocol.ApplePayEvent{}
	if err := util.JsonFast.Unmarshal(bts, event); err != nil {
		log.Log.Errorf("orderAsync_trace: proto unmarshal event err:%s", err)
		return err
	}

	if err := VerifyReceipt(event.Mode, event.UserId, event.OrderId, event.ProductId, event.TransactionId, event.Receipt); err != nil {
		log.Log.Errorf("appPayCheck_trace: verify receipt fail, userId:%s, orderId:%s, err:%s", event.UserId, event.OrderId, err)
		return err
	}

	return nil
}

// 苹果内购 校验交易
func VerifyReceipt(mode, userId, orderId, productId, transactionId, receipt string) error {
	session := dao.AppEngine.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return err
	}

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("pay_trace: user not found, userId:%s", userId)
		session.Rollback()
		return errors.New("user not found")
	}

	oModel := morder.NewOrderModel(session)
	order, err := oModel.GetOrder(orderId)
	if err != nil {
		log.Log.Errorf("pay_trace: get order info fail, orderId:%s, err:%s", orderId, err)
		session.Rollback()
		return err
	}

	if order.UserId != userId {
		session.Rollback()
		return errors.New("user not match")
	}

	if order.PayStatus != consts.ORDER_TYPE_WAIT {
		log.Log.Errorf("pay_trace: invalid orderType, payStatus:%s", order.PayStatus)
		session.Rollback()
		return nil
	}

	now := int(time.Now().Unix())
	if now-order.CreateAt > consts.PAYMENT_DURATION {
		log.Log.Errorf("pay_trace: order already time out, orderId:%s", orderId)
		session.Rollback()
		return errors.New("order time out")
	}

	client := apple.NewApple(mode)
	log.Log.Infof("")
	res, err := client.VerifyReceipt(receipt)
	if err != nil {
		log.Log.Errorf("pay_trace: verify receipt fail, orderId:%s, err:%s", orderId, err)
		session.Rollback()
		return err
	}

	// todo: bundleId 判断
	if res.Status != 0 || res.Receipt.BundleId != "com.bluetrans.okart" {
		// 收据信息是测试用（sandbox），但却被发送到产品环境中验证
		if res.Status == 21007 {
			log.Log.Errorf("pay_trace: applePay, status:21007, orderId:%s", orderId)
			session.Rollback()
			return VerifyReceipt("dev", userId, orderId, productId, transactionId, receipt)
		}

		session.Rollback()
		log.Log.Errorf("pay_trace: apple pay verify fail, res:%+v", res)
		return errors.New("verify fail")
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
		session.Rollback()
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
		log.Log.Errorf("pay_trace: get apple pay transaction fail, err:%s", err)
		session.Rollback()
		return err
	}

	if transaction != nil {
		log.Log.Errorf("pay_trace: transaction already process，orderId:%s, transactionId:%s", orderId, transactionId)
		session.Rollback()
		return errors.New("verify fail")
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
	if _, err := pModel.AddApplePayTransaction(info); err != nil {
		log.Log.Errorf("pay_trace: add apple pay transaction fail, orderId:%s, transactionId:%s, err:%s", orderId, tid, err)
		session.Rollback()
		return err
	}

	//purchaseTm, err := strconv.Atoi(res.Receipt.OriginalPurchaseDateTimestamp)
	//if err != nil {
	//	log.Log.Errorf("pay_trace: strconv.Atoi() fail, tm:%s, err:%s", res.Receipt.OriginalPurchaseDateTimestamp, err)
	//	session.Rollback()
	//	return err
	//}

	//payTime := purchaseTm/1000
	order.PayChannelId = consts.APPLE_ID
	order.Transaction = tid
	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)

	cols := "pay_status, transaction, pay_time, update_at, pay_channel_id"
	order.PayStatus = consts.ORDER_TYPE_PAID
	order.UpdateAt = now
	order.PayTime = now
	// 更新订单状态
	affected, err := oModel.UpdateOrderInfo(condition, cols, order)
	if err != nil {
		session.Rollback()
		log.Log.Errorf("order_trace: update order info fail, orderId:%s, err:%v", order.OrderId, err)
		return err
	}

	if affected != 1 {
		session.Rollback()
		log.Log.Errorf("order_trace: update order info fail, affected:%d", affected)
		return err
	}

	detail, err := oModel.GetOrderCollection(order.OrderId)
	if err != nil {
		session.Rollback()
		log.Log.Errorf("order_trace: get order product list fail, orderId:%s, err:%s", order.OrderId, err)
		return err
	}

	if detail == nil {
		session.Rollback()
		log.Log.Errorf("order_trace: order collection not found, orderId:%s", order.OrderId)
		return errors.New("order product not found")
	}

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByItemId(detail.ItemId)
	if err != nil {
		log.Log.Errorf("order_trace: get collection by itemId fail, itemId:%s, err:%s", detail.ItemId, err)
		session.Rollback()
		return errors.New("get collection fail")
	}

	if collection == nil {
		log.Log.Errorf("order_trace: collection not found, itemId:%s", detail.ItemId)
		session.Rollback()
		return errors.New("collection not found")
	}

	// 更新销量 todo: redis
	//if _, err := cModel.UpdateCollectionSaleNum(collection.Id); err != nil {
	//	log.Log.Errorf("order_trace: update product info fail, id:%d, err:%s", collection.Id, err)
	//	session.Rollback()
	//	return err
	//}
	//
	castInfo, err := cModel.GetCastingInfoById(fmt.Sprint(detail.CastingId))
	if err != nil {
		log.Log.Errorf("order_trace: get casting info by id fail, id:%d, err:%s", detail.CastingId, err)
		session.Rollback()
		return err
	}

	if castInfo == nil {
		log.Log.Errorf("order_trace: get casting info by id fail, id:%s, err:%s", detail.CastingId, err)
		session.Rollback()
		return errors.New("cast info not found")
	}

	if castInfo.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("appPayCheck_trace: ownerType not developer, orderId:%s, userId:%s, casting_id:%s, itemId:%s, info:%+v",
			order.OrderId, user.UserId, detail.CastingId, detail.ItemId, castInfo)
		session.Rollback()
		return errors.New("fail")
	}

	record := &models.NftCirculationRecord{
		UserId:     castInfo.OwnerId,
		ToUserId:   order.UserId,
		RecordType: int(consts.TYPE_GRANT),
		CreateAt:   now,
		UpdateAt:   now,
		// todo:
		//TransferHash: util.GenSecret(util.MIX_MODE, 18),
		CastingId: detail.Id,
		OrderId:   order.OrderId,
	}

	// 添加转赠/交易记录
	if _, err := cModel.AddTransferRecord(record); err != nil {
		log.Log.Errorf("order_trace: add transfer record fail, userId:%s, id:%s, err:%s", order.UserId, detail.Id, err)
		session.Rollback()
		return err
	}

	// 删除预购信息
	if _, err := oModel.DelOrderPreInfo(order.UserId); err != nil {
		log.Log.Errorf("order_trace: del order pre info fail, userId:%s, orderId:%s, err:%s",
			order.UserId, order.OrderId, err)
		session.Rollback()
		return err
	}

	// 删除redis缓存的订单信息
	if _, err := oModel.DelOrderInfoByRds(order.OrderId); err != nil {
		log.Log.Errorf("order_trace: del order info by rds fail, userId:%s, orderId:%s, err:%s", order.UserId, order.OrderId, err)
		session.Rollback()
		return err
	}

	cols = "receive_at, owner_id, owner_type, status"
	condition = fmt.Sprintf("id=%d", detail.Id)
	castInfo.Status = consts.IN_USED
	castInfo.ReceiveAt = now
	castInfo.OwnerId = order.UserId
	castInfo.OwnerType = consts.OWNER_TYPE_USER
	// 修改铸造成功藏品的所有者
	if _, err := cModel.UpdateCollectionCastingInfo(cols, condition, castInfo); err != nil {
		log.Log.Errorf("order_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
			detail.Id, order.OrderId, err)
		session.Rollback()
		return err
	}

	nModel := mnotify.NewNotifyModel(session)
	if _, err := nModel.AddMsgNotify(now, int(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY),
		order.UserId, fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName), "购买藏品"); err != nil {
		log.Log.Errorf("order_trace: add purchased msg fail, userId:%s, itemId:%s, err:%s", order.UserId,
			collection.ItemId, err)
		session.Rollback()
		return err
	}

	if config.Global.CanReqBlockChain {
		// 请求区块链进行发放
		resp, err := blockchain.BlockChain.Transfer(config.Global.BlockChainDevUserHash, user.UserHash, detail.ItemHash,
			config.Global.BlockChainDevSecret, time.Now().Unix())
		if err != nil {
			log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				order.OrderId, config.Global.BlockChainDevUserHash, user.UserHash, detail.ItemHash, config.Global.BlockChainDevSecret, err)
			session.Rollback()
			return err
		}

		if resp.Code != 200 {
			log.Log.Errorf("order_trace: blockChain transfer fail, orderId:%s, msg: %s", order.OrderId, resp.Msg)
			session.Rollback()
			return err
		}
	}

	log.Log.Infof("order_trace: order success, orderId:%s", order.OrderId)
	// 成功购买藏品事件
	producer.PushEventMsg(producer.NewEvent(order.UserId, producer.PurchasedEventInfo(collection.ItemId), consts.EVENT_PURCHASED_COLLECTION, now), rdskey.MSG_PUSH_EVENT_KEY)
	//if err := mq.PushEventMsg(mq.NewEvent(order.UserId, mq.PurchasedEventInfo(collection.BlindId), consts.EVENT_PURCHASED_COLLECTION, now), config.Global.PulsarPushTopic); err != nil {
	//	log.Log.Errorf("order_trace: push chased event fail, orderId:%s, err:%s", order.OrderId, err)
	//}

	session.Commit()
	return err
}
