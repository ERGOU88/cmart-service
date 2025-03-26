package event

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	castingEvent "cmart-service/server/pulsarmq/event"
	"context"
	"errors"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"

	//mq "cmart-service/server/redismq/event"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"time"
)

func CastingEvent() error {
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
		Topic: config.Global.PulsarCastingTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarCastingTopicName,
		// 订阅模式
		Type: pulsar.Shared,
		//NackRedeliveryDelay: 3 * time.Second,
	})
	if err != nil {
		return err
	}
	defer consumer.Close()

	for !closing {
		// 获取消息
		msg, err := consumer.Receive(context.Background())
		if err != nil {
			log.Log.Errorf("casting_trace: consumer receive fail, err:%s", err)
			continue
		}

		log.Log.Infof("Received message msgId: %#v -- content: '%s'\n",
			msg.ID(), string(msg.Payload()))
		// 业务处理
		if err := CastingEventConsumer(msg.Payload()); err != nil {
			log.Log.Errorf("casting_trace: casting event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Errorf("casting_trace: casting event consumer success, err:%s, msg:%s", err, string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("orderAsync_trace: un subcribe fail, err:%s", err)
	}

	return nil
}

func CastingEventConsumer(bts []byte) error {
	event := protocol.CastingEvent{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("casting_trace: proto unmarshal event err:%s", err)
		return err
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		log.Log.Errorf("casting_trace: session begin fail, err:%s", err)
		return err
	}

	cModel := mcollection.NewCollectionModel(session)

	status, err := cModel.GetCancelCollection(event.ItemId)
	if err == nil && status == 1 {
		log.Log.Errorf("casting_trace: cancel cast, itemId:%s, status:%d", event.ItemId, status)
		session.Rollback()
		return nil
	}

	collection, err := cModel.GetCollectionByDb(event.ItemId)
	if err != nil {
		log.Log.Errorf("casting_trace: get collection by itemId fail, itemId:%s, err:%s", event.ItemId, err)
		session.Rollback()
		return err
	}

	if collection == nil {
		log.Log.Errorf("casting_trace: collection not found, collectionId:%d", event.ItemId)
		session.Rollback()
		return nil
	}

	creator, err := cModel.GetCreatorInfo(fmt.Sprint(collection.CreatorId))
	if err != nil {
		session.Rollback()
		return err
	}

	if creator == nil {
		log.Log.Errorf("casting_trace: creator not found, creatorId:%d", collection.CreatorId)
		session.Rollback()
		return errors.New("creator not found")
	}

	orderNum, err := cModel.IncrCollectionOrderNum(collection.ItemId, 1)
	if err != nil {
		log.Log.Errorf("casting_trace: incr collection orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
		session.Rollback()
		return err
	}

	itemNo := genItemNo(collection.ItemId, orderNum, event.TotalStock)
	param := &blockchain.NftTokenParam{
		No:       itemNo,
		Name:     collection.CollectionName,
		Creator:  creator.CreatorName,
		Platform: blockchain.DEVELOP_NAME,
		Detail:   collection.Introduction,
		Image:    collection.CollectionImage,
		Source:   collection.MediaUrl,
		Type:     genType(collection.MediaType),
		SaleTime: collection.SaleTime,
		Extend:   "",
		Price:    collection.CurPrice,
	}

	tokenId := ""
	if config.Global.CanReqBlockChain {
		resp, err := blockchain.BlockChain.Casting(config.Global.BlockChainDevUserHash, blockchain.GenNftToken(param),
			config.Global.BlockChainDevSecret, collection.ItemId, time.Now().Unix())
		if err != nil {
			cModel.IncrCollectionOrderNum(collection.ItemId, -1)
			session.Rollback()
			return err
		}

		if resp.Code != 200 {
			cModel.IncrCollectionOrderNum(collection.ItemId, -1)
			session.Rollback()
			return errors.New("msg:" + resp.Msg)
		}

		tokenId = resp.Data.TokenId
	}

	now := int(time.Now().Unix())
	castingResult := &models.NftCollectionCasting{
		ItemId:    collection.ItemId,
		ItemNo:    itemNo,
		ItemHash:  tokenId,
		OwnerId:   blockchain.DEVELOP_USER_ID,
		OwnerType: consts.OWNER_TYPE_DEV,
		CreateAt:  now,
		OrderNum:  int(orderNum),
		Price:     int64(collection.CurPrice),
	}

	if _, err := cModel.AddCastingRecord(castingResult); err != nil {
		cModel.IncrCollectionOrderNum(collection.ItemId, -1)
		session.Rollback()
		return nil
	}

	log.Log.Infof("casting_trace: success, count:%d", orderNum)
	// 1号藏品留给馆藏
	if orderNum > 1 {
		// 如果序号 > 总发售量 + 1
		if int(orderNum) > event.Stock+1 {
			// 添加到系统预留的藏品集合
			if _, err := cModel.SAddSysCastingOrderNum(collection.ItemId, orderNum); err != nil {
				cModel.IncrCollectionOrderNum(collection.ItemId, -1)
				session.Rollback()
				return err
			}
		} else {
			// 添加到售卖的藏品集合
			if _, err := cModel.SAddCastingOrderNum(collection.ItemId, orderNum); err != nil {
				cModel.IncrCollectionOrderNum(collection.ItemId, -1)
				session.Rollback()
				return err
			}
		}
	}

	//total, err := cModel.GetTotalCastingByItemId(collection.BlindId)
	//if err != nil {
	//	cModel.IncrCollectionOrderNum(collection.BlindId, -1)
	//	session.Rollback()
	//	return err
	//}

	// 铸造已完成
	if int(orderNum) == event.TotalStock {
		// 更新藏品铸造状态
		collection.HasCast = 2
		collection.UpdateAt = now
		str, _ := util.JsonFast.MarshalToString(collection)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("pulsarMq_trace: update collection fail, itemId:%s, err:%s", collection.ItemId, err)
			session.Rollback()
			cModel.IncrCollectionOrderNum(collection.ItemId, -1)
			return err
		}

		cols := "has_cast, update_at"
		affected, err := cModel.UpdateCollection(collection.Id, cols, mp)
		if err != nil {
			log.Log.Errorf("pulsarMq_trace: update collection fail, itemId:%s", collection.ItemId)
			session.Rollback()
			cModel.IncrCollectionOrderNum(collection.ItemId, -1)
			return err
		}

		if affected != 1 {
			session.Rollback()
			cModel.IncrCollectionOrderNum(collection.ItemId, -1)
			return errors.New("update cast status fail")
		}

	}

	session.Commit()
	return nil
}

// 获取藏品唯一编号 藏品itemId + 藏品序号 + 藏品发售总量
func genItemNo(itemId string, itemNo int64, totalStock int) string {
	length := len(fmt.Sprint(totalStock))
	return fmt.Sprintf("%s#%0*d/%d", itemId, length, itemNo, totalStock)
}

// 默认3D
// 数据库 0 3d 1 图片 2 视频 3 音频
// 区块链 藏品类型 1:图片 2:2D 3:3D 4:音频 5:视频 |
func genType(mediaType int) int {
	switch mediaType {
	case 0:
		return 3
	case 1:
		return 1
	case 2:
		return 5
	case 3:
		return 4
	}

	return 3
}

// BlindBoxCastingEvent 盲盒铸造消费队列
func BlindBoxCastingEvent() error {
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
		Topic: config.Global.PulsarBlindBoxTopic,
		// 订阅名称
		SubscriptionName: config.Global.PulsarBlindBoxTopicName,
		// 订阅模式
		Type: pulsar.Shared,
		//NackRedeliveryDelay: 3 * time.Second,
	})
	if err != nil {
		return err
	}
	defer consumer.Close()

	for !closing {
		// 获取消息
		msg, err := consumer.Receive(context.Background())
		if err != nil {
			log.Log.Errorf("blind_box_casting_trace: consumer receive fail, err:%s", err)
			continue
		}

		log.Log.Infof("blind_box_casting_trace Received message msgId: %#v -- content: '%s'\n",
			msg.ID(), string(msg.Payload()))
		// 业务处理
		if err := castingEvent.BlindBoxCastingEventConsumer(msg.Payload()); err != nil {
			log.Log.Errorf("blind_box_casting_trace: casting event consumer fail, err:%s, msg:%s", err, string(msg.Payload()))
			consumer.Nack(msg)
			continue
		}

		log.Log.Errorf("blind_box_casting_trace: casting event consumer success, err:%s, msg:%s", err, string(msg.Payload()))
		// 消费成功，回复ack
		consumer.Ack(msg)
	}

	if err := consumer.Unsubscribe(); err != nil {
		log.Log.Errorf("blind_box_casting_trace orderAsync_trace: un subcribe fail, err:%s", err)
	}

	return nil
}
