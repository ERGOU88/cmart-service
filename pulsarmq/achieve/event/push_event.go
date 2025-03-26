package event

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/models/mblindbox"

	//"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/sms"
	"cmart-service/server/models/umeng"
	"cmart-service/server/pulsarmq/protocol"
	redisMq "cmart-service/server/redismq/event"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"time"
	//cli "cmart-service/server/tools/pulsar"
	"context"
	"github.com/apache/pulsar-client-go/pulsar"
)

func ConnectEventConsumer() error {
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
		Topic: config.Global.PulsarPushTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarPushTopicName,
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
			log.Log.Errorf("push_trace: consumer receive fail, err:%s", err)
			continue
		}

		//log.Log.Infof("Received message msgId: %#v -- content: '%s'\n",
		//	msg.ID(), string(msg.Payload()))
		// 业务处理
		if err := PushEventConsumer(msg.Payload()); err != nil {
			// 消费失败根据业务需要选择回复nack或ReconsumeLater
			//log.Log.Errorf("push_trace: event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Infof("push_trace: push msg success, msg:%s", string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("push_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

// 记录错误次数
func IncrErrCount(msgId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(msgId, 1)
}

// 获取错误次数
func GetErrCount(msgId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt(msgId)
}

func PushEventConsumer(bts []byte) (err error) {
	event := protocol.Event{}
	if err = util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal event err:%s", err)
		return err
	}

	//defer func() {
	//	if err != nil {
	//		IncrErrCount(fmt.Sprint(event.MsgId))
	//	}
	//}()

	if event.ProcessTm > int(time.Now().Unix()) {
		return errors.New("requeue")
	}

	switch event.EventType {
	case consts.EVENT_SYSTEM:
		if err := PushSystemNotify(event); err != nil {
			log.Log.Errorf("notify_trace: push system notify fail, err:%s", err)
		}

	case consts.EVENT_ACTIVITY:

	case consts.EVENT_APPOINTMENT_COLLECTION:
		if err = AppointmentCollectionEvent(event); err != nil {
			return err
		}

		// 预约事件 通知广告系统
		redisMq.PushEventMsg(bts, rdskey.MSG_PUSH_TO_ADVERT_SYS)

	case consts.EVENT_PURCHASED_COLLECTION:
		if err = PurchasedCollectionEvent(event); err != nil {
			return err
		}

		// 购买事件 通知广告系统
		redisMq.PushEventMsg(bts, rdskey.MSG_PUSH_TO_ADVERT_SYS)

	case consts.EVENT_TRANSFER_COLLECTION, consts.EVENT_PARADROP_COLLECTION: //藏品空投和赠送
		if err = TransferCollectionEvent(event); err != nil {
			return err
		}
	case consts.EVENT_TRANSFER_BLINDBOX, consts.EVENT_PARADROP_BLINDBOX: //盲盒空投和赠送
		if err = TransferBlindBoxEvent(event); err != nil {
			return err
		}
	case consts.EVENT_WIN_LOTTERY:
		if err := WinLotteryNotifyEvent(event); err != nil {
			return err
		}

	case consts.EVENT_APPONTMENT_BROADCAST, consts.EVENT_SALE_BROADCAST:
		if err := BroadcastEvent(event); err != nil {
			return err
		}
	case consts.EVEMT_PURCHASE_BLIND_BOX:
		if err = PurchasedBlindBoxEvent(event); err != nil {
			return err
		}
	case consts.EVENT_APPOINTMENT_BLINDBOX:
		if err := AppointmentBlindBoxEvent(event); err != nil {

		}
	case consts.EVENT_APPONTMENT_BROADCAST_BOX, consts.EVENT_SALE_BROADCAST_BOX:
		if err := BroadcastEventByBox(event); err != nil {
			return err
		}

	default:
		log.Log.Errorf("pulsarMq_trace: unsupported event type, eventType:%d", event.EventType)
		return nil
	}

	return nil
}

