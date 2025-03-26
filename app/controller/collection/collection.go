package collection

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mconfigure"
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/models/mdraw"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/msale"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strconv"
	"strings"
	"time"
)

type CollectionModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	collection *mcollection.CollectionModel
	user       *muser.UserModel
	notify     *mnotify.NotifyModel
	config     *mconfigure.ConfigModel
	draw       *mdraw.DrawModel
	coupon     *mcoupon.CouponModel
	sale       *msale.SaleModel
}

func New(c *gin.Context) CollectionModule {
	socket := dao.AppEngine.NewSession()
	return CollectionModule{
		context:    c,
		collection: mcollection.NewCollectionModel(socket),
		user:       muser.NewUserModel(socket),
		notify:     mnotify.NewNotifyModel(socket),
		config:     mconfigure.NewConfigModel(socket),
		draw:       mdraw.NewDrawModel(),
		coupon:     mcoupon.NewCouponModel(socket),
		sale:       msale.NewSaleModel(socket),
		Engine:     socket,
	}
}

func (svc *CollectionModule) GetCollectionSeries(page, limit, isReview int) (int, []*mcollection.SeriesInfo) {

	offset := (page - 1) * limit
	if isReview == 0 {
		slist, err := svc.collection.GetSelectedSeriesByRds(offset, limit, isReview)
		if slist != nil && err == nil {
			log.Log.Infof("load in rds cache")
			return errdef.SUCCESS, slist
		}
	}

	list, err := svc.collection.GetSelectedSeriesByDb(offset, limit, isReview)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection series fail, err:%s", err)
		return errdef.COLLECTION_GET_SERIES_FAIL, []*mcollection.SeriesInfo{}
	}

	if list == nil {
		return errdef.SUCCESS, []*mcollection.SeriesInfo{}
	}

	for _, item := range list {
		clist, err := svc.collection.GetCollectionInfoBySeries(item.Id)
		if err != nil {
			log.Log.Errorf("collection_trace: get collection sale tm fail, seriesId:%s, err:%s", item.Id, err)
		}

		if len(clist) > 0 {
			count := 0
			now := int(time.Now().Unix())
			for _, val := range clist {
				if item.LabelType == 0 {
					// 获取标签展示类型
					item.LabelType = svc.GetLabelType(val.CollectionType)
				}

				// 优先判断后台设置的藏品售罄状态
				status, err := svc.collection.GetSoldOutStatus(val.ItemId)
				if status == 1 && err == nil {
					count++
					continue
				}

				// 后台未设置售罄状态
				if status == 0 {
					// 查询售卖数量
					stockInfo, err := svc.collection.GetCollectionStockInfo(val.ItemId)
					if err != nil {
						log.Log.Errorf("collection_trace: get collection stockInfo fail, err:%s", err)
					}

					if stockInfo != nil {
						// 查询销量
						saleNum, err := svc.collection.GetCollectionSaleNumByRds(val.ItemId)
						if err == nil && saleNum >= int64(stockInfo.Stock) {
							count++
							continue
						}
					}
				}
				// 获取最小 开售时间
				if item.SaleTime == 0 || val.SaleTime < item.SaleTime {
					item.SaleTime = val.SaleTime
				}

				// 获取最小 开始预约时间
				if item.BeginAppointmentTm == 0 || item.BeginAppointmentTm > val.BeginAppointmentTm {
					item.BeginAppointmentTm = val.BeginAppointmentTm
				}

				// 获取最小 结束预约时间
				if item.EndAppointmentTm == 0 || item.EndAppointmentTm > val.EndAppointmentTm {
					item.EndAppointmentTm = val.EndAppointmentTm
				}

			}

			// 开始预约时间 > 当前时间 表示待预约
			if item.BeginAppointmentTm > now {
				item.SeriesStatus = 4
			}

			// 开始预约时间 <= 当前时间 && 结束预约时间 > 当前时间 表示在预约时间内
			if item.BeginAppointmentTm <= now && item.EndAppointmentTm > now {
				item.SeriesStatus = 3
			}

			// 结束预约时间 <= 当前时间 表示已过预约时间 即将开售
			if item.EndAppointmentTm <= now && item.EndAppointmentTm != 0 {
				item.SeriesStatus = 2
			}

			// 如果发售时间 <= 当前时间 表示发售中
			if item.SaleTime <= now {
				item.SeriesStatus = 1
			}

			// 如果主题下藏品数量 == 已售罄的藏品数量 表示该主题下藏品均已售罄
			if len(clist) == count {
				item.Soldout = 1
				item.SeriesStatus = 5
			}

			count = 0
		} else {
			// 主题下无藏品 售罄状态
			item.Soldout = 1
			item.SeriesStatus = 5
		}

		//if item.Soldout != 1 {
		//	count, err := svc.collection.GetSalesInfoBySeries(item.Id)
		//	if err != nil {
		//		log.Log.Errorf("collection_trace: get sales info fail, err:%s", err)
		//		continue
		//	}
		//
		//	item.Soldout = 0
		//	if count == 0 {
		//		item.Soldout = 1
		//	}
		//}

		// 如果后台设置了 主题状态 以后台设置为准
		if item.DisplayStatus > 0 {
			item.SeriesStatus = item.DisplayStatus
		}
	}

	svc.collection.SetSelectedSeriesToRds(offset, limit, isReview, list)

	return errdef.SUCCESS, list
}

// 获取标签展示类型
func (svc *CollectionModule) GetLabelType(collectionType int) int {
	switch collectionType {
	case consts.COLLECTION_TYPE_AIRDROP:
		return consts.LABEL_TYPE_AIRDROP
	}

	return 0
}

// 获取app首页推荐的banner 默认取10条
func (svc *CollectionModule) GetRecommendBanners() []*mconfigure.Banner {
	banners := svc.config.GetRecommendBanners(int32(consts.HOMEPAGE_BANNERS), time.Now().Unix(), 0, 10)
	if len(banners) == 0 {
		return []*mconfigure.Banner{}
	}

	return banners
}

// 主题系列详情
func (svc *CollectionModule) GetSeriesDetail(seriesId string) (int, *mcollection.SeriesDetail) {
	rdsDetail, err := svc.collection.GetSeriesDetailByRds(seriesId)
	if rdsDetail != nil && err == nil {
		log.Log.Info("load series detail by redis")
		if len(rdsDetail.Goods) > 0 {
			now := int(time.Now().Unix())
			// 获取藏品最新状态和 剩余时长
			for _, item := range rdsDetail.Goods {

				item.RemainDuration = svc.GetSaleRemainTm(now, item.SaleTime)
				item.AppointmentRemain = svc.GetAppointmentRemainTm(now, item.BeginAppointmentTm)
				item.AdvancePurchaseRemain = svc.GetAdvancePurchaseRemainTm(now, item.HasActivity, item.AdvancePurchaseTm)
				item.CollectionStatus = svc.GetCollectionStatus(item.BeginAppointmentTm, item.EndAppointmentTm,
					item.SaleTime, now, item.AdvancePurchaseTm, item.HasActivity)
				//item.EndAssistRemain = svc.GetEndAssistRemainTm(now, item.HasActivity, item.EndAppointmentTm)
				svc.GetCollectionSalesInfo(item)
			}
		}

		return errdef.SUCCESS, rdsDetail
	}

	info, err := svc.collection.GetSeriesById(seriesId)
	if err != nil {
		log.Log.Errorf("collection_trace: get series by id fail, err:%s", err)
		return errdef.COLLECTION_SERIES_INFO_FAIL, nil
	}

	if info == nil {
		return errdef.COLLECTION_SERIES_NOT_EXISTS, nil
	}

	condition := fmt.Sprintf("series_id=%s AND status=0", seriesId)
	list, err := svc.collection.GetCollectionListByCondition(condition, 0, 0)
	if err != nil {
		return errdef.COLLECTION_LIST_BY_SERIES_FAIL, nil
	}

	resp := &mcollection.SeriesDetail{
		SeriesName:      info.SeriesName,
		Id:              fmt.Sprint(info.Id),
		BackgroundImage: info.BackgroundImage,
		SeriesDetail:    info.Introduction,
		Count:           len(list),
		Prvurl:          info.SeriesCover,
		ShareUrl:        fmt.Sprintf("%s%d", config.Global.SeriesShareUrl, info.Id),
	}

	creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(info.CreatorId))
	if err != nil {
		log.Log.Errorf("collection_trace: get creator info fail, creatorId:%s, err:%s", info.CreatorId, err)
	}

	if creator != nil {
		resp.Developer = creator.CreatorName
		resp.Devurl = creator.CreatorAvatar
	}

	if len(list) == 0 {
		resp.Goods = make([]*mcollection.CollectionInfo, 0)
		return errdef.SUCCESS, resp
	}

	resp.Goods = make([]*mcollection.CollectionInfo, len(list))
	for index, item := range list {
		collection := svc.CollectionInfoResp(item)
		resp.Goods[index] = collection
	}

	svc.collection.SetSeriesDetailToRds(seriesId, resp)

	return errdef.SUCCESS, resp
}

// 获取发售剩余时长
func (svc *CollectionModule) GetSaleRemainTm(now, saleTime int) int {
	remainDuration := saleTime - now
	if remainDuration < 0 {
		remainDuration = 0
	}

	return remainDuration
}

// 获取预约剩余时长
func (svc *CollectionModule) GetAppointmentRemainTm(now, beginAppointmentTm int) int {
	appointmentRemain := beginAppointmentTm - now
	if appointmentRemain < 0 {
		appointmentRemain = 0
	}

	return appointmentRemain
}

// 结束助力/结束预约 剩余时长
func (svc *CollectionModule) GetEndAssistRemainTm(now, hasActivity, endTm int) int {
	var remain int
	//if hasActivity == 1 {
	remain = endTm - now
	if remain < 0 {
		remain = 0
	}
	//}

	return remain
}

// 获取提前购剩余时长
func (svc *CollectionModule) GetAdvancePurchaseRemainTm(now, hasActivity, advancePurchaseTm int) int {
	var remain int
	if hasActivity == 1 {
		remain = advancePurchaseTm - now
		if remain < 0 {
			remain = 0
		}
	}

	return remain
}

