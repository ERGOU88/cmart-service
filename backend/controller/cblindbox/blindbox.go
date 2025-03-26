package cblindbox

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/common"
	"cmart-service/server/models/mblind"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/pulsarmq/protocol"
	redisMq "cmart-service/server/redismq/event"
	redisProtocol "cmart-service/server/redismq/protocol"
	"cmart-service/server/util"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
)

type BlindModule struct {
	context  *gin.Context
	Engine   *xorm.Session
	BlindBox *mblind.BlindBoxModel
	user     *muser.UserModel
	notify   *mnotify.NotifyModel
}

func New(c *gin.Context) BlindModule {
	socket := dao.AppEngine.NewSession()

	return BlindModule{
		context:  c,
		Engine:   socket,
		BlindBox: mblind.NewBlindBoxModel(socket),
		user:     muser.NewUserModel(socket),
		notify:   mnotify.NewNotifyModel(socket),
	}
}
func (svc *BlindModule) GetBlindSeries() (int, interface{}) {
	var data []models.NftBlindSeries
	err := svc.Engine.Cols("").Find(&data)
	if err != nil {
		log.Log.Errorf("collection_trace: query  blind Series fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var resp []common.Options
	for _, item := range data {
		resp = append(resp, common.Options{
			Label: item.SeriesName,
			Value: item.Id,
		})
	}
	return errdef.SUCCESS, resp
}
func (svc *BlindModule) GetOpenMedia() (int, interface{}) {
	var data []models.NftCommonMedia
	err := svc.Engine.Where("applicable_scene = 0").Find(&data)
	if err != nil {
		log.Log.Errorf("collection_trace: query  blind media fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var resp []common.Options
	for _, item := range data {
		resp = append(resp, common.Options{
			Label: item.MediaName,
			Value: item.Id,
		})
	}
	return errdef.SUCCESS, resp
}
func (svc *BlindModule) ListBlindBox(req *mblind.ListBlindBox) (code int, res common.ListResponse) {
	var data []models.NftBlind
	db := svc.Engine
	if req.Name != "" {
		db = db.Where("blind_name like ?", fmt.Sprintf("%%%s%%", req.Name))
	}
	countDB := db.Clone()
	total, err := countDB.Count(&models.NftBlind{})
	if err != nil {
		log.Log.Errorf("[blind_trace] query blind count fail, err:%s", err)
		return errdef.ERROR, res
	}
	err = db.Desc("id").Limit(req.Size, (req.Page-1)*req.Size).Find(&data)
	if err != nil {
		log.Log.Errorf("[blind_trace] query blind fail, err:%s", err)
		return errdef.ERROR, res
	}
	var blindIds []string
	var seriesIds []int
	for i := range data {
		blindIds = append(blindIds, data[i].BlindId)
		seriesIds = append(seriesIds, data[i].SeriesId)
	}
	//查询盲盒主题
	// nft_blind_series
	var seriesData []models.NftBlindSeries
	err = svc.Engine.In("id", seriesIds).Find(&seriesData)
	if err != nil {
		log.Log.Errorf("[blind_trace] query nft_blind_series fail, err:%s", err)
		return errdef.ERROR, res
	}
	var seriesMap = make(map[int]string)
	for i := range seriesData {
		seriesMap[seriesData[i].Id] = seriesData[i].SeriesName
	}
	//查询发行数量
	var stockData []models.NftBlindBoxStock
	err = svc.Engine.In("blind_id", blindIds).Find(&stockData)
	if err != nil {
		log.Log.Errorf("[blind_trace] query stock fail, err:%s", err)
		return errdef.ERROR, res
	}
	var stockMap = make(map[string]models.NftBlindBoxStock)
	for i := range stockData {
		stockMap[stockData[i].BlindId] = stockData[i]
	}
	//done 查询空投
	var dropData []mblind.DropCount
	err = svc.Engine.Table(new(models.NftBlindCirculationRecord)).Alias("r").Join("LEFT", "nft_blind_casting AS c", "r.casting_id = c.id").Select("c.blind_id AS blind_id,count(IF(operator_type = 1, 1, null)) AS drop_count").In("c.blind_id", blindIds).Where("r.record_type = 3").Where("r.operator_type = 1").GroupBy("c.blind_id").Find(&dropData)
	if err != nil {
		log.Log.Errorf("[blind_trace] query drop count fail, err:%s", err)
		return errdef.ERROR, res
	}
	var dropMap = make(map[string]int)
	for i := range dropData {
		dropMap[dropData[i].BlindId] = dropData[i].DropCount
	}
	//查询盲盒奖品配置
	var prizeData []mblind.PrizeResponse
	err = svc.Engine.Table(new(models.NftBlindBoxPrize)).Alias("p").Join("LEFT", "nft_collection as c", "p.prize_id = c.item_id").Select("p.blind_id as blind_id,p.rate as rate,p.count as `limit`,c.collection_name as item_name").In("p.blind_id", blindIds).Find(&prizeData)
	if err != nil {
		log.Log.Errorf("[blind_trace] query prize fail, err:%s", err)
		return errdef.ERROR, res
	}
	var prizeMap = make(map[string][]mblind.PrizeResponse)
	for _, blindId := range blindIds {
		var prizes []mblind.PrizeResponse
		for _, prize := range prizeData {
			if blindId == prize.BlindId {
				prizes = append(prizes, prize)
			}
		}
		prizeMap[blindId] = prizes
	}
	//查询盲盒开启数量
	var openCountData []mblind.OpenCount
	err = svc.Engine.Table(new(models.NftBlindCasting)).Select("blind_id,count(IF(is_open=1,1,null)) as open_count").GroupBy("blind_id").Find(&openCountData)
	if err != nil {
		log.Log.Errorf("[blind_trace] query open count fail, err:%s", err)
		return errdef.ERROR, res
	}
	var openCountMap = make(map[string]mblind.OpenCount)
	for i := range openCountData {
		openCountMap[openCountData[i].BlindId] = openCountData[i]
	}
	var list []mblind.ListBlindBoxResponse
	for i := range data {
		var saleNum = 0
		//空投数量 todo
		rdsSaleNum, err := svc.BlindBox.GetBlindBoxSaleNumByRds(data[i].BlindId)
		if err == nil && rdsSaleNum > 0 {
			log.Log.Infof("blindBox_trace:totalSaleNum:%d,ReserveFreeSystemNum:%d", rdsSaleNum, data[i].SaleNum)
			saleNum = int(rdsSaleNum) - dropMap[data[i].BlindId]
			if saleNum <= 0 {
				saleNum = 0
			}
		}
		saleOut, err := svc.BlindBox.GetSoldOutStatus(data[i].BlindId)
		if err != nil {
			log.Log.Errorf("get sale out status fail, err:%v", err)
		}
		list = append(list, mblind.ListBlindBoxResponse{
			ID:            data[i].Id,
			BlindId:       data[i].BlindId,
			BlindName:     data[i].BlindName,
			TotalStock:    stockMap[data[i].BlindId].TotalStock,
			AirDrop:       dropMap[data[i].BlindId],
			SaleNum:       saleNum,
			SaleOut:       saleOut,
			Price:         data[i].CurPrice,
			OpenCount:     openCountMap[data[i].BlindId].OpenCount,
			CoverImage:    data[i].BlindImage,
			Prize:         prizeMap[data[i].BlindId],
			BlindSeries:   seriesMap[data[i].SeriesId],
			Sort:          data[i].Sortorder,
			Status:        data[i].Status,
			CastingStatus: data[i].HasCast,
			LastAction:    data[i].LastAction,
			OpenTime:      data[i].OpenTime,
		})
	}
	return errdef.SUCCESS, common.ListResponse{
		Paginator: common.Paginator{
			Total: total,
			Page:  req.Page,
			Size:  req.Size,
		},
		List: list,
	}
}

func (svc *BlindModule) AddBlindBox(req *mblind.AddRequest, administrator string) int {
	// 开始预约时间 不可大于发售时间
	if req.BeginAppointmentTm != 0 && req.EndAppointmentTm != 0 {
		if req.BeginAppointmentTm >= req.EndAppointmentTm {
			return errdef.COLLECTION_INVALID_END_TM
		}
	}
	if req.BeginAppointmentTm > req.SaleTime || req.EndAppointmentTm > req.SaleTime {
		log.Log.Errorf("blind_trace: invalid appointment time, beginTm > saleTm, beginTm:%d, saleTm:%d",
			req.BeginAppointmentTm, req.SaleTime)
		return errdef.COLLECTION_INVALID_APPOINTMENT_TM
	}
	cModel := mblind.NewBlindBoxModel(svc.Engine)
	num, err := cModel.IncrBlindBoxItemId()
	if err != nil {
		log.Log.Errorf("blind_trace: incr collection itemId fail, err:%s", err)
		//svc.Engine.Rollback()
		return errdef.COLLECTION_ADD_FAIL
	}
	var creator models.NftCreator
	creatorExist, err := svc.Engine.Where("creator_name = 'Animeta'").Get(&creator)
	if err != nil {
		log.Log.Errorf("query default creator fail, err: %v", err)
		return errdef.ERROR
	}
	if !creatorExist {
		return errdef.BLINDBOX_CREATOR_NOTEXIST
	}
	var blind = models.NftBlind{
		BlindId:            fmt.Sprintf("ANB%d", 10000+num),
		BlindName:          req.BlindName,
		BlindImage:         req.CoverImage,
		BackgroundImage:    req.Gif,
		BlindDetail:        req.DetailImage,
		CreatorId:          creator.Id,
		Sortorder:          0,
		MediaType:          1, //默认为图片类型
		CurPrice:           req.Price,
		SaleTime:           req.SaleTime,
		SeriesId:           req.BlindSeries,
		IapProductId:       req.ProductID,
		CreateAt:           int(time.Now().Unix()),
		UpdateAt:           int(time.Now().Unix()),
		BeginAppointmentTm: req.BeginAppointmentTm,
		EndAppointmentTm:   req.EndAppointmentTm,
		LastAction:         administrator,
		OpeningMedia:       req.OpenMedia,
		OpenBackground:     req.OpenBackground,
		OpenTime:           req.OpenTime,
	}
	svc.Engine.Begin()
	_, err = svc.Engine.InsertOne(&blind)
	if err != nil {
		log.Log.Errorf("[cblind_box trace] insert NftBlind fail, err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	var stocks = models.NftBlindBoxStock{
		BlindId:       blind.BlindId,
		Stock:         req.TotalStock,
		MaxBuy:        0,
		MinBuy:        0,
		CreateAt:      int(time.Now().Unix()),
		UpdateAt:      int(time.Now().Unix()),
		PurchasedNum:  0,
		TotalStock:    req.TotalStock,
		ReserveSystem: 0,
		SystemFrozen:  0,
	}
	_, err = svc.Engine.InsertOne(&stocks)
	if err != nil {
		log.Log.Errorf("[cblind_box trace] insert stocks fail, err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	var prize []models.NftBlindBoxPrize
	for _, pr := range req.Prize {
		var collection models.NftCollection
		exist, err := svc.Engine.Where("item_id = ?", pr.ItemId).Cols("collection_name,collection_image").Get(&collection)
		if err != nil {
			log.Log.Errorf("[cblind_box trace] query prize collection fail, err:%v", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
		if !exist {
			svc.Engine.Rollback()
			return errdef.COLLECTION_NOT_EXISTS
		}
		prize = append(prize, models.NftBlindBoxPrize{
			BlindId:      blind.BlindId,
			PrizeType:    pr.PrizeType,
			PrizeId:      pr.ItemId,
			MinNum:       pr.MinNum,
			MaxNum:       pr.MaxNum,
			PrizeName:    collection.CollectionName,
			PrizeImage:   collection.CollectionImage,
			PrizeLevel:   pr.PrizeLevel,
			IsProtect:    pr.IsProtect,
			OpeningImg:   "",
			OpeningTitle: "",
			Count:        pr.Limit,
			Rate:         pr.Rate,
			Status:       0,
			Extend:       "",
			CreateAt:     int(time.Now().Unix()),
			UpdateAt:     int(time.Now().Unix()),
		})
	}
	_, err = svc.Engine.InsertMulti(&prize)
	if err != nil {
		log.Log.Errorf("[cblind_box trace] insert prize fail, err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	err = svc.Engine.Commit()
	if err != nil {
		log.Log.Errorf("[cblind_box trace] commit blind fail, err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增盲盒《%s》", req.BlindName))
	return errdef.SUCCESS
}

func (svc *BlindModule) CastingBlindBox(req *mblind.CommonIdRequest, administrator string) int {

	var blind models.NftBlind
	exist, err := svc.Engine.ID(req.ID).Get(&blind)
	if err != nil {
		log.Log.Errorf("[cblind_box] query blind fail, err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		return errdef.BLINDBOX_NOT_EXIST
	}
	key := rdskey.MakeKey(rdskey.BLINDBOX_CASTING_LOCK, req)
	b, err := svc.SetCastingLock(key)
	if !b || err != nil {
		log.Log.Errorf("collection_trace: other admin casting, itemId:%s, b:%v, err:%s", blind, b, err)
		return errdef.BLINDBOX_OTHER_CASTING
	}

	rds := dao.NewRedisDao()
	if _, err := rds.EXPIRE64(key, 10); err != nil {
		log.Log.Errorf("reg_trace: expire login repeat key err:%s", err)
		return errdef.BLINDBOX_OTHER_CASTING
	}
	if blind.HasCast != 0 {
		return errdef.BLINDBOX_CASTING_REPEAT
	}
	// has_cast
	var stock models.NftBlindBoxStock
	_, err = svc.Engine.Where("blind_id = ?", blind.BlindId).Get(&stock)
	if err != nil {
		log.Log.Errorf("[cblind_box] query blind fail, err:%v", err)
		return errdef.ERROR
	}
	// if !exist {
	// 	return errdef.BLINDBOX_NOT_EXIST
	// }
	userId := jwt.GetUserInfo(svc.context, consts.USER_ID)
	go func() {
		defer func() {
			if err := recover(); err != nil {
				log.Log.Errorf("panic:%v", err)
			}
		}()
		//消息队列  发送铸造消息
		for i := 1; i <= stock.TotalStock; i++ {
			bts, _ := util.JsonFast.Marshal(protocol.BlindBoxCastingEvent{
				BlindId:       stock.BlindId,
				TotalStock:    stock.TotalStock,
				Stock:         stock.Stock,
				ReserveSystem: 0,
				ReserveSh:     0,
			})
			if err = mq.PushEventMsg(mq.NewEvent(userId, bts, consts.EVENT_BLINDCASTING_RANK, int(time.Now().Unix()+10)), config.Global.PulsarBlindBoxTopic, config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
				log.Log.Errorf("[cblind_box] : push chased event fail, orderId:%s, err:%s", userId, err)
			}
		}
	}()
	blind.HasCast = 1
	blind.UpdateAt = int(time.Now().Unix())
	blind.LastAction = administrator
	_, err = svc.Engine.ID(blind.Id).Cols("has_cast,update_at,last_action").Update(&blind)
	if err != nil {
		log.Log.Error("[cblind_box] update blind fail, err:%v", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

// 设置铸造锁
func (svc *BlindModule) SetCastingLock(key string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SETNX(key)
}

// 取消铸造
func (svc *BlindModule) CancelCast(param *mblind.CommonBlindID) int {
	blind, err := svc.BlindBox.GetBlindByDb(param.BlindID)
	if err != nil {
		log.Log.Errorf("[cblind_box_trace] [CancelCast]: get blind by BlindID:%s", param.BlindID)
		return errdef.ERROR
	}

	if blind == nil {
		log.Log.Errorf("[cblind_box_trace] [CancelCast]: blind not found, BlindID:%s", param.BlindID)
		return errdef.BLINDBOX_NOT_EXIST
	}

	// 3 表示已取消
	blind.HasCast = 3
	blind.UpdateAt = int(time.Now().Unix())
	str, _ := util.JsonFast.MarshalToString(blind)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("[cblind_box_trace] [CancelCast]: update blind fail, BlindID:%s, err:%s", blind.BlindId, err)
		return errdef.ERROR
	}

	cols := "has_cast, update_at"
	if _, err := svc.BlindBox.UpdateBlind(blind.Id, cols, mp); err != nil {
		log.Log.Errorf("[cblind_box_trace] [CancelCast]: update blind fail, BlindID:%s", blind.BlindId)
		return errdef.COLLECTION_CANCEL_CAST_FAIL
	}

	if err := svc.BlindBox.RecordCancelCollection(blind.BlindId); err != nil {
		log.Log.Errorf("[cblind_box_trace] [CancelCast]: record cancel blind fail, BlindID:%s", blind.BlindId)
		return errdef.COLLECTION_CANCEL_CAST_FAIL
	}

	return errdef.SUCCESS
}

// GetCastingResult 获取铸造结果
func (svc *BlindModule) GetCastingResult(req *mblind.CommonBlindID) (int, bool) {
	//code, num := svc.GetCastingRes(itemId)
	//if code != errdef.SUCCESS {
	//	return code, false
	//}

	total, err := svc.BlindBox.GetCastNum(req.BlindID)
	if err != nil {
		return errdef.SUCCESS, false
	}

	return svc.UpdateCastingStatus(req.BlindID, int(total))
}
func (svc *BlindModule) UpdateCastingStatus(blindId string, num int) (int, bool) {
	collection, err := svc.BlindBox.GetBlindByDb(blindId)
	if err != nil {
		log.Log.Errorf("[cblind_box_trace] [UpdateCastingStatus]: get blind by blindId:%s", blindId)
		return errdef.COLLECTION_INFO_FAIL, false
	}

	if collection == nil {
		log.Log.Errorf("[cblind_box_trace] [UpdateCastingStatus]: blind not found, blindId:%s", blindId)
		return errdef.COLLECTION_NOT_EXISTS, false
	}

	if collection.HasCast == 4 {
		return errdef.SUCCESS, true
	}

	stockInfo, err := svc.BlindBox.GetBlindStockInfo(collection.BlindId)
	if err != nil {
		log.Log.Errorf("[cblind_box_trace] [UpdateCastingStatus]: get total casting by blindId fail, blindId:%s, err:%s", collection.BlindId, err)
		return errdef.COLLECTION_CASTING_RESULT, false
	}

	if stockInfo.TotalStock > num {
		log.Log.Errorf("[cblind_box_trace] [UpdateCastingStatus]: blindId:%s, total:%d, casting num:%d", collection.BlindId, stockInfo.TotalStock, num)
		return errdef.SUCCESS, false
	}

	// 表示铸造完成 更新铸造状态
	if stockInfo.TotalStock <= num {
		log.Log.Infof("[cblind_box_trace] [UpdateCastingStatus]: casting success, blindId:%s, total:%d, casting num:%d",
			collection.BlindId, stockInfo.TotalStock, num)
		// 更新藏品铸造状态 4表示区块链铸造完成
		collection.HasCast = 4
		collection.UpdateAt = int(time.Now().Unix())
		str, _ := util.JsonFast.MarshalToString(collection)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("[cblind_box_trace] [UpdateCastingStatus]: update blind fail, blindId:%s, err:%s", collection.BlindId, err)
			return errdef.COLLECTION_CASTING_RESULT, false
		}

		cols := "has_cast, update_at"
		if _, err := svc.BlindBox.UpdateBlind(collection.Id, cols, mp); err != nil {
			log.Log.Errorf("[cblind_box_trace] [UpdateCastingStatus]: update blind fail, blindId:%s", collection.BlindId)
			return errdef.COLLECTION_CASTING_RESULT, false
		}
	}

	return errdef.SUCCESS, true
}
func (svc *BlindModule) InfoBlindBox(id int) (int, interface{}) {
	var blind models.NftBlind
	exist, err := svc.Engine.ID(id).Get(&blind)
	if err != nil {
		log.Log.Errorf("[cblind_box] [InfoBlindBox] query blind fail, err:%v", err)
		return errdef.ERROR, nil
	}
	if !exist {
		return errdef.BLINDBOX_NOT_EXIST, nil
	}
	//发行量
	var stock models.NftBlindBoxStock
	_, err = svc.Engine.Where("blind_id = ?", blind.BlindId).Get(&stock)
	if err != nil {
		log.Log.Errorf("[cblind_box] [InfoBlindBox] query InfoBlindBox fail, err:%v", err)
		return errdef.ERROR, nil
	}
	//奖品
	var prizeData []models.NftBlindBoxPrize
	err = svc.Engine.Where("blind_id = ?", blind.BlindId).Find(&prizeData)
	if err != nil {
		log.Log.Errorf("[cblind_box] [InfoBlindBox] query NtfBlindBoxPrize fail, err:%v", err)
		return errdef.ERROR, nil
	}
	var prizeInfo []mblind.PrizeConfigResponse
	for i := range prizeData {
		prizeInfo = append(prizeInfo, mblind.PrizeConfigResponse{
			Id:         prizeData[i].Id,
			PrizeType:  prizeData[i].PrizeType,
			ItemId:     prizeData[i].PrizeId,
			Rate:       prizeData[i].Rate,
			Limit:      prizeData[i].Count,
			MinNum:     prizeData[i].MinNum,
			MaxNum:     prizeData[i].MaxNum,
			IsProtect:  prizeData[i].IsProtect,
			PrizeLevel: prizeData[i].PrizeLevel,
		})
	}
	res := mblind.BlindBoxInfoResponse{
		Id:                 blind.Id,
		BlindName:          blind.BlindName,
		CoverImage:         blind.BlindImage,
		Gif:                blind.BackgroundImage,
		DetailImage:        blind.BlindDetail,
		TotalStock:         stock.TotalStock,
		Stock:              stock.Stock,
		BeginAppointmentTm: blind.BeginAppointmentTm,
		EndAppointmentTm:   blind.EndAppointmentTm,
		SaleTime:           blind.SaleTime,
		Price:              blind.CurPrice,
		ProductID:          blind.IapProductId,
		BlindSeries:        blind.SeriesId,
		Prize:              prizeInfo,
		CreatorId:          blind.CreatorId,
		OpeningMedia:       blind.OpeningMedia,
		OpenBackground:     blind.OpenBackground,
		OpenTime:           blind.OpenTime,
	}
	return errdef.SUCCESS, res
}
func (svc *BlindModule) EditBlindBox(req *mblind.EditRequest, administrator string) int {
	var blind models.NftBlind
	exist, err := svc.Engine.ID(req.ID).Get(&blind)
	if err != nil {
		log.Log.Errorf("[blind_trace] [EditBlindBox] query blind box fail, err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		return errdef.BLINDBOX_NOT_EXIST
	}
	var stock models.NftBlindBoxStock
	exist, err = svc.Engine.Where("blind_id = ?", blind.BlindId).Get(&stock)
	if err != nil {
		log.Log.Errorf("[blind_trace] [EditBlindBox] query blind stock fail, err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		log.Log.Errorf("[blind_trace] [EditBlindBox] blind stock not exist")
		return errdef.ERROR
	}
	//盲盒铸造中和铸造完成的，不允许修改发行量
	if (blind.HasCast == 1 || blind.HasCast == 2) && req.TotalStock != stock.TotalStock {
		return errdef.BLINDBOX_IN_CASTING
	}
	// 开始预约时间 不可大于发售时间
	if req.BeginAppointmentTm != 0 && req.EndAppointmentTm != 0 {
		if req.BeginAppointmentTm >= req.EndAppointmentTm {
			return errdef.COLLECTION_INVALID_END_TM
		}
	}
	if req.BeginAppointmentTm > req.SaleTime || req.EndAppointmentTm > req.SaleTime {
		log.Log.Errorf("blind_trace: invalid appointment time, beginTm > saleTm, beginTm:%d, saleTm:%d",
			req.BeginAppointmentTm, req.SaleTime)
		return errdef.COLLECTION_INVALID_APPOINTMENT_TM
	}
	var creator models.NftCreator
	creatorExist, err := svc.Engine.Where("creator_name = 'Animeta'").Get(&creator)
	if err != nil {
		log.Log.Errorf("query default creator fail, err: %v", err)
		return errdef.ERROR
	}
	if !creatorExist {
		return errdef.BLINDBOX_CREATOR_NOTEXIST
	}
	blind.BlindName = req.BlindName
	blind.BlindImage = req.CoverImage
	blind.BackgroundImage = req.Gif
	blind.BlindDetail = req.DetailImage
	blind.CreatorId = creator.Id
	blind.MediaType = 1 //默认为图片类型
	blind.CurPrice = req.Price
	blind.SaleTime = req.SaleTime
	blind.SeriesId = req.BlindSeries
	blind.IapProductId = req.ProductID
	blind.UpdateAt = int(time.Now().Unix())
	blind.BeginAppointmentTm = req.BeginAppointmentTm
	blind.EndAppointmentTm = req.EndAppointmentTm
	blind.LastAction = administrator
	blind.OpeningMedia = req.OpenMedia
	blind.OpenBackground = req.OpenBackground
	blind.OpenTime = req.OpenTime
	svc.Engine.Begin()
	_, err = svc.Engine.ID(req.ID).Update(&blind)
	if err != nil {
		log.Log.Errorf("[cblind_box trace] update NftBlind fail, err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	stock.Stock = req.TotalStock
	stock.UpdateAt = int(time.Now().Unix())
	stock.TotalStock = req.TotalStock

	_, err = svc.Engine.Where("blind_id = ?", stock.BlindId).Update(&stock)
	if err != nil {
		log.Log.Errorf("[cblind_box trace] update stocks fail, err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	//删除所有配置的奖品
	//_, err = svc.Engine.Where("blind_id = ?", blind.BlindId).Delete(&models.NftBlindBoxPrize{})
	//if err != nil {
	//	log.Log.Errorf("[cblind_box trace] delete blind box prize fail, err:%v", err)
	//	svc.Engine.Rollback()
	//	return errdef.ERROR
	//}
	var prize []models.NftBlindBoxPrize
	for _, pr := range req.Prize {
		//添加奖品
		if pr.Id == 0 {
			var collection models.NftCollection
			exist, err := svc.Engine.Where("item_id = ?", pr.ItemId).Cols("collection_name,collection_image").Get(&collection)
			if err != nil {
				svc.Engine.Rollback()
				log.Log.Errorf("[cblind_box trace] query prize collection fail, err:%v", err)
				return errdef.ERROR
			}
			if !exist {
				svc.Engine.Rollback()
				return errdef.COLLECTION_NOT_EXISTS
			}
			prize = append(prize, models.NftBlindBoxPrize{
				BlindId:      blind.BlindId,
				PrizeType:    pr.PrizeType,
				PrizeId:      pr.ItemId,
				MinNum:       pr.MinNum,
				MaxNum:       pr.MaxNum,
				PrizeName:    collection.CollectionName,
				PrizeImage:   collection.CollectionImage,
				PrizeLevel:   pr.PrizeLevel,
				IsProtect:    pr.IsProtect,
				OpeningImg:   "",
				OpeningTitle: "",
				Count:        pr.Limit,
				Rate:         pr.Rate,
				Status:       0,
				Extend:       "",
				CreateAt:     int(time.Now().Unix()),
				UpdateAt:     int(time.Now().Unix()),
			})
		} else {
			//更新奖品配置
			_, err = svc.Engine.Table(new(models.NftBlindBoxPrize)).ID(pr.Id).Update(map[string]interface{}{
				"count":       pr.Limit,
				"rate":        pr.Rate,
				"prize_level": pr.PrizeLevel,
				"is_protect":  pr.IsProtect,
				"min_num":     pr.MinNum,
				"max_num":     pr.MaxNum,
			})
			if err != nil {
				log.Log.Errorf("[cblind_box trace] update prize fail, err:%v", err)
				svc.Engine.Rollback()
				return errdef.ERROR
			}
		}

	}
	if len(prize) > 0 {
		_, err = svc.Engine.InsertMulti(&prize)
		if err != nil {
			log.Log.Errorf("[cblind_box trace] insert prize fail, err:%v", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
	}

	err = svc.Engine.Commit()
	if err != nil {
		log.Log.Errorf("[cblind_box trace] commit blind fail, err:%v", err)
		return errdef.ERROR
	}

	svc.BlindBox.DelBlindBoxByRds(blind.BlindId)
	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("编辑盲盒《%s》", req.BlindName))
	return errdef.SUCCESS
}
func (svc *BlindModule) ChangeShelvesBlindBox(req *mblind.OnAndOffShelvesRequest, administrator string) int {
	blind, err := svc.BlindBox.GetBlindByDb(req.BlindId)
	if err != nil {
		log.Log.Errorf("blind_trace: get blind by blind_id fail,blind_id:%d, err:%s", req.BlindId)
		return errdef.COLLECTION_INFO_FAIL
	}

	if blind == nil {
		log.Log.Errorf("blind_trace: blind not exists, id:%d", req.BlindId)
		return errdef.COLLECTION_NOT_EXISTS
	}

	//str, _ := util.JsonFast.MarshalToString(req)
	//mp, err := util.JsonStringToMap(str)
	//if err != nil {
	//	log.Log.Errorf("blind_trace: prepare blind fail, err:%s", err)
	//	return errdef.COLLECTION_GROUNDING_FAIL
	//}
	mp := make(map[string]interface{})
	mp["status"] = req.Status
	mp["buy_type"] = req.BuyType
	mp["last_action"] = administrator
	cols := "status, buy_type,last_action"
	// 更新盲盒
	if _, err := svc.BlindBox.UpdateBlind(blind.Id, cols, mp); err != nil {
		log.Log.Errorf("blind_trace: update blind fail, err:%s", err)
		return errdef.COLLECTION_GROUNDING_FAIL
	}

	blind.Status = req.Status
	blind.BuyType = req.BuyType
	blind.LastAction = administrator
	svc.DelCacheInfo(blind.BlindId, fmt.Sprint(blind.SeriesId))
	svc.BlindBox.SetBlindBoxToRds(blind.BlindId, blind)

	var statusName string
	if req.Status == 1 {
		statusName = "上架"
		now := int(time.Now().Unix())
		// 藏品类型 售卖
		if blind.BlindType == consts.COLLECTION_TYPE_SALE {
			sendUser := jwt.GetUserInfo(svc.context, consts.USER_NAME)
			if blind.BeginAppointmentTm > 0 {
				// 预约广播
				svc.PushBroadcastMsg(blind.BlindId, sendUser, now, consts.EVENT_APPONTMENT_BROADCAST_BOX)
			}

			if blind.SaleTime > 0 {
				// 发售广播
				svc.PushBroadcastMsg(blind.BlindId, sendUser, now, consts.EVENT_SALE_BROADCAST_BOX)
			}
		}
	}

	if req.Status == 0 {
		statusName = "下架"
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("编辑藏品《%s》%s", blind.BlindName, statusName))
	return errdef.SUCCESS
}

// 预约/发售 广播消息 todo: 管理后台重复上下架 多次发送 在异步队列中进行判断过滤
func (svc *BlindModule) PushBroadcastMsg(itemId, sendUser string, now, mType int) {
	if err := mq.PushEventMsg(mq.NewEvent("All", mq.BroadcastMsgEvent(config.Global.Mode, itemId, sendUser), int32(mType), now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("collection_trace: push broadcast msg fail, mType:%d, itemId:%s, err:%s", mType, itemId, err)
	}
}

// 清除缓存
func (svc *BlindModule) DelCacheInfo(blindId, seriesId string) {
	svc.BlindBox.DelSeriesDetailByRds(fmt.Sprint(seriesId))
	if blindId != "" {
		svc.BlindBox.DelBlindBoxByRds(blindId)
	}

	svc.DelSeriesListCache()
	svc.DelLatestLaunchListCache()
	svc.DelCollectionListCache()
}

// 清除主题列表缓存
func (svc *BlindModule) DelSeriesListCache() {
	total, err := svc.BlindBox.GetSelectedSeriesTotal()
	if err != nil {
		log.Log.Errorf("collection_trace: del cache info fail, err:%s", err)
	}

	if total > 0 {
		pages := util.PagesInfo(int(total), 1, 10)
		for i := 0; i < pages.Pn; i++ {
			if _, err = svc.BlindBox.DelSelectedSeriesByRds(i*10, 10); err != nil {
				log.Log.Errorf("collection_trace: del selected series cache fail, err:%s", err)
			}
		}
	}
}

// 清除发售日历列表缓存
func (svc *BlindModule) DelLatestLaunchListCache() {
	total, err := svc.BlindBox.GetLatestLaunchTotal(time.Now().Unix())
	if err != nil {
		log.Log.Errorf("collection_trace: get latest lauch total fail, total:%d, err:%s", total, err)
	}

	if total > 0 {
		pages := util.PagesInfo(int(total), 1, 10)
		for i := 0; i < pages.Pn; i++ {
			if _, err = svc.BlindBox.DelLatestLaunchListByRds(i*10, 10); err != nil {
				log.Log.Errorf("collection_trace: del selected series cache fail, err:%s", err)
			}
		}
	}
}

// 清除藏品列表缓存
func (svc *BlindModule) DelCollectionListCache() {
	sql := "SELECT count(1) FROM nft_blind WHERE status=1"
	total, err := svc.BlindBox.GetBlindBoxTotal(sql)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection total fail, total:%d, err:%s", total, err)
	}

	log.Log.Infof("collection list total:%d", total)
	if total > 0 {
		pages := util.PagesInfo(int(total), 1, 10)
		for i := 0; i < pages.Pn; i++ {
			if _, err = svc.BlindBox.DelBlindBoxListCache(i*10, 10); err != nil {
				log.Log.Errorf("collection_trace: del collection list cache fail, err:%s", err)
			}
		}
	}
}

// SetSoldOut 设置售罄
func (svc *BlindModule) SetSoldOut(param *mblind.SetSoldOut) int {
	info, err := svc.BlindBox.GetBlindByDb(param.BlindId)
	if err != nil {
		return errdef.BLINDBOX_NOT_EXIST
	}

	if info.SaleTime > int(time.Now().Unix()) {
		return errdef.COLLECTION_NOT_SOLD
	}

	if err := svc.BlindBox.SetSoldOutStatus(param.BlindId, param.Status); err != nil {
		return errdef.ERROR
	}

	svc.DelCacheInfo(param.BlindId, fmt.Sprint(param.SeriesId))
	return errdef.SUCCESS
}
func (svc *BlindModule) SortBlindBox(req *mblind.SortRequest) int {
	var blind models.NftBlind
	exist, err := svc.Engine.Where("blind_id = ?", req.BlindId).Exist(&blind)
	if err != nil {
		log.Log.Errorf("query blind fail, err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		return errdef.BLINDBOX_NOT_EXIST
	}
	_, err = svc.Engine.Table(new(models.NftBlind)).Where("blind_id = ?", req.BlindId).Update(map[string]interface{}{
		"sortorder": req.Sort,
	})
	if err != nil {
		log.Log.Errorf("update blind sort fail, err:%v", err)
		return errdef.ERROR
	}
	svc.BlindBox.DelBlindBoxByRds(req.BlindId)
	return errdef.SUCCESS
}

// AirDropBlindBox 盲盒空投
func (svc *BlindModule) AirDropBlindBox(req *mblind.AirDropRequest) (int, map[string]int) {
	res := make(map[string]int, 0)
	blind, err := svc.BlindBox.GetBlindByDb(req.BlindId)
	if err != nil {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: get blind by itemId:%s", req.BlindId)
		return errdef.ERROR, nil
	}

	if blind == nil {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: blind not found, itemId:%s", req.BlindId)
		return errdef.BLINDBOX_NOT_EXIST, nil
	}

	for _, mobileNum := range req.ToMobileNum {
		code, orderNum := svc.BlindTransfer(mobileNum, blind, req)
		if code != errdef.SUCCESS {
			res[mobileNum] = 0
		} else {
			res[mobileNum] = 1
		}

		if code != errdef.SUCCESS && orderNum > 0 {
			svc.SAddBlindBoxOrderNum(req.OpType, blind.BlindId, int64(orderNum))
		}
	}
	collection, err := svc.BlindBox.GetBlindByDb(blind.BlindId)
	if err == nil && collection != nil {
		svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
		svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("盲盒列表 空投盲盒《%s》", collection.BlindName))
	}

	return errdef.SUCCESS, res
}
func (svc *BlindModule) BlindTransfer(mobileNum string, blind *models.NftBlind, req *mblind.AirDropRequest) (int, int) {
	var (
		orderNum, transferType, recordType, msgType int
		topic, actionName                           string
		eventType                                   int32
	)

	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR, 0
	}

	toUser, err := svc.user.FindUserByPhone(mobileNum)
	if toUser == nil || err != nil {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: find user by mobileNum fail, mobileNum:%s, err:%s", mobileNum, err)
		svc.Engine.Rollback()
		return errdef.USER_INFO_FAIL, 0
	}

	if toUser.UserHash == "" {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: userHash is empty, mobileNum:%s, userHash:%s,", mobileNum, toUser.UserHash)
		svc.Engine.Rollback()
		return errdef.USER_INVALID_HASH, 0
	}
	switch req.OpType {
	case consts.OP_TYPE_TRANSFER:
		// 随机获取一个系统预留的藏品序号
		orderNum, err = svc.BlindBox.SPopSysCastingOrderNum(blind.BlindId)
		if err != nil {
			log.Log.Errorf("[blind_trace] [AirDropBlindBox]: spop casting orderNum fail, itemId:%s, err:%s", blind.BlindId, err)
			svc.Engine.Rollback()
			return errdef.BLINDBOX_TRANSFER_RECORD_FAIL, 0
		}

		// 更新系统预留藏品库存
		affected, err := svc.BlindBox.UpdateSysCollectionStock(blind.BlindId, 1)
		if affected != 1 || err != nil {
			log.Log.Errorf("[blind_trace] [AirDropBlindBox]: update sys stock info fail, BlindId:%s, err:%s, affected:%d",
				blind.BlindId, err, affected)
			svc.Engine.Rollback()
			return errdef.BLINDBOX_TRANSFER_RECORD_FAIL, orderNum
		}

		transferType = consts.TRANSFER_TYPE
		recordType = int(consts.TYPE_PRESENT)
		topic = "赠送盲盒"
		actionName = "赠予"
		msgType = int(consts.MSG_TYPE_GIVE_BLINDBOX_NOTIFY)
		eventType = consts.EVENT_TRANSFER_BLINDBOX
	case consts.OP_TYPE_PARADROP:
		// 随机获取一个销售的藏品序号
		orderNum, err = svc.BlindBox.SPopCastingOrderNum(blind.BlindId)
		if err != nil {
			log.Log.Errorf("[blind_trace] [AirDropBlindBox]: spop casting orderNum fail, itemId:%s, err:%s", blind.BlindId, err)
			svc.Engine.Rollback()
			return errdef.BLINDBOX_TRANSFER_RECORD_FAIL, 0
		}

		// todo: 空投取的销售库存 是否应增加销量？
		if _, err := svc.BlindBox.IncrCollectionSaleNumByRds(blind.BlindId, 1); err != nil {
			log.Log.Errorf("[blind_trace] [AirDropBlindBox]: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", blind.BlindId, orderNum, err)
			svc.Engine.Rollback()
			return errdef.BLINDBOX_TRANSFER_RECORD_FAIL, orderNum
		}

		transferType = consts.PARADROP_TYPE
		recordType = int(consts.TYPE_PARADROP)
		topic = "空投盲盒"
		actionName = "空投"
		msgType = int(consts.MSG_TYPE_PARADROP_BLINDBOX_NOTIFY)
		eventType = consts.EVENT_PARADROP_BLINDBOX
	default:
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: invalid opType, opType:%d", req.OpType)
		svc.Engine.Rollback()
		return errdef.BLINDBOX_TRANSFER_RECORD_FAIL, 0
	}

	// 获取盲盒铸造信息
	detail, err := svc.BlindBox.GetCastingInfoByOrderNum(blind.BlindId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			blind.BlindId, orderNum, err)
		svc.Engine.Rollback()
		return errdef.BLINDBOX_TRANSFER_RECORD_FAIL, orderNum
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: ownerType not develop, itemId:%s, orderNum:%d, mobileNum:%s, ownerType:%d",
			blind.BlindId, orderNum, toUser.MobileNum, detail.OwnerType)
		svc.Engine.Rollback()
		return errdef.BLINDBOX_TRANSFER_RECORD_FAIL, orderNum
	}

	now := int(time.Now().Unix())
	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))
	record := &models.NftBlindCirculationRecord{
		UserId:       detail.OwnerId,
		ToUserId:     toUser.UserId,
		RecordType:   recordType,
		CreateAt:     now,
		UpdateAt:     now,
		CastingId:    detail.Id,
		OperatorType: transferType,
		TaskId:       opId,
		BlindId:      detail.BlindId,
	}

	// 添加转赠/空投 记录
	if _, err := svc.BlindBox.AddTransferRecord(record); err != nil {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: add transfer record fail, toUserId:%s, id:%s, err:%s", toUser.UserId, detail.Id, err)
		svc.Engine.Rollback()
		return errdef.BLINDBOX_TRANSFER_RECORD_FAIL, orderNum
	}

	cols := "owner_id, receive_at, status, owner_type"
	condition := fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, blockchain.DEVELOP_USER_ID)
	detail.ReceiveAt = now
	detail.OwnerId = toUser.UserId
	detail.Status = consts.IN_USED
	detail.OwnerType = toUser.AccountType
	// 更改拥有者
	if _, err := svc.BlindBox.UpdateBlindCastingInfo(cols, condition, detail); err != nil {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: update collection owned fail, toUid:%s, id:%s, err:%s",
			toUser.UserId, detail.Id, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum
	}

	if _, err := svc.notify.AddMsgNotify(now, msgType, toUser.UserId,
		fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, "Animeta", actionName, blind.BlindName), topic); err != nil {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: add transfer msg fail, userId:%s, itemId:%s, err:%s", toUser.UserId,
			blind.BlindId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum
	}

	svc.Engine.Commit()

	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.TransferEventInfo("Animeta",
		blind.BlindId, actionName, msgType), eventType, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("[blind_trace] [AirDropBlindBox]: push transfer event fail, toUserId:%s, userId:%s, itemId:%s, itemNo:%s, err:%s", toUser.UserId,
			toUser.UserId, detail.BlindId, detail.BlindNo, err)
	}
	return errdef.SUCCESS, orderNum
}

// opType 操作类型 1 转赠 2 空投
func (svc *BlindModule) SAddBlindBoxOrderNum(opType int, itemId string, orderNum int64) {
	switch opType {
	case consts.OP_TYPE_TRANSFER:
		// 赠送 返还到系统预留库存
		if _, err := svc.BlindBox.SAddSysCastingOrderNum(itemId, orderNum); err != nil {
			log.Log.Errorf("collection_trace: sadd sys casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

	case consts.OP_TYPE_PARADROP:
		// 空投 返还到销售库存
		num, err := svc.BlindBox.SAddCastingOrderNum(itemId, orderNum)
		if num != 1 || err != nil {
			log.Log.Errorf("collection_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

		if _, err := svc.BlindBox.IncrCollectionSaleNumByRds(itemId, -1); err != nil {
			log.Log.Errorf("collection_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", itemId, orderNum, err)
		}
	}
}
func (svc *BlindModule) ShipListBlindBox(req *common.PageListRequest) (int, interface{}) {
	return errdef.SUCCESS, nil
}
func (svc *BlindModule) OpenedListBlindBox(req *mblind.OpenRecordRequest) (code int, res common.ListResponse) {
	var openRecord []mblind.BlindOpenRecordListResponse
	db := svc.Engine.Table(new(models.NftBlindOpenRecord)).Alias("r").Join("LEFT", "user AS u", "r.user_id = u.user_id").Join("LEFT", "nft_blind AS b", "r.blind_id = b.blind_id")
	if req.Mobile != "" {
		db = db.Where("u.mobile_num = ?", req.Mobile)
	}
	if req.UserId != "" {
		db = db.Where("r.user_id = ?", req.UserId)
	}
	if req.BlindId != "" {
		db = db.Where("r.blind_id = ?", req.BlindId)
	}
	if req.StartAt != 0 {
		db = db.Where("r.create_at >= ?", req.StartAt)
	}
	if req.EndAt != 0 {
		db = db.Where("r.create_at <= ?", req.EndAt)
	}
	countDb := db.Clone()
	total, err := countDb.Count()
	if err != nil {
		log.Log.Errorf("[blind_trace] [OpenedListBlindBox] count open record fail, err:%v", err)
		return errdef.ERROR, res
	}
	err = db.Select("r.id,r.blind_id,r.prize_name,r.user_id,u.mobile_num,u.user_hash as hash,r.create_at as open_time,b.blind_name").Limit(req.Size, (req.Page-1)*req.Size).Find(&openRecord)
	if err != nil {
		log.Log.Errorf("[blind_trace] [OpenedListBlindBox] query open record fail, err:%v", err)
		return errdef.ERROR, res
	}
	return errdef.SUCCESS, common.ListResponse{
		Paginator: common.Paginator{
			Total: total,
			Page:  req.Page,
			Size:  req.Size,
		},
		List: openRecord,
	}
}

// 组合空投
func (svc *BlindModule) AirdropCombined(params *mblind.CombinedAirDropRequest) int {
	count := len(params.Ids)
	if count == 0 {
		return errdef.INVALID_PARAMS
	}

	itemIds := "'" + strings.Join(params.Ids, "','") + "'"
	// 获取同时拥有这些藏品的用户
	uList, err := svc.BlindBox.GetCombinedAirDropUserWithItemId(itemIds, count)
	if err != nil {
		log.Log.Errorf("airdropCombined: get combined airdrop user fail, blindId:%s, err:%s", itemIds, err)
		return errdef.COLLECTION_COMBINED_AIRDROP_USER
	}

	if len(uList) == 0 {
		log.Log.Error("airdropCombined: uList len 0")
		return errdef.SUCCESS
	}

	// 最终发放名额列表
	grantlist := svc.BlindBox.GetGrantUserList(uList, itemIds)

	// 需空投的总人数
	totalNum := len(grantlist)
	// 查看剩余库存是否足够
	num, err := svc.BlindBox.SCardCastingOrderNum(params.ToItemId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("airdropCombined: scard casting order num fail, err:%s, toItemId:%s", err, params.ToItemId)
		return errdef.COLLECTION_STOCK_INFO_FAIL
	}

	// 剩余库存不足
	if num < totalNum {
		log.Log.Errorf("airdropCombined: stock not enough, itemIds:%s, toItemId:%s, curNum:%d, totalNum:%d", itemIds, params.ToItemId, num, totalNum)
		return errdef.BLINDBOX_STOCK_NOT_ENOUGH
	}

	xid := util.GetXID()
	opId := "blind_" + params.ToItemId + "_" + fmt.Sprint(xid)
	key := rdskey.MakeKey(rdskey.BLINDBOX_AIR_DROP_LOCK, opId)
	b, err := svc.SetAirCollectionLock(key)
	if !b || err != nil {
		log.Log.Errorf("airdropCombined: other admin airdrop, opId:%s, toItemId:%s, b:%v, err:%s", opId, params.ToItemId, b, err)
		return errdef.COLLECTION_OTHER_AIRDROP
	}

	rds := dao.NewRedisDao()
	if _, err := rds.EXPIRE64(key, 300); err != nil {
		log.Log.Errorf("airdropCombined: expire airdrop repeat key err:%s", err)
		return errdef.COLLECTION_OTHER_AIRDROP
	}

	sysId := jwt.GetUserInfo(svc.context, consts.IDENTIFY)
	userName := jwt.GetUserInfo(svc.context, consts.USER_NAME)
	roleName := jwt.GetUserInfo(svc.context, consts.ROLE_NAME)
	for _, uid := range grantlist {
		userInfo := svc.user.FindUserByUserid(uid)
		if userInfo == nil {
			log.Log.Errorf("airdropCombined: find user by userId fail, uid:%s", uid)
			continue
		}

		bts, _ := util.JsonFast.Marshal(redisProtocol.BlindAirDropEvent{
			BlindId:   itemIds,
			ToBlindId: params.ToItemId,
			MobileNum: userInfo.MobileNum,
			UserId:    uid,
			TotalNum:  totalNum,
			Xid:       xid,
			SysId:     sysId,
			UserName:  userName,
			RoleName:  roleName,
		})

		if err := redisMq.PushBlindBoxAirDropEvent(bts); err != nil {
			log.Log.Errorf("airdropCombined: push combined airDrop event fail, itemId:%s, toItemId:%s, mobileNum:%s, "+
				"userId:%s, err:%s", itemIds, params.ToItemId, userInfo.MobileNum, userInfo.UserId, err)
		}
	}

	return errdef.SUCCESS
}

// 设置批量空投锁
func (svc *BlindModule) SetAirCollectionLock(key string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SETNX(key)
}

func (svc *BlindModule) ListBlindBoxSoldOut(params *mblind.ListBlindBoxSoldOutRequest) (code int, res common.ListResponse) {
	db := svc.Engine.Table(new(models.NftBlindCirculationRecord)).Alias("cr").Join("LEFT", "nft_blind_casting AS cc", "cr.casting_id = cc.id").Join("LEFT", "user AS u", "cr.to_user_id = u.user_id").Select("").Where("cr.record_type = 1").Where("cr.blind_id = ?", params.BlindId)
	if params.BlindNo != "" {
		db = db.Where("blind_no = ?", params.BlindNo)
	}
	if params.UserId != "" {
		db = db.Where("u.user_id = ?", params.UserId)
	}
	if params.MobileNum != "" {
		db = db.Where("u.mobile_num = ?", params.MobileNum)
	}
	if params.StartAt > 0 && params.EndAt > 0 {
		db = db.Where("cc.receive_at >= ?", params.StartAt).Where("cc.receive_at <= ?", params.EndAt)
	}
	countDB := db.Clone()
	total, err := countDB.Count()
	if err != nil {
		log.Log.Errorf("count sold blind fail, err:%v", err)
		return errdef.ERROR, res
	}
	var list []mblind.SoldBlindBoxResponse
	err = db.Select("cr.id,cc.blind_no,u.mobile_num,u.user_id,cc.receive_at").Limit(params.Size, (params.Page-1)*params.Size).Find(&list)
	if err != nil {
		log.Log.Errorf("query sold blind list fail, err:%v", err)
		return errdef.ERROR, res
	}
	for i := range list {
		list[i].ReceiveAtString = time.Unix(int64(list[i].ReceiveAt), 0).Format("2006-01-02 15:04:05")
	}
	return errdef.SUCCESS, common.ListResponse{
		Paginator: common.Paginator{
			Total: total,
			Page:  params.Page,
			Size:  params.Size,
		},
		List: list,
	}
}
