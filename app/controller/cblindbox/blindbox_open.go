package cblindbox

import (
	"cmart-service/server/app/config"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mblindbox"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"strconv"
	"time"
)

func (svc *BlindBoxModule) GenTimesByOpType(opType string) int64 {
	switch opType {
	case "1":
		return 1
	case "2":
		return 5
	}

	return 0
}

// 用户是否预约 1 已预约 0 未预约
func (svc *BlindBoxModule) HasAppointment(userId, blindId string) int {
	// 查询是否已预约
	appointment, err := svc.collection.GetUserAppointmentInfo(userId, blindId)
	if err != nil {
		log.Log.Errorf("collection_trace: get user appointment info fail, err:%s", err)
	}

	if appointment != nil {
		return 1
	}

	return 0
}

func (svc *BlindBoxModule) GetBlindBoxSaleDetail(userId, blindId string) (int, *mblindbox.BlindBoxInfo) {
	box, err := svc.blind.GetBlindBoxByBlindId(blindId)
	if err != nil {
		log.Log.Errorf("box_trace: get blind box by id fail, blindId:%s, err:%s", blindId, err)
		return errdef.BLINDBOX_DETAIL_FAIL, nil
	}

	if box == nil {
		log.Log.Errorf("box_trace: blind box not exists, blindId:%s", blindId)
		return errdef.BLINDBOX_NOT_EXISTS, nil
	}

	// 0 下架 默认下架
	if box.Status == 0 {
		return errdef.BLINDBOX_NOT_SOLD, nil
	}

	info := svc.BlindBoxInfoResp(box)
	info.MediaUrl = box.MediaUrl
	info.Appm = svc.HasAppointment(userId, blindId)

	return errdef.SUCCESS, info
}

// method 1 h5 2 android 3 ios
func (svc *BlindBoxModule) BlindBoxAppointment(userId, method, blindId string) int {
	if user := svc.user.FindUserByUserid(userId); user == nil {
		return errdef.USER_NOT_EXISTS
	}

	blindbox, err := svc.blind.GetBlindBoxByBlindId(blindId)
	if err != nil {
		log.Log.Errorf("box_trace: get blindbox info fail, blindId:%s, err:%s", blindId, err)
		return errdef.BLINDBOX_INFO_FAIL
	}

	if blindbox == nil {
		log.Log.Errorf("box_trace: blindbox not exists, blindId:%s", blindId)
		return errdef.COLLECTION_NOT_EXISTS
	}

	now := int(time.Now().Unix())
	// 发售时间 <= 当前时间 藏品已开售
	if blindbox.SaleTime <= now {
		log.Log.Errorf("box_trace: saleTime:%d, now:%d", blindbox.SaleTime, time.Now().Unix())
		return errdef.COLLECTION_ALREADY_SALE
	}

	// 开始预约时间 >= 当前时间 表示预约尚未开始
	if blindbox.BeginAppointmentTm >= now {
		return errdef.COLLECTION_APPOINTMENT_NOT_BEGIN
	}

	// 结束预约时间 < 当前时间  表示预约已结束
	if blindbox.EndAppointmentTm < now {
		return errdef.COLLECTION_APPOINTMENT_ALREADY_END
	}

	apInfo, err := svc.collection.GetUserAppointmentInfo(userId, blindId)
	if err != nil {
		log.Log.Errorf("box_trace: get user appointment info fail,blindId:%s, userId:%s, err:%s", blindId, userId, err)
		return errdef.COLLECTION_GET_APPOINTMENT_FAIL
	}

	if apInfo != nil {
		log.Log.Errorf("box_trace: user already appointment, userId:%s, blindId:%s", userId, blindId)
		return errdef.COLLECTION_ALREADY_APPOINTMENT
	}

	platform, _ := strconv.Atoi(method)
	info := &models.NftUserAppointmentRecord{}
	info.UserId = userId
	info.ItemId = blindId
	info.Platform = platform
	info.CreateAt = now
	if _, err := svc.collection.AddUserAppointmentInfo(info); err != nil {
		log.Log.Errorf("collection_trace: appointment info fail,userId:%s, blindId:%s, err:%s", userId, blindId, err)
		return errdef.COLLECTION_APPOINTMENT_FAIL
	}

	saleTime := time.Unix(int64(blindbox.SaleTime), 0).Format(consts.FORMAT_TM)
	// 系统通知
	content := fmt.Sprintf(consts.APPOINTMENT_COLLECTION_MSG, blindbox.BlindName, saleTime)
	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_APPOINTMENT_COLLECTION_NOTIFY), userId, content, "预约盲盒"); err != nil {
		log.Log.Errorf("collection_trace: add appointment notify fail, err:%s", err)
		return errdef.COLLECTION_APPOINTMENT_FAIL
	}

	processTm := 0
	remain := blindbox.SaleTime - now
	if remain >= config.Global.AppointmentPushDuration {
		processTm = blindbox.SaleTime - config.Global.AppointmentPushDuration
	}

	if remain < config.Global.AppointmentPushDuration {
		processTm = now
	}

	// 预约事件
	//redisMq.PushEventMsg(redisMq.NewEvent(userId, redisMq.AppointmentEventInfo(blindId, blindbox.SaleTime),
	//consts.EVENT_APPOINTMENT_COLLECTION, processTm))
	if err := mq.PushEventMsg(mq.NewEvent(userId, mq.AppointmentEventInfo(blindId, blindbox.SaleTime),
		consts.EVENT_APPOINTMENT_BLINDBOX, processTm), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("box_trace: push appointment event fail, blindId:%s, userId:%s, err:%s", blindId, userId, err)
	}

	if _, err := svc.collection.SAddAppointmentUserByRds(userId, blindId); err != nil {
		log.Log.Errorf("box_trace: record appointment user by rds fail, userId:%s, blindId:%s, err:%s", userId, blindId, err)
	}

	return errdef.SUCCESS
}

