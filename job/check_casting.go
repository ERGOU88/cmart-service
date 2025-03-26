package job

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/mcollection"
	"fmt"
	"time"
)

// 检测藏品铸造结果
func CheckCasting() {
	ticker := time.NewTicker(time.Second * 2)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rds := dao.NewRedisDao()
			ok, err := rds.SETNX(rdskey.CHECK_CAST_JOB_EXEC)
			if !ok || err != nil {
				return
			}

			log.Log.Info("cast_trace:  exec begin~")
			rds.EXPIRE(rdskey.CHECK_CAST_JOB_EXEC, 60)
			if err := queryCastingResult(); err != nil {
				log.Log.Errorf("cast_trace: query casting result fail, err:%s", err)
			}
			rds.Del(rdskey.CHECK_CAST_JOB_EXEC)

		}
	}
}

func queryCastingResult() error {
	session := dao.AppEngine.NewSession()
	defer session.Close()

	cm := mcollection.NewCollectionModel(session)
	list, err := cm.FindUnfinishedCollection(0, 100)
	if err != nil {
		return err
	}

	if len(list) == 0 {
		return nil
	}

	for _, item := range list {
		if item == nil {
			continue
		}

		if item.TaskId == "" {
			continue
		}

		mavata := avata.NewAvataModel()
		result, err := mavata.TransferQuery(item.TaskId)
		if err != nil {
			return err
		}

		if result == nil {
			log.Log.Errorf("cast_trace: transfer query fail, taskId:" + item.TaskId)
			continue
		}

		if result.StatusCode != 200 {
			log.Log.Error("cast_trace: transfer query fail, msg:" + result.Status)
			continue
		}

		log.Log.Infof("cast_trace: result:%+v", result)

		if result.Data.Operation != 3 {
			log.Log.Errorf("cast_trace: invalid op type:%s, result:%+v", result.Data.Type, result)
			continue
		}

		if result.Data.Status != 1 {
			log.Log.Errorf("cast_trace: cast not success, result:%+v", result)
			continue
		}

		cols := "item_hash,tx_hash"
		condition := fmt.Sprintf("id=%d", item.Id)
		item.TxHash = result.Data.TxHash
		item.ItemHash = fmt.Sprint(result.Data.Nft.Id)
		//item.ReceiveAt = result.Data.Timestamp
		if _, err := cm.UpdateCollectionCastingInfo(cols, condition, item); err != nil {
			log.Log.Errorf("cast_trace: update collection casting info fail, item:%+v, err:%s", item, err)
			continue
		}

		if _, err := cm.IncrCastNum(item.ItemId); err != nil {
			log.Log.Errorf("cast_trace: incr cast num fail, itemId:%s, err:%s", item.ItemId, err)
		}

	}

	return nil
}
