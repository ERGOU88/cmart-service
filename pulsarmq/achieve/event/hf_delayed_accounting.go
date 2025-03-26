package event

import (
	"cmart-service/server/app/config"
	"cmart-service/server/app/controller/corder"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/pulsarmq/protocol"
	"cmart-service/server/util"
	"context"
	"errors"
	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"time"
)

func HFDelayedAccountingEventConsumer() error {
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
		Topic: config.Global.PulsarHFDelayedAccountingTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarHFDelayedAccountingTopicName,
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
			log.Log.Errorf("transfer_trace: consumer receive fail, err:%s", err)
			continue
		}

		//log.Log.Infof("Received message msgId: %#v -- content: '%s'\n",
		//	msg.ID(), string(msg.Payload()))
		// 业务处理
		if err := HFDelayedAccountingConsumer(msg.Payload()); err != nil {
			// 消费失败根据业务需要选择回复nack或ReconsumeLater
			log.Log.Errorf("transfer_trace: event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Infof("transfer_trace: push msg success, msg:%s", string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("transfer_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

func HFDelayedAccountingConsumer(bts []byte) (err error) {
	event := protocol.Event{}
	if err = util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("HFDelayedAccounting transfer_trace: proto unmarshal event err:%s", err)
		return err
	}

	info := &protocol.PushHFDelayedAccountingEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("FDelayedAccounting transfer_trace: proto unmarshal data err:%s", err)
		return nil
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	oSvc := corder.New(c)
	defer oSvc.Engine.Close()
	order, err := oSvc.Order.GetOrder(info.OrderId)
	if order == nil || err != nil {
		log.Log.Errorf("FDelayedAccounting transfer_trace: Order not exists, orderId:%s, err:%s, info:%+v", info.OrderId, err, info)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("FDelayedAccounting transfer_trace: orderId:%s, order.PayStatus:%d", order.OrderId, order.PayStatus)

	if order.DivideStatus == 3 || order.DivideStatus == 4 {
		c.String(http.StatusOK, "SUCCESS")
		return
	}

	if order.ProductType == 1 && order.OrderType == 0 && order.IsBulkPurchase == 1 {
		//code := oSvc.YopCSNotifyByBulkPurchase(info, order)
		//if code != errdef.SUCCESS {
		//	c.String(http.StatusBadRequest, "fail")
		//	return
		//}
	} else {
		code := oSvc.HFDelayedAccounting(info, order)
		if code != errdef.SUCCESS {
			return errors.New("分账失败")
		}
	}
	return nil
}
