package event

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/backend/controller/corder"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/morder"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/pulsarmq/protocol"
	"cmart-service/server/util"
	"context"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"time"
)

func InitLockOrderMq() {
	go func() {
		if err := OrderLockEventConsumer(); err != nil {
			log.Log.Errorf("lock_order_pulsar_trace: OrderLockEventConsumer fail, err:%s", err)
		}
	}()

	go func() {
		if err := OrderLockReleaseEventConsumer(); err != nil {
			log.Log.Errorf("cancel_trace: OrderLockReleaseEventConsumer fail, err:%s", err)
		}
	}()

}
func OrderLockEventConsumer() error {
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
		Topic: config.Global.PulsarOrderLockTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarOrderLockTopicName,
		// 订阅模式
		Type:                pulsar.Shared,
		NackRedeliveryDelay: 5 * time.Second,
	})
	if err != nil {
		return err
	}
	defer consumer.Close()

	for !closing {
		// 获取消息
		msg, err := consumer.Receive(context.Background())
		if err != nil {
			log.Log.Errorf("cancel_trace: consumer receive fail, err:%s", err)
			continue
		}
		// 业务处理
		if err := OrderLockConsumer(msg.Payload()); err != nil {
			// 消费失败根据业务需要选择回复nack或ReconsumeLater
			log.Log.Errorf("cancel_trace: event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Infof("cancel_trace: push msg success, msg:%s", string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("cancel_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

func OrderLockConsumer(bts []byte) error {
	event := protocol.Event{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal event err:%s", err)
		return err
	}
	info := &protocol.OrderLockEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := corder.NewOrderLockModule(c)
	defer svc.Engine.Close()
	//查询是否取消了
	var lockRecord models.LockOrder
	exist, err := svc.Engine.Where("id = ?", info.OrderLockID).Get(&lockRecord)
	if err != nil {
		log.Log.Errorf("[OrderLockConsumer] query lock record fail,err:%v", err)
		return err
	}
	if !exist {
		log.Log.Debug("[OrderLockConsumer] lock record not exist, msg :%s", string(event.Data))
		return nil
	}
	if lockRecord.Status == 2 {
		log.Log.Debug("[OrderLockConsumer] lock order has been cancel, msg :%s", string(event.Data))
		return nil
	}
	//根据item_id在二级市场查询一个可以购买的藏品
	var product models.NftCollectionConsignmentSaleProduct
	exist, err = svc.Engine.Where("item_id = ?", info.ItemID).Where("sale_out = 0").Where("is_lock = 0").Where("owner_type = 0").Desc("sale_price").Get(&product)
	if err != nil {
		log.Log.Errorf("[OrderLockConsumer] query sale product fail,err:%v", err)
		return err
	}
	if !exist {
		log.Log.Errorf("[OrderLockConsumer] sale product is not exist,item_id:%s", info.ItemID)
		return fmt.Errorf("sale product is not exist,item_id:%s", info.ItemID)
	}
	code, res := svc.SalePlaceOrder(&morder.PlaceOrderReq{
		UserId:      info.UserID,
		ClientIp:    "127.0.0.1",
		ItemId:      info.ItemID,
		Channel:     1000,
		ProductType: 1,
		SaleId:      fmt.Sprintf("%d", product.Id),
		IsAutoLock:  0,
	})
	if code != errdef.SUCCESS {
		return fmt.Errorf("[OrderLockConsumer] lock order faild")
	}
	//更新已完成数量
	//开启事务
	svc.Engine.Begin()
	//重新查一次并加行锁
	_, err = svc.Engine.Where("id = ?", info.OrderLockID).ForUpdate().Get(&lockRecord)
	if err != nil {
		log.Log.Errorf("[OrderLockConsumer] query lock record fail,err:%v", err)
		return err
	}
	status := 0
	if lockRecord.CompletedQuantity+1 == lockRecord.LockQuantity {
		status = 1
		sql := "UPDATE lock_order set completed_quantity = completed_quantity + 1,status = ?,update_at = ? where id = ?"
		_, err = svc.Engine.Exec(sql, status, time.Now().Unix(), lockRecord.Id)
		if err != nil {
			svc.Engine.Rollback()
			log.Log.Errorf("[OrderLockConsumer] update CompletedQuantity fail, err:%v ", err)
		}
	} else {
		sql := "UPDATE lock_order set completed_quantity = completed_quantity + 1,update_at = ? where id = ?"
		_, err = svc.Engine.Exec(sql, time.Now().Unix(), lockRecord.Id)
		if err != nil {
			svc.Engine.Rollback()
			log.Log.Errorf("[OrderLockConsumer] update CompletedQuantity fail, err:%v ", err)
		}
	}

	svc.Engine.Commit()
	//done 写入明细
	_, err = svc.Engine.InsertOne(&models.LockOrderDetail{
		LockOrderId: info.OrderLockID,
		OrderId:     res.OrderId,
		UserId:      info.UserID,
		UserMobile:  info.UserMobile,
		Status:      0,
		CreateAt:    time.Now().Unix(),
		UpdateAt:    time.Now().Unix(),
	})
	if err != nil {
		log.Log.Errorf("[OrderLockConsumer] insert lock order detail fail,err:%v", err)
	}
	//done 写入超时队列
	timeoutBts, _ := util.JsonFast.Marshal(protocol.OrderLockTimeoutEvent{
		LockOrderId: info.OrderLockID,
		OrderId:     res.OrderId,
		ItemId:      info.ItemID,
		UserID:      info.UserID,
	})
	if err = mq.PushEventMsg(mq.NewEvent(info.UserID, timeoutBts, consts.EVENT_ORDER_LOCK_CANCEL, int(time.Now().Unix()+300)), config.Global.PulsarOrderLockReleaseTopic, config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("cancel_trace: push chased event fail, orderId:%s, err:%s", info.UserID, err)
	}
	return nil
}

// OrderLockReleaseEventConsumer 锁单超时自动释放
func OrderLockReleaseEventConsumer() error {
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
		Topic: config.Global.PulsarOrderLockReleaseTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarOrderLockReleaseTopicName,
		// 订阅模式
		Type:                pulsar.Shared,
		NackRedeliveryDelay: 5 * time.Second,
	})
	if err != nil {
		return err
	}
	defer consumer.Close()

	for !closing {
		// 获取消息
		msg, err := consumer.Receive(context.Background())
		if err != nil {
			log.Log.Errorf("cancel_trace: consumer receive fail, err:%s", err)
			continue
		}
		// 业务处理
		if err := OrderLockReleaseConsumer(msg.Payload()); err != nil {
			// 消费失败根据业务需要选择回复nack或ReconsumeLater
			log.Log.Errorf("cancel_trace: event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Infof("cancel_trace: push msg success, msg:%s", string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("cancel_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

func OrderLockReleaseConsumer(bts []byte) error {
	event := protocol.Event{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal event err:%s", err)
		return err
	}
	//是否到了超时时间
	if event.ProcessTm > int(time.Now().Unix()) {
		return fmt.Errorf("requeue")
	}
	info := &protocol.OrderLockTimeoutEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := corder.NewOrderLockModule(c)
	defer svc.Engine.Close()
	code := svc.OrderCancel(&morder.ChangeOrderReq{
		OrderId:    info.OrderId,
		UserId:     info.UserID,
		PayChannel: 0,
	})
	if code != errdef.SUCCESS {
		return fmt.Errorf("[release order lock] release fail")
	}
	//判断已经释放的数量，如果全部释放则标记任务完成
	svc.Engine.Begin() //开启事务方便加锁
	var record = models.LockOrder{}
	_, err := svc.Engine.Where("id = ?", info.LockOrderId).ForUpdate().Get(&record)
	if err != nil {
		log.Log.Errorf("[release order lock] query record fail, err:%v", err)
		svc.Engine.Rollback()
		return err
	}
	status := record.Status
	if record.ReleaseQuantity+1 == record.LockQuantity {
		status = 3
	}
	sql := "UPDATE lock_order set release_quantity = release_quantity + 1,status = ?,update_at = ? where id = ?"
	_, err = svc.Engine.Exec(sql, status, time.Now().Unix(), info.LockOrderId)
	if err != nil {
		svc.Engine.Rollback()
		log.Log.Errorf("[OrderLockConsumer] update CompletedQuantity fail, err:%v ", err)
	}
	svc.Engine.Commit()
	return nil
}
