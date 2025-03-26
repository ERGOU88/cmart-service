package event

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"context"
	"errors"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"
	"time"
)

func OrderEvent() error {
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
		Topic: config.Global.PulsarOrderTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarOrderTopicName,
		// 订阅模式
		Type:                pulsar.Shared,
		NackRedeliveryDelay: 1 * time.Second,
	})
	if err != nil {
		return err
	}
	defer consumer.Close()

	for !closing {
		// 获取消息
		msg, err := consumer.Receive(context.Background())
		if err != nil {
			log.Log.Errorf("orderAsync_trace: consumer receive fail, err:%s", err)
			continue
		}

		//log.Log.Infof("Received message msgId: %#v -- content: '%s'\n",
		//	msg.ID(), string(msg.Payload()))
		// 处理订单消息
		if err := OrderEventConsumer(msg.Payload()); err != nil {
			//log.Log.Errorf("orderAsync_trace: order event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Errorf("orderAsync_trace: order event consumer success, err:%s, msg:%s", err, string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("orderAsync_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

func OrderEventConsumer(bts []byte) error {
	event := &morder.OrderResp{}
	if err := util.JsonFast.Unmarshal(bts, event); err != nil {
		log.Log.Errorf("orderAsync_trace: proto unmarshal event err:%s", err)
		return err
	}

	err, _ := OrderAsyncProcess(event)
	if err != nil {
		//SAddBlindBoxOrderNum(event.BlindId, orderNum)
		return err
	}

	return nil
}

// 藏品编号重新设置到redis
func SAddCollectionOrderNum(itemId string, orderNum int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.COLLECTION_ORDER_NUM, itemId), orderNum)
}