func (svc *CollectionModule) CollectionInfoResp(item *models.NftCollection) *mcollection.CollectionInfo {
	collection := &mcollection.CollectionInfo{
		CollectionImage:    item.CollectionImage,
		CollectionName:     item.CollectionName,
		ItemId:             item.ItemId,
		SaleTime:           item.SaleTime,
		CurPrice:           fmt.Sprintf("%.2f", float64(item.CurPrice)/100),
		Datestring:         time.Unix(int64(item.SaleTime), 0).Format(consts.FORMAT_DATE),
		Timestring:         time.Unix(int64(item.SaleTime), 0).Format(consts.FORMAT_HOUR),
		DynamicImg:         item.DynamicImg,
		SellingPoint:       item.SellingPoint,
		BeginAppointmentTm: item.BeginAppointmentTm,
		EndAppointmentTm:   item.EndAppointmentTm,
		HasActivity:        item.HasActivity,
		AdvancePurchaseTm:  item.AdvancePurchaseTm,
		ActivityId:         item.ActivityId,
		IapProductId:       item.IapProductId,
		Release:            item.SaleTime,
		CollectionType:     item.CollectionType,
	}

	now := int(time.Now().Unix())

	switch item.MediaType {
	case 0:
		collection.ShowType = "3D"
	case 1:
		collection.ShowType = "2D"
	case 2:
		collection.ShowType = "VIDEO"
	case 3:
		collection.ShowType = "AUDIO"
	}

	creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(item.CreatorId))
	if err != nil {
		log.Log.Errorf("collection_trace: get creator info fail, creatorId:%d, err:%s", item.CreatorId, err)
	}

	if creator != nil {
		collection.CreatorName = creator.CreatorName
		collection.CreatorAvatar = creator.CreatorAvatar
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(item.TagId))
	if err != nil {
		log.Log.Errorf("collection_trace: get tag info fail, tagId:%d, err:%s", item.TagId, err)
	}

	if tag != nil {
		collection.Tag = tag.TagName
	}

	condition := fmt.Sprintf("level_num=%d AND level_type=0", item.LevelNum)
	level, err := svc.config.GetNftLevel(condition)
	if err != nil {
		log.Log.Errorf("collection_trace: get nft level fail, itemId:%s, err:%s", item.ItemId, err)
	}

	if level != nil {
		collection.LevelInfo = &mcollection.LevelInfo{
			LevelNum:  level.LevelNum,
			LevelName: level.LevelName,
			IconUrl:   level.IconUrl,
		}
	}

	collection.RemainDuration = svc.GetSaleRemainTm(now, item.SaleTime)
	collection.AppointmentRemain = svc.GetAppointmentRemainTm(now, item.BeginAppointmentTm)
	//collection.EndAssistRemain = svc.GetEndAssistRemainTm(now, item.HasActivity, item.EndAppointmentTm)
	collection.AdvancePurchaseRemain = svc.GetAdvancePurchaseRemainTm(now, item.HasActivity, item.AdvancePurchaseTm)
	collection.CollectionStatus = svc.GetCollectionStatus(item.BeginAppointmentTm, item.EndAppointmentTm, item.SaleTime,
		now, item.AdvancePurchaseTm, item.HasActivity)
	svc.GetCollectionSalesInfo(collection)
	return collection
}

// 获取藏品销售信息
func (svc *CollectionModule) GetCollectionSalesInfo(collection *mcollection.CollectionInfo) {
	stockInfo, err := svc.collection.GetCollectionStockInfo(collection.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", collection.ItemId, err)
	}

	if stockInfo != nil {
		//log.Log.Errorf("collection_trace: err:%s", err)
		collection.Stock = stockInfo.Stock
		// 默认未开售
		collection.RemainCount = stockInfo.Stock - stockInfo.PurchasedNum
		collection.SoldNum = stockInfo.PurchasedNum
		// 未开售
		if collection.SaleTime < int(time.Now().Unix()) {
			// 已开售
			saleNum, err := svc.collection.GetCollectionSaleNumByRds(collection.ItemId)
			if err == nil && saleNum > 0 {
				stock := stockInfo.Stock
				if int(saleNum) >= stock {
					collection.RemainCount = 0
					collection.SoldNum = stockInfo.Stock
					collection.CollectionStatus = 5
				}

				if int(saleNum) < stock {
					collection.RemainCount = stock - int(saleNum)
					collection.SoldNum = int(saleNum)
				}
			}

		}
	}

	status, err := svc.collection.GetSoldOutStatus(collection.ItemId)
	if status == 1 && err == nil {
		collection.CollectionStatus = 5
		collection.RemainCount = 0
		collection.SoldNum = collection.Stock
	}
}

