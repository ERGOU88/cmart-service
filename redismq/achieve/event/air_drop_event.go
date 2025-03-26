package event

import (
	"cmart-service/server/backend/controller/cblindbox"
	"cmart-service/server/backend/controller/collection"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mblind"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/msystemlog"
	"cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strconv"
	"time"
)

func LoopAirDropEvent() {
	for !closing {
		log.Log.Infof("LoopAirDropEvent start")
		conn := dao.RedisPool().Get()
		values, err := redis.Values(conn.Do("BRPOP", rdskey.COLLECTION_AIR_LIST, 0))
		conn.Close()

		if err != nil {
			log.Log.Errorf("air_drop_trace: loopPop event fail, err:%s", err)
			// 防止出现错误时 频繁刷日志
			time.Sleep(time.Second)
			continue
		}

		if len(values) < 2 {
			log.Log.Errorf("air_drop_trace: invalid values, len:%d, values:%+v", len(values), values)
		}

		bts, ok := values[1].([]byte)
		if !ok {
			log.Log.Errorf("air_drop_trace: value[1] unSupport type")
			continue
		}

		log.Log.Infof("air_drop_trace: airDrop msg, bts:%s", string(bts))

		if err := AirDropEventConsumer(bts); err != nil {
			log.Log.Errorf("air_drop_trace: event consumer fail, err:%s, msg:%s", err, string(bts))
		}

	}

}