func (svc *BlindBoxModule) BlindBoxInfoResp(item *models.NftBlind) *mblindbox.BlindBoxInfo {
	info := &mblindbox.BlindBoxInfo{
		BlindBoxName:       item.BlindName,
		BlindId:            item.BlindId,
		BlindBoxImage:      item.BlindImage,
		BlindBoxDetail:     item.BlindDetail,
		CurPrice:           fmt.Sprintf("%.2f", float64(item.CurPrice)/100),
		SaleTime:           item.SaleTime,
		SaleDate:           time.Unix(int64(item.SaleTime), 0).Format(consts.FORMAT_DATE),
		DynamicImg:         item.DynamicImg,
		SellingPoint:       item.SellingPoint,
		BeginAppointmentTm: item.BeginAppointmentTm,
		EndAppointmentTm:   item.EndAppointmentTm,

		//HasActivity:        item.HasActivity,
		//AdvancePurchaseTm:  item.AdvancePurchaseTm,
		//ActivityId:         item.ActivityId,
		IapProductId: item.IapProductId,
		//Release:            item.SaleTime,
		//BlindBoxType:  item.BlindType,
	}

	switch item.MediaType {
	case 0:
		info.MediaType = "3D"
	case 1:
		info.MediaType = "2D"
	case 2:
		info.MediaType = "VIDEO"
	case 3:
		info.MediaType = "AUDIO"
	}

	tag, err := svc.blind.GetTagInfo(fmt.Sprint(item.TagId))
	if err != nil {
		log.Log.Errorf("box_trace: get tag info fail, err:%s", err)
	}

	if tag != nil {
		info.Tag = tag.TagName
	}

	creator, err := svc.blind.GetCreatorInfo(fmt.Sprint(item.CreatorId))
	if err != nil {
		log.Log.Errorf("box_trace: get creator info fail, err:%s", err)
	}

	if creator != nil {
		info.CreatorName = creator.CreatorName
		info.CreatorAvatar = creator.CreatorAvatar
	}

	now := int(time.Now().Unix())
	info.RemainDuration = svc.GetSaleRemainTm(now, item.SaleTime)
	info.AppointmentRemain = svc.GetAppointmentRemainTm(now, item.BeginAppointmentTm)
	//collection.EndAssistRemain = svc.GetEndAssistRemainTm(now, item.HasActivity, item.EndAppointmentTm)
	//info.AdvancePurchaseRemain = svc.GetAdvancePurchaseRemainTm(now, item.HasActivity, item.AdvancePurchaseTm)
	info.BlindBoxStatus = svc.GetBlindBoxStatus(item.BeginAppointmentTm, item.EndAppointmentTm, item.SaleTime,
		now, item.AdvancePurchaseTm, item.HasActivity)
	svc.GetBlindBoxSalesInfo(info)

	return info
}

