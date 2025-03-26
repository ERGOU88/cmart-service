package event

import (
	"cmart-service/server/app/config"
	"cmart-service/server/app/controller/corder"
	"cmart-service/server/global/app/errdef"
	"github.com/gin-gonic/gin"
	"net/http/httptest"

	//"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/pulsarmq/protocol"
	"cmart-service/server/util"
	"time"
	//cli "cmart-service/server/tools/pulsar"
	"context"
	"errors"
	"github.com/apache/pulsar-client-go/pulsar"
)

// 批量购买
func BulkPurchaseEventConsumer() error {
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
		Topic: config.Global.PulsarBulkPurchaseTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarBulkPurchaseTopicName,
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
			log.Log.Errorf("bulk_trace: consumer receive fail, err:%s", err)
			continue
		}

		log.Log.Infof("bulk_trace: Received message msgId: %#v -- content: '%s'\n",
			msg.ID(), string(msg.Payload()))
		// 业务处理
		if err := BulkPurchaseConsumer(msg.Payload()); err != nil {
			// 消费失败根据业务需要选择回复nack或ReconsumeLater
			log.Log.Errorf("bulk_trace: event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Infof("bulk_trace: push msg success, msg:%s", string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("bulk_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

func BulkPurchaseConsumer(bts []byte) (err error) {
	event := protocol.Event{}
	if err = util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("bulk_trace: proto unmarshal event err:%s", err)
		return err
	}

	info := &protocol.BulkPurchaseEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("bulk_trace: proto unmarshal data err:%s", err)
		return err
	}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := corder.New(c)
	defer svc.Engine.Close()

	order, err := svc.Order.GetOrder(info.OrderId)
	if err != nil {
		return err
	}

	if order == nil {
		return nil
	}

	if order.PayStatus != 2 {
		return errors.New("invalid order")
	}

	if err := svc.Engine.Begin(); err != nil {
		return err
	}

	if code := svc.BulkPurchaseDelivery(order); code != errdef.SUCCESS {
		svc.Engine.Rollback()
		log.Log.Errorf("bulk_trace: bulk purchase delivery fail, orderId:%s", order.OrderId)
		return errors.New("delivery fail")
	}

	svc.Engine.Commit()

	return nil
}
