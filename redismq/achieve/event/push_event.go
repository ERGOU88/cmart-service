package event

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/sms"
	"cmart-service/server/models/umeng"
	producer "cmart-service/server/redismq/event"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"time"
)

func LoopPopStatEvent() {
	for !closing {
		conn := dao.RedisPool().Get()
		values, err := redis.Values(conn.Do("BRPOP", rdskey.MSG_PUSH_EVENT_KEY, 0))
		conn.Close()
		if err != nil {
			log.Log.Errorf("redisMq_trace: loopPop event fail, err:%s", err)
			// 防止出现错误时 频繁刷日志
			time.Sleep(time.Second)
			continue
		}

		if len(values) < 2 {
			log.Log.Errorf("redisMq_trace: invalid values, len:%d, values:%+v", len(values), values)
		}

		bts, ok := values[1].([]byte)
		if !ok {
			log.Log.Errorf("redisMq_trace: value[1] unSupport type")
			continue
		}

		if err := EventConsumer(bts); err != nil {
			log.Log.Errorf("redisMq_trace: event consumer fail, err:%s, msg:%s", err, string(bts))
			// 重新投递消息
			producer.PushEventMsg(bts, rdskey.MSG_PUSH_EVENT_KEY)
		}

	}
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

func EventConsumer(bts []byte) (err error) {
	event := protocol.Event{}
	if err = util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("redisMq_trace: proto unmarshal event err:%s", err)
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

	case consts.EVENT_ACTIVITY:

	case consts.EVENT_APPOINTMENT_COLLECTION:
		if err = AppointmentCollectionEvent(event); err != nil {
			return err
		}

	case consts.EVENT_PURCHASED_COLLECTION:
		if err = PurchasedCollectionEvent(event); err != nil {
			return err
		}

	case consts.EVENT_TRANSFER_COLLECTION:
		if err = TransferCollectionEvent(event); err != nil {
			return err
		}
	}
	return nil
}

func PurchasedCollectionEvent(event protocol.Event) error {
	// 大于1小时 不处理
	count, err := GetErrCount(fmt.Sprint(event.MsgId))
	if err != nil {
		log.Log.Errorf("redisMq_trace: get err count fail, err:%s", err)
		return err
	}

	if count > 3 {
		return nil
	}

	info := &protocol.PurchasedEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("redisMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByItemId(info.ItemId)
	if err != nil {
		log.Log.Errorf("redisMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("redisMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("redisMq_trace: user not found, userId:%s", event.UserId)
		return errors.New("user not found")
	}

	// 短信通知
	//if err, code := SendSms(user.MobileNum, consts.COLLECTION_PURCHASED_TYPE, []string{collection.CollectionName}); err != nil {
	//	if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//		log.Log.Errorf("redisMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//		return nil
	//	}
	//
	//	return err
	//}

	// 推送通知
	content := fmt.Sprintf(consts.PURCHASED_COLLECTION_MSG, collection.CollectionName)
	PushNotify(user, "", content, "", int32(consts.MSG_TYPE_PURCHASED_COLLECTION_NOTIFY), 0)

	return nil
}

func AppointmentCollectionEvent(event protocol.Event) error {
	info := &protocol.AppointmentEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("redisMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	// 如果发售时间 <= 当前时间 藏品已发售
	//if info.SaleTime <= int(time.Now().Unix()) {
	//	return nil
	//}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByItemId(info.ItemId)
	if err != nil {
		log.Log.Errorf("redisMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("redisMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("redisMq_trace: user not found, userId:%s", event.UserId)
		return errors.New("user not found")
	}

	saleTime := time.Unix(int64(collection.SaleTime), 0).Format(consts.FORMAT_TM)
	// 短信通知
	//if err, code := SendSms(user.MobileNum, consts.COLLECTION_APPOINTMENT_TYPE, []string{collection.CollectionName, saleTime}); err != nil {
	//	if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//		log.Log.Errorf("redisMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//		return nil
	//	}
	//
	//	return err
	//}

	content := fmt.Sprintf(consts.APPOINTMENT_COLLECTION_MSG, collection.CollectionName, saleTime)
	// 推送通知
	PushNotify(user, "", content, "", int32(consts.MSG_TYPE_APPOINTMENT_COLLECTION_NOTIFY), 0)

	return nil
}

func TransferCollectionEvent(event protocol.Event) error {
	// 大于1小时 不处理
	count, err := GetErrCount(fmt.Sprint(event.MsgId))
	if err != nil {
		log.Log.Errorf("redisMq_trace: get err count fail, event.Data:%s, err:%s", string(event.Data), err)
		return err
	}

	if count > 3 {
		log.Log.Errorf("redisMq_trace: err count > 3, event.Data:%s, err:%s", string(event.Data), err)
		return nil
	}

	info := &protocol.TransferEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, info); err != nil {
		log.Log.Errorf("redisMq_trace: proto unmarshal data err:%s", err)
		return nil
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()

	uModel := muser.NewUserModel(session)
	user := uModel.FindUserByUserid(event.UserId)
	if user == nil {
		log.Log.Errorf("redisMq_trace: user not found, userId:%s", event.UserId)
		return errors.New("user not found")
	}

	cModel := mcollection.NewCollectionModel(session)
	collection, err := cModel.GetCollectionByItemId(info.ItemId)
	if err != nil {
		log.Log.Errorf("redisMq_trace: get collection by itemId fail, err:%s", err, info.ItemId)
		return err
	}

	if collection == nil {
		log.Log.Errorf("redisMq_trace: collection not found, itemId:%s", info.ItemId)
		return errors.New("collection not found")
	}

	// 短信通知
	//if err, code := SendSms(user.MobileNum, consts.COLLECTION_TRANSFER_TYPE, []string{info.UserHash, collection.CollectionName}); err != nil {
	//	if code == errdef.SMS_CODE_INTERVAL_ERROR {
	//		log.Log.Errorf("redisMq_trace: phoneNumber daily limit, userId:%s, mobileNum:%s, itemId:%s, collectionName:%s",
	//			user.UserId, user.MobileNum, collection.BlindId, collection.CollectionName)
	//		return nil
	//	}
	//
	//	return err
	//}

	// 推送通知
	content := fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, info.UserHash, collection.CollectionName)
	PushNotify(user, "", content, "", int32(consts.MSG_TYPE_GIVE_COLLECTION_NOTIFY), 0)

	return nil
}

// 推送通知
func PushNotify(user *models.User, title, content, cover string, msgType int32, unreadNum int64) {
	extra := make(map[string]interface{}, 0)
	extra["unread_num"] = unreadNum
	//title = "海上博物"
	// android推送
	if user.DeviceType == int(consts.ANDROID_PLATFORM) && user.DeviceToken != "" {
		client := umeng.New()
		if err := client.PushUnicastNotify(msgType, umeng.ANDROID, config.Global.Mode, user.DeviceToken, title, content, cover, extra, nil); err != nil {
			log.Log.Errorf("redisMq_trace: push notify by user err:%s", err)
		}
	}

	// iOS推送
	if user.DeviceType == int(consts.IOS_PLATFORM) && user.DeviceToken != "" {
		client := umeng.New()
		if err := client.PushUnicastNotify(msgType, umeng.IOS, config.Global.Mode, user.DeviceToken, title, content, cover, extra, nil); err != nil {
			log.Log.Errorf("redisMq_trace: push notify by user err:%s", err)
		}
	}
}

// 发送短信通知
func SendSms(mobileNum, sendType string, params []string) (error, int) {
	smsModel := sms.NewSmsModel()
	return smsModel.Send(mobileNum, sendType, params)
}
