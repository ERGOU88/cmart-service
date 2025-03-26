package event

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mblind"
	"cmart-service/server/pulsarmq/protocol"
	"cmart-service/server/util"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/go-sql-driver/mysql"
)

// 藏品铸造事件
func PushCastingEvent(msg []byte) error {
	log.Log.Infof("event_trace: 铸造消息, msg:%s", string(msg))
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
	// 使用客户端创建生产者
	producer, err := client.CreateProducer(pulsar.ProducerOptions{
		// topic完整路径，格式为persistent://集群（租户）ID/命名空间/Topic名称
		Topic: config.Global.PulsarCastingTopic,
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
		log.Log.Errorf("event_trace: send casting msg fail, msg:%s, err:%s", string(msg), err)
		return err
	}

	log.Log.Infof("envent_trace: the %s successfully published with the message ID %v", string(pushMsg.Payload), messageID)
	return nil
}

// BlindBoxCastingEventConsumer 盲盒铸造消费队列
func BlindBoxCastingEventConsumer(bts []byte) error {
	event := protocol.Event{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("pulsarMq_trace: proto unmarshal event err:%s", err)
		return err
	}
	castingEvent := protocol.BlindBoxCastingEvent{}
	if err := util.JsonFast.Unmarshal(event.Data, &castingEvent); err != nil {
		log.Log.Errorf("blind_casting_trace: proto unmarshal event err:%s", err)
		return err
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		log.Log.Errorf("blind_casting_trace: session begin fail, err:%s", err)
		return err
	}

	cModel := mblind.NewBlindBoxModel(session)

	status, err := cModel.GetCancelCasting(castingEvent.BlindId)
	if err == nil && status == 1 {
		log.Log.Errorf("blind_casting_trace: cancel cast, itemId:%s, status:%d", castingEvent.BlindId, status)
		session.Rollback()
		return nil
	}

	blind, err := cModel.GetBlindByDb(castingEvent.BlindId)
	if err != nil {
		log.Log.Errorf("blind_casting_trace: get collection by itemId fail, itemId:%s, err:%s", castingEvent.BlindId, err)
		session.Rollback()
		return err
	}

	if blind == nil {
		log.Log.Errorf("blind_casting_trace: collection not found, collectionId:%d", castingEvent.BlindId)
		session.Rollback()
		return errors.New("blind_casting_trace blind not found")
	}

	//creator, err := cModel.GetCreatorInfo(fmt.Sprint(blind.CreatorId))
	//if err != nil {
	//	session.Rollback()
	//	return err
	//}
	//
	//if creator == nil {
	//	log.Log.Errorf("blind_casting_trace: creator not found, creatorId:%d", blind.CreatorId)
	//	session.Rollback()
	//	return errors.New("creator not found")
	//}

	orderNum, err := cModel.IncrCollectionOrderNum(blind.BlindId, 1)
	if err != nil {
		log.Log.Errorf("casting_trace: incr collection orderNum fail, itemId:%s, err:%s", blind.BlindId, err)
		session.Rollback()
		return err
	}

	itemNo := genBlindBoxNo(blind.BlindId, orderNum, castingEvent.TotalStock)
	tokenId := ""
	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))
	now := int(time.Now().Unix())
	castingResult := &models.NftBlindCasting{
		BlindId:   blind.BlindId,
		BlindNo:   itemNo,
		BlindHash: tokenId,
		OwnerId:   blockchain.DEVELOP_USER_ID,
		OwnerType: consts.OWNER_TYPE_DEV,
		CreateAt:  now,
		OrderNum:  int(orderNum),
		TaskId:    opId,
		Price:     int64(blind.CurPrice),
	}

	if _, err := cModel.AddCastingRecord(castingResult); err != nil {
		session.Rollback()
		var myErr *mysql.MySQLError
		// 是否为mysql错误
		if errors.As(err, &myErr) {
			// 是唯一索引约束错误 则返回true
			if myErr.Number == 1062 {
				return nil
			}
		}

		cModel.IncrCollectionOrderNum(blind.BlindId, -1)
		return err
	}

	log.Log.Infof("casting_trace: success, itemId:%s, count:%d", blind.BlindId, orderNum)
	if castingEvent.ReserveSh == 1 {
		// 1号藏品留给馆藏
		//if orderNum > 1 {
		castingEvent.Stock = castingEvent.Stock + 1
		//// 如果序号 > 总发售量 + 1
		//if int(orderNum) > event.Stock+1 {
		//	// 添加到系统预留的藏品集合
		//	if _, err := cModel.SAddSysCastingOrderNum(collection.BlindId, orderNum); err != nil {
		//		cModel.IncrCollectionOrderNum(collection.BlindId, -1)
		//		session.Rollback()
		//		return err
		//	}
		//} else {
		//	// 添加到售卖的藏品集合
		//	if _, err := cModel.SAddCastingOrderNum(collection.BlindId, orderNum); err != nil {
		//		cModel.IncrCollectionOrderNum(collection.BlindId, -1)
		//		session.Rollback()
		//		return err
		//	}
		//}
		//}
	}

	//标记已铸造数量
	//if _, err := cModel.IncrCastNum(blind.BlindId); err != nil {
	//	log.Log.Errorf("cast_trace: incr cast num fail, itemId:%s, err:%s", blind.BlindId, err)
	//}

	// 如果序号 > 总发售量
	if int(orderNum) > castingEvent.Stock {
		// 添加到系统预留的藏品集合
		if _, err := cModel.SAddSysCastingOrderNum(blind.BlindId, orderNum); err != nil {
			cModel.IncrCollectionOrderNum(blind.BlindId, -1)
			session.Rollback()
			return err
		}
	} else {
		// 预留给馆藏的数量为0 || 预留给馆藏数量为1 且 编号 > 1
		if castingEvent.ReserveSh == 0 || castingEvent.ReserveSh == 1 && orderNum > 1 {
			// 添加到售卖的藏品集合
			if _, err := cModel.SAddCastingOrderNum(blind.BlindId, orderNum); err != nil {
				cModel.IncrCollectionOrderNum(blind.BlindId, -1)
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
	if int(orderNum) == castingEvent.TotalStock {
		// 更新藏品铸造状态
		blind.HasCast = 2
		blind.UpdateAt = now
		str, _ := util.JsonFast.MarshalToString(blind)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("pulsarMq_trace: update collection fail, itemId:%s, err:%s", blind.BlindId, err)
			session.Rollback()
			cModel.IncrCollectionOrderNum(blind.BlindId, -1)
			return err
		}

		cols := "has_cast, update_at"
		affected, err := cModel.UpdateBlind(blind.Id, cols, mp)
		if err != nil {
			log.Log.Errorf("pulsarMq_trace: update collection fail, itemId:%s", blind.BlindId)
			session.Rollback()
			cModel.IncrCollectionOrderNum(blind.BlindId, -1)
			return err
		}

		if affected != 1 {
			session.Rollback()
			cModel.IncrCollectionOrderNum(blind.BlindId, -1)
			return errors.New("update cast status fail")
		}

	}
	session.Commit()
	//标记已铸造数量
	if _, err := cModel.IncrCastNum(blind.BlindId); err != nil {
		log.Log.Errorf("cast_trace: incr cast num fail, itemId:%s, err:%s", blind.BlindId, err)
	}

	return nil
}

// 获取盲盒唯一编号 盲盒nlindId + 序号 + 发售总量
func genBlindBoxNo(blindId string, blindNo int64, totalStock int) string {
	length := len(fmt.Sprint(totalStock))
	return fmt.Sprintf("%s#%d/%0*d", blindId, totalStock, length, blindNo)
}
