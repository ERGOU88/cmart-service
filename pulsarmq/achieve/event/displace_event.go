package event

import (
	"cmart-service/server/app/config"
	"cmart-service/server/app/controller/cdisplace"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/consts"
	"fmt"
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

func DisplaceEventConsumer() error {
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
		Topic: config.Global.PulsarDisplaceTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarDisplaceTopicName,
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
			log.Log.Errorf("displace_trace: consumer receive fail, err:%s", err)
			continue
		}

		//log.Log.Infof("Received message msgId: %#v -- content: '%s'\n",
		//	msg.ID(), string(msg.Payload()))
		// 业务处理
		if err := DisplaceConsumer(msg.Payload()); err != nil {
			// 消费失败根据业务需要选择回复nack或ReconsumeLater
			log.Log.Errorf("displace_trace: event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Infof("displace_trace: push msg success, msg:%s", string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("displace_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

func DisplaceConsumer(bts []byte) (err error) {
	event := protocol.Event{}
	if err = util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal event err:%s", err)
		return err
	}

	info := &protocol.PushDisPlaceEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := cdisplace.New(c)
	defer svc.Engine.Close()
	switch info.RelateType {
	case 0:
		if err := svc.Engine.Begin(); err != nil {
			return err
		}

		code, orderNum, _ := svc.CollectionTransfer(consts.OP_TYPE_DISPLACE, fmt.Sprint(info.Id), info.RelateId, info.UserId)
		if code != errdef.SUCCESS {
			if orderNum > 0 {
				svc.SAddCollectionOrderNum(consts.OP_TYPE_SYNTHESIS, info.RelateId, int64(orderNum))
			}
			svc.Engine.Rollback()
			return errors.New("grant collection fail")
		}

		svc.Engine.Commit()
	case 1, 2, 3:
		if err := svc.GrantCoupon(fmt.Sprint(info.Id), info.RelateId, info.UserId); err != nil {
			log.Log.Errorf("displace_trace: grant coupon event fail, info:%+v, err:%s", info, err)
			return err
		}
	}

	return nil
}
