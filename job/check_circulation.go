package job

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/util"
	"fmt"
	"time"
)

// 检查流转
func CheckCirculation() {
	ticker := time.NewTicker(time.Minute * 1)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rds := dao.NewRedisDao()
			ok, err := rds.SETNX(rdskey.JOB_CHECK_CIRCULATION)
			if !ok || err != nil {
				return
			}

			log.Log.Info("check_circulation_trace: exec begin~")
			rds.EXPIRE(rdskey.JOB_CHECK_CIRCULATION, 90)
			if err := checkCirculation(); err != nil {
				log.Log.Errorf("check_circulation_trace: job fail, err:%s", err)
			}
			rds.Del(rdskey.JOB_CHECK_CIRCULATION)
		}
	}
}

const (
	CHECK_CIRCULATION = "select * from nft_circulation_record where transfer_hash='' and task_id != '' and status=0 and record_type !=6 and create_at <= ? order by id asc limit 20"
)

func checkCirculation() error {
	var list []*models.NftCirculationRecord
	tm := time.Now().Unix() - 86400
	if err := dao.AppEngine.Table(&models.NftCirculationRecord{}).SQL(CHECK_CIRCULATION, tm).Find(&list); err != nil {
		return err
	}

	if len(list) == 0 {
		return nil
	}

	for _, item := range list {
		detail := &models.NftCollectionCasting{}
		ok, err := dao.AppEngine.Where("id=?", item.CastingId).Get(detail)
		if !ok || err != nil {
			log.Log.Errorf("check_circulation_trace: get casting info by id fail, id:%d, err:%s", item.CastingId, err)
			continue
		}

		if detail == nil {
			log.Log.Errorf("check_circulation_trace: get casting info by id fail, id:%s, err:%s", item.CastingId, err)
			continue
		}

		opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))
		// 请求区块链进行发放
		avataModel := avata.NewAvataModel()
		hashAddr := ""
		if item.UserId == "666666" {
			hashAddr = config.Global.BlockChainDevUserHash
		} else {
			user := &models.User{}
			ok, err = dao.AppEngine.Where("user_id=?", item.UserId).Get(user)
			if !ok || err != nil {
				log.Log.Errorf("check_circulation_trace: user not found, userId:%s", item.UserId)
				continue
			}

			if user == nil {
				log.Log.Errorf("check_circulation_trace: user not found, userId:%s", item.UserId)
				continue
			}

			hashAddr = user.UserHash
		}

		toUser := &models.User{}
		ok, err = dao.AppEngine.Where("user_id=?", item.ToUserId).Get(toUser)
		if !ok || err != nil {
			log.Log.Errorf("check_circulation_trace: user not found, userId:%s", detail.OwnerId)
			continue
		}

		toUserHash := toUser.UserHash

		log.Log.Infof("check_circulation_trace: nft transfer, item:%+v, opId:%d, itemHash:%s", item, opId, detail.ItemHash)
		// 请求区块链进行转赠
		resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, hashAddr,
			toUserHash, detail.ItemHash, fmt.Sprint(opId))
		if err != nil {
			log.Log.Errorf("check_circulation_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				hashAddr, toUserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
			continue
			//return errdef.ERROR
		}

		if resp.StatusCode != 200 {
			log.Log.Errorf("check_circulation_trace: blockChain transfer fail, record:%+v, msg: %s", item, resp.Status)
			continue
		}

		item.Status = 1
		item.TaskId = fmt.Sprint(opId)
		if _, err := dao.AppEngine.Where("id=?", item.Id).Limit(1, 0).Update(item); err != nil {
			log.Log.Errorf("check_circulation_trace: update circulation record status fail, record:%+v, err: %s", item, err)
			continue
		}
	}

	return nil
}