func (svc *CollectionModule) GetCollectionSimpleInfoByItemId(itemId string) (int, *mcollection.CollectionSimple) {
	detail, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId fail, itemId:%s, err:%s", itemId, err)
		return errdef.COLLECTION_DETAIL_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("collection_trace: detail is nil, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}

	collection := &mcollection.CollectionSimple{
		Name:           detail.CollectionName,
		ItemId:         detail.ItemId,
		Details:        detail.CollectionDetail,
		Roty1:          detail.YMin,
		Roty2:          detail.YMax,
		PrvModel:       detail.Display3d,
		MediaUrl:       detail.MediaUrl,
		Prvurl:         detail.CollectionImage,
		DynamicImg:     detail.DynamicImg,
		SellingPoint:   detail.SellingPoint,
		CreateAt:       detail.CreateAt,
		CollectionType: detail.CollectionType,
		ShareContent:   detail.ShareContent,
		ContractAddr:   consts.CONTRACT_ADDR,
	}

	if detail.Params3d != "" {
		if err := util.JsonFast.UnmarshalFromString(detail.Params3d, &collection.Params3d); err != nil {
			log.Log.Errorf("collection_trace: unmarshal params3d fail, err:%s", err)
		}
	}

	switch detail.MediaType {
	case 0:
		// 纯3D
		collection.Type = "3D"
	case 1:
		// 图片
		collection.Type = "2D"
	case 2:
		// 视频
		collection.Type = "VIDEO"
	case 3:
		// 音频
		collection.Type = "AUDIO"
	}

	creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(detail.CreatorId))
	if err != nil {
		log.Log.Errorf("collection_trace: get creator info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if creator != nil {
		collection.Developer = creator.CreatorName
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(detail.TagId))
	if err != nil {
		log.Log.Errorf("collection_trace: get tag info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if tag != nil {
		collection.Tag = tag.TagName
	}

	stockInfo, err := svc.collection.GetCollectionStockInfo(detail.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", detail.ItemId, err)
	}

	condition := fmt.Sprintf("level_num=%d AND level_type=0", detail.LevelNum)
	level, err := svc.config.GetNftLevel(condition)
	if err != nil {
		log.Log.Errorf("collection_trace: get nft level fail, itemId:%s, err:%s", detail.ItemId, err)
	}

	if level != nil {
		collection.LevelInfo = &mcollection.LevelInfo{
			LevelNum:  level.LevelNum,
			LevelName: level.LevelName,
			IconUrl:   level.IconUrl,
		}
	}

	if stockInfo != nil {
		collection.Quantity = stockInfo.TotalStock
	}

	return errdef.SUCCESS, collection
}

func (svc *CollectionModule) GetCollectionDetailByItemId(userId, itemId string, isReview bool) (int, *mcollection.CollectionDetail) {
	detail, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId fail, itemId:%s, err:%s", itemId, err)
		return errdef.COLLECTION_DETAIL_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("collection_trace: detail is nil, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}

	now := int(time.Now().Unix())
	remain := svc.GetSaleRemainTm(now, detail.SaleTime)
	appointmentRemain := svc.GetAppointmentRemainTm(now, detail.BeginAppointmentTm)

	collection := &mcollection.CollectionDetail{
		Release:            detail.SaleTime,
		Name:               detail.CollectionName,
		BuyType:            detail.BuyType,
		ItemId:             detail.ItemId,
		Details:            detail.CollectionDetail,
		Price:              fmt.Sprintf("%.2f", float64(detail.CurPrice)/100),
		Roty1:              detail.YMin,
		Roty2:              detail.YMax,
		Realitem:           detail.HasEntity,
		RemainDuration:     remain,
		AppointmentRemain:  appointmentRemain,
		PrvModel:           detail.Display3d,
		MediaUrl:           detail.MediaUrl,
		IapProductId:       detail.IapProductId,
		Prvurl:             detail.CollectionImage,
		ShareUrl:           fmt.Sprintf("%s%s", config.Global.CollectionShareUrl, detail.ItemId),
		DynamicImg:         detail.DynamicImg,
		SellingPoint:       detail.SellingPoint,
		CreateAt:           detail.CreateAt,
		BeginAppointmentTm: detail.BeginAppointmentTm,
		EndAppointmentTm:   detail.EndAppointmentTm,
		CanSend:            isReview,
		// todo: 苹果审核使用 走配置
		// todo: 字段暂时用不到
		//CanSend:               config.Global.CanSend,
		ActivityId:            detail.ActivityId,
		AdvancePurchaseTm:     detail.AdvancePurchaseTm,
		HasActivity:           detail.HasActivity,
		AdvancePurchaseRemain: svc.GetAdvancePurchaseRemainTm(now, detail.HasActivity, detail.AdvancePurchaseTm),
		HasWinLottery:         svc.HasWinLottery(detail.HasActivity, detail.ActivityId, detail.ItemId, userId),
		EndAssistRemain:       svc.GetEndAssistRemainTm(now, detail.HasActivity, detail.EndAppointmentTm),
		CollectionType:        detail.CollectionType,
		ShareContent:          detail.ShareContent,
		ContractAddr:          consts.CONTRACT_ADDR,
		LimitPurchaseCount:    int64(detail.LimitPurchaseNum),
	}

	if detail.Params3d != "" {
		if err := util.JsonFast.UnmarshalFromString(detail.Params3d, &collection.Params3d); err != nil {
			log.Log.Errorf("collection_trace: unmarshal params3d fail, err:%s", err)
		}
	}

	switch detail.MediaType {
	case 0:
		// 纯3D
		collection.Type = "3D"
	case 1:
		// 图片
		collection.Type = "2D"
	case 2:
		// 视频
		collection.Type = "VIDEO"
	case 3:
		// 音频
		collection.Type = "AUDIO"
	}

	creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(detail.CreatorId))
	if err != nil {
		log.Log.Errorf("collection_trace: get creator info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if creator != nil {
		collection.Developer = creator.CreatorName
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(detail.TagId))
	if err != nil {
		log.Log.Errorf("collection_trace: get tag info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if tag != nil {
		collection.Tag = tag.TagName
	}

	userItem, err := svc.collection.GetUserCollection(userId, itemId, consts.OWNER_TYPE_USER, 0, 1)
	if err != nil {
		log.Log.Errorf("collection_trace: get user collection by itemId fail, userId:%s, itemId:%d, err:%s", userId, itemId, err)
	}

	if userItem != nil {
		collection.Owned = 1
	}

	stockInfo, err := svc.collection.GetCollectionStockInfo(detail.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", detail.ItemId, err)
	}

	condition := fmt.Sprintf("level_num=%d AND level_type=0", detail.LevelNum)
	level, err := svc.config.GetNftLevel(condition)
	if err != nil {
		log.Log.Errorf("collection_trace: get nft level fail, itemId:%s, err:%s", detail.ItemId, err)
	}

	if level != nil {
		collection.LevelInfo = &mcollection.LevelInfo{
			LevelNum:  level.LevelNum,
			LevelName: level.LevelName,
			IconUrl:   level.IconUrl,
		}
	}

	// 不是售卖型藏品 直接返回藏品基础信息
	if detail.CollectionType != consts.COLLECTION_TYPE_SALE {
		// 默认为售罄状态
		collection.CollectionStatus = 5
		collection.Remain = 0
		collection.Sellable = 0
		if stockInfo != nil {
			collection.Quantity = stockInfo.Stock
		}

		return errdef.SUCCESS, collection
	}

	collection.CollectionStatus = svc.GetCollectionStatus(detail.BeginAppointmentTm, detail.EndAppointmentTm, detail.SaleTime,
		now, detail.AdvancePurchaseTm, detail.HasActivity)

	if stockInfo != nil {
		//log.Log.Errorf("collection_trace: err:%s", err)
		collection.Quantity = stockInfo.Stock
		// 默认未开售
		collection.Remain = stockInfo.Stock - stockInfo.PurchasedNum
		collection.Sellable = 1
		// 未开售
		if detail.SaleTime < now {
			// 已开售
			saleNum, err := svc.collection.GetCollectionSaleNumByRds(detail.ItemId)
			if err == nil && saleNum > 0 {
				stock := stockInfo.Stock
				if int(saleNum) >= stock {
					collection.Remain = 0
					collection.Sellable = 0
					collection.CollectionStatus = 5
				}

				if int(saleNum) < stock {
					collection.Remain = stock - int(saleNum)
					collection.Sellable = 1
				}
			}

		}
	}

	status, err := svc.collection.GetSoldOutStatus(detail.ItemId)
	if status == 1 && err == nil {
		collection.Remain = 0
		collection.Sellable = 0
		collection.CollectionStatus = 5
	}

	collection.AssistanceList = []*mdraw.AssistanceUserInfo{}
	collection.AssistedNum = 0
	// todo: 后台暂时无相关助力配置管理 默认为3
	collection.AssistanceNum = 3

	// 获取助力相关数据
	svc.GetAssistInfo(userId, collection)

	// 查询是否已预约
	appointment, err := svc.collection.GetUserAppointmentInfo(userId, itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get user appointment info fail, err:%s", err)
	}

	if appointment != nil {
		collection.Appm = 1
	}

	collection.IsLimitPurchase = detail.IsLimitPurchase
	collection.NewUseLimitPurchase = detail.NewUseLimitPurchase
	collection.LimitPurchaseNum = detail.LimitPurchaseNum
	collection.FirstDiscountPrice = detail.FirstDiscountPrice
	collection.IsFirstDiscount = detail.IsFirstDiscount

	user := svc.user.FindUserByUserid(userId)
	if user != nil {
		discountPriceCount, err := svc.Engine.Where("user_id=? and pay_status=2 and item_id=? and product_type=0 and is_discount_price=1", userId, itemId).Count(new(models.NftOrders))
		if err != nil {
			log.Log.Errorf("db.count fail err:%v, userId:%s", err, userId)
		}
		if discountPriceCount > 0 {
			collection.UserDiscountPurchase = true
		}
	}

	return errdef.SUCCESS, collection
}

// 获取助力信息
func (svc *CollectionModule) GetAssistInfo(userId string, collection *mcollection.CollectionDetail) {
	if collection.HasActivity != 1 || collection.ActivityId <= 0 || userId == "" {
		return
	}

	// 用户是否已发起过助力
	record, err := svc.draw.GetInitAssistanceRecord(userId, fmt.Sprint(collection.ActivityId))
	if err != nil {
		log.Log.Errorf("draw_trace: get init assistance record fail, userId:%s, activityId:%d", userId, collection.ActivityId)
		return
	}

	if record == nil {
		return
	}

	collection.AssistanceList = svc.GetFriendAssistanceList(fmt.Sprint(record.Id), userId, fmt.Sprint(collection.ActivityId))
	collection.AssistedNum = len(collection.AssistanceList)
	collection.AssistanceNum = record.AssistanceNum
}

// 获取用户助力列表
func (svc *CollectionModule) GetFriendAssistanceList(assistanceId, toUserId, activityId string) []*mdraw.AssistanceUserInfo {
	cols := "assist_user_id"
	list, err := svc.draw.FindFriendAssistList(cols, assistanceId, toUserId, activityId)
	if err != nil {
		log.Log.Errorf("collection_trace: find friend assistance list fail, recordId:%d, toUserId:%s, activityId:%s, err:%s",
			assistanceId, toUserId, activityId, err)
		return []*mdraw.AssistanceUserInfo{}
	}

	if len(list) > 0 {
		assistanceList := make([]*mdraw.AssistanceUserInfo, len(list))
		for index, item := range list {
			assistanceInfo := &mdraw.AssistanceUserInfo{}
			uInfo := svc.user.FindUserByUserid(item)
			if uInfo != nil {
				assistanceInfo.UserId = uInfo.UserId
				assistanceInfo.NickName = uInfo.NickName
				assistanceInfo.Avatar = uInfo.Avatar
			}

			assistanceList[index] = assistanceInfo

		}

		return assistanceList
	}

	return []*mdraw.AssistanceUserInfo{}
}

// 是否中签
func (svc *CollectionModule) HasWinLottery(hasActivity, activityId int, itemId, userId string) bool {
	if hasActivity != 1 || userId == "" {
		return false
	}

	b, err := svc.draw.HasWinLotteryByUserId(activityId, itemId, userId)
	if err != nil {
		log.Log.Errorf("collection_trace: has win lottery by userId fail, userId:%s, itemId:%s, err:%s", userId, itemId, err)
	}

	return b
}

// 获取藏品状态
func (svc *CollectionModule) GetCollectionStatus(beginAppointmentTm, endAppointmentTm, saleTime, now, advancePurchaseTm,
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

// method 1 h5 2 android 3 ios
func (svc *CollectionModule) CollectionAppointment(userId, method, itemId string) int {
	if user := svc.user.FindUserByUserid(userId); user == nil {
		return errdef.USER_NOT_EXISTS
	}

	collection, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection info fail, itemId:%s, err:%s", itemId, err)
		return errdef.COLLECTION_INFO_FAIL
	}

	if collection == nil {
		log.Log.Errorf("collection_trace: collection not exists, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS
	}

	now := int(time.Now().Unix())
	// 发售时间 <= 当前时间 藏品已开售
	if collection.SaleTime <= now {
		log.Log.Errorf("collection_trace: saleTime:%d, now:%d", collection.SaleTime, time.Now().Unix())
		return errdef.COLLECTION_ALREADY_SALE
	}

	// 开始预约时间 >= 当前时间 表示预约尚未开始
	if collection.BeginAppointmentTm >= now {
		return errdef.COLLECTION_APPOINTMENT_NOT_BEGIN
	}

	// 结束预约时间 < 当前时间  表示预约已结束
	if collection.EndAppointmentTm < now {
		return errdef.COLLECTION_APPOINTMENT_ALREADY_END
	}

	apInfo, err := svc.collection.GetUserAppointmentInfo(userId, itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get user appointment info fail,itemId:%s, userId:%s, err:%s", itemId, userId, err)
		return errdef.COLLECTION_GET_APPOINTMENT_FAIL
	}

	if apInfo != nil {
		log.Log.Errorf("collection_trace: user already appointment, userId:%s, itemId:%s", userId, itemId)
		return errdef.COLLECTION_ALREADY_APPOINTMENT
	}

	platform, _ := strconv.Atoi(method)
	info := &models.NftUserAppointmentRecord{}
	info.UserId = userId
	info.ItemId = itemId
	info.Platform = platform
	info.CreateAt = now
	if _, err := svc.collection.AddUserAppointmentInfo(info); err != nil {
		log.Log.Errorf("collection_trace: appointment info fail,userId:%s, itemId:%s, err:%s", userId, itemId, err)
		return errdef.COLLECTION_APPOINTMENT_FAIL
	}

	saleTime := time.Unix(int64(collection.SaleTime), 0).Format(consts.FORMAT_TM)
	// 系统通知
	content := fmt.Sprintf(consts.APPOINTMENT_COLLECTION_MSG, collection.CollectionName, saleTime)
	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_APPOINTMENT_COLLECTION_NOTIFY), userId, content, "预约藏品"); err != nil {
		log.Log.Errorf("collection_trace: add appointment notify fail, err:%s", err)
		return errdef.COLLECTION_APPOINTMENT_FAIL
	}

	processTm := 0
	remain := collection.SaleTime - now
	if remain >= config.Global.AppointmentPushDuration {
		processTm = collection.SaleTime - config.Global.AppointmentPushDuration
	}

	if remain < config.Global.AppointmentPushDuration {
		processTm = now
	}

	// 预约事件
	//redisMq.PushEventMsg(redisMq.NewEvent(userId, redisMq.AppointmentEventInfo(itemId, collection.SaleTime),
	//consts.EVENT_APPOINTMENT_COLLECTION, processTm))
	if err := mq.PushEventMsg(mq.NewEvent(userId, mq.AppointmentEventInfo(itemId, collection.SaleTime),
		consts.EVENT_APPOINTMENT_COLLECTION, processTm), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("collection_trace: push appointment event fail, itemId:%s, userId:%s, err:%s", itemId, userId, err)
	}

	if _, err := svc.collection.SAddAppointmentUserByRds(userId, itemId); err != nil {
		log.Log.Errorf("collection_trace: record appointment user by rds fail, userId:%s, itemId:%s, err:%s", userId, itemId, err)
	}

	return errdef.SUCCESS
}

// 是否已预约
func (svc *CollectionModule) HasAppointment(userId, itemId string) (int, bool) {
	info, err := svc.collection.GetUserAppointmentInfo(userId, itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get user appointment info fail,itemId:%s, userId:%s, err:%s", itemId, userId, err)
		return errdef.COLLECTION_GET_APPOINTMENT_FAIL, false
	}

	if info != nil {
		return errdef.SUCCESS, true
	}

	return errdef.SUCCESS, false

}

// 用户/馆藏 藏品信息
func (svc *CollectionModule) UserCollectionListV2(uid string, page, limit int) (int, []*mcollection.UserCollectionV2Info, int64) {
	offset := (page - 1) * limit
	// 默认普通账号
	ownerType := consts.OWNER_TYPE_USER
	switch uid {
	case "1":
		// 馆藏
		ownerType = consts.OWNER_TYPE_OFFICIAL
		uid = consts.SHANGBO_UID
	case "":
		ok, err := jwt.Auth(svc.context)
		if !ok || err != nil {
			return errdef.UNAUTHORIZED, nil, 0
		}

		uid = jwt.GetUserInfo(svc.context, consts.USER_ID)
	}

	user := svc.user.FindUserByUserid(uid)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil, 0
	}

	ownerType = user.AccountType
	total := svc.GetUserCollectionTotal(uid, ownerType)
	//clist, err := svc.collection.GetUserCollectionListByRds(uid, ownerType, offset, limit)
	//if clist != nil && err == nil {
	//	log.Log.Infof("load in rds cache")
	//	return errdef.SUCCESS, clist, total
	//}

	list, err := svc.collection.GetUserCollectionListV2(uid, time.Now().Unix(), ownerType, offset, limit)
	if err != nil {
		log.Log.Errorf("collection_trace: get user collection info fail, uid:%s, err:%s", uid, err)
		return errdef.COLLECTION_INFO_BY_USER_FAIL, nil, total
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.UserCollectionV2Info{}, total
	}

	for _, item := range list {
		item.ShareUrl = fmt.Sprintf("%s%s", config.Global.CollectionShareUrl, item.ItemId)
		creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(item.CreatorId))
		if err != nil {
			log.Log.Errorf("collection_trace: get creator info fail, creatorId:%d, err:%s", item.CreatorId, err)
		}

		item.CreatorId = 0
		if creator != nil {
			item.Developer = creator.CreatorName
			item.Devurl = creator.CreatorAvatar
		}

		stockInfo, err := svc.collection.GetCollectionStockInfo(fmt.Sprint(item.ItemId))
		if err != nil {
			log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", item.ItemId, err)
		}

		if stockInfo != nil {
			item.Quantity = stockInfo.TotalStock
		}
	}

	//svc.collection.SetUserCollectionListToRds(uid, ownerType, offset, limit, list)

	return errdef.SUCCESS, list, total

}

// 用户/馆藏 藏品信息
func (svc *CollectionModule) GetUserCollectionListByItemId(itemId string, page, limit int) (int, []*mcollection.UserCollectionV2Info, string) {
	offset := (page - 1) * limit
	ok, err := jwt.Auth(svc.context)
	if !ok || err != nil {
		return errdef.UNAUTHORIZED, nil, ""
	}

	uid := jwt.GetUserInfo(svc.context, consts.USER_ID)
	user := svc.user.FindUserByUserid(uid)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil, ""
	}

	ownerType := user.AccountType
	//total := svc.GetUserBlindBoxTotal(uid, ownerType)
	//clist, err := svc.collection.GetUserCollectionListByRds(uid, ownerType, offset, limit)
	//if clist != nil && err == nil {
	//	log.Log.Infof("load in rds cache")
	//	return errdef.SUCCESS, clist, total
	//}

	list, err := svc.collection.GetUserCollectionListByItemId(uid, itemId, ownerType, offset, limit)
	if err != nil {
		log.Log.Errorf("collection_trace: get user collection info fail, uid:%s, err:%s", uid, err)
		return errdef.COLLECTION_INFO_BY_USER_FAIL, nil, ""
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.UserCollectionV2Info{}, ""
	}

	for _, item := range list {
		item.ShareUrl = fmt.Sprintf("%s%s", config.Global.CollectionShareUrl, item.ItemId)
		creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(item.CreatorId))
		if err != nil {
			log.Log.Errorf("collection_trace: get creator info fail, creatorId:%d, err:%s", item.CreatorId, err)
		}

		item.CreatorId = 0
		if creator != nil {
			item.Developer = creator.CreatorName
			item.Devurl = creator.CreatorAvatar
		}

		stockInfo, err := svc.collection.GetCollectionStockInfo(fmt.Sprint(item.ItemId))
		if err != nil {
			log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", item.ItemId, err)
		}

		if stockInfo != nil {
			item.Quantity = stockInfo.TotalStock
		}

		record, err := svc.sale.GetUserConsignmentRecord(user.UserId, item.ItemId, item.OrderNum)
		if err != nil {
			log.Log.Errorf("collection_trace: get user consignment fail, userId:%s, itemId:%s, orderNum:%s, err:%s", user.UserId, itemId, item.OrderNum)
		}

		if record != nil {
			item.HasConsigned = 1
		}
	}

	//svc.collection.SetUserCollectionListToRds(uid, ownerType, offset, limit, list)
	costPrice, err := svc.collection.GetCostPriceByUser(itemId, user.UserId)
	if err != nil {
		log.Log.Errorf("collection_trace: get cost price by user fail, userId:%s, itemId:%s, err:%s", user.UserId, itemId, err)
	}

	return errdef.SUCCESS, list, fmt.Sprintf("%.2f", costPrice/100)

}

