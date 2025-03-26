package event

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	producer "cmart-service/server/redismq/event"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/go-sql-driver/mysql"
	"time"
)

func LoopCastingEvent() {
	for !closing {
		log.Log.Infof("loopCastingEvent start")
		rds := dao.NewRedisDao()
		b, err := rds.SETNX(rdskey.COLLECTION_CAST_LOCK)
		if !b || err != nil {
			log.Log.Errorf("casting_trace: other obj get lock")
			time.Sleep(20 * time.Second)
			continue
		}
		rds.EXPIRE(rdskey.COLLECTION_CAST_LOCK, 60)
		rds.Del(rdskey.COLLECTION_CAST_LOCK)

		conn := dao.RedisPool().Get()
		values, err := redis.Values(conn.Do("BRPOP", rdskey.MSG_CASTING_EVENT_KEY, 0))
		conn.Close()
		if err != nil {
			log.Log.Errorf("casting_trace: loopPop event fail, err:%s", err)
			// 防止出现错误时 频繁刷日志
			time.Sleep(time.Second)
			continue
		}

		if len(values) < 2 {
			log.Log.Errorf("casting_trace: invalid values, len:%d, values:%+v", len(values), values)
		}

		bts, ok := values[1].([]byte)
		if !ok {
			log.Log.Errorf("casting_trace: value[1] unSupport type")
			continue
		}

		if err := CastingEventConsumer(bts); err != nil {
			log.Log.Errorf("casting_trace: event consumer fail, err:%s, msg:%s", err, string(bts))
			// 重新投递消息
			time.Sleep(1 * time.Second)
			producer.PushCastingEvent(bts)
		}

	}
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
		return errors.New("collection not found")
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
	//param := &blockchain.NftTokenParam{
	//	No:       itemNo,
	//	Name:     collection.CollectionName,
	//	Creator:  creator.CreatorName,
	//	Platform: blockchain.DEVELOP_NAME,
	//	Detail:   collection.Introduction,
	//	Image:    collection.CollectionImage,
	//	Source:   collection.Display3d,
	//	Type:     genType(collection.MediaType),
	//	SaleTime: collection.SaleTime,
	//	Extend:   "",
	//	Price:    collection.CurPrice,
	//}

	tokenId := ""
	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))
	items, err := cModel.GetNotReqBlockchainItem()
	if err != nil {
		log.Log.Errorf("collection_trace: get not req block chain item fail, err:%s", err)
	}
	if len(items) > 0 {
		for _, val := range items {
			if val == event.ItemId {
				opId = ""
				break
			}
		}
	}
	if config.Global.CanReqBlockChain && opId != "" {
		//resp, err := blockchain.BlockChain.Casting(config.Global.BlockChainDevUserHash, blockchain.GenNftToken(param),
		//	config.Global.BlockChainClassId, collection.BlindId, time.Now().Unix())
		//if err != nil {
		//	cModel.IncrCollectionOrderNum(collection.BlindId, -1)
		//	session.Rollback()
		//	return err
		//}
		//
		//if resp.Code != 0 {
		//	cModel.IncrCollectionOrderNum(collection.BlindId, -1)
		//	session.Rollback()
		//	return errors.New("msg:" + resp.Msg)
		//}
		//
		//tokenId = resp.Data.TokenId
		avataModel := avata.NewAvataModel()
		resp, err := avataModel.NftCreate(config.Global.BlockChainClassId, collection.CollectionName, collection.MediaUrl, opId)
		if err != nil {
			cModel.IncrCollectionOrderNum(collection.ItemId, -1)
			session.Rollback()
			return err
		}

		if resp.StatusCode != 200 {
			cModel.IncrCollectionOrderNum(collection.ItemId, -1)
			session.Rollback()
			log.Log.Errorf("casting_trace: resp:%+v", resp)
			return errors.New("msg:" + resp.Status)
		}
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
		TaskId:    opId,
		Price:     int64(collection.CurPrice),
	}

	if _, err := cModel.AddCastingRecord(castingResult); err != nil {
		session.Rollback()
		var myErr *mysql.MySQLError
		// 是否为mysql错误
		if errors.As(err, &myErr) {
			// 是唯一索引约束错误 则返回true
			if myErr.Number == 1062 {
				log.Log.Errorf("casting_trace: mysql err:%s", err)
				return err
			}
		}

		cModel.IncrCollectionOrderNum(collection.ItemId, -1)
		return err
	}

	log.Log.Infof("casting_trace: success, itemId:%s, count:%d", collection.ItemId, orderNum)
	if event.ReserveSh == 1 {
		// 1号藏品留给馆藏
		//if orderNum > 1 {
		event.Stock = event.Stock + 1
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

	// 如果序号 > 总发售量
	if int(orderNum) > event.Stock {
		// 添加到系统预留的藏品集合
		if _, err := cModel.SAddSysCastingOrderNum(collection.ItemId, orderNum); err != nil {
			cModel.IncrCollectionOrderNum(collection.ItemId, -1)
			session.Rollback()
			return err
		}
	} else {
		// 预留给馆藏的数量为0 || 预留给馆藏数量为1 且 编号 > 1
		if event.ReserveSh == 0 || event.ReserveSh == 1 && orderNum > 1 {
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

	if opId == "" {
		if _, err := cModel.IncrCastNum(collection.ItemId); err != nil {
			log.Log.Errorf("casting_trace: incr cast num fail, itemId:%s, err:%s", collection.ItemId, err)
		}
	}
	return nil
}

// 获取藏品唯一编号 藏品itemId + 藏品序号 + 藏品发售总量
func genItemNo(itemId string, itemNo int64, totalStock int) string {
	length := len(fmt.Sprint(totalStock))
	return fmt.Sprintf("%s#%d/%0*d", itemId, totalStock, length, itemNo)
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