func PushSystemNotify(event protocol.Event) error {
	info := &protocol.PushSystemNotifyEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()
	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByDb(event.UserId)
	if user == nil {
		log.Log.Errorf("pulsarMq_trace: user not found, userId:%s", event.UserId)
		return nil
	}

	PushNotify(user, "", info.Content, "", info.MsgType, 0)
	return nil
}

// 购买盲盒
func PurchasedBlindBoxEvent(event protocol.Event) error {
	info := &protocol.PurchasedEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	boxModel := mblindbox.NewBlindBoxModel(session)
	box, err := boxModel.GetBlindBoxByBlindId(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if box == nil {
		log.Log.Errorf("pulsarMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("pulsarMq_trace: user not found, userId:%s", event.UserId)
		return nil
	}

	// 短信通知
	//if err, code := SendSms([]string{user.MobileNum}, []string{collection.CollectionName}, consts.COLLECTION_PURCHASED_TYPE); err != nil {
	//	//if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//	//	//return nil
	//	//}
	//	//
	//	//if code == errdef.SMS_CODE_PHONENUM_IN_BLACK {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber in blackList, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//	//	//return nil
	//	//}
	//
	//	if code != errdef.SUCCESS {
	//		log.Log.Errorf("pulsarMq_trace: sendSms fail, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s, code:%s, err:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName, code, err)
	//		//return err
	//	}
	//}

	// 推送通知
	content := fmt.Sprintf(consts.PURCHASED_BLIND_BOX_MSG, box.BlindName)
	PushNotify(user, "", content, "", int32(consts.MSG_TYPE_PURCHASED_BOX_NOTIFY), 0)

	return nil
}

func PurchasedCollectionEvent(event protocol.Event) error {
	//// 大于1小时 不处理
	//count, err := GetErrCount(fmt.Sprint(event.MsgId))
	//if err != nil {
	//	log.Log.Errorf("pulsarMq_trace: get err count fail, err:%s", err)
	//	return err
	//}
	//
	//if count > 3 {
	//	return nil
	//}

	info := &protocol.PurchasedEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByDb(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("pulsarMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByDb(event.UserId)
	if user == nil {
		log.Log.Errorf("pulsarMq_trace: user not found, userId:%s", event.UserId)
		return nil
	}

	// 短信通知
	//if err, code := SendSms([]string{user.MobileNum}, []string{collection.CollectionName}, consts.COLLECTION_PURCHASED_TYPE); err != nil {
	//	//if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//	//	//return nil
	//	//}
	//	//
	//	//if code == errdef.SMS_CODE_PHONENUM_IN_BLACK {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber in blackList, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//	//	//return nil
	//	//}
	//
	//	if code != errdef.SUCCESS {
	//		log.Log.Errorf("pulsarMq_trace: sendSms fail, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s, code:%s, err:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName, code, err)
	//		//return err
	//	}
	//}

	// 推送通知
	content := fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName)
	PushNotify(user, "", content, "", int32(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY), 0)

	return nil
}

func AppointmentBlindBoxEvent(event protocol.Event) error {
	info := &protocol.AppointmentEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	// 如果发售时间 <= 当前时间 藏品已发售
	//if info.SaleTime <= int(time.Now().Unix()) {
	//	return nil
	//}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	cModel := mblindbox.NewBlindBoxModel(session)
	blindbox, err := cModel.GetBlindBoxByDb(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get blindbox by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if blindbox == nil {
		log.Log.Errorf("pulsarMq_trace: blindbox not found, itemId:%s", info.ItemId)
		return nil
	}

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByDb(event.UserId)
	if user == nil {
		log.Log.Errorf("pulsarMq_trace: user not found, userId:%s", event.UserId)
		return nil
	}

	saleTime := time.Unix(int64(blindbox.SaleTime), 0).Format(consts.FORMAT_TM)
	// 短信通知
	//if err, code := SendSms([]string{user.MobileNum}, []string{blindbox.CollectionName, saleTime}, consts.COLLECTION_APPOINTMENT_TYPE); err != nil {
	//	//if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, blindbox.BlindId, blindbox.CollectionName)
	//	//	//return nil
	//	//}
	//	//
	//	//if code == errdef.SMS_CODE_PHONENUM_IN_BLACK {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber in blackList, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, blindbox.BlindId, blindbox.CollectionName)
	//	//	//return nil
	//	//}
	//
	//	if code != errdef.SUCCESS {
	//		log.Log.Errorf("pulsarMq_trace: sendSms fail, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s, code:%s, err:%s",
	//			user.UserId, user.MobileNum, blindbox.BlindId, blindbox.CollectionName, code, err)
	//		//return err
	//	}
	//}

	content := fmt.Sprintf(consts.APPOINTMENT_COLLECTION_MSG, blindbox.BlindName, saleTime)
	// 推送通知
	PushNotify(user, "", content, "", int32(consts.MSG_TYPE_APPOINTMENT_COLLECTION_NOTIFY), 0)

	return nil
}

func AppointmentCollectionEvent(event protocol.Event) error {
	info := &protocol.AppointmentEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	// 如果发售时间 <= 当前时间 藏品已发售
	//if info.SaleTime <= int(time.Now().Unix()) {
	//	return nil
	//}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByDb(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("pulsarMq_trace: collection not found, itemId:%s", info.ItemId)
		return nil
	}

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByDb(event.UserId)
	if user == nil {
		log.Log.Errorf("pulsarMq_trace: user not found, userId:%s", event.UserId)
		return nil
	}

	saleTime := time.Unix(int64(collection.SaleTime), 0).Format(consts.FORMAT_TM)
	// 短信通知
	//if err, code := SendSms([]string{user.MobileNum}, []string{collection.CollectionName, saleTime}, consts.COLLECTION_APPOINTMENT_TYPE); err != nil {
	//	//if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//	//	//return nil
	//	//}
	//	//
	//	//if code == errdef.SMS_CODE_PHONENUM_IN_BLACK {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber in blackList, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//	//	//return nil
	//	//}
	//
	//	if code != errdef.SUCCESS {
	//		log.Log.Errorf("pulsarMq_trace: sendSms fail, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s, code:%s, err:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName, code, err)
	//		//return err
	//	}
	//}

	content := fmt.Sprintf(consts.APPOINTMENT_COLLECTION_MSG, collection.CollectionName, saleTime)
	// 推送通知
	PushNotify(user, "", content, "", int32(consts.MSG_TYPE_APPOINTMENT_COLLECTION_NOTIFY), 0)

	return nil
}

func TransferCollectionEvent(event protocol.Event) error {
	// 大于1小时 不处理
	//count, err := GetErrCount(fmt.Sprint(event.MsgId))
	//if err != nil {
	//	log.Log.Errorf("pulsarMq_trace: get err count fail, event.Data:%s, err:%s", string(event.Data), err)
	//	return err
	//}
	//
	//if count > 3 {
	//	log.Log.Errorf("pulsarMq_trace: err count > 3, event.Data:%s, err:%s", string(event.Data), err)
	//	return nil
	//}

	info := &protocol.TransferEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("pulsarMq_trace: user not found, userId:%s", event.UserId)
		return nil
	}

	if user.AccountType != consts.OWNER_TYPE_USER {
		return nil
	}

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByDb(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("pulsarMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	//sendType := consts.COLLECTION_TRANSFER_TYPE
	//if event.EventType == consts.EVENT_PARADROP_COLLECTION {
	//	sendType = consts.COLLECTION_PARADROP_TYPE
	//}

	//短信通知 todo 不发短信了
	//if err, code := SendSms(user.MobileNum, sendType, []string{info.UserInfo, collection.CollectionName}); err != nil {
	//	if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//		log.Log.Errorf("pulsarMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//		//return nil
	//	}
	//
	//	if code == errdef.SMS_CODE_PHONENUM_IN_BLACK {
	//		log.Log.Errorf("pulsarMq_trace: phoneNumber in blackList, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//		//return nil
	//	}
	//
	//	//if code != errdef.SUCCESS {
	//	//	log.Log.Errorf("pulsarMq_trace: sendSms fail, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s, code:%s, err:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName, code, err)
	//	//	//return err
	//	//}
	//}

	// 推送通知
	content := fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, info.UserInfo, info.ActionName, collection.CollectionName)
	PushNotify(user, "", content, "", int32(info.MsgType), 0)

	return nil
}

// TransferBlindBoxEvent 盲盒推送通知
func TransferBlindBoxEvent(event protocol.Event) error {
	// 大于1小时 不处理
	//count, err := GetErrCount(fmt.Sprint(event.MsgId))
	//if err != nil {
	//	log.Log.Errorf("pulsarMq_trace: get err count fail, event.Data:%s, err:%s", string(event.Data), err)
	//	return err
	//}
	//
	//if count > 3 {
	//	log.Log.Errorf("pulsarMq_trace: err count > 3, event.Data:%s, err:%s", string(event.Data), err)
	//	return nil
	//}

	info := &protocol.TransferEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("pulsarMq_trace: user not found, userId:%s", event.UserId)
		return nil
	}

	if user.AccountType != consts.OWNER_TYPE_USER {
		return nil
	}

	cModel := mblindbox.NewBlindBoxModel(session)
	collection, err := cModel.GetBlindBoxByBlindId(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("pulsarMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	//sendType := consts.COLLECTION_TRANSFER_TYPE
	//if event.EventType == consts.EVENT_PARADROP_COLLECTION {
	//	sendType = consts.COLLECTION_PARADROP_TYPE
	//}

	//短信通知 todo 不发短信了
	//if err, code := SendSms(user.MobileNum, sendType, []string{info.UserInfo, collection.CollectionName}); err != nil {
	//	if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//		log.Log.Errorf("pulsarMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//		//return nil
	//	}
	//
	//	if code == errdef.SMS_CODE_PHONENUM_IN_BLACK {
	//		log.Log.Errorf("pulsarMq_trace: phoneNumber in blackList, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//		//return nil
	//	}
	//
	//	//if code != errdef.SUCCESS {
	//	//	log.Log.Errorf("pulsarMq_trace: sendSms fail, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s, code:%s, err:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName, code, err)
	//	//	//return err
	//	//}
	//}

	// 推送通知
	content := fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, info.UserInfo, info.ActionName, collection.BlindName)
	PushNotify(user, "", content, "", int32(info.MsgType), 0)

	return nil
}

// 中签通知事件
func WinLotteryNotifyEvent(event protocol.Event) error {
	info := &protocol.WinLotteryEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("pulsarMq_trace: user not found, userId:%s", event.UserId)
		return nil
	}

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByDb(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("pulsarMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	saleTime := time.Unix(int64(info.SaleTime), 0).Format(consts.FORMAT_TM)
	//sendType := consts.ADVANCE_PURCHASE_WIN_LOTTERY
	//短信通知
	//if err, code := SendSms([]string{user.MobileNum}, []string{collection.CollectionName, saleTime}, sendType); err != nil {
	//	//if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//	//	//return nil
	//	//}
	//	//
	//	//if code == errdef.SMS_CODE_PHONENUM_IN_BLACK {
	//	//	log.Log.Errorf("pulsarMq_trace: phoneNumber in blackList, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//	//		user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//	//	//return nil
	//	//}
	//
	//	if code != errdef.SUCCESS {
	//		log.Log.Errorf("pulsarMq_trace: sendSms fail, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s, code:%s, err:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName, code, err)
	//		//return err
	//	}
	//}

	content := fmt.Sprintf(consts.ADVANCE_PURCHASE_WIN_LOTTERY_MSG, collection.CollectionName, saleTime)
	nModel := mnotify.NewNotifyModel(session)
	if _, err := nModel.AddMsgNotify(int(time.Now().Unix()), int(consts.MSG_ADVANCE_PURCHASE_WIN_LOTTERY_NOTIFY),
		user.UserId, content, "中签通知"); err != nil {
		log.Log.Errorf("pulsarMq_trace: add win lottery notify fail, err:%s", err)
	}

	// 推送通知
	PushNotify(user, "", content, "", int32(consts.MSG_ADVANCE_PURCHASE_WIN_LOTTERY_NOTIFY), 0)
	return nil
}

func BroadcastEventByBox(event protocol.Event) error {
	info := &protocol.BroadcastMsgEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	bModel := mblindbox.NewBlindBoxModel(session)
	blindbox, err := bModel.GetBlindBoxByDb(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get blindbox by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if blindbox == nil {
		log.Log.Errorf("pulsarMq_trace: blindbox not found, itemId:%s", info.ItemId)
		return errors.New("blindbox not found")
	}

	cModel := mcollection.NewCollectionModel(session)
	// 是否已发送过
	b, err := cModel.HasPushBroadCastMsg(int(event.EventType), info.ItemId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("pulsarMq_trace: has push broadcast msg, info:%+v, err:%s", info, err)
		return err
	}

	// 已发送过
	if b {
		return nil
	}

	nModel := mnotify.NewNotifyModel(session)
	switch event.EventType {
	case consts.EVENT_APPONTMENT_BROADCAST:
		// 开始预约时间 > 当前时间
		if blindbox.BeginAppointmentTm > int(time.Now().Unix()) {
			return errors.New("requeue")
		}

		if _, err := cModel.SAddPushBroadCastMsg(int(event.EventType), info.ItemId); err != nil {
			log.Log.Errorf("pulsarMq_trace: sadd push broadcast msg fail, info:%+v, err:%s", info, err)
			return err
		}

		content := fmt.Sprintf(consts.APPOINTMENT_BROADCAST_MODEL, blindbox.BlindName, time.Unix(int64(blindbox.SaleTime), 0).Format(consts.FORMAT_TM))
		if err := RecordBroadcast(info.Mode, "开始预约啦", content, info.SendUser, info.ItemId, blindbox.BeginAppointmentTm, nModel); err != nil {
			log.Log.Errorf("pulsarMq_trace: record broad cast fail, info:%+v", info)
			cModel.SREMPushBroadCastMsg(int(event.EventType), info.ItemId)
			return err
		}

	case consts.EVENT_SALE_BROADCAST:
		// 发售时间 > 当前时间
		if blindbox.SaleTime > int(time.Now().Unix()) {
			return errors.New("requeue")
		}

		if _, err := cModel.SAddPushBroadCastMsg(int(event.EventType), info.ItemId); err != nil {
			log.Log.Errorf("pulsarMq_trace: sadd push broadcast msg fail, info:%+v, err:%s", info, err)
			return err
		}

		content := fmt.Sprintf(consts.SALE_BROADCAST_MODEL, blindbox.BlindName)
		if err := RecordBroadcast(info.Mode, "火热发售中", content, info.SendUser, info.ItemId, blindbox.SaleTime, nModel); err != nil {
			log.Log.Errorf("pulsarMq_trace: record broad cast fail, info:%+v", info)
			cModel.SREMPushBroadCastMsg(int(event.EventType), info.ItemId)
			return err
		}
	}

	return nil
}

// 广播事件
func BroadcastEvent(event protocol.Event) error {
	info := &protocol.BroadcastMsgEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByDb(info.ItemId)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("pulsarMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	// 是否已发送过
	b, err := cModel.HasPushBroadCastMsg(int(event.EventType), info.ItemId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("pulsarMq_trace: has push broadcast msg, info:%+v, err:%s", info, err)
		return err
	}

	// 已发送过
	if b {
		return nil
	}

	nModel := mnotify.NewNotifyModel(session)
	switch event.EventType {
	case consts.EVENT_APPONTMENT_BROADCAST:
		// 开始预约时间 > 当前时间
		if collection.BeginAppointmentTm > int(time.Now().Unix()) {
			return errors.New("requeue")
		}

		if _, err := cModel.SAddPushBroadCastMsg(int(event.EventType), info.ItemId); err != nil {
			log.Log.Errorf("pulsarMq_trace: sadd push broadcast msg fail, info:%+v, err:%s", info, err)
			return err
		}

		content := fmt.Sprintf(consts.APPOINTMENT_BROADCAST_MODEL, collection.CollectionName, time.Unix(int64(collection.SaleTime), 0).Format(consts.FORMAT_TM))
		if err := RecordBroadcast(info.Mode, "开始预约啦", content, info.SendUser, info.ItemId, collection.BeginAppointmentTm, nModel); err != nil {
			log.Log.Errorf("pulsarMq_trace: record broad cast fail, info:%+v", info)
			cModel.SREMPushBroadCastMsg(int(event.EventType), info.ItemId)
			return err
		}

	case consts.EVENT_SALE_BROADCAST:
		// 发售时间 > 当前时间
		if collection.SaleTime > int(time.Now().Unix()) {
			return errors.New("requeue")
		}

		if _, err := cModel.SAddPushBroadCastMsg(int(event.EventType), info.ItemId); err != nil {
			log.Log.Errorf("pulsarMq_trace: sadd push broadcast msg fail, info:%+v, err:%s", info, err)
			return err
		}

		content := fmt.Sprintf(consts.SALE_BROADCAST_MODEL, collection.CollectionName)
		if err := RecordBroadcast(info.Mode, "火热发售中", content, info.SendUser, info.ItemId, collection.SaleTime, nModel); err != nil {
			log.Log.Errorf("pulsarMq_trace: record broad cast fail, info:%+v", info)
			cModel.SREMPushBroadCastMsg(int(event.EventType), info.ItemId)
			return err
		}
	}

	return nil
}

// 记录广播消息
func RecordBroadcast(mode, topic, content, sendId, itemId string, sendTm int, nModel *mnotify.NotifyModel) error {
	umodel := umeng.New()
	// android端广播推送
	taskId, err := umodel.PushBroadcastNotifyByAndroid(mode, topic, content, nil, nil)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: push android broadcast notify err:%s", err)
		return err
	}

	notify := new(models.SystemMessage)
	notify.SendType = 0
	notify.Status = 0
	notify.SendTime = sendTm
	notify.ReceiveId = ""
	notify.SystemContent = content
	notify.SystemTopic = topic
	notify.SendDefault = 1
	notify.SendId = sendId
	notify.CreateAt = sendTm
	notify.AndroidTaskId = taskId
	notify.SendStatus = 0
	notify.JumpType = 2
	notify.JumpParam = itemId

	// ios端广播推送
	taskId, err = umodel.PushBroadcastNotifyByIos(mode, topic, content, nil, nil)
	if err != nil {
		log.Log.Errorf("pulsarMq_trace: push ios broadcast notify err:%s", err)
	}
	notify.IosTaskId = taskId

	affected, err := nModel.AddSystemNotify(notify)
	if affected != 1 || err != nil {
		log.Log.Errorf("pulsarMq_trace: add system notify err:%s", err)
		return errors.New("add system notify fail")
	}

	return nil
}

// 推送通知
func PushNotify(user *models.User, title, content, cover string, msgType int32, unreadNum int64) {
	extra := make(map[string]interface{}, 0)
	extra["unread_num"] = unreadNum
	title = "Animeta"
	// android推送
	if user.DeviceType == int(consts.ANDROID_PLATFORM) && user.DeviceToken != "" {
		client := umeng.New()
		if err := client.PushUnicastNotify(msgType, umeng.ANDROID, config.Global.Mode, user.DeviceToken, title, content, cover, extra, nil); err != nil {
			log.Log.Errorf("pulsarMq_trace: push notify by user err:%s", err)
		}
	}

	// iOS推送
	if user.DeviceType == int(consts.IOS_PLATFORM) && user.DeviceToken != "" {
		client := umeng.New()
		if err := client.PushUnicastNotify(msgType, umeng.IOS, config.Global.Mode, user.DeviceToken, title, content, cover, extra, nil); err != nil {
			log.Log.Errorf("pulsarMq_trace: push notify by user err:%s", err)
		}
	}
}

// 发送短信通知
func SendSms(mobileNum, sendType string, params []string) (error, int) {
	smsModel := sms.NewSmsModel()
	return smsModel.Send(mobileNum, sendType, params)
}

//func SendSms(mobileNum, params []string, sendType string) (error, int) {
//	smsModel := sms.NewSmsModel()
//	return smsModel.SendSms(mobileNum, params, sendType)
//}