// 用户/馆藏 藏品信息
func (svc *CollectionModule) UserCollectionList(uid string, page, limit int) (int, []*mcollection.UserCollectionInfo, int64) {
	offset := (page - 1) * limit
	// 默认普通账号
	ownerType := consts.OWNER_TYPE_USER
	switch uid {
	case "1":
		// 馆藏
		ownerType = consts.OWNER_TYPE_OFFICIAL
		uid = consts.SHANGBO_UID
	case "":
		ok, err := jwt.Auth(svc.context)
		if !ok || err != nil {
			return errdef.UNAUTHORIZED, nil, 0
		}

		uid = jwt.GetUserInfo(svc.context, consts.USER_ID)
	}

	user := svc.user.FindUserByUserid(uid)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil, 0
	}

	ownerType = user.AccountType
	total := svc.GetUserCollectionTotal(uid, ownerType)
	//clist, err := svc.collection.GetUserCollectionListByRds(uid, ownerType, offset, limit)
	//if clist != nil && err == nil {
	//	log.Log.Infof("load in rds cache")
	//	return errdef.SUCCESS, clist, total
	//}

	list, err := svc.collection.GetUserCollectionList(uid, time.Now().Unix(), ownerType, offset, limit)
	if err != nil {
		log.Log.Errorf("collection_trace: get user collection info fail, uid:%s, err:%s", uid, err)
		return errdef.COLLECTION_INFO_BY_USER_FAIL, nil, total
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.UserCollectionInfo{}, total
	}

	for _, item := range list {
		item.ShareUrl = fmt.Sprintf("%s%s", config.Global.CollectionShareUrl, item.ItemId)
		creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(item.CreatorId))
		if err != nil {
			log.Log.Errorf("collection_trace: get creator info fail, creatorId:%d, err:%s", item.CreatorId, err)
		}

		item.CreatorId = 0
		if creator != nil {
			item.Developer = creator.CreatorName
			item.Devurl = creator.CreatorAvatar
		}

		stockInfo, err := svc.collection.GetCollectionStockInfo(fmt.Sprint(item.ItemId))
		if err != nil {
			log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", item.ItemId, err)
		}

		if stockInfo != nil {
			item.Quantity = stockInfo.Stock
		}
	}

	//svc.collection.SetUserCollectionListToRds(uid, ownerType, offset, limit, list)

	return errdef.SUCCESS, list, total

}

// 获取用户/馆藏 藏品总数
func (svc *CollectionModule) GetUserCollectionTotal(userId string, ownerType int) int64 {
	total, err := svc.collection.GetUserCollectionTotal(userId, ownerType)
	if err != nil {
		log.Log.Errorf("collection_trace: get user collection total fail, userId:%s, err:%s", userId, err)
		return 0
	}

	return total
}

