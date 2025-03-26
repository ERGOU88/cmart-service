package event

import (
	"github.com/apache/pulsar-client-go/pulsar"
	cli "cmart-service/server/tools/pulsar"
	"testing"
	"context"
)

func TestPushCastingEvent(t *testing.T) {
	producer, err := cli.NewProducer("http://pulsar-pb5e3ne7ozbv.tdmq-pulsar.ap-sh.public.tencenttdmq.com:8080",
		"eyJrZXlJZCI6InB1bHNhci1wYjVlM25lN296YnYiLCJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJwdWxzYXItcGI1ZTNuZTdvemJ2X29rYXJ0LWFwaSJ9.hb-oWMp_4Hb7Az6HlPxotFipKyZCXJ_dPntRaheHxgM",
		"persistent://pulsar-pb5e3ne7ozbv/okart-app-api-qa/nft-order-topic")
	if err != nil {
		t.Errorf("event_trace: new producer fail, err:%s", err)
		return
	}
	defer producer.Close()
	pushMsg := pulsar.ProducerMessage{
		Payload: CastingEventInfo("测试888888·12·12·12·12··1", 1, 1),
	}

	ctx := context.Background()
	// Attempt to send the message
	messageID, err := producer.Send(ctx, &pushMsg)
	if err != nil {
		t.Errorf("event_trace: send casting msg fail, err:%s", err)
		return
	}

	t.Logf("messageId:%v", messageID)
	return
}
