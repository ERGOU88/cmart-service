package collection

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mconfigure"
	"cmart-service/server/models/mdraw"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/msystemlog"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/redismq/protocol"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strconv"
	"strings"
	//mq "cmart-service/server/pulsarmq/event"
	redisMq "cmart-service/server/redismq/event"
	"cmart-service/server/util"
	"path"
	"time"
)

type CollectionModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	Collection *mcollection.CollectionModel
	user       *muser.UserModel
	notify     *mnotify.NotifyModel
	config     *mconfigure.ConfigModel
	systemLog  *msystemlog.SystemLogModel
	draw       *mdraw.DrawModel
}

func New(c *gin.Context) CollectionModule {
	socket := dao.AppEngine.NewSession()

	return CollectionModule{
		context:    c,
		Collection: mcollection.NewCollectionModel(socket),
		user:       muser.NewUserModel(socket),
		notify:     mnotify.NewNotifyModel(socket),
		config:     mconfigure.NewConfigModel(socket),
		systemLog:  msystemlog.NewSystemLogModel(socket),
		draw:       mdraw.NewDrawModel(),
		Engine:     socket,
	}
}

// 添加藏品
func (svc *CollectionModule) AddCollection(params *mcollection.NftCollectionParams) int {
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}

	if params.Stock == 0 || params.TotalStock == 0 || params.ReserveSh > 1 || params.ReserveSh < 0 {
		log.Log.Errorf("collection_trace: invalid stock info")
		svc.Engine.Rollback()
		return errdef.COLLECTION_STOCK_INFO_FAIL
	}

	cinfo, err := svc.Collection.GetCollectionByItemId(params.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INFO_FAIL
	}

	//if params.Display3d != "" {
	//	fileType := svc.GetFileType(params.Display3d)
	//	if fileType != ".gltf" && fileType != ".glb" {
	//		log.Log.Errorf("collection_trace: invalid fileType, fileType:%d", fileType)
	//		svc.Engine.Rollback()
	//		return errdef.COLLECTION_INVALID_3D_FILE
	//	}
	//}

	if params.MediaType == 0 {
		fileType := svc.GetFileType(params.MediaUrl)
		if fileType != ".gltf" && fileType != ".glb" {
			log.Log.Errorf("collection_trace: invalid fileType, fileType:%d", fileType)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_3D_FILE
		}
	}

	if cinfo != nil {
		log.Log.Errorf("collection_trace: collection already exists, itemId:%s", params.ItemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_ALREADY_EXISTS
	}

	tagInfo, err := svc.Collection.GetTagInfo(fmt.Sprint(params.TagId))
	if err != nil {
		log.Log.Errorf("collection_trace: get tag info fail, tagId:%d, err:%s", params.TagId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TAG_INFO_FAIL
	}

	if tagInfo == nil {
		log.Log.Errorf("collection_trace: tag info not found, tagId:%d, err:%s", params.TagId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TAG_NOT_EXISTS
	}

	if params.SeriesId > 0 {
		series, err := svc.Collection.GetSeriesById(fmt.Sprint(params.SeriesId))
		if err != nil {
			log.Log.Errorf("collection_trace: get series by id fail, seriesId:%s, err:%s", params.SeriesId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_SERIES_FAIL
		}

		if series == nil {
			log.Log.Errorf("collection_trace: series not exists, seriesId:%s, err:%s", params.SeriesId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_SERIES_NOT_EXISTS
		}
	}

	timeStamp, err := time.ParseInLocation(consts.FORMAT_TM, params.SaleTime, time.Local)
	if err != nil {
		log.Log.Errorf("collection_trace: invalid sale time, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INVALID_SALETIME
	}

	now := int(time.Now().Unix())
	saleTm := int(timeStamp.Unix())
	if saleTm < now {
		log.Log.Errorf("collection_trace: invalid saleTime:%d", params.SaleTime)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INVALID_SALETIME
	}

	var (
		beginTm, endTm int
	)
	if params.BeginAppointmentTm != "" {
		appointmentTimeStamp, err := time.ParseInLocation(consts.FORMAT_TM, params.BeginAppointmentTm, time.Local)
		if err != nil {
			log.Log.Errorf("collection_trace: invalid appointment timeStamp, beginTm:%s, err:%s",
				params.BeginAppointmentTm, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_APPOINTMENT_TM
		}

		// 开始预约时间戳
		beginTm = int(appointmentTimeStamp.Unix())
		// 开始预约时间 不可大于发售时间 todo: 最少时间间隔
		if beginTm > saleTm {
			log.Log.Errorf("collection_trace: invalid appointment time, beginTm > saleTm, beginTm:%d, saleTm:%d, err:%s",
				beginTm, saleTm, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_APPOINTMENT_TM
		}
	}

	if params.EndAppointmentTm != "" {
		appointmentTimeStamp, err := time.ParseInLocation(consts.FORMAT_TM, params.EndAppointmentTm, time.Local)
		if err != nil {
			log.Log.Errorf("collection_trace: invalid appointment timeStamp, endTm:%s, err:%s",
				params.EndAppointmentTm, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_APPOINTMENT_TM
		}

		// 结束预约时间戳
		endTm = int(appointmentTimeStamp.Unix())
		// 结束预约时间 不可大于发售时间 todo: 最少时间间隔
		if endTm > saleTm {
			log.Log.Errorf("collection_trace: invalid appointment time, beginTm > saleTm, beginTm:%d, saleTm:%d, err:%s",
				endTm, saleTm, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_APPOINTMENT_TM
		}
	}

	if endTm <= beginTm {
		svc.Engine.Rollback()
		return errdef.COLLECTION_INVALID_END_TM
	}

	if params.HasActivity == 1 {
		if params.ExecTm < endTm || params.ExecTm > params.AdvancePurchaseTm || params.AdvancePurchaseTm >= saleTm {
			log.Log.Errorf("collection_trace: invalid execTm:%d, endTm:%d, advanceTm:%d", params.ExecTm, endTm, params.AdvancePurchaseTm)
			svc.Engine.Rollback()
			return errdef.INVALID_PARAMS
		}
	}

	num, err := svc.Collection.IncrCollectionItemId()
	if err != nil {
		log.Log.Errorf("collection_trace: incr collection itemId fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_ADD_FAIL
	}

	//params.ReserveSh = 1
	params.ReserveSystem = params.TotalStock - params.Stock - params.ReserveSh
	if params.TotalStock-params.Stock-params.ReserveSh < 0 {
		log.Log.Errorf("collection_trace: stock info fail, totalStock:%d, stock:%d, reservesSystem:%d, "+
			"reserveSh:%d", params.TotalStock, params.Stock, params.ReserveSystem, params.ReserveSh)
		svc.Engine.Rollback()
		return errdef.COLLECTION_STOCK_INFO_FAIL
	}

	itemId := fmt.Sprintf("ANM%d", num)
	// 当前藏品有活动 todo: 如果多活动 需用添加中间关系表 记录 藏品对应的活动 包含活动类型  或 设定一个通用的活动信息基础表 通过活动类型 向下延展不同的活动表
	if params.HasActivity == 1 {
		activity := &models.DrawLotsActivity{
			ItemId: itemId,
			// todo: 管理后台暂无添加活动功能
			Title:           fmt.Sprintf("%s-抽签优先购", params.CollectionName),
			BeginTm:         beginTm,
			EndTm:           endTm,
			ExecTm:          params.ExecTm,
			PublishTm:       params.AdvancePurchaseTm,
			WinLotteryTotal: params.WinLotteryTotal,
			Status:          1,
			CreateAt:        now,
			UpdateAt:        now,
			LimitPurchase:   params.LimitPurchase,
		}

		affected, err := svc.draw.AddDrawLotsActivity(svc.Engine, activity)
		if affected != 1 || err != nil {
			log.Log.Errorf("collection_trace: add draw lots activity fail, activity:%+v, err:%s", activity, err)
			svc.Engine.Rollback()
			return errdef.DRAW_ADD_ACTIVITY_FAIL
		}

		params.ActivityId = activity.Id
		channelId := fmt.Sprintf("%s_%d", itemId, activity.Id)
		if addCode := svc.AddActivityChannel(activity.Title, channelId, now); addCode != errdef.SUCCESS {
			svc.Engine.Rollback()
			return addCode
		}
	}

	collection := &models.NftCollection{
		ItemId:             itemId,
		CollectionImage:    params.CollectionImage,
		CollectionName:     params.CollectionName,
		CollectionDetail:   params.CollectionDetail,
		TagId:              params.TagId,
		YMin:               params.YMin,
		YMax:               params.YMax,
		CurPrice:           params.CurPrice,
		SaleTime:           saleTm,
		CreatorId:          params.CreatorId,
		SeriesId:           params.SeriesId,
		Display3d:          params.Display3d,
		MediaUrl:           params.MediaUrl,
		HasEntity:          params.HasEntity,
		MediaType:          params.MediaType,
		IapProductId:       params.IapProductId,
		CreateAt:           now,
		UpdateAt:           now,
		DynamicImg:         params.DynamicImg,
		SellingPoint:       params.SellingPoint,
		Status:             1,
		Params3d:           params.Params3d,
		Introduction:       params.Introduction,
		BuyType:            params.BuyType,
		BeginAppointmentTm: beginTm,
		EndAppointmentTm:   endTm,
		Sortorder:          params.Sortorder,
		HasActivity:        params.HasActivity,
		AdvancePurchaseTm:  params.AdvancePurchaseTm,
		ActivityId:         params.ActivityId,
		CollectionType:     params.CollectionType,
		ShareContent:       params.ShareContent,
		//CanSend:      params.CanSend,
		LevelNum:            params.LevelNum,
		IsReview:            params.IsReview,
		IsLimitPurchase:     params.IsLimitPurchase,
		LimitPurchaseNum:    params.LimitPurchaseNum,
		IsFirstDiscount:     params.IsFirstDiscount,
		FirstDiscountPrice:  params.FirstDiscountPrice,
		NewUseLimitPurchase: params.NewUseLimitPurchase,
	}

	// 添加藏品
	if _, err := svc.Collection.AddCollection(collection); err != nil {
		log.Log.Errorf("collection_trace: add collection fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_ADD_FAIL
	}

	stock := &models.NftCollectionStock{
		ItemId:        itemId,
		Stock:         params.Stock,
		TotalStock:    params.TotalStock,
		MinBuy:        params.MinBuy,
		MaxBuy:        params.MaxBuy,
		ReserveSystem: params.ReserveSystem,
		ReserveSh:     params.ReserveSh,
		CreateAt:      now,
		UpdateAt:      now,
	}

	if _, err := svc.Collection.AddCollectionStock(stock); err != nil {
		log.Log.Errorf("collection_trace: add collection stock fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_ADD_STOCK_FAIL
	}

	// 库存设置到redis
	//if err := svc.collection.SetCollectionStockToRds(params.BlindId, params.Stock); err != nil {
	//	log.Log.Errorf("collection_trace: add collection stock fail, err:%s", err)
	//	svc.Engine.Rollback()
	//	return errdef.COLLECTION_ADD_STOCK_FAIL
	//}
	svc.DelCacheInfo(itemId, fmt.Sprint(params.SeriesId))
	svc.Collection.SetCollectionToRds(itemId, collection)

	svc.Engine.Commit()

	// 不请求区块链
	if params.CanReqBlockChain == 1 {
		if _, err := svc.Collection.SADDCanNotReqBlockchainItem(itemId); err != nil {
			log.Log.Errorf("collection_trace: sadd can not req blockchain item fail, itemId:%s, err:%s", itemId, err)
		}
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增藏品《%s》", params.CollectionName))
	return errdef.SUCCESS
}

// 开启活动
func (svc *CollectionModule) OpenActivity() {

}

// 添加活动渠道
func (svc *CollectionModule) AddActivityChannel(activityName, channelId string, now int) int {
	channel := &models.ChannelInfo{
		Name: activityName,
		// 藏品id_活动id
		ChannelId: channelId,
		CreateAt:  now,
		UpdateAt:  now,
	}

	// 添加活动渠道号
	if _, err := svc.user.AddChannelInfo(channel); err != nil {
		log.Log.Errorf("collection_trace: add channel info fail, channelId:%s, err:%s", channelId, err)
		return errdef.DRAW_ADD_ACTIVITY_FAIL
	}

	return errdef.SUCCESS
}

// 修改藏品权重
func (svc *CollectionModule) UpdateCollectionSort(params *mcollection.UpdateSortParam) int {
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}

	collection, err := svc.Collection.GetCollectionById(fmt.Sprint(params.Id))
	if err != nil {
		svc.Engine.Rollback()
		return errdef.COLLECTION_INFO_FAIL
	}

	if collection == nil {
		svc.Engine.Rollback()
		return errdef.COLLECTION_NOT_EXISTS
	}

	str, _ := util.JsonFast.MarshalToString(params)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("collection_trace: update creator fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	// 更新藏品
	if _, err := svc.Collection.UpdateCollection(params.Id, "sortorder", mp); err != nil {
		log.Log.Errorf("collection_trace: update collection fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_ADD_FAIL
	}
	svc.Engine.Commit()

	svc.DelCacheInfo(collection.ItemId, fmt.Sprint(collection.SeriesId))

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("编辑藏品权重《%s》", collection.CollectionName))
	return errdef.SUCCESS
}

// 更新藏品
func (svc *CollectionModule) UpdateCollection(params *mcollection.NftCollectionParams) int {
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}

	if params.Stock == 0 || params.TotalStock == 0 {
		log.Log.Errorf("collection_trace: invalid stock info")
		svc.Engine.Rollback()
		return errdef.COLLECTION_STOCK_INFO_FAIL
	}

	cinfo, err := svc.Collection.GetCollectionByDb(params.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INFO_FAIL
	}

	if cinfo == nil {
		log.Log.Errorf("collection_trace: collection already exists, itemId:%s", params.ItemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_NOT_EXISTS
	}

	// 状态不是未铸造
	if cinfo.HasCast != 0 {
		log.Log.Errorf("collection_trace: collection has casting, itemId:%s", params.ItemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_HAS_CASTING
	}

	if params.MediaType == 0 {
		fileType := svc.GetFileType(params.MediaUrl)
		if fileType != ".gltf" && fileType != ".glb" {
			log.Log.Errorf("collection_trace: invalid fileType, fileType:%d", fileType)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_3D_FILE
		}
	}

	tagInfo, err := svc.Collection.GetTagInfo(fmt.Sprint(params.TagId))
	if err != nil {
		log.Log.Errorf("collection_trace: get tag info fail, tagId:%d, err:%s", params.TagId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TAG_INFO_FAIL
	}

	if tagInfo == nil {
		log.Log.Errorf("collection_trace: tag info not found, tagId:%d, err:%s", params.TagId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TAG_NOT_EXISTS
	}

	if params.SeriesId > 0 {
		series, err := svc.Collection.GetSeriesById(fmt.Sprint(params.SeriesId))
		if err != nil {
			log.Log.Errorf("collection_trace: get series by id fail, seriesId:%s, err:%s", params.SeriesId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_SERIES_FAIL
		}

		if series == nil {
			log.Log.Errorf("collection_trace: series not exists, seriesId:%s, err:%s", params.SeriesId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_SERIES_NOT_EXISTS
		}
	}

	timeStamp, err := time.ParseInLocation(consts.FORMAT_TM, params.SaleTime, time.Local)
	if err != nil {
		log.Log.Errorf("collection_trace: series not exists, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INVALID_SALETIME
	}

	now := int(time.Now().Unix())
	saleTm := int(timeStamp.Unix())
	if saleTm < now {
		log.Log.Errorf("collection_trace: invalid saleTime:%d", params.SaleTime)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INVALID_SALETIME
	}

	var (
		beginTm, endTm int
	)
	if params.BeginAppointmentTm != "" {
		appointmentTimeStamp, err := time.ParseInLocation(consts.FORMAT_TM, params.BeginAppointmentTm, time.Local)
		if err != nil {
			log.Log.Errorf("collection_trace: invalid appointment timeStamp, beginTm:%s, err:%s",
				params.BeginAppointmentTm, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_APPOINTMENT_TM
		}

		// 开始预约时间戳
		beginTm = int(appointmentTimeStamp.Unix())
		// 开始预约时间 不可大于发售时间 todo: 最少时间间隔
		if beginTm > saleTm {
			log.Log.Errorf("collection_trace: invalid appointment time, beginTm > saleTm, beginTm:%d, saleTm:%d, err:%s",
				beginTm, saleTm, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_APPOINTMENT_TM
		}
	}

	if params.EndAppointmentTm != "" {
		appointmentTimeStamp, err := time.ParseInLocation(consts.FORMAT_TM, params.EndAppointmentTm, time.Local)
		if err != nil {
			log.Log.Errorf("collection_trace: invalid appointment timeStamp, endTm:%s, err:%s",
				params.EndAppointmentTm, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_APPOINTMENT_TM
		}

		// 结束预约时间戳
		endTm = int(appointmentTimeStamp.Unix())
		// 结束预约时间 不可大于发售时间 todo: 最少时间间隔
		if endTm > saleTm {
			log.Log.Errorf("collection_trace: invalid appointment time, beginTm > saleTm, beginTm:%d, saleTm:%d, err:%s",
				endTm, saleTm, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_INVALID_APPOINTMENT_TM
		}
	}

	if endTm <= beginTm {
		svc.Engine.Rollback()
		return errdef.COLLECTION_INVALID_END_TM
	}

	//params.ReserveSh = 1
	params.ReserveSystem = params.TotalStock - params.Stock - params.ReserveSh
	if params.TotalStock-params.Stock-params.ReserveSh < 0 {
		log.Log.Errorf("collection_trace: stock info fail, totalStock:%d, stock:%d, reservesSystem:%d, "+
			"reserveSh:%d", params.TotalStock, params.Stock, params.ReserveSystem, params.ReserveSh)
		svc.Engine.Rollback()
		return errdef.COLLECTION_STOCK_INFO_FAIL
	}

	activity := &models.DrawLotsActivity{
		BeginTm:         beginTm,
		EndTm:           endTm,
		ExecTm:          params.ExecTm,
		PublishTm:       params.AdvancePurchaseTm,
		WinLotteryTotal: params.WinLotteryTotal,
		UpdateAt:        now,
		CreateAt:        now,
		ItemId:          params.ItemId,
		Title:           fmt.Sprintf("%s_抽签优先购", params.CollectionName),
		LimitPurchase:   params.LimitPurchase,
	}

	if params.HasActivity == 1 {
		if params.ExecTm < endTm || params.ExecTm > params.AdvancePurchaseTm || params.AdvancePurchaseTm >= saleTm {
			log.Log.Errorf("collection_trace: invalid execTm:%d, endTm:%d, advanceTm:%d", params.ExecTm, endTm, params.AdvancePurchaseTm)
			svc.Engine.Rollback()
			return errdef.INVALID_PARAMS
		}

		activity.Status = 1

		if params.ActivityId == 0 {
			affected, err := svc.draw.AddDrawLotsActivity(svc.Engine, activity)
			if affected != 1 || err != nil {
				log.Log.Errorf("collection_trace: add draw lots activity fail, activity:%+v, err:%s", activity, err)
				svc.Engine.Rollback()
				return errdef.DRAW_ADD_ACTIVITY_FAIL
			}

			params.ActivityId = activity.Id
			channelId := fmt.Sprintf("%s_%d", params.ItemId, activity.Id)
			if addCode := svc.AddActivityChannel(activity.Title, channelId, now); addCode != errdef.SUCCESS {
				svc.Engine.Rollback()
				return addCode
			}

		} else {
			activity.Id = params.ActivityId
			str, _ := util.JsonFast.MarshalToString(activity)
			mp, err := util.JsonStringToMap(str)
			if err != nil {
				log.Log.Errorf("collection_trace: string to map fail, err:%s", err)
				svc.Engine.Rollback()
				return errdef.ERROR
			}

			affected, err := svc.draw.UpdateDrawLotsActivity(svc.Engine, fmt.Sprint(params.ActivityId), "", mp)
			if affected != 1 || err != nil {
				log.Log.Errorf("collection_trace: update draw lots activity fail, activity:%+v, err:%s", activity, err)
				svc.Engine.Rollback()
				return errdef.DRAW_ADD_ACTIVITY_FAIL
			}
		}
	} else {
		if params.ActivityId > 0 {
			// 将活动设置为关闭状态
			activity.Status = 0
			activity.Id = params.ActivityId
			str, _ := util.JsonFast.MarshalToString(activity)
			mp, err := util.JsonStringToMap(str)
			if err != nil {
				log.Log.Errorf("collection_trace: string to map fail, err:%s", err)
				svc.Engine.Rollback()
				return errdef.ERROR
			}

			affected, err := svc.draw.UpdateDrawLotsActivity(svc.Engine, fmt.Sprint(params.ActivityId), "", mp)
			if affected != 1 || err != nil {
				log.Log.Errorf("collection_trace: update draw lots activity fail, activity:%+v, err:%s", activity, err)
				svc.Engine.Rollback()
				return errdef.DRAW_ADD_ACTIVITY_FAIL
			}
		}
	}

	collection := &models.NftCollection{
		ItemId:             params.ItemId,
		CollectionImage:    params.CollectionImage,
		CollectionName:     params.CollectionName,
		CollectionDetail:   params.CollectionDetail,
		TagId:              params.TagId,
		YMin:               params.YMin,
		YMax:               params.YMax,
		CurPrice:           params.CurPrice,
		SaleTime:           saleTm,
		CreatorId:          params.CreatorId,
		SeriesId:           params.SeriesId,
		Display3d:          params.Display3d,
		MediaUrl:           params.MediaUrl,
		HasEntity:          params.HasEntity,
		MediaType:          params.MediaType,
		IapProductId:       params.IapProductId,
		CreateAt:           cinfo.CreateAt,
		UpdateAt:           now,
		DynamicImg:         params.DynamicImg,
		SellingPoint:       params.SellingPoint,
		Params3d:           params.Params3d,
		Introduction:       params.Introduction,
		BuyType:            params.BuyType,
		Id:                 params.Id,
		Status:             params.Status,
		BeginAppointmentTm: beginTm,
		EndAppointmentTm:   endTm,
		Sortorder:          params.Sortorder,
		AdvancePurchaseTm:  params.AdvancePurchaseTm,
		ActivityId:         params.ActivityId,
		HasActivity:        params.HasActivity,
		CollectionType:     params.CollectionType,
		ShareContent:       params.ShareContent,
		//CanSend:      params.CanSend,
		LevelNum:            params.LevelNum,
		IsReview:            params.IsReview,
		IsLimitPurchase:     params.IsLimitPurchase,
		LimitPurchaseNum:    params.LimitPurchaseNum,
		IsFirstDiscount:     params.IsFirstDiscount,
		FirstDiscountPrice:  params.FirstDiscountPrice,
		NewUseLimitPurchase: params.NewUseLimitPurchase,
	}

	str, _ := util.JsonFast.MarshalToString(collection)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("collection_trace: json string to map fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	// 更新藏品
	if _, err := svc.Collection.UpdateCollection(collection.Id, "", mp); err != nil {
		log.Log.Errorf("collection_trace: update collection fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_ADD_FAIL
	}

	stock := &models.NftCollectionStock{
		ItemId:        params.ItemId,
		Stock:         params.Stock,
		TotalStock:    params.TotalStock,
		MinBuy:        params.MinBuy,
		MaxBuy:        params.MaxBuy,
		ReserveSystem: params.ReserveSystem,
		ReserveSh:     params.ReserveSh,
		UpdateAt:      now,
	}

	if _, err := svc.Collection.UpdateCollectionStockInfo("stock, total_stock, reserve_system, reserve_sh, update_at", stock); err != nil {
		log.Log.Errorf("collection_trace: update collection stock fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_UPDATE_STOCK_FAIL
	}

	//if err := svc.collection.SetCollectionStockToRds(params.BlindId, params.Stock); err != nil {
	//	log.Log.Errorf("collection_trace: add collection stock fail, err:%s", err)
	//	svc.Engine.Rollback()
	//	return errdef.COLLECTION_ADD_STOCK_FAIL
	//}
	svc.DelCacheInfo(collection.ItemId, fmt.Sprint(collection.SeriesId))
	svc.Collection.SetCollectionToRds(collection.ItemId, collection)
	svc.Collection.DelCollectionStockInfoByRds(collection.ItemId)
	svc.Engine.Commit()
	// 不请求区块链
	if params.CanReqBlockChain == 1 {
		if _, err := svc.Collection.SADDCanNotReqBlockchainItem(collection.ItemId); err != nil {
			log.Log.Errorf("collection_trace: sadd can not req blockchain item fail, itemId:%s, err:%s", collection.ItemId, err)
		}
	} else {
		// 请求区块链
		if _, err := svc.Collection.DelNotReqBlockchainItem(collection.ItemId); err != nil {
			log.Log.Errorf("collection_trace: del can not req blockchain item fail, itemId:%s, err:%s", collection.ItemId, err)
		}
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("编辑藏品《%s》", collection.CollectionName))
	return errdef.SUCCESS
}

// 编辑藏品上下架
func (svc *CollectionModule) EditCollectionStatus(params *mcollection.EditCollectionStatus) int {
	collection, err := svc.Collection.GetCollectionById(fmt.Sprint(params.Id))
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by id fail,id:%d, err:%s", params.Id, err)
		return errdef.COLLECTION_INFO_FAIL
	}

	if collection == nil {
		log.Log.Errorf("collection_trace: collection not exists, id:%d", params.Id)
		return errdef.COLLECTION_NOT_EXISTS
	}

	// 上架 todo: 先注释掉 方便测试
	//if params.Status == 0 {
	//	if collection.HasCast != 4 {
	//		log.Log.Errorf("collection_trace: collection not casting, itemId:%s", collection.BlindId)
	//		return errdef.COLLECTION_NOT_CASTING
	//	}
	//
	//	// 获取1号藏品铸造时间 需求：铸造后一天才可上架
	//	info, err := svc.collection.GetCastingInfoByOrderNum(collection.BlindId, 1)
	//	if info == nil || err != nil {
	//		log.Log.Errorf("collection_trace: get casting info by orderNum fail, itemId:%d, err:%s", collection.BlindId, err)
	//		return errdef.COLLECTION_GROUNDING_FAIL
	//	}
	//
	//	// 如果小于一天
	//	if time.Now().Unix() - int64(info.CreateAt) < 86400 {
	//		log.Log.Errorf("collection_trace: grounding duration < 86400, itemId:%s, now:%d, createAt:%",
	//			collection.BlindId, time.Now().Unix(), info.CreateAt)
	//		return errdef.COLLECTION_GROUNDING_DURATION
	//	}
	//
	//	// todo: 确认机制 将藏品编号load到redis
	//	//list, err := svc.collection.GetCastingOrderNumByItemId(blockchain.DEVELOP_USER_ID, info.BlindId)
	//	//if err != nil || len(list) == 0 {
	//	//	log.Log.Errorf("collection_trace: get casting order num by itemId fail, itemId:%s", info.BlindId)
	//	//	return errdef.COLLECTION_CASTING_ORDER_NUM
	//	//}
	//}

	str, _ := util.JsonFast.MarshalToString(params)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("collection_trace: update creator fail, err:%s", err)
		return errdef.COLLECTION_GROUNDING_FAIL
	}

	cols := "status, buy_type"
	// 更新藏品
	if _, err := svc.Collection.UpdateCollection(params.Id, cols, mp); err != nil {
		log.Log.Errorf("collection_trace: update collection fail, err:%s", err)
		return errdef.COLLECTION_GROUNDING_FAIL
	}

	collection.Status = params.Status
	collection.BuyType = params.BuyType
	svc.DelCacheInfo(collection.ItemId, fmt.Sprint(collection.SeriesId))
	svc.Collection.SetCollectionToRds(collection.ItemId, collection)

	var statusName string
	if params.Status == 0 {
		statusName = "上架"
		now := int(time.Now().Unix())
		// 藏品类型 售卖
		if collection.CollectionType == consts.COLLECTION_TYPE_SALE {
			sendUser := jwt.GetUserInfo(svc.context, consts.USER_NAME)
			if collection.BeginAppointmentTm > 0 && collection.IsReview == 0 {
				// 预约广播
				svc.PushBroadcastMsg(collection.ItemId, sendUser, now, consts.EVENT_APPONTMENT_BROADCAST)
			}

			if collection.SaleTime > 0 && collection.IsReview == 0 {
				// 发售广播
				svc.PushBroadcastMsg(collection.ItemId, sendUser, now, consts.EVENT_SALE_BROADCAST)
			}
		}
	}

	if params.Status == 1 {
		statusName = "下架"
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("编辑藏品《%s》%s", collection.CollectionName, statusName))
	return errdef.SUCCESS
}

// 预约/发售 广播消息 todo: 管理后台重复上下架 多次发送 在异步队列中进行判断过滤
func (svc *CollectionModule) PushBroadcastMsg(itemId, sendUser string, now, mType int) {
	if err := mq.PushEventMsg(mq.NewEvent("All", mq.BroadcastMsgEvent(config.Global.Mode, itemId, sendUser), int32(mType), now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("collection_trace: push broadcast msg fail, mType:%d, itemId:%s, err:%s", mType, itemId, err)
	}
}

func (svc *CollectionModule) GetFileType(fileUrl string) string {
	baseName := path.Base(fileUrl)
	return path.Ext(baseName)
}

// 设置铸造锁
func (svc *CollectionModule) SetCastingLock(key string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SETNX(key)
}

// 设置批量空投锁
func (svc *CollectionModule) SetAirCollectionLock(key string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SETNX(key)
}

// 铸造藏品
func (svc *CollectionModule) CastingCollection(itemId string) int {
	key := rdskey.MakeKey(rdskey.COLLECTION_CASTING_LOCK, itemId)
	b, err := svc.SetCastingLock(key)
	if !b || err != nil {
		log.Log.Errorf("collection_trace: other admin casting, itemId:%s, b:%v, err:%s", itemId, b, err)
		return errdef.COLLECTION_OTHER_CASTING
	}

	rds := dao.NewRedisDao()
	if _, err := rds.EXPIRE64(key, 2); err != nil {
		log.Log.Errorf("reg_trace: expire login repeat key err:%s", err)
		return errdef.COLLECTION_OTHER_CASTING
	}

	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}

	collection, err := svc.Collection.GetCollectionByItemId(itemId)
	if collection == nil || err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_NOT_EXISTS
	}

	if collection.HasCast != 0 {
		log.Log.Errorf("collection_trace: already casting, itemId:%s", collection.ItemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_ALREADY_CASTING
	}

	stockInfo, err := svc.Collection.GetCollectionStockInfo(itemId)
	if stockInfo == nil || err != nil {
		log.Log.Errorf("collection_trace: get collection stockInfo fail, itemId:%s, err:%s", itemId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_STOCK_INFO_FAIL
	}

	// 1 表示铸造中
	collection.HasCast = 1
	collection.UpdateAt = int(time.Now().Unix())
	str, _ := util.JsonFast.MarshalToString(collection)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("collection_trace: update collection fail, itemId:%s, err:%s", collection.ItemId, err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	cols := "has_cast, update_at"
	if _, err := svc.Collection.UpdateCollection(collection.Id, cols, mp); err != nil {
		log.Log.Errorf("collection_trace: update collection fail, itemId:%s", collection.ItemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CASTING_FAIL
	}

	svc.Engine.Commit()
	PushCastingEvent(collection.ItemId, stockInfo.TotalStock, stockInfo.Stock, stockInfo.ReserveSh)

	svc.Collection.DelCollectionByRds(collection.ItemId)
	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("铸造藏品《%s》", collection.CollectionName))
	return errdef.SUCCESS
}

// 铸造藏品事件
func PushCastingEvent(itemId string, totalStock, stock, reserveSh int) {
	go func() {
		for i := 0; i < totalStock; i++ {
			redisMq.PushCastingEvent(redisMq.CastingEventInfo(itemId, totalStock, stock, reserveSh, i+1))
			//if err := mq.PushCastingEvent(mq.CastingEventInfo(itemId, totalStock, stock)); err != nil {
			//	log.Log.Errorf("collection_trace: push casting event fail, itemId:%s, no:%d err:%s", itemId, i, err)
			//}
		}
	}()
}

func (svc *CollectionModule) AddTag(tag *models.NftCollectionTag) int {
	tag.CreateAt = int(time.Now().Unix())
	if _, err := svc.Collection.AddCollectionTag(tag); err != nil {
		log.Log.Errorf("collection_trace: add collection tag fail, err:%s", err)
		return errdef.ERROR
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增标签【%s】", tag.TagName))
	return errdef.SUCCESS
}

// 添加创作者
func (svc *CollectionModule) AddCreator(creator *models.NftCreator) int {
	creator.CreateAt = int(time.Now().Unix())
	if _, err := svc.Collection.AddCreator(creator); err != nil {
		log.Log.Errorf("collection_trace: add creator fail, err:%s", err)
		return errdef.ERROR
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增授权方【%s】", creator.CreatorName))
	return errdef.SUCCESS
}

// 更新创作者
func (svc *CollectionModule) UpdateCreator(creator *models.NftCreator) int {
	creator.UpdateAt = int(time.Now().Unix())
	str, _ := util.JsonFast.MarshalToString(creator)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("collection_trace: update creator fail, err:%s", err)
		return errdef.ERROR
	}

	if _, err := svc.Collection.UpdateCreator(creator.Id, mp); err != nil {
		log.Log.Errorf("collection_trace: update creator fail, err:%s", err)
		return errdef.ERROR
	}
	// 更新缓存信息
	svc.Collection.SetCreatorInfoToRds(creator)

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("编辑授权方【ID:%d, %s】", creator.Id, creator.CreatorName))
	return errdef.SUCCESS
}

// 创作者列表
func (svc *CollectionModule) GetCreatorList(page, size int) (int, []*models.NftCreator) {
	offset := (page - 1) * size
	list, err := svc.Collection.GetCreatorList(offset, size)
	if err != nil {
		log.Log.Errorf("collection_trace: get creator list fail, err:%s", err)
		return errdef.ERROR, []*models.NftCreator{}
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*models.NftCreator{}
	}

	return errdef.SUCCESS, list

}

// 获取创建者总数
func (svc *CollectionModule) GetCreatorTotal() int64 {
	total, err := svc.Collection.GetCreatorTotal()
	if err != nil {
		log.Log.Errorf("collection_trace: get creator total fail, err:%s", err)
		return 0
	}

	return total
}

func (svc *CollectionModule) AddSeries(series *models.NftCollectionSeries) int {
	// 默认下架
	series.Status = 1
	series.CreateAt = int(time.Now().Unix())
	if _, err := svc.Collection.AddCollectionSeries(series); err != nil {
		log.Log.Errorf("collection_trace: add collection tag fail, err:%s", err)
		return errdef.ERROR
	}

	svc.DelCacheInfo("", fmt.Sprint(series.Id))
	// 设置到redis
	svc.Collection.SetSeriesToRds(fmt.Sprint(series.Id), series)

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增主题【ID:%d, %s】", series.Id, series.SeriesName))
	return errdef.SUCCESS
}

func (svc *CollectionModule) UpdateSeries(series *models.NftCollectionSeries) int {
	series.UpdateAt = int(time.Now().Unix())
	str, _ := util.JsonFast.MarshalToString(series)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("collection_trace: update series fail, err:%s", err)
		return errdef.ERROR
	}

	if _, err := svc.Collection.UpdateCollectionSeries(series.Id, mp); err != nil {
		log.Log.Errorf("collection_trace: update series fail, err:%s", err)
		return errdef.ERROR
	}

	svc.DelCacheInfo("", fmt.Sprint(series.Id))
	svc.Collection.SetSeriesToRds(fmt.Sprint(series.Id), series)

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("编辑主题【ID:%d, %s】", series.Id, series.SeriesName))
	return errdef.SUCCESS
}

func (svc *CollectionModule) GetTagList(page, size int) (int, []*models.NftCollectionTag) {
	offset := (page - 1) * size
	list, err := svc.Collection.GetTagList(offset, size)
	if err != nil {
		log.Log.Errorf("collection_trace: get tag list fail, err:%s", err)
		return errdef.ERROR, []*models.NftCollectionTag{}
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*models.NftCollectionTag{}
	}

	return errdef.SUCCESS, list
}

func (svc *CollectionModule) GetTagTotal() int64 {
	total, err := svc.Collection.GetTagTotal()
	if err != nil {
		log.Log.Errorf("collection_trace: get collection series total fail, err:%s", err)
		return 0
	}

	return total
}

func (svc *CollectionModule) GetSeriesList(page, size int, seriesName string, creatorName string) (int, []*mcollection.NftSeries) {
	offset := (page - 1) * size
	list, err := svc.Collection.GetSeriesList(offset, size, seriesName, creatorName)
	if err != nil {
		log.Log.Errorf("collection_trace: get series list fail, err:%s", err)
		return errdef.ERROR, []*mcollection.NftSeries{}
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.NftSeries{}
	}

	/*for _, item := range list {
		creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(item.CreatorId))
		if err != nil {
			log.Log.Errorf("collection_trace: get creator info fail, creatorId:%s, err:%s", item.CreatorId, err)
			continue
		}
		item.CreatorName = creator.CreatorName
	}*/

	return errdef.SUCCESS, list
}

func (svc *CollectionModule) GetSeriesTotal(seriesName string, creatorName string) int64 {
	total, err := svc.Collection.GetSeriesTotal(seriesName, creatorName)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection series total fail, err:%s", err)
		return 0
	}

	return total
}

func (svc *CollectionModule) GetCollectionTotal(creatorName string, collectionName string, hasCast string, tagName string) int64 {
	/*sql := "SELECT count(*) FROM nft_collection AS nc LEFT JOIN nft_creator AS c " +
	"ON nc.creator_id=c.id where 1=1"*/

	sql := "SELECT"
	sql += " count(DISTINCT `nc`.`item_id`)"
	sql += " FROM"
	sql += " `nft_collection` AS `nc`"
	sql += " LEFT JOIN `nft_user_appointment_record` AS `nuar` ON `nc`.`item_id` = `nuar`.`item_id`"
	sql += " LEFT JOIN `nft_creator` AS `c` ON `nc`.`creator_id` = `c`.`id` "
	sql += " WHERE 1 = 1"

	if creatorName != "" && collectionName != "" {
		sql += " and collection_name LIKE '%" + collectionName + "%' AND creator_name LIKE '%" + creatorName + "%' "
	}

	//藏品名称搜索
	if collectionName != "" {
		sql += " and collection_name LIKE '%" + collectionName + "%'"
	}

	//授权方搜索
	if creatorName != "" {
		sql += " and creator_name LIKE '%" + creatorName + "%'"
	}

	//铸造状态搜索
	if hasCast != "" {
		sql += fmt.Sprintf(" AND `nc`.`has_cast` in (%s) ", hasCast)
	}

	tagIdList := ""
	if tagName != "" {
		tagList, _ := svc.Collection.GetTagListByTagName(tagName)
		if len(tagList) != 0 {
			for _, item := range tagList {
				tagIdList += strconv.Itoa(item.Id) + ","
			}
		} else {
			tagIdList = "0"
		}
	}

	if tagIdList != "" {
		sql += fmt.Sprintf(" AND `nc`.`tag_id` in (%s) ", strings.TrimRight(tagIdList, ","))
	}

	total, err := svc.Collection.GetCollectionTotal(sql)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection total fail, err:%s", err)
		return 0
	}

	return total
}

/*func (svc *CollectionModule) GetCollectionTotal() int64 {
	total, err := svc.collection.GetCollectionTotal()
	if err != nil {
		log.Log.Errorf("collection_trace: get collection total fail, err:%s", err)
		return 0
	}

	return total
}*/

func (svc *CollectionModule) GetCollectionTotalByOwnerId(ownerId string) int64 {
	sql := " SELECT"
	sql += " count(*)"
	sql += " FROM"
	sql += " `nft_collection_casting` AS `ncc`"
	sql += " LEFT JOIN nft_collection AS `c` ON `ncc`.`item_id` = `c`.`item_id`"
	sql += " WHERE"
	if ownerId != "" {
		sql += fmt.Sprintf(" `ncc`.`owner_id` = %s ", ownerId)
	}
	sql += " AND `ncc`.`owner_type` =0 AND `ncc`.is_delete=0 "
	total, err := svc.Collection.GetCollectionTotal(sql)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection total fail, err:%s", err)
		return 0
	}

	return total
}

func (svc *CollectionModule) GetSoldOutCollectionTotalByItemId(itemId string, searchType string, keyword string, startTime string, endTime string) int64 {
	collection, err := svc.Collection.GetCollectionByItemId(itemId)
	if collection == nil || err != nil {
		log.Log.Errorf("collection_trace: collection not found, itemId:%s", itemId)
		return 0
	}

	sql := "SELECT"
	sql += " count(*)"
	sql += " FROM"
	sql += " `nft_collection_casting` AS `cc`"
	sql += " LEFT JOIN `nft_circulation_record` AS `cr` ON `cc`.`id` = `cr`.`casting_id`"
	sql += " LEFT JOIN `user` AS `u` ON `u`.`user_id` = `cr`.`to_user_id`"
	sql += " WHERE "

	if collection.CollectionType == 2 {
		sql += " `cr`.`record_type`  in(5,8)"
	} else {
		sql += " `cr`.`record_type` in(1,8)"
	}

	sql += " AND `cc`.`owner_type` = 0"

	if itemId != "" {
		sql += fmt.Sprintf(" AND `cc`.`item_id` = '%s'", itemId)
	}

	if keyword != "" {
		if searchType == "user_id" || searchType == "mobile_num" {
			sql += fmt.Sprintf(" and `u`.`%s`='%s'", searchType, keyword)
			//sql += " and `u`.`" + searchType + "` =" + keyword
		} else {
			sql += fmt.Sprintf(" and `cc`.`%s`='%s'", searchType, keyword)
			//sql += " and `cc`.`" + searchType + "` =" + keyword
		}
	}

	timeObj := util.TimeS{}
	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}
	//时间查询
	if startUnixTime != 0 {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `cc`.`receive_at` >= %s", strconv.Itoa(int(startUnixTime)))
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `cc`.`receive_at` between %s and %s ", strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)))
		}
	}

	total, err := svc.Collection.GetCollectionTotal(sql)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection total fail, err:%s", err)
		return 0
	}

	return total
}

func (svc *CollectionModule) CollectionList(page, size int, creatorName, collectionName, hasCast, tagName, orderName, orderType, status, collectionType string) (int, []*mcollection.NftCollection) {
	offset := (page - 1) * size

	// 标签ID搜索
	tagIdList := ""
	if tagName != "" {
		tagList, _ := svc.Collection.GetTagListByTagName(tagName)
		if len(tagList) > 0 {
			for _, item := range tagList {
				tagIdList += strconv.Itoa(item.Id) + ","
			}
		} else {
			tagIdList = "0"
		}
	}

	list, err := svc.Collection.GetCollectionList(offset, size, creatorName, collectionName, hasCast,
		strings.TrimRight(tagIdList, ","), orderName, orderType, status, collectionType)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection list fail, err:%s", err)
		return errdef.COLLECTION_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.NftCollection{}
	}

	for _, item := range list {
		tagInfo, err := svc.Collection.GetTagInfo(fmt.Sprint(item.TagId))
		if err != nil {
			log.Log.Errorf("collection_trace: get tag info fail, tagId:%d, err:%s", item.TagId, err)
		}

		if tagInfo != nil {
			item.TagName = tagInfo.TagName
		}

		condition := fmt.Sprintf("level_num=%d AND level_type=0", item.LevelNum)
		level, err := svc.config.GetNftLevel(condition)
		if err != nil {
			log.Log.Errorf("collection_trace: get nft level fail, itemId:%s, err:%s", item.ItemId, err)
		}

		if level != nil {
			item.LevelInfo = &mcollection.LevelInfo{
				LevelNum:  level.LevelNum,
				LevelName: level.LevelName,
				IconUrl:   level.IconUrl,
			}
		}

		// 如果藏品是上架状态 且 发售时间 >= 当前时间
		if item.Status == 0 && item.SaleTime >= int(time.Now().Unix()) {
			// todo : 获取发售状态
		}

		//total, err := svc.collection.GetTotalCastingByItemId(item.BlindId)
		//if err != nil {
		//	log.Log.Errorf("collection_trace: get tag info fail, itemId:%s", item.BlindId)
		//}
		/*total, err := svc.collection.GetAppointmentNumByCollection(item.BlindId)
		if err != nil {
			log.Log.Errorf("collection_trace: get appointment num by collection fail, itemId:%s, err:%s", item.BlindId, err)
		}

		item.AppointmentNum = total*/

		stockInfo, err := svc.Collection.GetCollectionStockInfo(item.ItemId)
		if err != nil {
			log.Log.Errorf("collection_trace: get stockInfo fail, itemId:%s, err:%s", item.ItemId, err)
		}

		// 铸造中
		if item.HasCast == 1 {
			//code, count := svc.GetCastingRes(item.BlindId)
			//if code == errdef.SUCCESS {
			//	item.TotalCast = int64(count)
			//	//go svc.UpdateCastingStatus(item.BlindId, count)
			//}

			count, err := svc.Collection.GetCastNum(item.ItemId)
			if err != nil {
				log.Log.Errorf("collection_trace: get cast num fail, itemId:%s, err:%s", item.ItemId, err)
			}

			item.TotalCast = count
		}

		if stockInfo != nil {
			item.TotalStock = stockInfo.TotalStock
			item.Stock = stockInfo.Stock
			// 如果是铸造完成
			if item.HasCast == 4 {
				item.TotalCast = int64(item.TotalStock)
			}

			// 赠送总额
			item.ReserveSystemNum = stockInfo.ReserveSystem
			// 已赠送
			item.ReserveFreeSystemNum, _ = svc.Collection.GetCollectionFreeTransferCount(0, item.ItemId)
		}

		series, err := svc.Collection.GetSeriesById(fmt.Sprint(item.SeriesId))
		if err != nil {
			log.Log.Errorf("collection_trace: get series by id fail, seriesId:%s, err:%s", item.SeriesId, err)
		}

		if series != nil {
			item.SeriesId = series.Id
			item.SeriesName = series.SeriesName
		}
		//空投数量 todo
		item.ReserveAirSystemNum, _ = svc.Collection.GetAirCollectionNum(item.ItemId)
		//item.ReserveAirSystemNum, _ = svc.Box.GetTransferCollectionListTotal("3", item.BlindId, "", "", "", "")
		//已售数 = 销售数 - 空投数
		//if item.SaleNum == 0 { //不存在就取redis
		rdsSaleNum, err := svc.Collection.GetCollectionSaleNumByRds(item.ItemId)
		if err == nil && rdsSaleNum > 0 {
			log.Log.Infof("collection_trace:totalSaleNum:%d,ReserveFreeSystemNum:%d", rdsSaleNum, item.ReserveFreeSystemNum)
			item.SaleNum = int(rdsSaleNum) - int(item.ReserveAirSystemNum)

			if item.SaleNum <= 0 {
				item.SaleNum = 0
			}
		}
		//} else {
		//	item.SaleNum = item.SaleNum - int(item.ReserveAirSystemNum)
		//
		//	if item.SaleNum <= 0 {
		//		item.SaleNum = 0
		//	}
		//}

		b, err := svc.Collection.SISMemberNotReqBlockchainItem(item.ItemId)
		if err != nil {
			log.Log.Errorf("collection_trace: sismember fail, itemId:%s, err:%s", item.ItemId, err)
		}
		if b {
			item.CanReqBlockChain = 1
		}

		item.SoldOutStatus, _ = svc.Collection.GetSoldOutStatus(item.ItemId)

	}

	return errdef.SUCCESS, list
}

// 获取藏品详情
func (svc *CollectionModule) GetCollectionDetail(itemId string) (int, *mcollection.NftCollection) {
	detail, err := svc.Collection.GetCollectionDetail(itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection detail fail, err:%s", err)
		return errdef.COLLECTION_DETAIL_FAIL, nil
	}

	if detail == nil {
		return errdef.SUCCESS, detail
	}

	tagInfo, err := svc.Collection.GetTagInfo(fmt.Sprint(detail.TagId))
	if err != nil {
		log.Log.Errorf("collection_trace: get tag info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if tagInfo != nil {
		detail.TagName = tagInfo.TagName
	}

	activity, err := svc.draw.GetDrawLotsActivityById(fmt.Sprint(detail.ActivityId))
	if err != nil {
		log.Log.Errorf("collection_trace: get draw lots activity by id fail, activityId:%d, err:%s", detail.ActivityId, err)
	}

	if activity != nil {
		detail.WinLotteryTotal = activity.WinLotteryTotal
		detail.ExecTm = activity.ExecTm
		detail.LimitPurchase = activity.LimitPurchase
	}

	stockInfo, err := svc.Collection.GetCollectionStockInfo(detail.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get stockInfo fail, itemId:%s, err:%s", detail.ItemId, err)
	}

	if stockInfo != nil {
		detail.TotalStock = stockInfo.TotalStock
		detail.Stock = stockInfo.Stock
		detail.ReserveSh = stockInfo.ReserveSh
	}

	//condition := fmt.Sprintf("level_num=%d AND level_type=0", detail.LevelNum)
	//level, err := svc.config.GetNftLevel(condition)
	//if err != nil {
	//	log.Log.Errorf("collection_trace: get nft level fail, itemId:%s, err:%s", detail.BlindId, err)
	//}
	//
	//if level != nil {
	//	detail.LevelInfo = &mcollection.LevelInfo{
	//		LevelNum: level.LevelNum,
	//		LevelName: level.LevelName,
	//		IconUrl: level.IconUrl,
	//	}
	//}

	b, err := svc.Collection.SISMemberNotReqBlockchainItem(detail.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: sismember fail, itemId:%s, err:%s", detail.ItemId, err)
	}
	if b {
		detail.CanReqBlockChain = 1
	}

	total, err := svc.Collection.GetAppointmentNumByCollection(detail.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get appointment num by collection fail, itemId:%s, err:%s", detail.ItemId, err)
	}

	detail.AppointmentNum = total

	return errdef.SUCCESS, detail
}

// opType 操作类型 1 转赠 2 空投
func (svc *CollectionModule) SAddCollectionOrderNum(opType int, itemId string, orderNum int64) {
	switch opType {
	case consts.OP_TYPE_TRANSFER:
		// 赠送 返还到系统预留库存
		if _, err := svc.Collection.SAddSysCastingOrderNum(itemId, orderNum); err != nil {
			log.Log.Errorf("collection_trace: sadd sys casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

	case consts.OP_TYPE_PARADROP:
		// 空投 返还到销售库存
		num, err := svc.Collection.SAddCastingOrderNum(itemId, orderNum)
		if num != 1 || err != nil {
			log.Log.Errorf("collection_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
				itemId, orderNum, err)
		}

		if _, err := svc.Collection.IncrCollectionSaleNumByRds(itemId, -1); err != nil {
			log.Log.Errorf("collection_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", itemId, orderNum, err)
		}
	}
}

// 系统空投藏品
func (svc *CollectionModule) SystemParaDropCollection(itemId string, toMobileNum []string) (int, map[string]int) {
	// key 手机号  val 是否成功 0 失败 1 成功
	res := make(map[string]int, 0)
	for _, mobileNum := range toMobileNum {
		code, orderNum := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, itemId, mobileNum)
		if code != errdef.SUCCESS {
			res[mobileNum] = 0
		} else {
			res[mobileNum] = 1
		}

		if code != errdef.SUCCESS && orderNum > 0 {
			svc.SAddCollectionOrderNum(consts.OP_TYPE_PARADROP, itemId, int64(orderNum))
		}
	}

	collection, err := svc.Collection.GetCollectionByItemId(itemId)
	if err == nil && collection != nil {
		svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
		svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("藏品列表 空投藏品《%s》", collection.CollectionName))
	}

	return errdef.SUCCESS, res
}

// 系统赠送藏品
func (svc *CollectionModule) SystemTransferCollection(itemId string, toMobileNum []string) (int, map[string]int) {
	res := make(map[string]int, 0)
	for _, mobileNum := range toMobileNum {
		code, orderNum := svc.CollectionTransfer(consts.OP_TYPE_TRANSFER, itemId, mobileNum)
		if code != errdef.SUCCESS {
			res[mobileNum] = 0
		} else {
			res[mobileNum] = 1
		}

		if code != errdef.SUCCESS && orderNum > 0 {
			svc.SAddCollectionOrderNum(consts.OP_TYPE_TRANSFER, itemId, int64(orderNum))
		}
	}

	collection, err := svc.Collection.GetCollectionByItemId(itemId)
	if err == nil && collection != nil {
		svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
		svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("赠送藏品《%s》", collection.CollectionName))
	}

	return errdef.SUCCESS, res
}

func (svc *CollectionModule) SingleAirdropCollection(itemId, toItemId, sysId, userName, roleName string) int {
	list, _ := svc.user.GetUserInfoByItemId(itemId)

	stockNum, _ := svc.Collection.SCardCastingOrderNum(toItemId)

	if stockNum <= 0 || stockNum < len(list) {
		log.Log.Errorf("collection_trace: push airDrop event fail, stockNum:%d, list_len:%d, toItemId:%s, err:%s", stockNum, len(list), toItemId)
		return errdef.COLLECTION_STOCK_NOT_ENOUGH
	}

	Xid := util.GetXID()
	for _, val := range list {
		bts, _ := util.JsonFast.Marshal(protocol.AirDropEvent{
			ItemId:    itemId,
			ToItemId:  toItemId,
			MobileNum: val.MobileNum,
			UserId:    val.UserId,
			TotalNum:  len(list),
			Xid:       Xid,
			SysId:     sysId,
			UserName:  userName,
			RoleName:  roleName,
		})

		if err := redisMq.PushAirDropEvent(bts); err != nil {
			log.Log.Errorf("collection_trace: push airDrop event fail, itemId:%s, mobileNum:%s, userId:%s, err:%s", toItemId, val.MobileNum, val.UserId, err)
		}
	}

	return errdef.SUCCESS
}

func (svc *CollectionModule) AirdropNewCollection(opertionUniqueId, toItemId, sysId, userName, roleName string) int {

	info, _ := svc.systemLog.SysemLogInfoBackendByOpertionUniqueId(opertionUniqueId)
	if info == nil {
		log.Log.Errorf("collection_trace: airdrop collection is empty opertionUniqueId:%s", opertionUniqueId)
		return errdef.SYSTEM_LOG_EMPTY
	}

	if info.Source == 2 {
		log.Log.Errorf("collection_trace: SysemLogInfoBackendByOpertionUniqueId fail opertionUniqueId:%s", opertionUniqueId)
		return errdef.COLLECTION_AIRDROP_REPEAT
	}

	key := rdskey.MakeKey(rdskey.COLLECTION_AIR_DROP_LOCK, opertionUniqueId)
	b, err := svc.SetAirCollectionLock(key)

	if !b || err != nil {
		log.Log.Errorf("collection_trace: other admin airdrop,opertionUniqueId:%s, toitemId:%s, b:%v, err:%s", opertionUniqueId, toItemId, b, err)
		return errdef.COLLECTION_OTHER_AIRDROP
	}

	rds := dao.NewRedisDao()
	if _, err := rds.EXPIRE64(key, 300); err != nil {
		log.Log.Errorf("collection_trace: expire airdrop repeat key err:%s", err)
		return errdef.COLLECTION_OTHER_AIRDROP
	}

	list, _ := svc.Collection.GetFailSummaryRecordByOpId(opertionUniqueId)
	stockNum, _ := svc.Collection.SCardCastingOrderNum(toItemId)

	totalNum := len(list)
	if stockNum <= 0 || stockNum < totalNum {
		log.Log.Errorf("collection_trace: push airDrop fail collection event fail, stockNum:%d, list_len:%d, toItemId:%s, err:%s", stockNum, len(list), toItemId)
		return errdef.COLLECTION_STOCK_NOT_ENOUGH
	}

	Xid := util.GetXID()
	for _, val := range list {
		bts, _ := util.JsonFast.Marshal(protocol.AirDropEvent{
			ToItemId:         toItemId,
			MobileNum:        val.MobileNum,
			UserId:           strconv.Itoa(val.UserId),
			TotalNum:         totalNum,
			Xid:              Xid,
			SysId:            sysId,
			UserName:         userName,
			RoleName:         roleName,
			IsNew:            true,
			OpertionUniqueId: opertionUniqueId,
		})

		if err := redisMq.PushAirDropEvent(bts); err != nil {
			log.Log.Errorf("collection_trace: push airDrop fail collection event fail, itemId:%s, mobileNum:%s, userId:%s, err:%s", toItemId, val.MobileNum, val.UserId, err)
		}
	}

	return errdef.SUCCESS
}

func (svc *CollectionModule) AirdropCollection(itemIdList []string, toItemId, sysId, userName, roleName string, count int) int {
	if len(itemIdList) == 0 {
		return errdef.INVALID_PARAMS
	}

	mp := make(map[string]string, 0)
	userList, _ := svc.user.GetUserListByItemId("'" + strings.Join(itemIdList, "','") + "'")
	//log.Log.Infof("userList%+v", userList)
	if len(userList) > 0 {
		for _, userInfo := range userList {
			if userInfo.MobileNum != "" {
				if count == 0 || userInfo.Count >= count && count > 0 {
					mp[userInfo.MobileNum] = userInfo.UserId
				}
			}
		}
	}
	//fmt.Println(mp)
	//log.Log.Infof("mp%+v", mp)

	/*	res := make(map[string]int, 0)
		for mobileNum := range mp {
			code, orderNum := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, toItemId, mobileNum)

			if code != errdef.SUCCESS {
				res[mobileNum] = 0
			} else {
				res[mobileNum] = 1
			}

			if code != errdef.SUCCESS && orderNum > 0 {
				svc.SAddBlindBoxOrderNum(consts.OP_TYPE_PARADROP, toItemId, int64(orderNum))
			}
		}*/

	stockNum, _ := svc.Collection.SCardCastingOrderNum(toItemId)

	if stockNum <= 0 || stockNum < len(mp) {
		log.Log.Errorf("collection_trace: push airDrop event fail, stockNum:%d, list_len:%d, toItemId:%s, err:%s", stockNum, len(mp), toItemId)
		return errdef.COLLECTION_STOCK_NOT_ENOUGH
	}

	Xid := util.GetXID()
	for mobileNum, userId := range mp {
		bts, _ := util.JsonFast.Marshal(protocol.AirDropEvent{
			ItemId:    itemIdList[0],
			ToItemId:  toItemId,
			MobileNum: mobileNum,
			UserId:    userId,
			TotalNum:  len(mp),
			Xid:       Xid,
			SysId:     sysId,
			UserName:  userName,
			RoleName:  roleName,
		})

		if err := redisMq.PushAirDropEvent(bts); err != nil {
			log.Log.Errorf("collection_trace: push airDrop event fail, itemId:%s, mobileNum:%s, userId:%s, err:%s", toItemId, mobileNum, userId, err)
		}
	}
	//for mobileNum, userId := range mp {
	//	bts, _ := util.JsonFast.Marshal(protocol.AirDropEvent{
	//		BlindId:    toItemId,
	//		MobileNum: mobileNum,
	//		UserId:    userId,
	//	})
	//
	//	if err := redisMq.PushAirDropEvent(bts); err != nil {
	//		log.Log.Errorf("collection_trace: push airDrop event fail, itemId:%s, mobileNum:%s, userId:%s, err:%s", toItemId, mobileNum, userId, err)
	//
	//		/*data := &models.SystemLog{
	//			SysId: jwt.,
	//		}
	//
	//		svc.systemLog.AddSystemLog()*/
	//	}
	//}

	return errdef.SUCCESS
}

func (svc *CollectionModule) AirdropUserCollection(userId []string, toItemId string) (int, map[string]int) {

	userList, err := svc.user.GetUserListByIdList("'" + strings.Join(userId, "','") + "'")
	if err != nil {
		log.Log.Errorf("collection_trace: air drop user collection fail, err:%s", err)
		return errdef.USER_LIST_FAIL, nil
	}

	log.Log.Infof("userList:%+v", userList)
	mp := make(map[string]int, 0)
	if len(userList) > 0 {
		for _, userInfo := range userList {
			if userInfo.MobileNum != "" {
				mp[userInfo.MobileNum] = 0
			}
		}
	}
	res := make(map[string]int, 0)

	for mobileNum := range mp {
		code, orderNum := svc.CollectionTransfer(consts.OP_TYPE_PARADROP, toItemId, mobileNum)

		if code != errdef.SUCCESS {
			res[mobileNum] = 0
		} else {
			res[mobileNum] = 1
		}

		if code != errdef.SUCCESS && orderNum > 0 {
			svc.SAddCollectionOrderNum(consts.OP_TYPE_PARADROP, toItemId, int64(orderNum))
		}
	}

	return errdef.SUCCESS, res
}

// 转赠/空投 藏品
//func (svc *CollectionModule) CollectionTransfer(opType int, itemId, mobileNum string) (int, int) {
//	if err := svc.Engine.Begin(); err != nil {
//		return errdef.ERROR, 0
//	}
//
//	collection, err := svc.Box.GetBlindBoxByItemId(itemId)
//	if err != nil {
//		log.Log.Errorf("collection_trace: get collection by itemId:%s", itemId)
//		svc.Engine.Rollback()
//		return errdef.COLLECTION_INFO_FAIL, 0
//	}
//
//	if collection == nil {
//		log.Log.Errorf("collection_trace: collection not found, itemId:%s", itemId)
//		svc.Engine.Rollback()
//		return errdef.COLLECTION_NOT_EXISTS, 0
//	}
//
//	toUser, err := svc.user.FindUserByPhone(mobileNum)
//	if err != nil {
//		log.Log.Errorf("user_trace: find user by phone fail, mobileNum:%s, err:%s", mobileNum, err)
//		svc.Engine.Rollback()
//		return errdef.ERROR, 0
//	}
//
//	if toUser == nil {
//		log.Log.Errorf("collection_trace: find user by mobileNum fail, mobileNum:%s, err:%s", mobileNum, err)
//		svc.Engine.Rollback()
//		return errdef.USER_INFO_FAIL, 0
//	}
//
//	if toUser.UserHash == "" {
//		log.Log.Errorf("collection_trace: userHash is empty, mobileNum:%s, userHash:%s,", mobileNum, toUser.UserHash)
//		svc.Engine.Rollback()
//		return errdef.USER_INVALID_HASH, 0
//	}
//
//	var (
//		orderNum, transferType, recordType, msgType int
//		topic, actionName                           string
//		eventType                                   int32
//	)
//	switch opType {
//	case consts.OP_TYPE_TRANSFER:
//		// 随机获取一个系统预留的藏品序号
//		orderNum, err = svc.Box.SPopSysCastingOrderNum(collection.BlindId)
//		if err != nil {
//			log.Log.Errorf("collection_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.BlindId, err)
//			svc.Engine.Rollback()
//			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0
//		}
//
//		// 更新系统预留藏品库存
//		affected, err := svc.Box.UpdateSysCollectionStock(collection.BlindId, 1)
//		if affected != 1 || err != nil {
//			log.Log.Errorf("collection_trace: update sys stock info fail, itemId:%s, err:%s, affected:%d",
//				collection.BlindId, err, affected)
//			svc.Engine.Rollback()
//			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
//		}
//
//		transferType = consts.TRANSFER_TYPE
//		recordType = int(consts.TYPE_PRESENT)
//		topic = "赠送藏品"
//		actionName = "赠予"
//		msgType = int(consts.MSG_TYPE_GIVE_COLLECTION_NOTIFY)
//		eventType = consts.EVENT_TRANSFER_COLLECTION
//	case consts.OP_TYPE_PARADROP:
//		// 随机获取一个销售的藏品序号
//		orderNum, err = svc.Box.SPopCastingOrderNum(collection.BlindId)
//		if err != nil {
//			log.Log.Errorf("collection_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.BlindId, err)
//			svc.Engine.Rollback()
//			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0
//		}
//
//		// todo: 空投取的销售库存 是否应增加销量？
//		if _, err := svc.Box.IncrCollectionSaleNumByRds(collection.BlindId, 1); err != nil {
//			log.Log.Errorf("collection_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", collection.BlindId, orderNum, err)
//			svc.Engine.Rollback()
//			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
//		}
//
//		transferType = consts.PARADROP_TYPE
//		recordType = int(consts.TYPE_PARADROP)
//		topic = "空投藏品"
//		actionName = "空投"
//		msgType = int(consts.MSG_TYPE_PARADROP_COLLECTION_NOTIFY)
//		eventType = consts.EVENT_PARADROP_COLLECTION
//	default:
//		log.Log.Errorf("collection_trace: invalid opType, opType:%d", opType)
//		svc.Engine.Rollback()
//		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0
//	}
//
//	// 获取藏品铸造信息
//	detail, err := svc.Box.GetCastingInfoByOrderNum(collection.BlindId, orderNum)
//	if detail == nil || err != nil {
//		log.Log.Errorf("collection_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
//			collection.BlindId, orderNum, err)
//		svc.Engine.Rollback()
//		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
//	}
//
//	if detail.OwnerType != consts.OWNER_TYPE_DEV {
//		log.Log.Errorf("collection_trace: ownerType not develop, itemId:%s, orderNum:%d, mobileNum:%s, ownerType:%d",
//			collection.BlindId, orderNum, toUser.MobileNum, detail.OwnerType)
//		svc.Engine.Rollback()
//		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
//	}
//
//	txHash := ""
//	if config.Global.CanReqBlockChain {
//		// 请求区块链进行转赠
//		resp, err := blockchain.BlockChain.Transfer(config.Global.BlockChainDevUserHash, toUser.UserHash, detail.BlindHash,
//			config.Global.BlockChainDevSecret, time.Now().Unix())
//		if err != nil {
//			log.Log.Errorf("collection_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
//				config.Global.BlockChainDevUserHash, toUser.UserHash, detail.BlindHash, config.Global.BlockChainDevSecret, err)
//			svc.Engine.Rollback()
//			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
//		}
//
//		if resp != nil {
//			if resp.Code != 200 {
//				log.Log.Errorf("collection_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, "+
//					"err:%s, resp:%+v", config.Global.BlockChainDevUserHash, toUser.UserHash, detail.BlindHash, config.Global.BlockChainDevSecret, err, resp)
//				svc.Engine.Rollback()
//				return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
//			}
//
//			txHash = resp.Data.TxHash
//		}
//	}
//
//	now := int(time.Now().Unix())
//	record := &models.NftCirculationRecord{
//		UserId:       detail.OwnerId,
//		ToUserId:     toUser.UserId,
//		RecordType:   recordType,
//		CreateAt:     now,
//		UpdateAt:     now,
//		CastingId:    detail.Id,
//		OperatorType: transferType,
//		TransferHash: txHash,
//	}
//
//	// 添加转赠/空投 记录
//	if _, err := svc.Box.AddTransferRecord(record); err != nil {
//		log.Log.Errorf("collection_trace: add transfer record fail, toUserId:%s, id:%s, err:%s", toUser.UserId, detail.Id, err)
//		svc.Engine.Rollback()
//		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
//	}
//
//	cols := "owner_id, receive_at, status, owner_type"
//	condition := fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, blockchain.DEVELOP_USER_ID)
//	detail.ReceiveAt = now
//	detail.OwnerId = toUser.UserId
//	detail.Status = consts.IN_USED
//	detail.OwnerType = toUser.AccountType
//	// 更改拥有者
//	if _, err := svc.Box.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
//		log.Log.Errorf("collection_trace: update collection owned fail, toUid:%s, id:%s, err:%s",
//			toUser.UserId, detail.Id, err)
//		svc.Engine.Rollback()
//		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum
//	}
//
//	if _, err := svc.notify.AddMsgNotify(now, msgType, toUser.UserId,
//		fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, "Animeta", actionName, collection.CollectionName), topic); err != nil {
//		log.Log.Errorf("redisMq_trace: add transfer msg fail, userId:%s, itemId:%s, err:%s", toUser.UserId,
//			collection.BlindId, err)
//		svc.Engine.Rollback()
//		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum
//	}
//
//	svc.Engine.Commit()
//
//	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.TransferEventInfo("Animeta",
//		collection.BlindId, actionName, msgType), eventType, now), config.Global.PulsarPushTopic,
//		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
//		log.Log.Errorf("collection_trace: push transfer event fail, toUserId:%s, userId:%s, itemId:%s, itemNo:%s, err:%s", toUser.UserId,
//			toUser.UserId, detail.BlindId, detail.BlindNo, err)
//	}
//
//	return errdef.SUCCESS, orderNum
//}

// 转赠/空投 藏品
func (svc *CollectionModule) CollectionTransfer(opType int, itemId, mobileNum string) (int, int) {
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR, 0
	}

	collection, err := svc.Collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId:%s", itemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_INFO_FAIL, 0
	}

	if collection == nil {
		log.Log.Errorf("collection_trace: collection not found, itemId:%s", itemId)
		svc.Engine.Rollback()
		return errdef.COLLECTION_NOT_EXISTS, 0
	}

	toUser, err := svc.user.FindUserByPhone(mobileNum)
	if toUser == nil || err != nil {
		log.Log.Errorf("collection_trace: find user by mobileNum fail, mobileNum:%s, err:%s", mobileNum, err)
		svc.Engine.Rollback()
		return errdef.USER_INFO_FAIL, 0
	}

	if toUser.UserHash == "" {
		log.Log.Errorf("collection_trace: userHash is empty, mobileNum:%s, userHash:%s,", mobileNum, toUser.UserHash)
		svc.Engine.Rollback()
		return errdef.USER_INVALID_HASH, 0
	}

	var (
		orderNum, transferType, recordType, msgType int
		topic, actionName                           string
		eventType                                   int32
	)
	switch opType {
	case consts.OP_TYPE_TRANSFER:
		// 随机获取一个系统预留的藏品序号
		orderNum, err = svc.Collection.SPopSysCastingOrderNum(collection.ItemId)
		if err != nil {
			log.Log.Errorf("collection_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0
		}

		// 更新系统预留藏品库存
		affected, err := svc.Collection.UpdateSysCollectionStock(collection.ItemId, 1)
		if affected != 1 || err != nil {
			log.Log.Errorf("collection_trace: update sys stock info fail, itemId:%s, err:%s, affected:%d",
				collection.ItemId, err, affected)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
		}

		transferType = consts.TRANSFER_TYPE
		recordType = int(consts.TYPE_PRESENT)
		topic = "赠送藏品"
		actionName = "赠予"
		msgType = int(consts.MSG_TYPE_GIVE_COLLECTION_NOTIFY)
		eventType = consts.EVENT_TRANSFER_COLLECTION
	case consts.OP_TYPE_PARADROP:
		// 随机获取一个销售的藏品序号
		orderNum, err = svc.Collection.SPopCastingOrderNum(collection.ItemId)
		if err != nil {
			log.Log.Errorf("collection_trace: spop casting orderNum fail, itemId:%s, err:%s", collection.ItemId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0
		}

		// todo: 空投取的销售库存 是否应增加销量？
		if _, err := svc.Collection.IncrCollectionSaleNumByRds(collection.ItemId, 1); err != nil {
			log.Log.Errorf("collection_trace: incr collection saleNum fail, itemId:%s, orderNum:%s, err:%s", collection.ItemId, orderNum, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
		}

		transferType = consts.PARADROP_TYPE
		recordType = int(consts.TYPE_PARADROP)
		topic = "空投藏品"
		actionName = "空投"
		msgType = int(consts.MSG_TYPE_PARADROP_COLLECTION_NOTIFY)
		eventType = consts.EVENT_PARADROP_COLLECTION
	default:
		log.Log.Errorf("collection_trace: invalid opType, opType:%d", opType)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, 0
	}

	// 获取藏品铸造信息
	detail, err := svc.Collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("collection_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
	}

	if detail.OwnerType != consts.OWNER_TYPE_DEV {
		log.Log.Errorf("collection_trace: ownerType not develop, itemId:%s, orderNum:%d, mobileNum:%s, ownerType:%d",
			collection.ItemId, orderNum, toUser.MobileNum, detail.OwnerType)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
	}

	now := int(time.Now().Unix())
	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))

	items, err := svc.Collection.GetNotReqBlockchainItem()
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
	if _, err := svc.Collection.AddTransferRecord(record); err != nil {
		log.Log.Errorf("collection_trace: add transfer record fail, toUserId:%s, id:%s, err:%s", toUser.UserId, detail.Id, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
	}

	cols := "owner_id, receive_at, status, owner_type"
	condition := fmt.Sprintf("id=%d AND owner_id=%s", detail.Id, blockchain.DEVELOP_USER_ID)
	detail.ReceiveAt = now
	detail.OwnerId = toUser.UserId
	detail.Status = consts.IN_USED
	detail.OwnerType = toUser.AccountType
	// 更改拥有者
	if _, err := svc.Collection.UpdateCollectionCastingInfo(cols, condition, detail); err != nil {
		log.Log.Errorf("collection_trace: update collection owned fail, toUid:%s, id:%s, err:%s",
			toUser.UserId, detail.Id, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum
	}

	if _, err := svc.notify.AddMsgNotify(now, msgType, toUser.UserId,
		fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, "Animeta", actionName, collection.CollectionName), topic); err != nil {
		log.Log.Errorf("redisMq_trace: add transfer msg fail, userId:%s, itemId:%s, err:%s", toUser.UserId,
			collection.ItemId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL, orderNum
	}

	if config.Global.CanReqBlockChain && opId != "" {
		// 请求区块链进行发放
		avataModel := avata.NewAvataModel()
		// 请求区块链进行转赠
		resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, config.Global.BlockChainDevUserHash,
			toUser.UserHash, detail.ItemHash, opId)
		if err != nil {
			log.Log.Errorf("collection_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s",
				config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum

		}

		if resp.StatusCode != 200 {
			log.Log.Errorf("collection_trace: blockChain transfer fail, userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, "+
				"err:%s, msg:%s", config.Global.BlockChainDevUserHash, toUser.UserHash, detail.ItemHash, config.Global.BlockChainClassId, err, resp.Status)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL, orderNum
		}

	}

	svc.Engine.Commit()

	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.TransferEventInfo("Animeta",
		collection.ItemId, actionName, msgType), eventType, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("collection_trace: push transfer event fail, toUserId:%s, userId:%s, itemId:%s, itemNo:%s, err:%s", toUser.UserId,
			toUser.UserId, detail.ItemId, detail.ItemNo, err)
	}

	return errdef.SUCCESS, orderNum
}

// 取消铸造
func (svc *CollectionModule) CancelCast(param *mcollection.CancelCast) int {
	collection, err := svc.Collection.GetCollectionByDb(param.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId:%s", param.ItemId)
		return errdef.COLLECTION_INFO_FAIL
	}

	if collection == nil {
		log.Log.Errorf("collection_trace: collection not found, itemId:%s", param.ItemId)
		return errdef.COLLECTION_NOT_EXISTS
	}

	// 3 表示已取消
	collection.HasCast = 3
	collection.UpdateAt = int(time.Now().Unix())
	str, _ := util.JsonFast.MarshalToString(collection)
	mp, err := util.JsonStringToMap(str)
	if err != nil {
		log.Log.Errorf("collection_trace: update collection fail, itemId:%s, err:%s", collection.ItemId, err)
		return errdef.ERROR
	}

	cols := "has_cast, update_at"
	if _, err := svc.Collection.UpdateCollection(collection.Id, cols, mp); err != nil {
		log.Log.Errorf("collection_trace: update collection fail, itemId:%s", collection.ItemId)
		return errdef.COLLECTION_CANCEL_CAST_FAIL
	}

	if err := svc.Collection.RecordCancelCollection(collection.ItemId); err != nil {
		log.Log.Errorf("collection_trace: record cancel collection fail, itemId:%s", collection.ItemId)
		return errdef.COLLECTION_CANCEL_CAST_FAIL
	}

	return errdef.SUCCESS
}

// 请求区块链获取铸造结果
//func (svc *CollectionModule) GetCastingResult(itemId string) (int, bool) {
//	//code, num := svc.GetCastingRes(itemId)
//	//if code != errdef.SUCCESS {
//	//	return code, false
//	//}
//	//
//	//return svc.UpdateCastingStatus(itemId, num)
//	collection, err := svc.Box.GetBlindBoxByItemId(itemId)
//	if err != nil {
//		return errdef.COLLECTION_INFO_FAIL, false
//	}
//
//	if collection == nil {
//		return errdef.COLLECTION_NOT_EXISTS, false
//	}
//
//	if collection.HasCast != 4 {
//		return errdef.SUCCESS, false
//	}
//
//	return errdef.SUCCESS, true
//}

// 获取铸造结果
func (svc *CollectionModule) GetCastingRes(itemId string) (int, int) {
	res, err := blockchain.BlockChain.GetCastingResult(itemId, time.Now().Unix())
	if err != nil {
		log.Log.Errorf("collection_trace: get blockChain casting result fail, itemId:%s, err:%s", itemId, err)
		return errdef.COLLECTION_CASTING_RESULT, 0
	}

	if res.Code != 200 {
		log.Log.Errorf("collection_trace: get blockChain casting result fail, itemId:%s, msg: %s", itemId, res.Msg)
		return errdef.COLLECTION_CASTING_RESULT, 0
	}

	log.Log.Infof("collection_trace: blockChain casting result:%+v", res)
	return errdef.SUCCESS, res.Data.Number
}

func (svc *CollectionModule) UpdateCastingStatus(itemId string, num int) (int, bool) {
	collection, err := svc.Collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId:%s", itemId)
		return errdef.COLLECTION_INFO_FAIL, false
	}

	if collection == nil {
		log.Log.Errorf("collection_trace: collection not found, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS, false
	}

	if collection.HasCast == 4 {
		return errdef.SUCCESS, true
	}

	stockInfo, err := svc.Collection.GetCollectionStockInfo(collection.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get total casting by itemId fail, itemId:%s, err:%s", collection.ItemId, err)
		return errdef.COLLECTION_CASTING_RESULT, false
	}

	if stockInfo.TotalStock > num {
		log.Log.Errorf("collection_trace: itemId:%s, total:%d, casting num:%d", collection.ItemId, stockInfo.TotalStock, num)
		return errdef.SUCCESS, false
	}

	// 表示铸造完成 更新铸造状态
	if stockInfo.TotalStock <= num {
		log.Log.Infof("collection_trace: casting success, itemId:%s, total:%d, casting num:%d",
			collection.ItemId, stockInfo.TotalStock, num)
		// 更新藏品铸造状态 4表示区块链铸造完成
		collection.HasCast = 4
		collection.UpdateAt = int(time.Now().Unix())
		str, _ := util.JsonFast.MarshalToString(collection)
		mp, err := util.JsonStringToMap(str)
		if err != nil {
			log.Log.Errorf("collection_trace: update collection fail, itemId:%s, err:%s", collection.ItemId, err)
			return errdef.COLLECTION_CASTING_RESULT, false
		}

		cols := "has_cast, update_at"
		if _, err := svc.Collection.UpdateCollection(collection.Id, cols, mp); err != nil {
			log.Log.Errorf("collection_trace: update collection fail, itemId:%s", collection.ItemId)
			return errdef.COLLECTION_CASTING_RESULT, false
		}
	}

	return errdef.SUCCESS, true
}

func (svc *CollectionModule) SetSoldOut(param *mcollection.SetSoldOut) int {
	info, err := svc.Collection.GetCollectionByItemId(param.ItemId)
	if err != nil {
		return errdef.COLLECTION_NOT_EXISTS
	}

	if info.SaleTime > int(time.Now().Unix()) {
		return errdef.COLLECTION_NOT_SOLD
	}

	if err := svc.Collection.SetSoldOutStatus(param.ItemId, param.Status); err != nil {
		return errdef.ERROR
	}

	svc.DelCacheInfo(param.ItemId, fmt.Sprint(param.SeriesId))
	//svc.collection.DelSelectedSeriesByRds(0, 10)
	//svc.collection.DelSelectedSeriesByRds(10, 10)
	//svc.collection.DelSelectedSeriesByRds(0, 5)
	//svc.collection.DelSelectedSeriesByRds(3, 3)
	//svc.collection.DelLatestLaunchListByRds(0, 10)
	//svc.collection.DelLatestLaunchListByRds(10, 10)
	//svc.collection.DelSeriesDetailByRds(fmt.Sprint(param.SeriesId))
	//svc.collection.DelCollectionByRds(param.BlindId)
	return errdef.SUCCESS
}

// 清除主题列表缓存
func (svc *CollectionModule) DelSeriesListCache() {
	total, err := svc.Collection.GetSelectedSeriesTotal()
	if err != nil {
		log.Log.Errorf("collection_trace: del cache info fail, err:%s", err)
	}

	if total > 0 {
		pages := util.PagesInfo(int(total), 1, 10)
		for i := 0; i < pages.Pn; i++ {
			if _, err = svc.Collection.DelSelectedSeriesByRds(i*10, 10); err != nil {
				log.Log.Errorf("collection_trace: del selected series cache fail, err:%s", err)
			}
		}
	}
}

// 清除发售日历列表缓存
func (svc *CollectionModule) DelLatestLaunchListCache() {
	total, err := svc.Collection.GetLatestLaunchTotal(time.Now().Unix())
	if err != nil {
		log.Log.Errorf("collection_trace: get latest lauch total fail, total:%d, err:%s", total, err)
	}

	if total > 0 {
		pages := util.PagesInfo(int(total), 1, 10)
		for i := 0; i < pages.Pn; i++ {
			if _, err = svc.Collection.DelLatestLaunchListByRds(i*10, 10); err != nil {
				log.Log.Errorf("collection_trace: del selected series cache fail, err:%s", err)
			}
		}
	}
}

// 清除藏品列表缓存
func (svc *CollectionModule) DelCollectionListCache() {
	sql := "SELECT count(1) FROM nft_collection WHERE status=0"
	total, err := svc.Collection.GetCollectionTotal(sql)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection total fail, total:%d, err:%s", total, err)
	}

	log.Log.Infof("collection list total:%d", total)
	if total > 0 {
		pages := util.PagesInfo(int(total), 1, 10)
		for i := 0; i < pages.Pn; i++ {
			if _, err = svc.Collection.DelCollectionListCache(i*10, 10); err != nil {
				log.Log.Errorf("collection_trace: del collection list cache fail, err:%s", err)
			}
		}
	}
}

// 清除缓存
func (svc *CollectionModule) DelCacheInfo(itemId, seriesId string) {
	svc.Collection.DelSeriesDetailByRds(fmt.Sprint(seriesId))
	if itemId != "" {
		svc.Collection.DelCollectionByRds(itemId)
	}

	svc.DelSeriesListCache()
	svc.DelLatestLaunchListCache()
	svc.DelCollectionListCache()
}

func (svc *CollectionModule) GetCollectionListByOwnerid(page int, size int, ownerId string) (int, []*mcollection.OwnerCollectionList) {
	offset := (page - 1) * size
	list, err := svc.Collection.GetCollectionListByOwnerid(offset, size, ownerId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection list by owner id fail, err:%s", err)
		return errdef.ERROR, []*mcollection.OwnerCollectionList{}
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.OwnerCollectionList{}
	}

	for _, item := range list {
		collection, err := svc.Collection.GetCollectionByItemId(item.ItemId)
		if collection != nil && err == nil {
			item.CollectionName = collection.CollectionName
			item.CollectionImage = collection.CollectionImage
		}

		item.ReceiveAtStr = time.Unix(int64(item.ReceiveAt), 0).Format(consts.FORMAT_TM)
	}

	//计算itemid 的成本

	return errdef.SUCCESS, list
}

func (svc *CollectionModule) GetSoldOutCollectionByItemId(page int, size int, itemId string, searchType string, keyword string, startTime string, endTime string) (int, []*mcollection.SoldOutCollectionInfo) {
	offset := (page - 1) * size

	timeObj := util.TimeS{}
	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	collection, err := svc.Collection.GetCollectionByItemId(itemId)
	if collection == nil || err != nil {
		log.Log.Errorf("collection_trace: collection not found, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}

	list, err := svc.Collection.GetSoldOutCollectionByItemId(offset, size, collection.CollectionType, itemId, searchType, keyword, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)))

	if err != nil {
		log.Log.Errorf("collection_trace: get soldout collection by itemId fail, err:%s", err)
		return errdef.ERROR, []*mcollection.SoldOutCollectionInfo{}
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.SoldOutCollectionInfo{}
	}

	for _, item := range list {
		item.ReceiveAtStr = time.Unix(int64(item.ReceiveAt), 0).Format(consts.FORMAT_TM)
	}

	return errdef.SUCCESS, list
}

func (svc *CollectionModule) SetSpecial(itemId string, isSpecial int) int {
	collectionInfo, err := svc.Collection.GetCollectionDetail(itemId)

	if err != nil {
		return errdef.COLLECTION_DETAIL_FAIL
	}

	if collectionInfo.DisplayStatus != consts.DISPLAY_STATUS_SOLDOUT {
		return errdef.COLLECTION_SOLD_OUT_STATUS_FAIL
	}

	cols := "is_special"
	mp := make(map[string]interface{})
	mp["is_special"] = isSpecial
	if _, err := svc.Collection.UpdateCollection(collectionInfo.Id, cols, mp); err != nil {
		log.Log.Errorf("collection_trace: set special collection fail, itemId:%s", itemId)
		return errdef.COLLECTION_SET_SPECIAL_FAIL
	}

	return errdef.SUCCESS
}

func (svc *CollectionModule) GetFailSummaryRecordByOpId(opertionUniqueId string) (int, []*mcollection.CollectionSummaryRecord) {

	if opertionUniqueId == "" {
		log.Log.Errorf("collection_trace: get CollectionSummaryRecordBackend fail, opertionUniqueId:%s", opertionUniqueId)
		return errdef.ERROR, []*mcollection.CollectionSummaryRecord{}
	}

	list, err := svc.Collection.GetFailSummaryRecordByOpId(opertionUniqueId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection list fail, err:%s", err)
		return errdef.COLLECTION_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.CollectionSummaryRecord{}
	}

	for _, item := range list {
		item.CreateAtStr = time.Unix(int64(item.CreateAt), 0).Format(consts.FORMAT_TM)
	}
	return errdef.SUCCESS, list
}

// 获取管理后台 空投/转赠总数
func (svc *CollectionModule) GetTransferCollectionListTotal(recordType, itemId, searchType, keyword, startTime, endTime string) int64 {
	if itemId == "" {
		log.Log.Errorf("collection_trace: get GetAirDropCollectionSummarList fail, itemId:%s", itemId)
		return 0
	}

	timeObj := util.TimeS{}
	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	total, err := svc.Collection.GetTransferCollectionListTotal(recordType, itemId, searchType, keyword, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)))
	if err != nil {
		log.Log.Errorf("collection_trace: get collection total fail, err:%s", err)
		return 0
	}

	return total

}

// 获取后台 空投/赠送 藏品记录
func (svc *CollectionModule) GetTransferCollectionList(page, size int, recordType, itemId, searchType, keyword, startTime, endTime string) (int, []*mcollection.AirDropCollectionInfo) {
	offset := (page - 1) * size
	if itemId == "" {
		log.Log.Errorf("collection_trace: get GetAirDropCollectionSummarList fail, itemId:%s", itemId)
		return errdef.ERROR, []*mcollection.AirDropCollectionInfo{}
	}

	timeObj := util.TimeS{}
	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	list, err := svc.Collection.GetTransferCollectionList(offset, size, recordType, itemId, searchType, keyword, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)))
	if err != nil {
		log.Log.Errorf("collection_trace: get collection list fail, err:%s", err)
		return errdef.COLLECTION_AIRDROP_EMPTY, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.AirDropCollectionInfo{}
	}

	for _, item := range list {
		item.ReceiveAtStr = time.Unix(int64(item.ReceiveAt), 0).Format(consts.FORMAT_TM)
	}
	return errdef.SUCCESS, list

}

func (svc *CollectionModule) GetAirDropCollectionSummarList(page, size int, itemId string) (int, []*mcollection.CollectionSummaryRecord) {
	offset := (page - 1) * size
	if itemId == "" {
		log.Log.Errorf("collection_trace: get GetAirDropCollectionSummarList fail, itemId:%s", itemId)
		return errdef.ERROR, []*mcollection.CollectionSummaryRecord{}
	}

	list, err := svc.Collection.GetAirDropCollectionSummarList(offset, size, itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection list fail, err:%s", err)
		return errdef.COLLECTION_AIRDROP_EMPTY, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.CollectionSummaryRecord{}
	}

	for _, item := range list {
		item.CreateAtStr = time.Unix(int64(item.CreateAt), 0).Format(consts.FORMAT_TM)
	}
	return errdef.SUCCESS, list
}

// 组合空投
func (svc *CollectionModule) AirdropCombined(params []string, toItemId string) int {
	count := len(params)
	if count == 0 {
		return errdef.INVALID_PARAMS
	}

	itemIds := "'" + strings.Join(params, "','") + "'"
	fmt.Printf("\n itemIds:%s", itemIds)
	// 获取同时拥有这些藏品的用户
	uList, err := svc.Collection.GetCombinedAirDropUser(itemIds, count)
	if err != nil {
		log.Log.Errorf("collection_trace: get combined airdrop user fail, itemIds:%s, err:%s", itemIds, err)
		return errdef.COLLECTION_COMBINED_AIRDROP_USER
	}

	if len(uList) == 0 {
		log.Log.Error("collection_trace: uList len 0")
		return errdef.SUCCESS
	}

	// 最终发放名额列表
	grantlist := svc.Collection.GetGrantUserList(uList, itemIds)

	// 需空投的总人数
	totalNum := len(grantlist)
	// 查看剩余库存是否足够
	num, err := svc.Collection.SCardCastingOrderNum(toItemId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("collection_trace: scard casting order num fail, err:%s, toItemId:%s", err, toItemId)
		return errdef.COLLECTION_STOCK_INFO_FAIL
	}

	// 剩余库存不足
	if num < totalNum {
		log.Log.Errorf("collection_trace: stock not enough, itemIds:%s, toItemId:%s, curNum:%d, totalNum:%d", itemIds, toItemId, num, totalNum)
		return errdef.COLLECTION_STOCK_NOT_ENOUGH
	}

	xid := util.GetXID()
	opId := "collection_" + toItemId + "_" + fmt.Sprint(xid)
	key := rdskey.MakeKey(rdskey.COLLECTION_AIR_DROP_LOCK, opId)
	b, err := svc.SetAirCollectionLock(key)
	if !b || err != nil {
		log.Log.Errorf("collection_trace: other admin airdrop, opId:%s, toItemId:%s, b:%v, err:%s", opId, toItemId, b, err)
		return errdef.COLLECTION_OTHER_AIRDROP
	}

	rds := dao.NewRedisDao()
	if _, err := rds.EXPIRE64(key, 300); err != nil {
		log.Log.Errorf("collection_trace: expire airdrop repeat key err:%s", err)
		return errdef.COLLECTION_OTHER_AIRDROP
	}

	sysId := jwt.GetUserInfo(svc.context, consts.IDENTIFY)
	userName := jwt.GetUserInfo(svc.context, consts.USER_NAME)
	roleName := jwt.GetUserInfo(svc.context, consts.ROLE_NAME)
	for _, uid := range grantlist {
		userInfo := svc.user.FindUserByUserid(uid)
		if userInfo == nil {
			log.Log.Errorf("collection_trace: find user by userId fail, uid:%s", uid)
			continue
		}

		bts, _ := util.JsonFast.Marshal(protocol.AirDropEvent{
			ItemId:    itemIds,
			ToItemId:  toItemId,
			MobileNum: userInfo.MobileNum,
			UserId:    uid,
			TotalNum:  totalNum,
			Xid:       xid,
			SysId:     sysId,
			UserName:  userName,
			RoleName:  roleName,
		})

		if err := redisMq.PushAirDropEvent(bts); err != nil {
			log.Log.Errorf("collection_trace: push combined airDrop event fail, itemId:%s, toItemId:%s, mobileNum:%s, "+
				"userId:%s, err:%s", itemIds, toItemId, userInfo.MobileNum, userInfo.UserId, err)
		}
	}

	return errdef.SUCCESS
}

// 请求区块链获取铸造结果
func (svc *CollectionModule) GetCastingResult(itemId string) (int, bool) {
	//code, num := svc.GetCastingRes(itemId)
	//if code != errdef.SUCCESS {
	//	return code, false
	//}

	total, err := svc.Collection.GetCastNum(itemId)
	if err != nil {
		return errdef.SUCCESS, false
	}

	return svc.UpdateCastingStatus(itemId, int(total))
}

func (svc *CollectionModule) BlockchainQuery(nftHash string, page, size int) (int, interface{}) {
	offset := (page - 1) * size
	mavata := avata.NewAvataModel()
	result, err := mavata.NftHistoryQuery(config.Global.BlockChainClassId, nftHash, "DATE_DESC", fmt.Sprint(offset), fmt.Sprint(size), "")
	if err != nil {
		return errdef.ERROR, nil
	}

	if result == nil {
		log.Log.Errorf("collection_trace: history query fail, nftId:%s", nftHash)
		return errdef.ERROR, nil
	}

	if result.StatusCode != 200 {
		log.Log.Error("collection_trace: history query fail, msg:" + result.Status)
		return errdef.ERROR, nil
	}

	return errdef.SUCCESS, result.Data
}

func (svc *CollectionModule) DestructionCollection(itemId string) int {
	collectionInfo, err := svc.Collection.GetCollectionDetail(itemId)
	if err != nil {
		return errdef.COLLECTION_DETAIL_FAIL
	}

	if collectionInfo.HasCast != 4 {
		return errdef.COLLECTION_DETAIL_FAIL
	}

	if _, err := svc.Engine.Where("is_delete=0 AND item_id=?", itemId).Update(&models.NftCollectionCasting{
		IsDelete: 1,
	}); err != nil {
		log.Log.Errorf("collection_trace: destruction fail, err:%s", err)
		return errdef.ERROR
	}

	if _, err := svc.Engine.Where("is_delete=0 AND item_id=?", itemId).Update(&models.NftCollection{
		IsDelete: 1,
	}); err != nil {
		log.Log.Errorf("collection_trace: update collection delete status fail, itemId:%s, err:%s", itemId, err)
		//return errdef.ERROR
	}

	svc.Collection.DelCollectionByRds(itemId)

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_DELETE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("批量销毁藏品《%s》 藏品id：%s", collectionInfo.CollectionName, itemId))

	return errdef.SUCCESS
}
