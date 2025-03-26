package job

import (
	"fmt"
	"cmart-service/server/dao"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"time"
	"cmart-service/server/global/app/log"
	"cmart-service/server/app/config"
)

// 所有藏品 1号赠送给馆藏
func CollectionTransfer() {
	ticker := time.NewTicker(time.Second * 30)
	defer ticker.Stop()

	for {
		select {
		case <- ticker.C:
			if err := transfer(); err != nil {
				log.Log.Errorf("transfer_trace: give collection to shanghai museum fail,")
			}
		}
	}
}

func transfer() error {
	session := dao.AppEngine.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return err
	}

	cModel := mcollection.NewCollectionModel(session)
	info, err := cModel.GetGiveShMuseumCollection()
	if err != nil {
		log.Log.Errorf("transfer_trace: get shanghai museum collection fail, err:%s", err)
		session.Rollback()
		return err
	}

	if info == nil {
		session.Rollback()
		return nil
	}

	now := int(time.Now().Unix())
	record := &models.NftCirculationRecord{
		UserId:     blockchain.DEVELOP_USER_ID,
		ToUserId:   blockchain.SYSTEM_USER_ID,
		RecordType: int(consts.TYPE_GRANT),
		CreateAt:   now,
		UpdateAt:   now,
		CastingId:  info.Id,
	}

	// 添加转赠记录
	if _, err := cModel.AddTransferRecord(record); err != nil {
		log.Log.Errorf("transfer_trace: add transfer record fail, toUserId:%s, id:%s, err:%s",
			blockchain.SYSTEM_USER_ID, info.Id, err)
		session.Rollback()
		return err
	}

	cols := "owner_id, receive_at, status, owner_type"
	condition := fmt.Sprintf("id=%d AND owner_id=%s", info.Id, blockchain.DEVELOP_USER_ID)
	castInfo := &models.NftCollectionCasting{
		ReceiveAt: now,
		OwnerId: blockchain.SYSTEM_USER_ID,
		Status: consts.IN_USED,
		OwnerType: consts.OWNER_TYPE_OFFICIAL,
	}

	// 更改拥有者
	if _, err := cModel.UpdateCollectionCastingInfo(cols, condition, castInfo); err != nil {
		log.Log.Errorf("transfer_trace: update collection owned fail, toUid:%s, id:%s, err:%s",
			blockchain.SYSTEM_USER_ID, info.Id, err)
		session.Rollback()
		return err
	}

	// 请求区块链进行转赠
	resp, err := blockchain.BlockChain.Transfer(config.Global.BlockChainDevUserHash, config.Global.BlockChainSysUserHash, info.ItemHash,
		config.Global.BlockChainDevSecret, time.Now().Unix())
	if err != nil {
		log.Log.Errorf("transfer_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
			config.Global.BlockChainDevUserHash, config.Global.BlockChainSysUserHash, info.ItemHash, config.Global.BlockChainDevSecret, err)
		session.Rollback()
		return err
	}

	if resp.Code != 200 {
		log.Log.Errorf("transfer_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, "+
			"err:%s, msg:%s", config.Global.BlockChainDevUserHash, config.Global.BlockChainSysUserHash, info.ItemHash, config.Global.BlockChainDevSecret, err, resp.Msg)
		session.Rollback()
		return err
	}

	log.Log.Infof("transfer_trace: itemHash:%s, id:%d, give to shanghai museum success", info.ItemHash, info.Id)
	session.Commit()

	return nil
}