// 获取1级市场盲盒发售列表
func (svc *BlindBoxModule) GetBlindBoxSaleList(page, size int) (int, []*mblindbox.BlindBoxInfo) {
	offset := (page - 1) * size
	//user := svc.user.FindUserByUserid(userId)
	//if user == nil {
	//	log.Log.Errorf("box_trace: user not found, userId:%s", userId)
	//	return errdef.USER_NOT_EXISTS, nil
	//}

	list, err := svc.blind.GetBlindBoxSaleList(offset, size)
	if err != nil {
		log.Log.Errorf("box_trace: get bliond box sale list fail, err:%s", err)
		return errdef.ERROR, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mblindbox.BlindBoxInfo{}
	}

	res := make([]*mblindbox.BlindBoxInfo, len(list))
	for index, item := range list {
		res[index] = svc.BlindBoxInfoResp(item)
	}

	return errdef.SUCCESS, res
}

// 获取盲盒销售信息
func (svc *BlindBoxModule) GetBlindBoxSalesInfo(blindbox *mblindbox.BlindBoxInfo) {
	stockInfo, err := svc.blind.GetBlindBoxStockInfo(blindbox.BlindId)
	if err != nil {
		log.Log.Errorf("box_trace: get stock info fail, itemId:%d, err:%s", blindbox.BlindId, err)
	}

	if stockInfo != nil {
		//log.Log.Errorf("collection_trace: err:%s", err)
		blindbox.Stock = stockInfo.Stock
		blindbox.Sellable = 1
		// 默认未开售
		// 未开售
		if blindbox.SaleTime < int(time.Now().Unix()) {
			// 已开售
			saleNum, err := svc.collection.GetCollectionSaleNumByRds(blindbox.BlindId)
			if err == nil && saleNum > 0 {
				stock := stockInfo.Stock
				if int(saleNum) >= stock {
					blindbox.BlindBoxStatus = 5
					blindbox.Sellable = 0
				}
			}

		}
	}

	status, err := svc.blind.GetSoldOutStatus(blindbox.BlindId)
	if status == 1 && err == nil {
		blindbox.Sellable = 0
		blindbox.BlindBoxStatus = 5
	}
}

// 获取发售剩余时长
func (svc *BlindBoxModule) GetSaleRemainTm(now, saleTime int) int {
	remainDuration := saleTime - now
	if remainDuration < 0 {
		remainDuration = 0
	}

	return remainDuration
}

// 获取预约剩余时长
func (svc *BlindBoxModule) GetAppointmentRemainTm(now, beginAppointmentTm int) int {
	appointmentRemain := beginAppointmentTm - now
	if appointmentRemain < 0 {
		appointmentRemain = 0
	}

	return appointmentRemain
}

// 获取盲盒状态
func (svc *BlindBoxModule) GetBlindBoxStatus(beginAppointmentTm, endAppointmentTm, saleTime, now, advancePurchaseTm,
	hasActivity int) int {

	var status int
	// 开始预约时间 > 当前时间 表示待预约
	if beginAppointmentTm > now {
		status = 4
	}

	// 开始预约时间 <= 当前时间 && 结束预约时间 > 当前时间 表示在预约时间内
	if beginAppointmentTm <= now && endAppointmentTm > now {
		status = 3
	}

	// 结束预约时间 <= 当前时间 表示已过预约时间 即将开售
	if endAppointmentTm <= now && endAppointmentTm != 0 {
		status = 2
	}

	// 如果开启了抽签购活动
	if hasActivity == 1 {
		// 当前时间 > 结束预约时间 && 当前时间 < 提前购时间 表示 抽签待公布
		if now >= endAppointmentTm && now < advancePurchaseTm {
			status = 6
		}

		// 提前购时间 <= 当前时间 && 当前时间 < 发售时间 抽签结果已公布
		if advancePurchaseTm <= now && now < saleTime {
			status = 7
		}
	}

	// 如果发售时间 <= 当前时间 表示发售中
	if saleTime <= now {
		status = 1
	}

	return status
}