// 用户/馆藏 藏品详情
func (svc *CollectionModule) UserCollectionDetail(id, userId, viewType string) (int, *mcollection.UserCollectionInfo) {
	info, err := svc.collection.GetCastingInfoById(id)
	if err != nil {
		log.Log.Errorf("collection_trace: get casting info by id fail, err:%s", err)
		return errdef.COLLECTION_DETAIL_BY_USER_FAIL, nil
	}

	if info == nil {
		return errdef.SUCCESS, nil
	}

	var uid string
	switch viewType {
	// 查看用户自己的藏品详情
	case "0":
		uid = consts.SHANGBO_UID
		if info.OwnerId != consts.SHANGBO_UID {

			ok, err := jwt.Auth(svc.context)
			if !ok || err != nil {
				return errdef.UNAUTHORIZED, nil
			}

			uid = jwt.GetUserInfo(svc.context, consts.USER_ID)
		}
	// 查看其他用户藏品详情
	case "1":
		if userId == "" {
			log.Log.Errorf("collection_trace: invalid userId, userId:%s", userId)
			return errdef.INVALID_PARAMS, nil
		}

		uid = userId
	default:
		log.Log.Errorf("collection_trace: unsupported viewType:%d", viewType)
		return errdef.INVALID_PARAMS, nil
	}

	user := svc.user.FindUserByUserid(uid)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil
	}

	uCollection, err := svc.collection.GetUserCollectionDetailByRds(id, uid)
	if uCollection != nil && err == nil {
		uCollection.Consignment = &mcollection.Consignment{}
		uCollection.Consignment = svc.GetConsignmentInfo(uid, info.ItemId, info.OrderNum, int(info.Price))
		log.Log.Infof("load in rds cache")
		return errdef.SUCCESS, uCollection
	}

	detail, err := svc.collection.GetUserCollectionDetail(id, uid)
	if err != nil {
		log.Log.Errorf("collection_trace: get user collection detail fail, id:%s, uid:%s, err:%s", id, uid, err)
		return errdef.COLLECTION_DETAIL_BY_USER_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("collection_trace: detail is nil, id:%s, uid:%s", id, uid)
		return errdef.COLLECTION_DETAIL_BY_USER_FAIL, nil
	}

	collection, err := svc.collection.GetCollectionByItemId(detail.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId fail, itemId:%s, err:%s", detail.ItemId, err)
		return errdef.COLLECTION_INFO_FAIL, nil
	}

	if collection == nil {
		return errdef.COLLECTION_INFO_FAIL, nil
	}

	detail.CreateAt = collection.SaleTime
	detail.CollectionName = collection.CollectionName
	detail.Roty1 = collection.YMin
	detail.Roty2 = collection.YMax
	detail.Realitem = collection.HasEntity
	detail.MediaUrl = collection.MediaUrl
	detail.Prvimg = collection.CollectionImage
	detail.PrvModel = collection.Display3d
	detail.Details = collection.CollectionDetail
	detail.ShareUrl = fmt.Sprintf(config.Global.MuseumDetailUrl, id, uid)
	detail.ShareContent = collection.ShareContent
	detail.ContractAddr = consts.CONTRACT_ADDR

	//if uid == consts.SHANGBO_UID {
	//	// 分享地址 跳h5馆藏详情
	//	detail.ShareUrl = fmt.Sprintf("%s%s", config.Global.MuseumDetailUrl, id)
	//} else {
	//	// 分享地址 跳h5首页
	//	detail.ShareUrl = config.Global.HomePageUrl
	//}

	if collection.Params3d != "" {
		if err := util.JsonFast.UnmarshalFromString(collection.Params3d, &detail.Params3d); err != nil {
			log.Log.Errorf("collection_trace: unmarshal params3d fail, err:%s", err)
		}
	}

	switch collection.MediaType {
	case 0:
		// 纯3D
		detail.Type = "3D"
	case 1:
		// 3D + 图片
		detail.Type = "2D"
	case 2:
		// 3D + 视频
		detail.Type = "VIDEO"
	case 3:
		// 3D + 音频
		detail.Type = "AUDIO"
	}

	creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(collection.CreatorId))
	if err != nil {
		log.Log.Errorf("collection_trace: get creator info fail, creatorId:%d, err:%s", collection.CreatorId, err)
	}

	if creator != nil {
		detail.Developer = creator.CreatorName
		detail.Devurl = creator.CreatorAvatar
	}

	stockInfo, err := svc.collection.GetCollectionStockInfo(detail.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", detail.ItemId, err)
	}

	if stockInfo != nil {
		log.Log.Errorf("collection_trace: err:%s", err)
		detail.Quantity = stockInfo.TotalStock
	}

	condition := fmt.Sprintf("level_num=%d AND level_type=0", collection.LevelNum)
	level, err := svc.config.GetNftLevel(condition)
	if err != nil {
		log.Log.Errorf("collection_trace: get nft level fail, itemId:%s, err:%s", collection.ItemId, err)
	}

	if level != nil {
		detail.LevelInfo = &mcollection.LevelInfo{
			LevelNum:  level.LevelNum,
			LevelName: level.LevelName,
			IconUrl:   level.IconUrl,
		}
	}

	detail.OwnerId = uid
	detail.Owner = user.NickName
	detail.Consignment = svc.GetConsignmentInfo(uid, info.ItemId, info.OrderNum, int(info.Price))
	svc.collection.SetUserCollectionDetailToRds(id, uid, detail)
	return errdef.SUCCESS, detail
}

// 获取寄售相关信息
func (svc *CollectionModule) GetConsignmentInfo(userId, itemId string, orderNum, price int) *mcollection.Consignment {
	info := &mcollection.Consignment{}

	saleConfig, err := svc.sale.GetNftCollectionConsignmentSale(itemId)
	if saleConfig == nil || err != nil {
		info.HasConsigned = 0
		info.IsConsignmentSale = 0
		info.BuyingRate = price
		info.FeeRatio = 500
		info.LimitPrice = 0
		info.LimitLowestPrice = 0
		log.Log.Errorf("collection_trace: get collection consignment by itemId fail, itemId:%s, err:%s", itemId, err)
		return info
	}

	// 是否开启售卖
	info.IsConsignmentSale = saleConfig.IsConsignmentSale
	info.LimitPrice = saleConfig.LimitPrice
	info.LimitLowestPrice = saleConfig.LimitLowestPrice
	//now := time.Now().Unix()
	//if now >= saleConfig.ConsignmentSaleBegin && now < saleConfig.ConsignmentSaleEnd {
	//	info.IsConsignmentSale = 1
	//}

	info.BuyingRate = price
	info.HasConsigned = 0
	info.FeeRatio = 500
	record, err := svc.sale.GetUserConsignmentRecord(userId, itemId, orderNum)
	if err != nil {
		info.IsConsignmentSale = 0
		log.Log.Errorf("collection_trace: get user consignment fail, userId:%s, itemId:%s, orderNum:%s, err:%s", userId, itemId, orderNum)
		return info
	}

	if record != nil {
		info.HasConsigned = 1
	}

	return info

}

// 获取最新上线的藏品列表
func (svc *CollectionModule) GetLatestLaunchList(page, limit int) (int, []*mcollection.CollectionInfo) {
	offset := (page - 1) * limit
	rdsList, err := svc.collection.GetLatestLaunchListByRds(offset, limit)
	if rdsList != nil && err == nil {
		log.Log.Infof("load in rds cache")
		now := int(time.Now().Unix())
		// 获取藏品最新状态和 剩余时长
		for _, item := range rdsList {
			if item.CollectionType != consts.COLLECTION_TYPE_SALE {
				continue
			}

			item.RemainDuration = svc.GetSaleRemainTm(now, item.SaleTime)
			item.AppointmentRemain = svc.GetAppointmentRemainTm(now, item.BeginAppointmentTm)
			item.AdvancePurchaseRemain = svc.GetAdvancePurchaseRemainTm(now, item.HasActivity, item.AdvancePurchaseTm)
			item.CollectionStatus = svc.GetCollectionStatus(item.BeginAppointmentTm, item.EndAppointmentTm, item.SaleTime,
				now, item.AdvancePurchaseTm, item.HasActivity)

			ok, err := jwt.Auth(svc.context)
			if ok && err == nil {
				uid := jwt.GetUserInfo(svc.context, consts.USER_ID)
				item.Appm = svc.GetUserAppointmentStatus(uid, item.ItemId)
			}

			svc.GetCollectionSalesInfo(item)
		}

		return errdef.SUCCESS, rdsList
	}

	// tip: 多展示24小时的数据
	now := int(time.Now().Unix()) - 24*60*60
	//condition := fmt.Sprintf("status=0 AND is_apple_review=0 AND collection_type=0 AND sale_time >= %d", now)
	condition := fmt.Sprintf("status=0 AND collection_type=0 AND is_review=0 AND sale_time >= %d", now)
	list, err := svc.collection.GetLatestLaunchList(offset, limit, condition)
	if err != nil {
		log.Log.Errorf("collection_trace: get latest launch list fail, err:%s", err)
		return errdef.COLLECTION_LATEST_LAUNCH_FAIL, nil
	}

	if list == nil {
		return errdef.SUCCESS, []*mcollection.CollectionInfo{}
	}

	resp := make([]*mcollection.CollectionInfo, len(list))
	for index, item := range list {
		info := svc.CollectionInfoResp(item)

		ok, err := jwt.Auth(svc.context)
		if ok && err == nil {
			uid := jwt.GetUserInfo(svc.context, consts.USER_ID)
			info.Appm = svc.GetUserAppointmentStatus(uid, item.ItemId)
		}

		resp[index] = info
	}

	svc.collection.SetLatestLaunchListToRds(offset, limit, resp)

	return errdef.SUCCESS, resp
}

// 获取用户预约状态
func (svc *CollectionModule) GetUserAppointmentStatus(uid, itemId string) int {
	if uid != "" {
		// 查询是否已预约
		appointment, err := svc.collection.GetUserAppointmentInfo(uid, itemId)
		if err != nil {
			log.Log.Errorf("collection_trace: get user appointment info fail, err:%s", err)
		}

		if appointment != nil {
			return 1
		}
	}

	return 0
}

func (svc *CollectionModule) GetCollectionRankList(page, limit int) (int, []*mcollection.CollectionRankList) {
	//offset := (page - 1) * limit
	if page > 1 {
		return errdef.SUCCESS, []*mcollection.CollectionRankList{}
	}

	if limit >= 0 {
		return errdef.SUCCESS, []*mcollection.CollectionRankList{}
	}

	list, err := svc.collection.GetCollectionRankList(0, 10)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection rank list fail, err:%s", err)
		return errdef.COLLECTION_RANK_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.CollectionRankList{}
	}

	for index, item := range list {
		item.No = index + 1
		nfts, err := svc.collection.GetUserCollectionList(item.UserId, time.Now().Unix(), consts.OWNER_TYPE_USER, 0, 2)
		if err != nil {
			log.Log.Errorf("collection_trace: get user collection list fail, userId:%s, err:%s", item.UserId, err)
			continue
		}

		if nfts == nil {
			item.Nfts = make([]*mcollection.UserCollectionInfo, 0)
			continue
		}

		item.Nfts = make([]*mcollection.UserCollectionInfo, len(nfts))
		for index, info := range nfts {
			creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(info.CreatorId))
			if err != nil {
				log.Log.Errorf("collection_trace: get creator info fail, creatorId:%d, err:%s", info.CreatorId, err)
			}

			info.ItemName = info.CollectionName
			info.CreatorId = 0
			info.Prvimg = info.CollectionImage
			if creator != nil {
				info.Developer = creator.CreatorName
				info.Devurl = creator.CreatorAvatar
			}

			item.Nfts[index] = info
		}

	}

	return errdef.SUCCESS, list
}

