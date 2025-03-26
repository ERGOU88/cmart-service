package job

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"time"
)

// load待销毁的藏品 执行销毁逻辑 is_delete = 1
func CollectionDestruction() {
	ticker := time.NewTicker(time.Second * 1)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:

			rds := dao.NewRedisDao()
			ok, err := rds.SETNX(rdskey.JOB_DESTRUCTION_LOCK)
			if !ok || err != nil {
				return
			}

			rds.EXPIRE(rdskey.JOB_DESTRUCTION_LOCK, 10)
			if err := destruction(); err != nil {
				log.Log.Errorf("destruction_trace: destruction fail, err:%s", err)
			}

			rds.Del(rdskey.JOB_DESTRUCTION_LOCK)
		}
	}
}

func destruction() error {
	session := dao.AppEngine.NewSession()
	defer session.Close()

	if err := session.Begin(); err != nil {
		return err
	}

	cm := mcollection.NewCollectionModel(session)
	list, err := cm.FindUnDestructionCollection(0, 1)
	if err != nil {
		session.Rollback()
		return err
	}

	if len(list) == 0 {
		session.Rollback()
		return nil
	}

	um := muser.NewUserModel(session)

	userHash := ""
	for _, item := range list {
		if item.OwnerId != blockchain.DEVELOP_USER_ID {
			log.Log.Infof("destruction_trace: userId:%s", item.OwnerId)
			user := um.FindUserByUserid(item.OwnerId)
			if user == nil {
				session.Rollback()
				return errors.New("user not found")
			}

			userHash = user.UserHash
		} else {
			userHash = config.Global.BlockChainDevUserHash
		}

		opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 6))
		now := int(time.Now().Unix())
		record := &models.NftCirculationRecord{
			UserId: item.OwnerId,
			//ToUserId:   blockchain.SYSTEM_USER_ID,
			RecordType: int(consts.TYPE_DESTRUCTION),
			CreateAt:   now,
			UpdateAt:   now,
			CastingId:  item.Id,
			TaskId:     opId,
		}

		// 添加转赠/销毁记录
		if _, err := cm.AddTransferRecord(record); err != nil {
			log.Log.Errorf("destruction_trace: add destruction record fail, toUserId:%s, id:%s, err:%s",
				blockchain.SYSTEM_USER_ID, item.Id, err)
			session.Rollback()
			return err
		}

		cols := "is_delete"
		condition := fmt.Sprintf("id=%d AND owner_id=%s AND is_delete=1", item.Id, item.OwnerId)
		castInfo := &models.NftCollectionCasting{
			// 2 销毁中
			IsDelete: 2,
		}

		mavata := avata.NewAvataModel()
		result, err := mavata.NftDelete(config.Global.BlockChainClassId, userHash, item.ItemHash, opId)
		if err != nil {
			log.Log.Errorf("destruction_trace: nft delete fail, opId:%s, item:%+v", opId, item)
			session.Rollback()
			return err
		}

		if result == nil {
			log.Log.Errorf("destruction_trace: nft delete fail, opId:%s, item:%+v", opId, item)
			session.Rollback()
			return err
		}

		if result.StatusCode != 200 {
			log.Log.Errorf("destruction_trace: nft delete fail, msg:%+v, opId:%s, item:%+v", result, opId, item)
			if result.StatusCode != 404 {
				session.Rollback()
				return err
			}

			castInfo.IsDelete = 3
		}

		// 更改销毁状态 从待销毁 变更为销毁中
		if _, err := cm.UpdateCollectionCastingInfo(cols, condition, castInfo); err != nil {
			log.Log.Errorf("destruction_trace: update collection owned fail, toUid:%s, id:%s, err:%s",
				blockchain.SYSTEM_USER_ID, item.Id, err)
			session.Rollback()
			return err
		}

		log.Log.Infof("destruction_trace: nft delete success, cast_id:%d, item:%+v", item.Id, item)
	}

	session.Commit()

	return nil
}
