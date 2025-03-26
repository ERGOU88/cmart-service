package event

import (
	"cmart-service/server/global/app/log"
	"cmart-service/server/pulsarmq/protocol"
	"cmart-service/server/util"
	"context"
	"encoding/json"
	"github.com/apache/pulsar-client-go/pulsar"
	"time"
)

// 事件消息
func PushEventMsg(msg []byte, topic, url, authentication string) error {
	log.Log.Infof("event_trace: 事件推送, topic:%s, msg:%s", topic, string(msg))
	// 创建pulsar客户端
	client, err := pulsar.NewClient(pulsar.ClientOptions{
		// 服务接入地址
		URL: url,
		// 授权角色密钥
		Authentication:    pulsar.NewAuthenticationToken(authentication),
		OperationTimeout:  30 * time.Second,
		ConnectionTimeout: 30 * time.Second,
	})

	if err != nil {
		return err
	}
	defer client.Close()
	// 使用客户端创建生产者
	producer, err := client.CreateProducer(pulsar.ProducerOptions{
		// topic完整路径，格式为persistent://集群（租户）ID/命名空间/Topic名称
		Topic: topic,
	})
	if err != nil {
		return err
	}
	defer producer.Close()

	pushMsg := pulsar.ProducerMessage{
		Payload: msg,
	}

	ctx := context.Background()
	// Attempt to send the message
	messageID, err := producer.Send(ctx, &pushMsg)
	if err != nil {
		log.Log.Errorf("event_trace: send msg fail, msg:%s, err:%s", string(msg), err)
		return err
	}

	log.Log.Infof("envent_trace: the %s successfully published with the message ID %v", string(pushMsg.Payload), messageID)

	return nil
}

// toUserId 接收者id
func NewEvent(toUserId string, data []byte, eventType int32, processTm int) []byte {
	event := new(protocol.Event)
	event.UserId = toUserId
	event.EventType = eventType
	event.Ts = int(time.Now().Unix())
	event.Data = data
	event.ProcessTm = processTm
	event.MsgId = util.GetXID()

	b, err := util.JsonFast.Marshal(event)
	if err != nil {
		log.Log.Errorf("event_trace: marshal err:%s", err)
	}

	return b
}

func AppointmentEventInfo(itemId string, saleTime int) []byte {
	data := protocol.AppointmentEvent{
		ItemId:   itemId,
		SaleTime: saleTime,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

func PurchasedEventInfo(itemId string) []byte {
	data := protocol.PurchasedEvent{
		ItemId: itemId,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

func TransferEventInfo(uInfo, itemId, actionName string, msgType int) []byte {
	data := protocol.TransferEvent{
		UserInfo:   uInfo,
		ItemId:     itemId,
		ActionName: actionName,
		MsgType:    msgType,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

// 藏品铸造事件
func CastingEventInfo(itemId string, totalStock, stock int) []byte {
	data := protocol.CastingEvent{
		TotalStock: totalStock,
		ItemId:     itemId,
		Stock:      stock,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

// 苹果支付事件
func ApplePayEventInfo(mode, userId, orderId, productId, transactionId, receipt string) []byte {
	data := protocol.ApplePayEvent{
		Mode:          mode,
		UserId:        userId,
		OrderId:       orderId,
		ProductId:     productId,
		TransactionId: transactionId,
		Receipt:       receipt,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

// 优先购中签事件
func WinLotteryEventInfo(itemId string, saleTm int) []byte {
	data := protocol.WinLotteryEvent{
		ItemId:   itemId,
		SaleTime: saleTm,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

// 广播消息事件
func BroadcastMsgEvent(mode, itemId, sendUser string) []byte {
	data := protocol.BroadcastMsgEvent{
		ItemId:   itemId,
		Mode:     mode,
		SendUser: sendUser,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

func PushSystemNotifyEventInfo(content string, msgType int32) []byte {
	data := protocol.PushSystemNotifyEvent{
		Content: content,
		MsgType: msgType,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

func DisplaceEventInfo(relateId, userId string, id, relateType int) []byte {
	data := protocol.PushDisPlaceEvent{
		UserId:     userId,
		RelateId:   relateId,
		RelateType: relateType,
		Id:         id,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

func BulkPurchaseSuccessEvent(orderId string) []byte {
	data := protocol.BulkPurchaseEvent{
		OrderId: orderId,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

// HFDelayedAccounting 汇付异步分账
func HFDelayedAccounting(orderId string, userID, ownerID string, payTime time.Time) []byte {
	data := protocol.PushHFDelayedAccountingEvent{
		OrderId: orderId,
		Amount:  0,
		UserId:  userID,
		OwnerId: ownerID,
		PayTime: payTime,
	}
	bts, _ := json.Marshal(&data)
	return bts
}

// 异步转让事件
func AsyncTransferEventInfo(relateId, userId string, id, relateType int) []byte {
	data := protocol.PushTransferEvent{
		UserId:     userId,
		RelateId:   relateId,
		RelateType: relateType,
		Id:         id,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}