// 校验是否可转赠
func (svc *CollectionModule) VerifyTransfer(userId, id string) (int, bool) {
	user := svc.user.FindUserByDb(userId)
	if user == nil {
		log.Log.Errorf("collection_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, false
	}

	info, err := svc.collection.GetCastingInfoById(id)
	if err != nil {
		log.Log.Errorf("collection_trace: get casting info by id fail, err:%s", err)
		return errdef.ERROR, false
	}

	if info == nil {
		log.Log.Errorf("collection_trace: casting info not found, userId:%s, castingId:%d", userId, id)
		return errdef.ERROR, false
	}

	if info.OwnerId != userId || info.OwnerType != consts.OWNER_TYPE_USER || user.UserType != consts.OWNER_TYPE_USER {
		log.Log.Errorf("collection_trace: invalid user account type. userId:%s", userId)
		return errdef.COLLECTION_NOT_OWNED, false
	}

	collection, err := svc.collection.GetCollectionByDb(info.ItemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId:%s", info.ItemId)
		return errdef.SUCCESS, false
	}

	if collection == nil {
		log.Log.Errorf("collection_trace: collection not found, itemId:%s", info.ItemId)
		return errdef.SUCCESS, false
	}

	// 如果获取时间 < 配置时间 不可转赠 todo:
	if int(time.Now().Unix())-info.ReceiveAt < config.Global.GiftDurationLimit {
		log.Log.Errorf("collection_trace: invalid gift tm, now:%d, receiveAt:%d, durationLimit:%d", time.Now().Unix(), info.ReceiveAt, config.Global.GiftDurationLimit)
		return errdef.SUCCESS, false
	}

	return errdef.SUCCESS, true
}

// 获取用户藏品记录列表
func (svc *CollectionModule) GetCollectionRecordList(userId string, page, limit int) (int, []*mcollection.UserCollectionInfo) {
	offset := (page - 1) * limit
	list, err := svc.collection.GetCollectionRecordList(userId, userId, offset, limit)
	if err != nil {
		return errdef.COLLECTION_GET_TRANSFER_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.UserCollectionInfo{}
	}

	for _, item := range list {
		info, err := svc.collection.GetCollectionByItemId(item.ItemId)
		if err != nil {
			log.Log.Errorf("collection_trace: get collection by itemId:%d", item.ItemId)
			continue
		}

		item.Status = 1
		if info != nil {
			item.CollectionName = info.CollectionName
			item.Prvimg = info.CollectionImage
		}

		user := svc.user.FindUserByUserid(item.UserId)
		if user != nil {
			item.UserHash = "-"
		}

		toUser := svc.user.FindUserByUserid(item.ToUserId)
		if toUser != nil {
			item.ToUserHash = "-"
		}

		// todo: 隐藏
		item.TransferHash = ""
	}

	return errdef.SUCCESS, list
}

// 获取用户被转赠记录
func (svc *CollectionModule) GetTransferRecordList(userId string, page, limit int) (int, []*mcollection.UserCollectionInfo) {
	offset := (page - 1) * limit
	list, err := svc.collection.GetTransferRecordList(userId, userId, int(consts.TYPE_PRESENT), offset, limit)
	if err != nil {
		return errdef.COLLECTION_GET_TRANSFER_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.UserCollectionInfo{}
	}

	for _, item := range list {
		info, err := svc.collection.GetCollectionByItemId(item.ItemId)
		if err != nil {
			log.Log.Errorf("collection_trace: get collection by itemId:%d", item.ItemId)
			continue
		}

		item.Status = 1
		if info != nil {
			item.CollectionName = info.CollectionName
			item.Prvimg = info.CollectionImage
		}

		user := svc.user.FindUserByUserid(item.UserId)
		if user != nil {
			item.UserHash = user.UserHash
		}

		toUser := svc.user.FindUserByUserid(item.ToUserId)
		if toUser != nil {
			item.ToUserHash = toUser.UserHash
		}
	}

	return errdef.SUCCESS, list
}

// 转赠藏品（老版本）
func (svc *CollectionModule) CollectionTransfer(userId, id, toHashAddr string) int {
	oid, err := strconv.Atoi(id)
	if err != nil {
		log.Log.Errorf("collection_trace: invalid oid:%s, err:%s", oid, err)
		return errdef.INVALID_PARAMS
	}

	if toHashAddr == config.Global.BlockChainDevUserHash || toHashAddr == config.Global.BlockChainSysUserHash {
		log.Log.Error("collection_trace: invalid hashAddr")
		return errdef.USER_INVALID_HASH
	}

	b, err := svc.collection.SetTransferLock(userId, int64(oid))
	if !b || err != nil {
		log.Log.Errorf("collection_trace: set transfer lock fail, userId:%s, castingId:%d, b:%v, err:%s", userId, oid, b, err)
		return errdef.COLLECTION_TRANS_REPEAT_OP
	}

	if _, err := svc.collection.SetTransferLockExpire(userId, int64(oid)); err != nil {
		log.Log.Errorf("collection_trace: set transfer lock expire fail, userId:%s, castingId:%d, b:%v, err:%s", userId, oid, b, err)
	}

	defer func() {
		if _, err = svc.collection.DelTransferLock(userId, int64(oid)); err != nil {
			log.Log.Errorf("collection_trace: del transfer lock fail,userId:%s, castingId:%d, err:%s", userId, oid, err)
		}
	}()

	code, can := svc.VerifyTransfer(userId, id)
	if code != errdef.SUCCESS {
		return code
	}

	if !can {
		return errdef.COLLECTION_CAN_NOT_TRANSFER
	}

	toUser, err := svc.user.FindUserByHashAddr(toHashAddr)
	if err != nil {
		log.Log.Errorf("collection_trace: find user by hashAddr fail, toHashAddr:%s, err:%s", toHashAddr, err)
		return errdef.USER_GET_INFO_FAIL
	}

	if toUser == nil {
		log.Log.Errorf("collection_trace: user not found, hashAddr:%s", toHashAddr)
		return errdef.USER_NOT_EXISTS
	}

	if toUser.UserId == userId {
		log.Log.Errorf("collection_trace: user can't give collection to self, uid:%s, toUid:%s", userId, toUser.UserId)
		return errdef.COLLECTION_CAN_NOT_TO_ONESELF
	}

	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("collection_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))
	now := int(time.Now().Unix())
	record := &models.NftCirculationRecord{
		UserId:     userId,
		ToUserId:   toUser.UserId,
		RecordType: int(consts.TYPE_TRANSFER),
		CreateAt:   now,
		UpdateAt:   now,
		//TransferHash: util.GenSecret(util.MIX_MODE, 18),
		CastingId: int64(oid),
		TaskId:    opId,
	}

	// 添加转赠记录
	if _, err := svc.collection.AddTransferRecord(record); err != nil {
		log.Log.Errorf("collection_trace: add transfer record fail, userId:%s, id:%s, err:%s", userId, id, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL
	}

	cols := "owner_id, receive_at, status, owner_type"
	condition := fmt.Sprintf("id=%d", oid)
	svc.collection.Casting.ReceiveAt = now
	svc.collection.Casting.OwnerId = toUser.UserId
	svc.collection.Casting.Status = consts.IN_USED
	svc.collection.Casting.OwnerType = toUser.AccountType
	// 更改拥有者
	if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, svc.collection.Casting); err != nil {
		log.Log.Errorf("collection_trace: update collection owned fail, uid:%s, toUid:%s, id:%s, err:%s",
			userId, toUser.UserId, id, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL
	}

	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_TRANSFER_COLLECTION_NOTIFY), toUser.UserId,
		fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, svc.user.User.UserHash, "转赠", svc.collection.Collection.CollectionName), "转赠藏品"); err != nil {
		log.Log.Errorf("collection_trace: add transfer msg fail, userId:%s, itemId:%s, err:%s", toUser.UserId,
			svc.collection.Collection.ItemId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL
	}

	if config.Global.CanReqBlockChain {
		avataModel := avata.NewAvataModel()
		// 请求区块链进行转赠
		resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, svc.user.User.UserHash,
			toUser.UserHash, svc.collection.Casting.ItemHash, opId)
		if err != nil {
			log.Log.Errorf("collection_trace: blockChain transfer fail, userId:%s, toUserId:%s, castingId:%s,"+
				" userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s", userId, toUser.UserId, id,
				svc.user.User.UserHash, toUser.UserHash, svc.collection.Casting.ItemHash, svc.user.User.UserSecret, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL
		}

		if resp.StatusCode != 200 {
			log.Log.Errorf("collection_trace: blockChain transfer fail, userId:%s, toUserId:%s, castingId:%s, msg: %s", userId,
				toUser.UserId, svc.collection.Casting.Id, resp.Status)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL
		}
	}

	svc.Engine.Commit()

	// 转赠藏品事件
	//redisMq.PushEventMsg(redisMq.NewEvent(toUser.UserId, redisMq.TransferEventInfo(svc.user.User.UserInfo,
	//	svc.collection.Casting.BlindId), consts.EVENT_TRANSFER_COLLECTION, now))

	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.TransferEventInfo(svc.user.User.UserHash,
		svc.collection.Casting.ItemId, "转赠", int(consts.MSG_TYPE_TRANSFER_COLLECTION_NOTIFY)),
		consts.EVENT_TRANSFER_COLLECTION, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("collection_trace: push transfer event fail, toUserId:%s, userId:%s, itemId:%s, itemNo:%s, err:%s", toUser.UserId,
			svc.user.User.UserId, svc.collection.Casting.ItemId, svc.collection.Casting.ItemNo, err)
	}

	return errdef.SUCCESS
}