func AirDropEventConsumer(bts []byte) error {
	event := protocol.AirDropEvent{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("air_drop_trace: proto unmarshal event err:%s", err)
		return err
	}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := collection.New(c)
	defer svc.Engine.Close()

	detail, err := svc.Collection.GetCollectionByItemId(event.ToItemId)
	if err != nil {
		log.Log.Errorf("air_drop_trace: GetBlindBoxByItemId detail item_id:%s , err:%s", event.ItemId, err)
		return err
	}

	code, orderNum := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, event.ToItemId, event.MobileNum)
	rds := dao.NewRedisDao()

	session := dao.AppEngine.NewSession()
	defer session.Close()
	mModel := mcollection.NewCollectionModel(session)
	userId, _ := strconv.Atoi(event.UserId)
	tm := int(time.Now().Unix())

	if code != errdef.SUCCESS {
		log.Log.Errorf("air_drop_trace: airDrop fail, itemId:%s, toitemId:%s,mobileNum:%s, userId:%s,code:%d", event.ItemId, event.ToItemId, event.MobileNum, event.UserId, code)

		info := &models.CollectionSummaryRecord{
			CollectionName:   detail.CollectionName,
			ItemId:           event.ToItemId,
			UserId:           userId,
			OpertionUniqueId: "collection_" + event.ToItemId + "_" + strconv.Itoa(int(event.Xid)),
			Status:           0,
			CreateAt:         tm,
			Type:             1,
			MobileNum:        event.MobileNum,
		}

		mModel.AddSummaryLog(info)
	} else {
		log.Log.Infof("air_drop_trace: airDrop fail, itemId:%s, toitemId:%s, mobileNum:%s, orderNum:%d", event.ItemId, event.ToItemId, event.MobileNum, orderNum)

		info := &models.CollectionSummaryRecord{
			CollectionName:   detail.CollectionName,
			ItemId:           event.ToItemId,
			UserId:           userId,
			OpertionUniqueId: "collection_" + event.ToItemId + "_" + strconv.Itoa(int(event.Xid)),
			Status:           1,
			CreateAt:         tm,
			Type:             1,
			MobileNum:        event.MobileNum,
		}
		mModel.AddSummaryLog(info)
	}

	if code != errdef.SUCCESS && orderNum > 0 {
		svc.SAddCollectionOrderNum(consts.OP_TYPE_PARADROP, event.ToItemId, int64(orderNum))
	}

	totalKey := rdskey.MakeKey(rdskey.COLLECTION_AIR_TOTAL_NUM, event.ToItemId, strconv.Itoa(int(event.Xid)))
	rds.INCRBY(totalKey, 1)
	rdsTotalNum, _ := rds.Get(totalKey)
	totalNum, _ := strconv.Atoi(rdsTotalNum)
	if totalNum == event.TotalNum {
		rds.EXPIRE64(totalKey, int64(24*time.Hour))

		log.Log.Infof("air_drop_trace: airDrop last record:%+v", event)

		key := "collection_" + event.ToItemId + "_" + strconv.Itoa(int(event.Xid))
		summaryList, err := mModel.GetSummaryLogByUniqueId(key)
		if err != nil {
			log.Log.Errorf("air_drop_trace: GetSummaryLogByUniqueId key:%s ,  err:%s", key, err)
			return err
		}

		successNum := 0
		failNum := 0
		for _, val := range summaryList {
			if val.Status == 1 {
				successNum++
			} else {
				failNum++
			}
		}

		content := "空投藏品《" + detail.CollectionName + "》" + strconv.Itoa(len(summaryList)) + "人，成功" + strconv.Itoa(successNum) + "人，失败" + strconv.Itoa(failNum) + "人"
		sysId, _ := strconv.ParseInt(event.SysId, 10, 64)
		tm := int(time.Now().Unix())

		if event.IsNew {
			info := &models.SystemLog{
				Source: 2,
			}

			sModel := msystemlog.NewSystemLogModel(session)
			sModel.UpdateSystemLogByOpertionUniqueId(event.OpertionUniqueId, info)
		}

		info := &models.SystemLog{
			SysId:            sysId,
			SysUser:          event.UserName,
			SysRole:          event.RoleName,
			LogType:          "1",
			LogCont:          content,
			CreateAt:         tm,
			LogText:          "",
			Source:           1,
			OpertionUniqueId: key,
		}

		sModel := msystemlog.NewSystemLogModel(session)
		sModel.AddSystemLog(info)

		rds.Del(rdskey.MakeKey(rdskey.COLLECTION_AIR_DROP_LOCK, event.OpertionUniqueId))
	}

	return nil
}
func LoopBlindAirDropEvent() {
	for !closing {
		log.Log.Infof("LoopBlindAirDropEvent start")
		conn := dao.RedisPool().Get()
		values, err := redis.Values(conn.Do("BRPOP", rdskey.BLINDBOX_AIR_LIST, 0))
		conn.Close()

		if err != nil {
			log.Log.Errorf("blind_air_drop_trace: loopPop event fail, err:%s", err)
			// 防止出现错误时 频繁刷日志
			time.Sleep(time.Second)
			continue
		}

		if len(values) < 2 {
			log.Log.Errorf("blind_air_drop_trace: invalid values, len:%d, values:%+v", len(values), values)
		}

		bts, ok := values[1].([]byte)
		if !ok {
			log.Log.Errorf("blind_air_drop_trace: value[1] unSupport type")
			continue
		}

		log.Log.Infof("blind_air_drop_trace: airDrop msg, bts:%s", string(bts))

		if err := BlindAirDropEventConsumer(bts); err != nil {
			log.Log.Errorf("blind_air_drop_trace: event consumer fail, err:%s, msg:%s", err, string(bts))
		}

	}

}