// 订单异步处理
func OrderAsyncProcess(resp *morder.OrderResp) (error, int) {
	//bT := time.Now()            // 开始时间
	//et := time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: begin et:%d", et)
	session := dao.AppEngine.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return err, resp.OrderNum
	}

	cModel := mcollection.NewCollectionModel(session)
	//eT := time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: user et:%d", eT)

	tag, err := cModel.GetTagInfo(fmt.Sprint(resp.TagId))
	if tag != nil && err == nil {
		resp.TagName = tag.TagName
	}

	//eT = time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: tag et:%d", eT)

	series, err := cModel.GetSeriesById(fmt.Sprint(resp.SeriesId))
	if series != nil && err == nil {
		resp.SeriesName = series.SeriesName
	}

	//eT = time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: series et:%d", eT)
	//creator, err := cModel.GetCreatorInfo(fmt.Sprint(resp.CreatorId))
	//if err != nil {
	//	log.Log.Errorf("orderAsync_trace: get creator info fail, creatorId:%d, err:%s", resp.CreatorId, err)
	//}
	//
	//if creator != nil {
	//	resp.CreatorName = creator.CreatorName
	//	resp.CreatorAvatar = creator.CreatorAvatar
	//}
	//
	// 获取藏品铸造信息
	detail, err := cModel.GetCastingInfoByOrderNum(resp.ItemId, resp.OrderNum)
	if err != nil {
		log.Log.Errorf("orderAsync_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			resp.ItemId, resp.OrderNum, err)
		session.Rollback()
		return err, resp.OrderNum
	}

	//eT = time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: collection et:%d", eT)

	if detail == nil {
		log.Log.Errorf("orderAsync_trace: casting info not found, orderNum:%d, itemId:%s, userId:%s",
			resp.OrderNum, resp.ItemId, resp.UserId)
		session.Rollback()
		return errors.New("casting info not found"), resp.OrderNum
	}

	stockInfo, err := cModel.GetCollectionStockInfo(resp.ItemId)
	if err != nil {
		log.Log.Errorf("orderAsync_trace: get collection stock info fail, itemId:%s, err:%s", resp.ItemId, err)
	}

	if stockInfo != nil {
		resp.Stock = stockInfo.Stock
	}

	resp.CastingId = detail.Id
	resp.OrderNum = detail.OrderNum
	resp.ItemNo = detail.ItemNo
	resp.ItemHash = detail.ItemHash
	//eT = time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: collection et:%d", eT)

	//now := time.Now()
	//tm := int(now.Unix())
	//resp.CreateAt = tm
	//resp.CreateTm = now.Format(consts.FORMAT_TM)
	resp.PayDuration = consts.PAYMENT_DURATION
	resp.PayAmount = resp.CurPrice
	resp.GiftDurationLimit = config.Global.GiftDurationLimit

	oModel := morder.NewOrderModel(session)
	// 默认库存足够
	resp.IsEnough = true
	// 更新库存
	//affected, err := oModel.UpdateCollectionStock(resp.BlindId, 1)
	//if err != nil {
	//	log.Log.Errorf("orderAsync_trace: update collection stock fail, skuId:%s, err:%s", resp.BlindId, err)
	//	session.Rollback()
	//	return err, resp.OrderNum
	//}

	//if affected != 1 {
	//	resp.IsEnough = false
	//}

	// 如果需支付金额为0 则订单可直接置为成功 无需走支付流程
	if resp.PayAmount == 0 {
		uModel := muser.NewUserModel(session)
		user := uModel.FindUserByUserid(resp.UserId)
		if user == nil {
			log.Log.Errorf("orderAsync_trace: find user by userId fail, userId:%s", resp.UserId)
			session.Rollback()
			return errors.New("user not found"), resp.OrderNum
		}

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
		if _, err := cModel.AddTransferRecord(record); err != nil {
			log.Log.Errorf("orderAsync_trace: add transfer record fail, userId:%s, id:%s, err:%s", resp.UserId, detail.Id, err)
			session.Rollback()
			return err, resp.OrderNum
		}

		cols := "receive_at, owner_id, owner_type, status"
		condition := fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, blockchain.DEVELOP_USER_ID)
		detail.Status = consts.IN_USED
		detail.ReceiveAt = tm
		detail.OwnerId = resp.UserId
		detail.OwnerType = consts.OWNER_TYPE_USER
		// 修改铸造成功藏品的所有者
		if _, err := cModel.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
			log.Log.Errorf("orderAsync_trace: update collection casting info fail, id:%d, orderId:%s, err:%s",
				detail.Id, resp.OrderId, err)
			session.Rollback()
			return err, resp.OrderNum
		}

		// 更新销量
		//if _, err := cModel.UpdateCollectionSaleNum(resp.Id); err != nil {
		//	log.Log.Errorf("orderAsync_trace: update product info fail, id:%d, err:%s", resp.Id, err)
		//	session.Rollback()
		//	return err, resp.OrderNum
		//}

		if config.Global.CanReqBlockChain {
			// todo: 入队
			// 请求区块链进行转赠
			res, err := blockchain.BlockChain.Transfer(config.Global.BlockChainDevUserHash, user.UserHash, detail.ItemHash,
				config.Global.BlockChainDevSecret, time.Now().Unix())
			if err != nil {
				log.Log.Errorf("orderAsync_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
					config.Global.BlockChainDevUserHash, user.UserHash, detail.ItemHash, user.UserSecret, err)
				session.Rollback()
				return err, resp.OrderNum
			}

			if res.Code != 200 {
				log.Log.Errorf("orderAsync_trace: blockChain transfer fail, msg: %s", res.Msg)
				session.Rollback()
				return err, resp.OrderNum
			}
		}

		oModel.DelOrderPreInfo(resp.UserId)
		oModel.RemoveOrderId(resp.OrderId)
	}

	//else {
	//	cols := "status"
	//	condition := fmt.Sprintf("id=%d", detail.Id)
	//	detail.Status = consts.IN_USED
	//	// 将选中的铸造后的藏品 置为 已使用
	//	if _, err := cModel.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
	//		log.Log.Errorf("orderAsync_trace: update unsold collection status fail, itemId:%s, detailId:%d, err:%s",
	//			resp.BlindId, detail.Id, err)
	//		session.Rollback()
	//		return err, resp.OrderNum
	//	}
	//}

	if !resp.IsEnough {
		log.Log.Errorf("orderAsync_trace: stock not enough, itemId:%s, userId:%s", resp.UserId, resp.ItemId)
		session.Rollback()
		return nil, resp.OrderNum
	}

	order := setOrderInfo(resp)
	if _, err := oModel.AddOrder(order); err != nil {
		log.Log.Errorf("orderAsync_trace: add order fail, err:%s", err)
		session.Rollback()
		return err, resp.OrderNum
	}
	//eT = time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: add order et:%d", eT)

	resp.GiftDurationLimit = config.Global.GiftDurationLimit
	affected, err := oModel.AddOrderCollection(resp)
	if int(affected) != 1 || err != nil {
		log.Log.Errorf("orderAsync_trace: add order product fail, itemId:%s, userId:%s, orderNum:%s, affected:%d, err:%s", resp.ItemId,
			resp.UserId, resp.OrderNum, affected, err)
		session.Rollback()
		return err, resp.OrderNum
	}

	//eT = time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: add order collection et:%d", eT)

	if _, err := oModel.RecordOrderId(resp.OrderId); err != nil {
		log.Log.Errorf("placeOrder_trace: record orderId fail, itemId:%s, userId:%s, orderId:%s, err:%s",
			resp.ItemId, resp.UserId, resp.OrderId, err)
		session.Rollback()
		return err, resp.OrderNum
	}

	//if resp.PayAmount > 0 {
	//if _, err := oModel.RecordOrderId(resp.OrderId); err != nil {
	//	log.Log.Errorf("orderAsync_trace: record orderId fail, orderId:%s, err:%s", resp.OrderId, err)
	//	session.Rollback()
	//	return err, resp.OrderNum
	//}

	//if err := oModel.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration + time.Now().Unix()); err != nil {
	//	log.Log.Errorf("orderAsync_trace: record order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
	//		resp.OrderId, err)
	//	session.Rollback()
	//	return err, resp.OrderNum
	//}
	//}

	session.Commit()

	if _, err := oModel.DelOrderInfoByRds(resp.OrderId); err != nil {
		log.Log.Errorf("orderAsync_trace: del order info by redis fail,orderId:%s, err:%s", resp.OrderId, err)
	}

	if resp.PayAmount == 0 {
		if _, err := cModel.IncrCollectionSaleNumByRds(resp.ItemId, 1); err != nil {
			log.Log.Errorf("orderAsync_trace: update product info fail, itemId:%d, err:%s", resp.ItemId, err)
		}
	}
	//eT = time.Since(bT).Milliseconds()
	//log.Log.Errorf("tm_trace: success et:%d", eT)
	return nil, resp.OrderNum
}

func setOrderInfo(resp *morder.OrderResp) *models.NftOrders {
	str, _ := util.JsonFast.MarshalToString(resp)

	order := &models.NftOrders{
		OrderId:       resp.OrderId,
		Extra:         str,
		UserId:        resp.UserId,
		PayAmount:     resp.PayAmount,
		OrderTypeName: "购买藏品",
		ChannelId:     resp.ChannelId,
		CreateAt:      resp.CreateAt,
		UpdateAt:      int(time.Now().Unix()),
		Count:         1,
		PayStatus:     resp.PayStatus,
	}

	if resp.ChannelId == consts.PLT_TYPE_IOS {
		order.ChannelId = consts.APPLE_ID
	}

	return order
}
