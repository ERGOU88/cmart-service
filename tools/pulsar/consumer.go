package pulsar

import (
	"github.com/apache/pulsar-client-go/pulsar"
	"time"
)

func NewConsumer(serviceUrl, auth, topic, name string) (pulsar.Consumer, error) {
	// 创建pulsar客户端
	client, err := pulsar.NewClient(pulsar.ClientOptions{
		// 服务接入地址
		URL: serviceUrl,
		// 授权角色密钥
		Authentication:    pulsar.NewAuthenticationToken(auth),
		OperationTimeout:  30 * time.Second,
		ConnectionTimeout: 30 * time.Second,
	})
	
	if err != nil {
		return nil, err
	}
	//defer client.Close()
	
	// 使用客户端创建消费者
	consumer, err := client.Subscribe(pulsar.ConsumerOptions{
		// topic完整路径，格式为persistent://集群（租户）ID/命名空间/Topic名称
		Topic:            topic,
		// 订阅名称
		SubscriptionName: name,
		// 订阅模式
		Type:             pulsar.Shared,
	})
	if err != nil {
		return nil, err
	}
	
	return consumer, nil
}