// BlindAirDropEventConsumer 盲盒组合空投
func BlindAirDropEventConsumer(bts []byte) error {
	event := protocol.BlindAirDropEvent{}
	if err := util.JsonFast.Unmarshal(bts, &event); err != nil {
		log.Log.Errorf("blind_air_drop_trace: proto unmarshal event err:%s", err)
		return err
	}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := cblindbox.New(c)
	defer svc.Engine.Close()

	blind, err := svc.BlindBox.GetBlindByDb(event.ToBlindId)
	if err != nil {
		log.Log.Errorf("blind_air_drop_trace: GetBlindBoxByItemId detail item_id:%s , err:%s", event.BlindId, err)
		return err
	}

	//code, orderNum := svc.BlindTransfer(consts.OP_TYPE_PARADROP, event.ToItemId, event.MobileNum)
	code, orderNum := svc.BlindTransfer(event.MobileNum, blind, &mblind.AirDropRequest{
		OpType:      consts.OP_TYPE_PARADROP,
		BlindId:     blind.BlindId,
		ToMobileNum: []string{event.MobileNum},
	})
	rds := dao.NewRedisDao()

	session := dao.AppEngine.NewSession()
	defer session.Close()
	mModel := mblind.NewBlindBoxModel(session)
	userId, _ := strconv.Atoi(event.UserId)
	tm := int(time.Now().Unix())

	if code != errdef.SUCCESS {
		log.Log.Errorf("blind_air_drop_trace: airDrop fail, itemId:%s, toitemId:%s,mobileNum:%s, userId:%s,code:%d", event.BlindId, event.ToBlindId, event.MobileNum, event.UserId, code)

		info := &models.CollectionSummaryRecord{
			CollectionName:   blind.BlindName,
			ItemId:           event.ToBlindId,
			ItemType:         1,
			UserId:           userId,
			OpertionUniqueId: "blind_" + event.ToBlindId + "_" + strconv.Itoa(int(event.Xid)),
			Status:           0,
			CreateAt:         tm,
			Type:             1,
			MobileNum:        event.MobileNum,
		}

		mModel.AddSummaryLog(info)
	} else {
		log.Log.Infof("blind_air_drop_trace: airDrop fail, itemId:%s, toitemId:%s, mobileNum:%s, orderNum:%d", event.BlindId, event.ToBlindId, event.MobileNum, orderNum)

		info := &models.CollectionSummaryRecord{
			CollectionName:   blind.BlindName,
			ItemId:           event.ToBlindId,
			ItemType:         1,
			UserId:           userId,
			OpertionUniqueId: "collection_" + event.ToBlindId + "_" + strconv.Itoa(int(event.Xid)),
			Status:           1,
			CreateAt:         tm,
			Type:             1,
			MobileNum:        event.MobileNum,
		}
		mModel.AddSummaryLog(info)
	}

	if code != errdef.SUCCESS && orderNum > 0 {
		svc.SAddBlindBoxOrderNum(consts.OP_TYPE_PARADROP, event.ToBlindId, int64(orderNum))
	}

	totalKey := rdskey.MakeKey(rdskey.BLINDBOX_AIR_TOTAL_NUM, event.TotalNum, strconv.Itoa(int(event.Xid)))
	rds.INCRBY(totalKey, 1)
	rdsTotalNum, _ := rds.Get(totalKey)
	totalNum, _ := strconv.Atoi(rdsTotalNum)
	if totalNum == event.TotalNum {
		rds.EXPIRE64(totalKey, int64(24*time.Hour))

		log.Log.Infof("blind_air_drop_trace: airDrop last record:%+v", event)

		key := "collection_" + event.ToBlindId + "_" + strconv.Itoa(int(event.Xid))
		summaryList, err := mModel.GetSummaryLogByUniqueId(key)
		if err != nil {
			log.Log.Errorf("blind_air_drop_trace: GetSummaryLogByUniqueId key:%s ,  err:%s", key, err)
			return err
		}

		successNum := 0
		failNum := 0
		for _, val := range summaryList {
			if val.Status == 1 {
				successNum++
			} else {
				failNum++
			}
		}

		content := "空投盲盒《" + blind.BlindName + "》" + strconv.Itoa(len(summaryList)) + "人，成功" + strconv.Itoa(successNum) + "人，失败" + strconv.Itoa(failNum) + "人"
		sysId, _ := strconv.ParseInt(event.SysId, 10, 64)
		tm := int(time.Now().Unix())

		if event.IsNew {
			info := &models.SystemLog{
				Source: 2,
			}

			sModel := msystemlog.NewSystemLogModel(session)
			sModel.UpdateSystemLogByOpertionUniqueId(event.OpertionUniqueId, info)
		}

		info := &models.SystemLog{
			SysId:            sysId,
			SysUser:          event.UserName,
			SysRole:          event.RoleName,
			LogType:          "1",
			LogCont:          content,
			CreateAt:         tm,
			LogText:          "",
			Source:           1,
			OpertionUniqueId: key,
		}

		sModel := msystemlog.NewSystemLogModel(session)
		sModel.AddSystemLog(info)

		rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_AIR_DROP_LOCK, event.OpertionUniqueId))
	}

	return nil
}
