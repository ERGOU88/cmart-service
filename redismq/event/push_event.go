package event

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"github.com/garyburd/redigo/redis"
	"time"
)

// 事件消息
func PushEventMsg(msg []byte, key string) error {
	log.Log.Infof("event_trace: 事件消息, msg:%s", string(msg))
	//body := newEvent(userId, nickname, cover, content, eventType)
	conn := dao.RedisPool().Get()
	defer conn.Close()

	if _, err := redis.Int(conn.Do("LPUSH", key, msg)); err != nil {
		log.Log.Infof("event_trace: msg push fail, err:%s", err)
		return err
	}

	return nil
}

// 藏品铸造事件
func PushCastingEvent(msg []byte) {
	log.Log.Infof("event_trace: 铸造消息, msg:%s", string(msg))

	conn := dao.RedisPool().Get()
	defer conn.Close()

	if _, err := redis.Int(conn.Do("LPUSH", rdskey.MSG_CASTING_EVENT_KEY, msg)); err != nil {
		log.Log.Errorf("event_trace: msg push fail, msg:%s, err:%s", string(msg), err)
	}
}

func PushOrderEvent(msg []byte) error {
	log.Log.Infof("event_trace: 订单消息, msg:%s", string(msg))

	conn := dao.RedisPool().Get()
	defer conn.Close()

	if _, err := redis.Int(conn.Do("LPUSH", rdskey.MSG_ORDER_EVENT_KEY, msg)); err != nil {
		log.Log.Errorf("event_trace: msg push fail, msg:%s, err:%s", string(msg), err)
		return err
	}

	return nil
}

func PushApplePayEvent(msg []byte) error {
	log.Log.Infof("event_trace: 订单消息, msg:%s", string(msg))

	conn := dao.RedisPool().Get()
	defer conn.Close()

	if _, err := redis.Int(conn.Do("LPUSH", rdskey.MSG_APPLE_PAY_EVENT_KEY, msg)); err != nil {
		log.Log.Errorf("event_trace: msg push fail, msg:%s, err:%s", string(msg), err)
		return err
	}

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

func TransferEventInfo(hash, itemId string) []byte {
	data := protocol.TransferEvent{
		UserHash: hash,
		ItemId:   itemId,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

// 藏品铸造事件
func CastingEventInfo(itemId string, totalStock, stock, reserveSh, orderNum int) []byte {
	data := protocol.CastingEvent{
		TotalStock: totalStock,
		ItemId:     itemId,
		Stock:      stock,
		ReserveSh:  reserveSh,
		OrderNum:   orderNum,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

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

// PushAirDropEvent 推送空投任务
func PushAirDropEvent(msg []byte) error {
	log.Log.Infof("event_trace: 空投消息, msg:%s", string(msg))

	conn := dao.RedisPool().Get()
	defer conn.Close()

	if _, err := redis.Int(conn.Do("LPUSH", rdskey.COLLECTION_AIR_LIST, msg)); err != nil {
		log.Log.Errorf("event_trace: msg push fail, msg:%s, err:%s", string(msg), err)
		return err
	}

	return nil
}

func PushBlindBoxAirDropEvent(msg []byte) error {
	log.Log.Infof("event_trace: 空投消息, msg:%s", string(msg))

	conn := dao.RedisPool().Get()
	defer conn.Close()

	if _, err := redis.Int(conn.Do("LPUSH", rdskey.BLINDBOX_AIR_LIST, msg)); err != nil {
		log.Log.Errorf("event_trace: msg push fail, msg:%s, err:%s", string(msg), err)
		return err
	}

	return nil
}

// 用户注册事件
func UserRegisterEvent(regMethod int32, channelId string) []byte {
	data := protocol.UserRegEvent{
		RegMethod: regMethod,
		ChannelId: channelId,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

// 生成转赠券/电子券事件
func GenCouponEvent(curNum, batchId, quota, couponType int, couponCode string) []byte {
	data := protocol.GenCouponEvent{
		CurNum:     curNum,
		BatchId:    batchId,
		Quota:      quota,
		CouponCode: couponCode,
		CouponType: couponType,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}

// 用户拉新事件
func InviteUserEvent(inviterId, inviteeId, code string, tm int, now time.Time) []byte {
	data := protocol.InviteUserEvent{
		InviterId:  inviterId,
		InviteeId:  inviteeId,
		InviteCode: code,
		Tm:         tm,
		Now:        now,
	}

	bts, _ := util.JsonFast.Marshal(data)
	return bts
}