// 转赠结算
func (svc *CollectionModule) TransferSettlement(castingId, userId, couponIds, opType, toUserHash string) (int, *mcollection.TransferSettlementInfo) {

	info, err := svc.collection.GetCastingInfoById(castingId)
	if err != nil {
		log.Log.Errorf("collection_trace: get casting info by castingId fail, err:%s", err)
		return errdef.ERROR, nil
	}

	if info == nil {
		log.Log.Errorf("collection_trace: casting info not found, userId:%s, castingId:%d", userId, castingId)
		return errdef.ERROR, nil
	}

	if info.OwnerId != userId || info.OwnerType != consts.OWNER_TYPE_USER {
		log.Log.Errorf("collection_trace: invalid user account type. userId:%s", userId)
		return errdef.COLLECTION_NOT_OWNED, nil
	}

	if info.IsDelete != 0 {
		log.Log.Errorf("collection_trace: has destruction, info:%+v", info)
		return errdef.COLLETION_HAS_DESTRUCTION, nil
	}

	res := &mcollection.TransferSettlementInfo{
		CastingId:           info.Id,
		ItemHash:            info.ItemHash,
		ItemNo:              info.ItemNo,
		CollectTm:           info.ReceiveAt,
		LimitDuration:       config.Global.GiftDurationLimit,
		UserId:              userId,
		DeductionCouponIds:  make([]int64, 0),
		DeductionCouponInfo: make([]*models.NftCoupon, 0),
	}

	now := int(time.Now().Unix())
	remain := now - info.ReceiveAt
	if remain < config.Global.GiftDurationLimit {
		res.CanTransfer = false
		res.CurDuration = config.Global.GiftDurationLimit - remain
		res.RemainDuration = res.CurDuration
	} else {
		res.CanTransfer = true
	}

	idArr := strings.Split(couponIds, ",")
	total, err := svc.coupon.GetTotalCoupon(userId, "0", consts.COUPON_TYPE_TRANSFER)
	if err != nil {
		log.Log.Errorf("collection_trace: get total coupon fail, userId:%s, err:%s", userId, err)
	}

	log.Log.Infof("res:%+v", res)
	res.CouponTotal = total
	//// 如果未使用的券总数 < 用户选择的券数量
	//if len(idArr) > 0 && int(total) < len(idArr) {
	//	res.CanTransfer = false
	//	res.HasSomeExpired = true
	//	log.Log.Errorf("collection_trace: invalid coupon num, clientNum:%d, total:%d", len(idArr), total)
	//	return errdef.SUCCESS, res
	//}
	if code := svc.CouponDeductionProcess(idArr, info.ItemId, opType, toUserHash, now, res); code != errdef.SUCCESS {
		return code, res
	}

	return errdef.SUCCESS, res
}

// 转赠券抵扣流程 opType 0为查询抵扣信息 1为抵扣
func (svc *CollectionModule) CouponDeductionProcess(couponIds []string, itemId, opType, toUserHash string, now int, res *mcollection.TransferSettlementInfo) int {
	collection, err := svc.collection.GetCollectionByItemId(itemId)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection by itemId:%s", itemId)
		return errdef.COLLECTION_INFO_FAIL
	}

	if collection == nil {
		log.Log.Errorf("collection_trace: collection not found, itemId:%s", itemId)
		return errdef.COLLECTION_NOT_EXISTS
	}

	res.Name = collection.CollectionName
	res.Cover = collection.CollectionImage

	list, err := svc.coupon.GetCouponListByIds(couponIds)
	if err != nil {
		log.Log.Errorf("coupon_trace: get coupon list by ids fail, ids:%v, err:%s", couponIds, err)
		return errdef.COUPON_LIST_BY_USER_FAIL
	}

	// 用于记录券批次使用数量
	mp := make(map[int64]int, 0)
	for _, item := range list {
		// status 0 表示未使用
		if item.Status != 0 {
			log.Log.Errorf("coupon_trace: coupon has used or expired, item:%+v", item)
			res.HasSomeExpired = true
			continue
		}

		if item.CouponType != 0 {
			res.HasSomeExpired = true
			continue
		}

		// 如果券不是无期限使用 且 结束使用时间 < 当前时间 表示券已过期
		if item.ValidEndTm != 0 && item.ValidEndTm < now {
			res.HasSomeExpired = true
			log.Log.Errorf("collection_trace: some coupon has expired, couponId:%s", item.Id)
			continue
		}

		// 券所有者 是否为当前用户
		if item.UserId != res.UserId {
			log.Log.Errorf("collection_trace: coupon wrong owner, userId:%s, couponUserId:%s", res.UserId, item.UserId)
			res.HasSomeExpired = true
			continue
		}

		mp[item.BatchId] += 1
		res.RemainDuration = res.RemainDuration - item.CouponReduction
		res.DeductionDuration += item.CouponReduction
		res.DeductionTotal += 1
		// 标注为已使用
		item.Status = 1
		item.CastingId = res.CastingId
		item.UsedTm = now
		res.DeductionCouponInfo = append(res.DeductionCouponInfo, item)
		res.DeductionCouponIds = append(res.DeductionCouponIds, item.Id)
		if res.RemainDuration <= 0 {
			res.RemainDuration = 0
			res.CanTransfer = true
			//break
		}
	}

	if opType == "1" && !res.CanTransfer && res.HasSomeExpired {
		return errdef.COUPON_SOME_EXPIRED
	}

	if opType == "1" && res.CanTransfer {
		if code := svc.CollectionTransferV2(res.UserId, toUserHash, res.Name, res.ItemHash, collection.ItemId,
			res.CastingId, now, res.DeductionCouponIds, mp); code != errdef.SUCCESS {
			return code
		}
	}

	return errdef.SUCCESS
}

// 转赠藏品 v2版（可使用转赠券抵扣）
func (svc *CollectionModule) CollectionTransferV2(userId, toHashAddr, name, itemHash, itemId string, castingId int64,
	now int, couponIds []int64, mp map[int64]int) int {

	b, err := svc.collection.SetTransferLock(userId, castingId)
	if !b || err != nil {
		log.Log.Errorf("collection_trace: set transfer lock fail, userId:%s, castingId:%d, b:%v, err:%s", userId, castingId, b, err)
		return errdef.COLLECTION_TRANS_REPEAT_OP
	}

	if _, err := svc.collection.SetTransferLockExpire(userId, castingId); err != nil {
		log.Log.Errorf("collection_trace: set transfer lock expire fail, userId:%s, castingId:%d, b:%v, err:%s", userId, castingId, b, err)
	}

	defer func() {
		if _, err = svc.collection.DelTransferLock(userId, castingId); err != nil {
			log.Log.Errorf("collection_trace: del transfer lock fail,userId:%s, castingId:%d, err:%s", userId, castingId, err)
		}
	}()

	if toHashAddr == config.Global.BlockChainDevUserHash || toHashAddr == config.Global.BlockChainSysUserHash || toHashAddr == "" {
		log.Log.Error("collection_trace: invalid hashAddr")
		return errdef.USER_INVALID_HASH
	}

	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("collection_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS
	}

	//if user.UserType != consts.OWNER_TYPE_USER {
	//	return errdef.COLLECTION_NOT_OWNED
	//}

	toUser, err := svc.user.FindUserByHashAddr(toHashAddr)
	if err != nil {
		log.Log.Errorf("collection_trace: find user by hashAddr fail, toHashAddr:%s, err:%s", toHashAddr, err)
		return errdef.USER_GET_INFO_FAIL
	}

	if toUser == nil {
		log.Log.Errorf("collection_trace: user not found, hashAddr:%s", toHashAddr)
		return errdef.USER_NOT_EXISTS
	}

	if toUser.UserId == userId {
		log.Log.Errorf("collection_trace: user can't give collection to self, uid:%s, toUid:%s", userId, toUser.UserId)
		return errdef.COLLECTION_CAN_NOT_TO_ONESELF
	}

	opId := fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8))

	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("collection_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	record := &models.NftCirculationRecord{
		UserId:     userId,
		ToUserId:   toUser.UserId,
		RecordType: int(consts.TYPE_TRANSFER),
		CreateAt:   now,
		UpdateAt:   now,
		CastingId:  castingId,
		//TransferHash: txHash,
		TaskId: opId,
	}

	// 添加转赠记录
	if _, err := svc.collection.AddTransferRecord(record); err != nil {
		log.Log.Errorf("collection_trace: add transfer record fail, userId:%s, castingId:%d, err:%s", userId, castingId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_TRANSFER_RECORD_FAIL
	}

	cols := "owner_id, receive_at, status, owner_type"
	condition := fmt.Sprintf("id=%d", castingId)
	svc.collection.Casting.ReceiveAt = now
	svc.collection.Casting.OwnerId = toUser.UserId
	svc.collection.Casting.Status = consts.IN_USED
	svc.collection.Casting.OwnerType = toUser.AccountType
	// 更改拥有者
	if _, err := svc.collection.UpdateCollectionCastingInfo(cols, condition, svc.collection.Casting); err != nil {
		log.Log.Errorf("collection_trace: update collection owned fail, uid:%s, toUid:%s, castingId:%s, err:%s",
			userId, toUser.UserId, castingId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL
	}

	if _, err := svc.notify.AddMsgNotify(now, int(consts.MSG_TYPE_TRANSFER_COLLECTION_NOTIFY), toUser.UserId,
		fmt.Sprintf(consts.TRANSFER_COLLECTION_MSG, user.UserHash, "转赠", name), "转赠藏品"); err != nil {
		log.Log.Errorf("collection_trace: add transfer msg fail, userId:%s, castingId:%d, err:%s", toUser.UserId,
			castingId, err)
		svc.Engine.Rollback()
		return errdef.COLLECTION_CHANGE_OWNED_FAIL
	}

	if len(couponIds) > 0 {
		couponInfo := &models.NftCoupon{
			UsedTm:        now,
			Status:        1,
			CastingId:     castingId,
			CirculationId: record.Id,
			UpdateAt:      now,
		}

		affected, err := svc.coupon.UpdateCouponInfoByIds(couponIds, couponInfo)
		if int(affected) != len(couponIds) || err != nil {
			log.Log.Errorf("collection_trace: update coupon info by ids fail, ids:%v, couponInfo:%q", couponIds, couponInfo)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL
		}

		for key, val := range mp {
			if err := svc.coupon.UpdateCouponBatchUsedCount(key, val); err != nil {
				log.Log.Errorf("collection_trace: update coupon batch used count fail, batchId:%d, count:%d, err:%s", key, val, err)
			}
		}
	}

	if config.Global.CanReqBlockChain {
		log.Log.Infof("req block chain")
		// 请求区块链进行转赠
		avataModel := avata.NewAvataModel()
		// 请求区块链进行转赠
		resp, err := avataModel.NftTransfer(config.Global.BlockChainClassId, user.UserHash,
			toUser.UserHash, svc.collection.Casting.ItemHash, opId)
		if err != nil {
			log.Log.Errorf("collection_trace: blockChain transfer fail, userHash:%s, userId:%s, toUserId:%s, castingId:%d,"+
				" userHash:%s, toUserHash:%s, itemHash:%s, secret:%s, err:%s", user.UserHash, userId, toUser.UserId, castingId,
				svc.user.User.UserHash, toUser.UserHash, svc.collection.Casting.ItemHash, svc.user.User.UserSecret, err)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL
		}

		if resp.StatusCode != 200 {
			log.Log.Errorf("collection_trace: blockChain transfer fail, userId:%s, toUserId:%s, castingId:%s, msg: %+v", userId,
				toUser.UserId, svc.collection.Casting.Id, resp)
			svc.Engine.Rollback()
			return errdef.COLLECTION_TRANSFER_RECORD_FAIL
		}
	}

	svc.Engine.Commit()

	// 转赠藏品事件
	//redisMq.PushEventMsg(redisMq.NewEvent(toUser.UserId, redisMq.TransferEventInfo(svc.user.User.UserInfo,
	//	svc.collection.Casting.BlindId), consts.EVENT_TRANSFER_COLLECTION, now))

	if err := mq.PushEventMsg(mq.NewEvent(toUser.UserId, mq.TransferEventInfo(user.UserHash,
		itemId, "转赠", int(consts.MSG_TYPE_TRANSFER_COLLECTION_NOTIFY)),
		consts.EVENT_TRANSFER_COLLECTION, now), config.Global.PulsarPushTopic,
		config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
		log.Log.Errorf("collection_trace: push transfer event fail, toUserId:%s, userId:%s, itemId:%s, castingId:%d, err:%s", toUser.UserId,
			userId, itemId, castingId, err)
	}

	return errdef.SUCCESS
}

func (svc *CollectionModule) GetAppleReviewList(page, size int) (int, []*mcollection.CollectionInfo) {
	offset := (page - 1) * size
	// 用于苹果审核的藏品
	condition := "status=0 AND is_review=1"
	list, err := svc.collection.GetCollectionListByCondition(condition, offset, size)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection list fail, err:%s", err)
		return errdef.SUCCESS, []*mcollection.CollectionInfo{}
	}

	sql, _ := svc.collection.Engine.LastSQL()
	log.Log.Infof("collection_trace: last sql:%+v", sql)

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.CollectionInfo{}
	}

	resp := make([]*mcollection.CollectionInfo, len(list))
	for index, item := range list {
		collection := svc.CollectionInfoResp(item)
		resp[index] = collection
	}

	return errdef.SUCCESS, resp
}