func (svc *BlindBoxModule) GetOpenBlindBoxRecord(userId, blindId string, page, size int) ([]*mblindbox.OpenBoxResult, int, int) {
	offset := (page - 1) * size
	condition := fmt.Sprintf("is_delete=0 AND user_id='%s'", userId)
	if userId == "all" && blindId != "" {
		condition = fmt.Sprintf("is_delete=0 AND blind_id='%s'", blindId)
	}

	list, err := svc.blind.GetOpenBoxRecord(condition, offset, size)
	if err != nil {
		log.Log.Errorf("OpenBox_trace: get OpenBox record fail, err:%s", err)
		return nil, errdef.ERROR, 0
	}

	if len(list) == 0 {
		return []*mblindbox.OpenBoxResult{}, errdef.SUCCESS, 0
	}

	res := make([]*mblindbox.OpenBoxResult, len(list))
	for index, item := range list {
		info := &mblindbox.OpenBoxResult{
			Id:        item.Id,
			UserId:    item.UserId,
			PrizeName: item.PrizeName,
			PrizeType: item.PrizeType,
			PrizeImg:  item.PrizeImg,
			//RelateId: item.RelateId,
			Status:   item.Status,
			CreateAt: item.CreateAt,
			//OpenBoxType: item.OpenBoxType,
			BlindId: item.BlindId,
		}

		user := svc.user.FindUserByUserid(item.UserId)
		if user != nil {
			info.UserAddr = util.HideUserAddr(user.UserHash)
		}

		box, err := svc.blind.GetBlindBoxByBlindId(item.BlindId)
		if box != nil && err == nil {
			info.BlindBoxName = box.BlindName
		}

		if info.PrizeName == "" || info.PrizeImg == "" {
			cast, err := svc.collection.GetCastingInfoById(fmt.Sprint(item.EntityId))
			if cast != nil && err == nil {
				collection, err := svc.collection.GetCollectionByItemId(cast.ItemId)
				if collection != nil && err == nil {
					info.PrizeName = collection.CollectionName
					info.PrizeImg = collection.CollectionImage
				}
			}
		}

		res[index] = info
	}

	total, err := svc.blind.GetTotalByCondition(condition)
	if err != nil {
		log.Log.Errorf("OpenBox_trace: get OpenBox total fail, err:%s", err)
	}

	return res, errdef.SUCCESS, int(total)
}

