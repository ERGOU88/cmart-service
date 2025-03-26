package job

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/mcollection"
	"fmt"
	"time"
)

// 检查交易
func CheckTransfer() {
	ticker := time.NewTicker(time.Second * 5)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rds := dao.NewRedisDao()
			ok, err := rds.SETNX(rdskey.QUERY_TRANSFER_JOB)
			if !ok || err != nil {
				return
			}

			log.Log.Info("transfer_trace: exec begin~")
			rds.EXPIRE(rdskey.QUERY_TRANSFER_JOB, 60)
			if err := queryTransferResult(); err != nil {
				log.Log.Errorf("transfer_trace: query transfer result fail, err:%s", err)
			}
			rds.Del(rdskey.QUERY_TRANSFER_JOB)
		}
	}
}

func queryTransferResult() error {
	session := dao.AppEngine.NewSession()
	defer session.Close()

	cm := mcollection.NewCollectionModel(session)
	list, err := cm.FindUnfinishedCirculation(0, 200)
	if err != nil {
		return err
	}

	if len(list) == 0 {
		return nil
	}

	for _, item := range list {
		mavata := avata.NewAvataModel()
		result, err := mavata.TransferQuery(item.TaskId)
		if err != nil {
			log.Log.Errorf("transfer_trace: transfer query fail, taskId:%s, item:%+v", item.TaskId, item)
			return err
		}

		if result == nil {
			log.Log.Errorf("transfer_trace: transfer query fail, taskId:" + item.TaskId)
			continue
		}

		if result.StatusCode != 200 {
			log.Log.Errorf("transfer_trace: transfer query fail, msg:%+v, item:%+v", result, item)
			continue
		}

		log.Log.Infof("transfer_trace: taskId:%s, result:%+v", item.TaskId, result)

		// 5 流转 6 销毁
		if result.Data.Operation != 5 && result.Data.Operation != 6 {
			log.Log.Errorf("transfer_trace: invalid op type:%s, result:%+v", result.Data.Type, result)
			continue
		}

		if result.Data.Status != 1 {
			log.Log.Errorf("transfer_trace: transfer not success, result:%+v", result)
			continue
		}

		cols := "transfer_hash"
		condition := fmt.Sprintf("id=%d", item.Id)
		item.TransferHash = result.Data.TxHash
		if _, err := cm.UpdateCirculationInfo(cols, condition, item); err != nil {
			log.Log.Errorf("transfer_trace: update collection circulation info fail, item:%+v, err:%s", item, err)
			continue
		}

		// 销毁
		if result.Data.Operation == 6 {
			cols := "is_delete"
			condition := fmt.Sprintf("id=%d AND owner_id=%s AND is_delete=2", item.CastingId, item.UserId)
			castInfo := &models.NftCollectionCasting{
				// 3 销毁成功
				IsDelete: 3,
			}

			// 更改销毁状态 从销毁中 变更为 销毁成功
			if _, err := cm.UpdateCollectionCastingInfo(cols, condition, castInfo); err != nil {
				log.Log.Errorf("destruction_trace: update collection casting info fail, toUid:%s, castId:%s, err:%s",
					item.UserId, item.CastingId, err)
				continue
			}
		}
	}

	return nil
}