func (svc *CollectionModule) GetLatestLaunchListByAppleView(page, size int) (int, []*mcollection.CollectionInfo) {
	offset := (page - 1) * size
	now := int(time.Now().Unix()) - 24*60*60
	condition := fmt.Sprintf("status=0 AND is_review=1 AND sale_time >= %d", now)
	list, err := svc.collection.GetLatestLaunchList(offset, size, condition)
	if err != nil {
		log.Log.Errorf("collection_trace: get latest launch list fail, err:%s", err)
		return errdef.COLLECTION_LATEST_LAUNCH_FAIL, nil
	}

	if list == nil {
		return errdef.SUCCESS, []*mcollection.CollectionInfo{}
	}

	resp := make([]*mcollection.CollectionInfo, len(list))
	for index, item := range list {
		info := svc.CollectionInfoResp(item)

		ok, err := jwt.Auth(svc.context)
		if ok && err == nil {
			uid := jwt.GetUserInfo(svc.context, consts.USER_ID)
			info.Appm = svc.GetUserAppointmentStatus(uid, item.ItemId)
		}

		resp[index] = info
	}

	return errdef.SUCCESS, resp
}

// 获取藏品列表
func (svc *CollectionModule) CollectionList(page, size int) (int, []*mcollection.CollectionInfo) {
	offset := (page - 1) * size
	rdsList, err := svc.collection.GetCollectionListByRds(offset, size)
	if rdsList != nil && err == nil {
		log.Log.Info("load list in rds cache")
		if len(rdsList) > 0 {
			now := int(time.Now().Unix())
			// 获取藏品最新状态和 剩余时长
			for _, item := range rdsList {
				item.RemainDuration = svc.GetSaleRemainTm(now, item.SaleTime)
				item.AppointmentRemain = svc.GetAppointmentRemainTm(now, item.BeginAppointmentTm)
				item.AdvancePurchaseRemain = svc.GetAdvancePurchaseRemainTm(now, item.HasActivity, item.AdvancePurchaseTm)
				item.CollectionStatus = svc.GetCollectionStatus(item.BeginAppointmentTm, item.EndAppointmentTm,
					item.SaleTime, now, item.AdvancePurchaseTm, item.HasActivity)
				svc.GetCollectionSalesInfo(item)
			}
		}

		return errdef.SUCCESS, rdsList
	}

	// 上架的藏品
	//condition := "status=0 AND is_apple_review=0"
	condition := "status=0 AND is_review=0"
	list, err := svc.collection.GetCollectionListByCondition(condition, offset, size)
	if err != nil {
		log.Log.Errorf("collection_trace: get collection list fail, err:%s", err)
		return errdef.SUCCESS, []*mcollection.CollectionInfo{}
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mcollection.CollectionInfo{}
	}

	resp := make([]*mcollection.CollectionInfo, len(list))
	for index, item := range list {
		collection := svc.CollectionInfoResp(item)
		resp[index] = collection
	}

	svc.collection.SetCollectionListToRds(offset, size, resp)

	return errdef.SUCCESS, resp
}

func (svc *CollectionModule) BlockchainQuery(nftHash, page string, size int) (int, interface{}, interface{}, int) {
	offset := page
	if page == "1" {
		offset = ""
	}

	mavata := avata.NewAvataModel()
	if nftHash[:2] == "0x" && len(nftHash) <= 50 {
		result, err := mavata.NftQuery(nftHash, offset, fmt.Sprint(size))
		if err != nil {
			return errdef.ERROR, nil, nil, 1
		}

		if result == nil {
			log.Log.Errorf("collection_trace: history query fail, nftId:%s", nftHash)
			return errdef.ERROR, nil, nil, 1
		}

		if result.StatusCode != 200 {
			log.Log.Error("collection_trace: history query fail, msg:" + result.Status)
			return errdef.ERROR, nil, nil, 1
		}

		if result.Data.TotalCount >= 100000 {
			return errdef.SUCCESS, nil, nil, 1
		}

		for _, item := range result.Data.Nfts {
			item.TxHash = util.HideUserAddr(item.TxHash)
			casting, err := svc.collection.GetCastingInfoByItemHash(fmt.Sprint(item.Id))
			if err != nil {
				log.Log.Errorf("collection_trace: get castingInfo by id fail, itemId:%s, err:%s", item.Id, err)
			}

			if casting != nil {
				collection, err := svc.collection.GetCollectionByItemId(casting.ItemId)
				if err != nil {
					log.Log.Errorf("collection_trace: get collection by itemId fail, itemId:%s, err:%s", casting.ItemId, err)
				}

				if collection != nil {
					item.Name = collection.CollectionName
				}
			}

		}

		return errdef.SUCCESS, result.Data, nil, 1
	}

	record, err := svc.collection.GetCirculationRecordByTxHash(nftHash)
	if err != nil {
		log.Log.Errorf("collection_trace: get circulation record fail, nftHash:%s, err:%s", nftHash, err)
	}

	txHash := ""
	if record != nil {
		casting, err := svc.collection.GetCastingInfoById(fmt.Sprint(record.CastingId))
		if err != nil {
			log.Log.Errorf("collection_trace: get casting info by id fail, id:%d, err:%s", record.CastingId, err)
		}

		if casting != nil {
			txHash = nftHash
			nftHash = casting.ItemHash
		}
	}

	if record == nil {
		casting, err := svc.collection.GetCastingInfoByTxHash(nftHash)
		if err != nil {
			log.Log.Errorf("collection_trace: get casting info by id fail, id:%d, err:%s", record.CastingId, err)
		}

		if casting != nil {
			txHash = nftHash
			nftHash = casting.ItemHash
		}
	}

	result, err := mavata.NftHistoryQuery(config.Global.BlockChainClassId, nftHash, "DATE_DESC", fmt.Sprint(offset), fmt.Sprint(size), txHash)
	if err != nil {
		return errdef.ERROR, nil, nil, 0
	}

	if result == nil {
		log.Log.Errorf("collection_trace: history query fail, nftId:%s", nftHash)
		return errdef.ERROR, nil, nil, 0
	}

	if result.StatusCode != 200 {
		log.Log.Errorf("collection_trace: history query fail, msg:%s, result:%+v", result.Status, result)
		return errdef.ERROR, nil, nil, 0
	}

	casting, err := svc.collection.GetCastingInfoByItemHash(nftHash)
	if err != nil {
		log.Log.Errorf("collection_trace: get casting info by itemHash fail, hash:%s, err:%s", nftHash, err)
	}

	info := &mcollection.CollectionSimpleInfo{}
	if casting != nil {
		collection, err := svc.collection.GetCollectionByItemId(casting.ItemId)
		if err != nil {
			log.Log.Errorf("collection_trace: get collection by itemId fail, itemId:%s, err:%s", casting.ItemId, err)
		}

		if collection != nil {
			info.CollectionName = collection.CollectionName
			info.ItemId = collection.ItemId
			info.ItemNo = casting.ItemNo
			info.ItemHash = casting.ItemHash
			info.Introduction = collection.Introduction

			creator, err := svc.collection.GetCreatorInfo(fmt.Sprint(collection.CreatorId))
			if creator != nil && err == nil {
				info.Creator = creator.CreatorName
			}

			user := svc.user.FindUserByUserid(casting.OwnerId)
			if user != nil {
				info.UserName = user.NickName
			}

		}
	}

	if len(result.Data.OperationRecords) > 0 {
		for _, item := range result.Data.OperationRecords {
			item.Recipient = util.HideUserAddr(item.Recipient)
			item.Signer = util.HideUserAddr(item.Signer)
			item.TxHash = util.HideUserAddr(item.TxHash)
		}
	}

	return errdef.SUCCESS, result.Data, info, 0
}