// 保底开盒
func (svc *BlindBoxModule) UserOpenBoxByMinGuarantee(userId, oid, opType string) (int, *mblindbox.UserOpenBoxDetail) {
	//if OpenBoxType == "0" {
	//	status, err := svc.blind.GetOpenBoxStatus()
	//	if err != nil && err != redis.ErrNil {
	//		log.Log.Errorf("OpenBox_trace: get OpenBox status fail, err:%s", err)
	//		return errdef.OpenBox_STATUS_FAIL, nil, 0
	//	}
	//
	//	if status != "1" && status != "" {
	//		log.Log.Errorf("OpenBox_trace: OpenBox not open, status:%s", status)
	//		return errdef.OpenBox_NOT_OPEN, nil, 0
	//	}
	//}

	b, err := svc.blind.SetOpenBoxLock(userId)
	if !b || err != nil {
		log.Log.Errorf("OpenBox_trace: set OpenBox lock fail, userId:%s, b:%v, err:%s", userId, b, err)
		return errdef.LOTTERY_REPEAT_OP, nil
	}

	if _, err := svc.blind.SetOpenBoxLockExpire(userId); err != nil {
		log.Log.Errorf("OpenBox_trace: set lock expire fail, userId:%s, b:%v, err:%s", userId, b, err)
	}

	defer func() {
		if _, err = svc.blind.DelOpenBoxLock(userId); err != nil {
			log.Log.Errorf("OpenBox_trace: del lock fail,userId:%s, err:%s", userId, err)
		}
	}()

	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("OpenBox_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	casting := new(models.NftBlindCasting)
	exist, err := svc.Engine.Where("id=? and owner_id=? and is_delete=0", oid, userId).Get(casting)
	if err != nil {
		log.Log.Errorf("OpenBox_trace: db.Find dail err:%v, oid:%s, userId:%s", err, oid, userId)
		return errdef.ERROR, nil
	}

	if !exist {
		log.Log.Errorf("OpenBox_trace: record not found fail, err:%s, oid:%s, userId:%s", err, oid, userId)
		return errdef.BLINDBOX_ALREADY_OPEN, nil
	}

	if casting == nil {
		return errdef.ERROR, nil
	}

	blind, err := svc.blind.GetBlindBoxByBlindId(casting.BlindId)
	if err != nil {
		log.Log.Errorf("OpenBox_trace: get blind box by blind id fail, userId:%s, blindId:%s", userId, casting.BlindId)
	}

	now := int(time.Now().Unix())
	if blind.OpenTime > now {
		log.Log.Errorf("OpenBox_trace: blindbox can not open, blindId:%s, oid:%s, userId:%s, openTime:%d", blind.BlindId, casting.Id, userId, blind.OpenTime)
		return errdef.BLINDBOX_CAN_NOT_OPEN, nil
	}

	record, err := svc.blind.GetUserConsignmentRecord(user.UserId, casting.BlindId, casting.OrderNum)
	if err != nil {
		log.Log.Errorf("OpenBox_trace: get user consignment fail, userId:%s, itemId:%s, orderNum:%s, err:%s", user.UserId, casting.BlindId, casting.OrderNum)
	}

	if record != nil {
		log.Log.Errorf("OpenBox_trace: get user consignment fail, userId:%s, itemId:%s, orderNum:%s", user.UserId, casting.BlindId, casting.OrderNum)
		return errdef.BLINDBOX_HAS_CONSIGNMENT, nil
	}

	//times := svc.GenTimesByOpType(opType)
	//if times == 0 {
	//	log.Log.Errorf("OpenBox_trace: invalid opType, userId:%s, opType:%d", userId, opType)
	//	return errdef.OpenBox_INVALID_OP_TYPE, nil, 0
	//}

	prizes, err := svc.blind.GetPrizeConfList(casting.BlindId)
	if err != nil {
		log.Log.Errorf("OpenBox_trace: get prize conf list fail, userId:%s, err:%s", userId, err)
		return errdef.BLINDBOX_OPEN_FAIL, nil
	}

	if len(prizes) == 0 {
		log.Log.Errorf("OpenBox_trace: get prize conf list fail, userId:%s, err:%s", userId, err)
		return errdef.BLINDBOX_OPEN_FAIL, nil
	}

	//now := int(time.Now().Unix())
	//affected, err := svc.blind.UpdateOpenBoxCouponInfo(userId, now, int(times))
	//if affected != times || err != nil {
	//	log.Log.Errorf("OpenBox_trace: update OpenBox coupon info fail,userId:%s, affected:%d, err:%s", userId, affected, err)
	//	return errdef.OpenBox_FAIL, nil, total
	//}

	hasWin, prize, curCode := svc.OpenBoxProcess(prizes)
	log.Log.Infof("OpenBox_trace: userId:%s, hasWin:%v, prize:%+v, curCode:%d", userId, hasWin, prize, curCode)
	result := svc.DistributeRewardsByMinGuarantee(casting, prize, user)
	if result == nil {
		return errdef.BLINDBOX_OPEN_FAIL, nil
	}

	info := &mblindbox.UserOpenBoxDetail{
		UserId:    userId,
		PrizeName: result.PrizeName,
		PrizeImg:  result.PrizeImg,
	}

	cast, err := svc.collection.GetCastingInfoById(fmt.Sprint(result.EntityId))
	if cast != nil && err == nil {
		collection, err := svc.collection.GetCollectionByItemId(cast.ItemId)
		if collection != nil && err == nil {
			info.PrizeName = collection.CollectionName
			info.PrizeImg = collection.CollectionImage

			condition := fmt.Sprintf("level_num=%d AND level_type=0", collection.LevelNum)
			level, err := svc.conf.GetNftLevel(condition)
			if err != nil {
				log.Log.Errorf("OpenBox_trace: get nft level fail, itemId:%s, err:%s", collection.ItemId, err)
			}

			if level != nil {
				info.LevelInfo = &mblindbox.LevelInfo{
					LevelNum:  level.LevelNum,
					LevelName: level.LevelName,
					IconUrl:   level.IconUrl,
				}
			}

		}
	}

	//affected, err := svc.blind.UpdateOpenBoxCouponInfo(userId, int(couponType), now, int(times))
	//if affected != times || err != nil {
	//	log.Log.Errorf("OpenBox_trace: update OpenBox coupon info fail,userId:%s, affected:%d, err:%s", userId, affected, err)
	//}

	return errdef.SUCCESS, info
}

func (svc *BlindBoxModule) DestructionBlindBox(now int, item *models.NftBlindCasting) error {
	record := &models.NftBlindCirculationRecord{
		UserId:     item.OwnerId,
		ToUserId:   item.OwnerId,
		RecordType: int(consts.TYPE_DESTRUCTION),
		CreateAt:   now,
		UpdateAt:   now,
		CastingId:  item.Id,
		BlindId:    item.BlindId,
		//TaskId:     opId,
	}

	// 添加销毁记录
	if _, err := svc.blind.AddTransferRecord(record); err != nil {
		log.Log.Errorf("OpenBox_trace: add destruction record fail, toUserId:%s, id:%s, err:%s",
			blockchain.SYSTEM_USER_ID, item.Id, err)
		return err
	}

	cols := "is_delete,is_open"
	condition := fmt.Sprintf("id=%d AND owner_id=%s AND is_delete=0", item.Id, item.OwnerId)
	castInfo := &models.NftBlindCasting{
		// 4 已销毁
		IsDelete: 4,
		IsOpen:   1,
	}

	// 更改销毁状态 从待销毁 变更为销毁中
	affected, err := svc.blind.UpdateBlindBoxCastingInfo(cols, condition, castInfo)
	if err != nil {
		log.Log.Errorf("OpenBox_trace: update collection owned fail, toUid:%s, id:%s, err:%s", item.OwnerId, item.Id, err)
		return err
	}

	if affected != 1 {
		log.Log.Errorf("OpenBox_trace: update collection owned fail, toUid:%s, affected:%d, id:%s, err:%s", item.OwnerId, item.Id, err)
		return errors.New("OpenBox_trace: update collection owned fail")
	}

	return nil
}

// 发放奖励(保底抽奖模式)
func (svc *BlindBoxModule) DistributeRewardsByMinGuarantee(casting *models.NftBlindCasting, prize *models.NftBlindBoxPrize, user *models.User) *models.NftBlindOpenRecord {
	extra, _ := util.JsonFast.MarshalToString(prize)
	now := int(time.Now().Unix())
	result := &models.NftBlindOpenRecord{
		PrizeId:       fmt.Sprint(prize.Id),
		PrizeImg:      prize.PrizeImage,
		UserId:        user.UserId,
		BlindId:       prize.BlindId,
		BlindEntityId: int(casting.Id),
		PrizeName:     prize.PrizeName,
		PrizeType:     prize.PrizeType,
		EntityId:      0,
		Status:        0,
		Extra:         extra,
		CreateAt:      now,
		UpdateAt:      now,
	}

	switch prize.PrizeType {
	// 开出藏品
	case 0:

		// 记录发放数量
		num, err := svc.blind.IncrOpenBoxDistributeNum(prize.Id, 1)
		if err != nil {
			log.Log.Errorf("OpenBox_trace: incr OpenBox distribute num fail, prizeId:%d, err:%s", prize.Id, err)
		}

		if err := svc.Engine.Begin(); err != nil {
			return nil
		}

		now := int(time.Now().Unix())
		if err := svc.DestructionBlindBox(now, casting); err != nil {
			log.Log.Errorf("OpenBox_trace: destruction blind box fail, casting:%+v, prizeId:%d, err:%s", casting, prize.Id, err)
			if num > 0 {
				svc.blind.IncrOpenBoxDistributeNum(prize.Id, -1)
			}

			svc.Engine.Rollback()
			return nil
		}

		if int(num) > prize.Count && prize.Count >= 0 {
			svc.blind.IncrOpenBoxDistributeNum(prize.Id, -1)
			// 作为保底的奖项
			protectPrize, err := svc.blind.GetProtectPrizeConf(prize.BlindId)
			if err != nil {
				log.Log.Errorf("OpenBox_trace: get prize conf by protect fail, casting:%+v, err:%s", casting, err)
			}

			log.Log.Infof("OpenBox_trace: protect prize, protectPrize:%+v, casting:%+v, err:%s", protectPrize, casting, err)

			if protectPrize == nil {
				log.Log.Errorf("OpenBox_trace: get prize conf by protect fail, protectPrize is nil")
				svc.Engine.Rollback()
				return nil
			}

			extra, _ = util.JsonFast.MarshalToString(protectPrize)
			result.PrizeId = fmt.Sprint(protectPrize.Id)
			result.PrizeImg = protectPrize.PrizeImage
			result.UserId = user.UserId
			result.PrizeName = protectPrize.PrizeName
			result.PrizeType = protectPrize.PrizeType
			result.BlindId = protectPrize.BlindId
			result.Status = 0
			result.Extra = extra

			code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, protectPrize.PrizeId, user)
			if code != errdef.SUCCESS && orderNum > 0 {
				svc.SAddCollectionOrderNum(consts.OP_TYPE_PARADROP, protectPrize.PrizeId, int64(orderNum))
			}

			svc.blind.IncrOpenBoxDistributeNum(protectPrize.Id, 1)
			if code == errdef.SUCCESS {
				result.BlindNo = fmt.Sprint(orderNum)
				result.EntityId = int(castingId)
				result.Status = 1
				if _, err := svc.RecordOpenBoxResult(result); err != nil {
					log.Log.Errorf("OpenBox_trace: record OpenBox result fail, userId:%s, result:%+v", user.UserId, result)
				}
				svc.Engine.Commit()
			} else {
				svc.blind.IncrOpenBoxDistributeNum(protectPrize.Id, -1)
				svc.Engine.Rollback()
				return nil
			}
		} else {
			log.Log.Infof("OpenBox_trace: normal prize, casting:%+v, err:%s", casting, err)
			// 发放藏品奖励
			code, orderNum, castingId := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, prize.PrizeId, user)
			if code != errdef.SUCCESS && orderNum > 0 {
				svc.SAddCollectionOrderNum(consts.OP_TYPE_PARADROP, prize.PrizeId, int64(orderNum))
			}

			if code == errdef.SUCCESS {
				result.BlindNo = fmt.Sprint(orderNum)
				result.EntityId = int(castingId)
				result.Status = 1
				if _, err := svc.RecordOpenBoxResult(result); err != nil {
					log.Log.Errorf("OpenBox_trace: record OpenBox result fail, userId:%s, result:%+v", user.UserId, result)
				}

				svc.Engine.Commit()
			} else {
				svc.blind.IncrOpenBoxDistributeNum(prize.Id, -1)
				svc.Engine.Rollback()
				return nil
			}
		}

	default:
		return nil
	}

	return result
}

// opType 操作类型 1 转赠 2 空投
func (svc *BlindBoxModule) SAddCollectionOrderNum(opType int, itemId string, orderNum int64) {
	switch opType {
	case consts.OP_TYPE_TRANSFER:
		// 赠送 返还到系统预留库存
		if _, err := svc.collection.SAddSysCastingOrderNum(itemId, orderNum); err != nil {
			log.Log.Errorf("OpenBox_trace: sadd sys casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

	case consts.OP_TYPE_PARADROP:
		// 空投 返还到销售库存
		num, err := svc.collection.SAddCastingOrderNum(itemId, orderNum)
		if num != 1 || err != nil {
			log.Log.Errorf("OpenBox_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

		if _, err := svc.collection.IncrCollectionSaleNumByRds(itemId, -1); err != nil {
			log.Log.Errorf("OpenBox_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", itemId, orderNum, err)
		}
	}
}

// 转赠/空投 藏品
func (svc *BlindBoxModule) CollectionTransfer(opType int, itemId string, toUser *models.User) (int, int, int64) {
	collection, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("OpenBox_trace:  get collection by itemId:%s", itemId)
		return errdef.COLLECTION_INFO_FAIL, 0, 0
	}

	if collection == nil {
		log.Log.Errorf("OpenBox_trace:  collection not found, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS, 0, 0
	}

	if toUser.UserHash == "" {
		log.Log.Errorf("OpenBox_trace:  userHash is empty, userId:%s, userHash:%s,", toUser.UserId, toUser.UserHash)
		return errdef.USER_INVALID_HASH, 0, 0
	}

	var (
		orderNum, transferType, recordType, msgType int
		topic                                       string
	)
	switch opType {
	// 3 合成
	case consts.OP_TYPE_PARADROP:
		// 随机获取一个销售的藏品序号
		orderNum, err = svc.collection.SPopCastingOrderNum(collection.ItemId)
		if err != nil {
			log.Log.Errorf("OpenBox_trace:  spop casting orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
		}

		// todo: 空投取的销售库存 是否应增加销量？
		if _, err := svc.collection.IncrCollectionSaleNumByRds(collection.ItemId, 1); err != nil {
			log.Log.Errorf("OpenBox_trace:  incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", collection.ItemId, orderNum, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

		transferType = 0
		recordType = int(consts.TYPE_PARADROP)
		topic = "开启盲盒"
		msgType = int(consts.MSG_TYPE_SYNTHESIS_COLLECTION_NOTIFY)

	case consts.OP_TYPE_DESTRUCTION:

	default:
		log.Log.Errorf("OpenBox_trace:  invalid opType, opType:%d", opType)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0, 0
	}

	// 获取藏品铸造信息
	detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("OpenBox_trace:  get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("OpenBox_trace:  ownerType not develop, itemId:%s, orderNum:%d, mobileNum:%s, ownerType:%d",
			collection.ItemId, orderNum, toUser.MobileNum, detail.OwnerType)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	now := int(time.Now().Unix())
	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 6))
	items, err := svc.collection.GetNotReqBlockchainItem()
	if err != nil {
		log.Log.Errorf("collection_trace: get not req block chain item fail, err:%s", err)
	}
	if len(items) > 0 {
		for _, val := range items {
			if val == detail.ItemId {
				opId = ""
				break
			}
		}
	}

	record := &models.NftCirculationRecord{
		UserId:       detail.OwnerId,
		ToUserId:     toUser.UserId,
		RecordType:   recordType,
		CreateAt:     now,
		UpdateAt:     now,
		CastingId:    detail.Id,
		OperatorType: transferType,
		TaskId:       opId,
	}

	// 添加转赠/空投 记录
	if _, err := svc.collection.AddTransferRecord(record); err != nil {
		log.Log.Errorf("OpenBox_trace:  add transfer record fail, toUserId:%s, id:%s, err:%s", toUser.UserId, detail.Id, err)
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
	}

	cols := "owner_id, receive_at, status, owner_type"
	condition := fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, blockchain.DEVELOP_USER_ID)
	detail.ReceiveAt = now
	detail.OwnerId = toUser.UserId
	detail.Status = consts.IN_USED
	detail.OwnerType = toUser.AccountType
	// 更改拥有者
	if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
		log.Log.Errorf("OpenBox_trace:  update collection owned fail, toUid:%s, id:%s, err:%s",
			toUser.UserId, detail.Id, err)
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum, 0
	}

	if _, err := svc.notify.AddMsgNotify(now, msgType, toUser.UserId,
		fmt.Sprintf(consts.BLINDBOX_COLLECTION_MSG, collection.CollectionName), topic); err != nil {
		log.Log.Errorf("OpenBox_trace:  add transfer msg fail, userId:%s, itemId:%s, err:%s", toUser.UserId,
			collection.ItemId, err)
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum, 0
	}

	if config.Global.CanReqBlockChain && opId != "" {
		// 请求区块链进行发放
		avataModel := avata.NewAvataModel()
		// 请求区块链进行转赠
		resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
			toUser.UserHash, detail.ItemHash, opId)
		if err != nil {
			log.Log.Errorf("OpenBox_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0

		}

		if resp.StatusCode != 200 {
			log.Log.Errorf("OpenBox_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, "+
				"err:%s, msg:%s", config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err, resp.Status)
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum, 0
		}

	}

	content := fmt.Sprintf("恭喜您 成功开启盲盒~ 获得《%s》～", collection.CollectionName)
	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.PushSystemNotifyEventInfo(content, int32(consts.MSG_TYPE_SYNTHESIS_COLLECTION_NOTIFY)),
		consts.EVENT_SYSTEM, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("OpenBox_trace: push system notify event fail, userId:%s, err:%s", toUser.UserId, err)
	}

	return errdef.SUCCESS, orderNum, detail.Id
}

// 记录中奖结果
func (svc *BlindBoxModule) RecordOpenBoxResult(result *models.NftBlindOpenRecord) (int64, error) {
	return svc.blind.AddOpenBoxResult(result)
}

func (svc *BlindBoxModule) OpenBoxProcess(prizes []*models.NftBlindBoxPrize) (bool, *models.NftBlindBoxPrize, int) {
	code := util.GenerateRandnum(1, 10000)

	var hasWin bool
	var prize *models.NftBlindBoxPrize
	var curCode int

	// 匹配是否中签
	for _, item := range prizes {
		//rateInfo = &rateList[i]
		//rateInfo.CurCode = code
		//rateInfo = rate
		// 满足中奖条件
		if code >= item.MinNum && code <= item.MaxNum {
			hasWin = true
			//// 奖品类型 -1 表示无奖励 未中奖
			if item.PrizeType == -1 {
				hasWin = false
			}

			prize = item
			curCode = code
			break
		}
	}

	return hasWin, prize, curCode
}
