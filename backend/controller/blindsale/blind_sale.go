package blindsale

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mannouncement"
	"cmart-service/server/models/mblind"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strings"
	"time"
)

// BlindSaleModule 盲盒二级市场
type BlindSaleModule struct {
	context  *gin.Context
	Engine   *xorm.Session
	blindBox *mblind.BlindBoxModel
	user     *muser.UserModel
	notify   *mnotify.NotifyModel
}

func New(c *gin.Context) BlindSaleModule {
	socket := dao.AppEngine.NewSession()

	return BlindSaleModule{
		context:  c,
		Engine:   socket,
		blindBox: mblind.NewBlindBoxModel(socket),
		user:     muser.NewUserModel(socket),
		notify:   mnotify.NewNotifyModel(socket),
	}
}

func (svc *BlindSaleModule) AddSaleBlind(req *mblind.AddSaleBlindRequest) int {
	saleBlind := new(models.NftBlindConsignmentSale)
	exist, err := svc.Engine.Where("blind_id = ?", req.BlindId).Get(saleBlind)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] AddSaleBlind db.get fail err:%v", err)
		return errdef.ERROR
	}
	if exist {
		return errdef.SALE_EXIST_BLIND_ERROR
	}
	saleBlind.BlindId = req.BlindId
	saleBlind.ConsignmentSaleBegin = req.Begin
	saleBlind.ConsignmentSaleEnd = req.End
	if req.LimitPrice > 0 {
		saleBlind.LimitPrice = int(req.LimitPrice)
		saleBlind.IsLimitPrice = 1
	}
	saleBlind.CreateAt = time.Now().Unix()
	saleBlind.UpdateAt = time.Now().Unix()

	if time.Now().Unix() > req.Begin && time.Now().Unix() <= req.End {
		saleBlind.IsConsignmentSale = 1
	}
	//检测盲盒是否存在
	collection := new(models.NftBlind)
	itemExist, err := svc.Engine.Where("blind_id=?", saleBlind.BlindId).Get(collection)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] AddSaleBlind db.Get fail err:%v", err)
		return errdef.ERROR
	}
	if !itemExist {
		return errdef.BLINDBOX_NOT_EXIST
	}
	//开启事物
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}
	//写入寄售
	_, err = svc.Engine.InsertOne(saleBlind)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] AddSaleBlind db.insert one fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	//插入公告
	_, err = svc.Engine.InsertOne(prepareAnnouncementData(saleBlind, collection, 6, 0))
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] AddSaleBlind db.insert fail err:%g", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	svc.Engine.Commit()
	return errdef.SUCCESS
}

// coverList 公告封面
var coverList = map[int]string{
	1: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/operate_0001.png",  //运营
	2: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/activity_0001.png", //活动
	3: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/limit_0001.png",    //限价
	6: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/blindbox_0001.png", //盲盒
	5: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/limit_0001.png",    //限价
}

func prepareAnnouncementData(saleBlind *models.NftBlindConsignmentSale, blind *models.NftBlind, typ int, isTop int) *models.NftAnnouncement {
	//获取模板
	title, content := mannouncement.GetAnnouncementTemplate(typ)
	newAnouncement := new(models.NftAnnouncement)
	newAnouncement.Typ = typ
	newAnouncement.Cover = coverList[typ]
	newAnouncement.ItemId = blind.BlindId
	newAnouncement.IsTop = isTop
	newAnouncement.IsPub = 1
	newAnouncement.Title = strings.ReplaceAll(title, "${{price}}", fmt.Sprintf("%.2f", float64(saleBlind.LimitPrice)/float64(100)))
	newAnouncement.Title = strings.ReplaceAll(newAnouncement.Title, "${{collectionName}}", blind.BlindName)
	newAnouncement.Title = strings.ReplaceAll(newAnouncement.Title, "${{time}}", time.Now().Format("15:04:05"))
	newAnouncement.Content = strings.ReplaceAll(content, "${{price}}", fmt.Sprintf("%.2f", float64(saleBlind.LimitPrice)/float64(100)))
	newAnouncement.Content = strings.ReplaceAll(newAnouncement.Content, "${{collectionName}}", blind.BlindName)
	newAnouncement.Content = strings.ReplaceAll(newAnouncement.Content, "${{time}}", time.Unix(saleBlind.ConsignmentSaleBegin, 0).Format("15:04:05"))
	newAnouncement.CreateAt = time.Now().Unix()
	newAnouncement.UpdateAt = time.Now().Unix()
	return newAnouncement
}

// 更新藏品限价
func (svc *BlindSaleModule) UpdateSaleBlindLimitPrice(req *mblind.UpdateSaleBlindLimitPriceRequest) int {
	saleBlind := new(models.NftBlindConsignmentSale)
	_, err := svc.Engine.Where("id = ?", req.ID).Get(saleBlind)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindLimitPrice db.get fail err:%v", err)
		return errdef.ERROR
	}
	if req.LimitPrice == 0 {
		return errdef.INVALID_PARAMS
	}
	_, err = svc.Engine.Table(saleBlind).Where("id=?", req.ID).Update(map[string]interface{}{
		"update_at":      time.Now().Unix(),
		"limit_price":    req.LimitPrice,
		"is_limit_price": 1,
	})
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindLimitPrice db.insert one fail err:%v", err)
		return errdef.ERROR
	}
	blind := new(models.NftBlind)
	exist, err := svc.Engine.Where("blind_id=?", saleBlind.BlindId).Get(blind)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindLimitPrice db.Get fail err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindLimitPrice db.Get collection is not exist itemId:%s", saleBlind.BlindId)
		return errdef.ERROR
	}
	anouncement := new(models.NftAnnouncement)
	exist, err = svc.Engine.Where("item_id=? and typ=3 and is_pub=1", saleBlind.BlindId).Get(anouncement)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindLimitPrice db.Get fail err:%v", err)
		return errdef.ERROR
	}
	if exist {
		newAnouncement := new(models.NftAnnouncement)
		newAnouncement.Typ = 3
		newAnouncement.Cover = coverList[3]
		newAnouncement.ItemId = anouncement.ItemId
		newAnouncement.IsTop = anouncement.IsTop
		newAnouncement.IsPub = anouncement.IsPub
		title := anouncement.Title
		title = strings.ReplaceAll(title, "${{price}}", fmt.Sprintf("%.2f", float64(saleBlind.LimitPrice)/float64(100)))
		title = strings.ReplaceAll(title, "${{collectionName}}", fmt.Sprintf("《%s》", blind.BlindName))
		newAnouncement.Title = title
		content := anouncement.Content
		content = strings.ReplaceAll(anouncement.Content, "${{price}}", fmt.Sprintf("%.2f", float64(saleBlind.LimitPrice)/float64(100)))
		content = strings.ReplaceAll(anouncement.Content, "${{collectionName}}", fmt.Sprintf("《%s》", blind.BlindName))
		newAnouncement.Content = content
		newAnouncement.CreateAt = time.Now().Unix()
		newAnouncement.UpdateAt = time.Now().Unix()
		_, err = svc.Engine.InsertOne(newAnouncement)
		if err != nil {
			log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindLimitPrice db.insert fail err:%g", err)
			return errdef.ERROR
		}
	} else {
		if saleBlind.LimitPrice != int(req.LimitPrice) {
			saleBlind.LimitPrice = int(req.LimitPrice)
			newAnouncement := prepareAnnouncementData(saleBlind, blind, 5, 1)
			_, err = svc.Engine.InsertOne(newAnouncement)
			if err != nil {
				log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindLimitPrice db.insert fail err:%g", err)
				return errdef.ERROR
			}
		}

	}
	return errdef.SUCCESS
}

// 更新藏品流通量
func (svc *BlindSaleModule) UpdateSaleBlindTurnWeight(req *mblind.UpdateSaleBlindTurnWeightRequest) int {
	saleBlind := new(models.NftBlindConsignmentSale)
	_, err := svc.Engine.Where("id = ?", req.ID).Get(saleBlind)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindTurnWeight db.get fail err:%v", err)
		return errdef.ERROR
	}
	_, err = svc.Engine.Table(saleBlind).Where("id=?", req.ID).Update(map[string]interface{}{
		"update_at":      time.Now().Unix(),
		"turn_weight":    req.TurnWeight,
		"is_limit_price": 1,
	})
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] UpdateSaleBlindTurnWeight db.insert one fail err:%v", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

// 关闭寄售
func (svc *BlindSaleModule) CloseSaleBlind(req *mblind.CloseSaleBlindRequest) int {
	// 开启事务 添加卖单记录、添加sale product 表
	err := svc.Engine.Begin()
	defer svc.Engine.Rollback()
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] CloseSaleBlind svc.Engine.Begin fail err:%v", err)
		return errdef.ERROR
	}
	saleBlind := new(models.NftBlindConsignmentSale)
	_, err = svc.Engine.Where("id = ?", req.ID).Get(saleBlind)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] CloseSaleBlind db.get fail err:%v", err)
		return errdef.ERROR
	}
	_, err = svc.Engine.Table(saleBlind).Where("id=?", req.ID).Update(map[string]interface{}{
		"update_at":           time.Now().Unix(),
		"is_consignment_sale": req.Status,
	})
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] CloseSaleBlind db.insert one fail err:%v", err)
		return errdef.ERROR
	}

	//更新记录为撤单
	record := new(models.NftPlatformSaleRecord)
	_, err = svc.Engine.Table(record).Where("item_id =? and item_type=1 and is_cancel=0", saleBlind.BlindId).Update(map[string]interface{}{
		"is_cancel": 1,
		"update_at": time.Now().Unix(),
	})
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] CloseSaleBlind db.Update fail err:%v", err)
		return errdef.ERROR
	}
	product := new(models.NftBlindConsignmentSaleProduct)
	rows, err := svc.Engine.Where("blind_id=? and sale_out=0 and is_lock=0", saleBlind.BlindId).Delete(product)
	// 删除未售卖的商品表
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] CloseSaleBlind db.Delete fail err:%v", err)
		return errdef.ERROR
	}
	_, err = svc.Engine.Table(new(models.NftBlindCasting)).Where("blind_id=?", saleBlind.BlindId).Update(map[string]interface{}{
		"sale_record_id": 0,
	})
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] CloseSaleBlind db.update fail err:%v", err)
		return errdef.ERROR
	}
	log.Log.Infof("SaleRecordCancel rows:%d", rows)
	err = svc.Engine.Commit()
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] CloseSaleBlind db.Commit fail err:%v", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

// SaleBlindList 寄售列表
func (svc *BlindSaleModule) SaleBlindList(req *mblind.SaleBlindListRequest) (int, *mblind.SaleBlindResponseResponse) {
	dataList := make([]models.NftBlindConsignmentSale, 0)
	dataMap := make(map[string]models.NftBlindConsignmentSale)
	err := svc.Engine.Limit(req.Size, (req.Page-1)*req.Size).Find(&dataList)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleBlindList db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	var total int64
	total, err = svc.Engine.Count(new(models.NftBlindConsignmentSale))
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleBlindList db.count fail err:%v", err)
		return errdef.ERROR, nil
	}
	for i, _ := range dataList {
		o := dataList[i]
		dataMap[o.BlindId] = o
	}

	resultList := make([]mblind.SaleBlindModel, 0)
	itemIds := make([]string, 0)
	for _, o := range dataList {
		itemIds = append(itemIds, o.BlindId)
	}
	type BlindCastingReport struct {
		BlindId           string `json:"blindId"`
		ActCount          int64  `json:"actCount"`          //流通量
		PlatformHoldCount int64  `json:"platformHoldCount"` //平台持有量
		UserHoldCount     int64  `json:"userHoldCount"`     //用户持有量
		BlockchainCount   int64  `json:"blockchain_count"`  //区块链存量
		TotalUserCost     int64  `json:"total_user_cost"`   //用户总成本
	}

	type SaleBlindReport struct {
		BlindId       string  `json:"blindId"`
		SaleCount     int64   `json:"saleCount"` //当前寄售数量
		MinPrice      int64   `json:"minPrice"`
		MaxPrice      int64   `json:"maxPrice"`
		AvgPrice      float64 `json:"avgPrice"`
		Begin         int64   `json:"begin"`
		End           int64   `json:"end"`
		SaleOutCount  int64   `json:"saleOutCount"`
		TurnOverCount float64 `json:"turn_over_count"` //藏品换手率
	}
	castingMap := make(map[string]BlindCastingReport)
	collectionMap := make(map[string]models.NftBlind)
	stockMap := make(map[string]models.NftBlindBoxStock)
	saleProductReportMap := make(map[string]SaleBlindReport)
	if len(itemIds) > 0 {
		casting := new(models.NftBlindCasting)
		castingReportList := make([]BlindCastingReport, 0)
		err = svc.Engine.Table(casting).
			Select("blind_id,count(if(is_delete=0,1,null)) as blockchain_count, count(if(is_delete=0,1,NULL)) as act_count,count(if(owner_type=1,1,null)) as platform_hold_count,count(if(owner_type=0,1,null)) as user_hold_count,sum(if(owner_type=0,price,null)) as total_user_cost").
			In("blind_id", itemIds).Where("is_delete = 0").GroupBy("blind_id").Find(&castingReportList)
		if err != nil {
			log.Log.Errorf("[blind_box_sale_trace] SaleBlindList db.Find fail err:%v", err)
		}
		log.Log.Infof("castingReportList:%+v", castingReportList)

		saleProduct := new(models.NftBlindConsignmentSaleProduct)
		saleProductReportList := make([]SaleBlindReport, 0)
		err = svc.Engine.Table(saleProduct).
			Select("blind_id,count(if(sale_out=0,1,null)) as sale_count,max(if(sale_out=0,sale_price,null)) as max_price,min(if(sale_out=0,sale_price,null)) as min_price,avg(if(sale_out=0,sale_price,null)) as avg_price,count(if(sale_out=1,1,null)) as sale_out_count").
			In("blind_id", itemIds).GroupBy("blind_id").Find(&saleProductReportList)
		if err != nil {
			log.Log.Errorf("[blind_box_sale_trace] SaleBlindList db.Find fail err:%v", err)
		}

		for i, _ := range saleProductReportList {
			o := saleProductReportList[i]
			saleProductReportMap[o.BlindId] = o
		}

		for i, _ := range castingReportList {
			o := castingReportList[i]
			castingMap[o.BlindId] = o
		}
		//发行量 stock
		stockList := make([]models.NftBlindBoxStock, 0)
		err = svc.Engine.In("blind_id", itemIds).Find(&stockList)
		if err != nil {
			log.Log.Errorf("[blind_box_sale_trace] SaleBlindList db.Find fail err:%v", err)
		}
		for i, _ := range stockList {
			o := stockList[i]
			stockMap[o.BlindId] = o
		}

		//藏品信息 collection
		collectionList := make([]models.NftBlind, 0)
		err = svc.Engine.In("blind_id", itemIds).Find(&collectionList)
		if err != nil {
			log.Log.Errorf("[blind_box_sale_trace] SaleBlindList db.Find fail err:%v", err)
		}
		for i, _ := range collectionList {
			o := collectionList[i]
			collectionMap[o.BlindId] = o
		}
	}

	for _, itemId := range itemIds {
		stat := 1
		if saleProductReportMap[itemId].SaleCount == 0 {
			stat = 2
		}
		userCost := "0.00"
		if castingMap[itemId].TotalUserCost != 0 && castingMap[itemId].UserHoldCount != 0 {
			userCost = fmt.Sprintf("%.2f", float64(castingMap[itemId].TotalUserCost)/float64(100)/float64(castingMap[itemId].UserHoldCount))
		}
		//换手率=二级市场已售数量/发售数量
		turnOverRate := float64(saleProductReportMap[itemId].SaleOutCount) / float64(stockMap[itemId].Stock)
		resultList = append(resultList, mblind.SaleBlindModel{
			BlindName:         collectionMap[itemId].BlindName,
			ActCount:          castingMap[itemId].ActCount,
			PlatformHoldCount: castingMap[itemId].PlatformHoldCount,
			UserHoldCount:     castingMap[itemId].UserHoldCount,
			SaleTotal:         int64(stockMap[itemId].TotalStock),
			SaleCount:         saleProductReportMap[itemId].SaleCount,
			SaleMinPrice:      saleProductReportMap[itemId].MinPrice,
			SaleAvgPrice:      int64(saleProductReportMap[itemId].AvgPrice),
			Begin:             dataMap[itemId].ConsignmentSaleBegin,
			End:               dataMap[itemId].ConsignmentSaleEnd,
			TurnOverRate:      turnOverRate,
			Stat:              stat,
			LimitPrice:        dataMap[itemId].LimitPrice,
			BlindId:           itemId,
			Id:                dataMap[itemId].Id,
			IsConsignmentSale: dataMap[itemId].IsConsignmentSale,
			BlockchainCount:   castingMap[itemId].BlockchainCount,
			TurnWeight:        dataMap[itemId].TurnWeight,
			PlatformCost:      "",
			UserCost:          userCost,
		})
	}

	return errdef.SUCCESS, &mblind.SaleBlindResponseResponse{
		List:  resultList,
		Total: total,
	}
}

// SaleRecordAdd 新增卖单
func (svc *BlindSaleModule) SaleRecordAdd(req *mblind.SaleRecordAddRequest) int {
	// 判断item ID useid 的库存是否足够
	user := new(models.User)
	ok, err := svc.Engine.Where("mobile_num=?", req.MobileNum).Get(user)
	if !ok || err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: find user by userid err:%s, userid:%v", err, req.MobileNum)
		return errdef.ERROR
	}
	//必须是官方账号才可以
	if user.AccountType != 1 {
		return errdef.USER_TYPE_NOT_MATCH
	}

	saleCollection := new(models.NftBlindConsignmentSale)
	_, err = svc.Engine.Where("blind_id = ?", req.BlindId).Desc("id").Get(saleCollection)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: query blind fail err:%v", err)
		return errdef.ERROR
	}

	if saleCollection.IsLimitPrice == 1 && saleCollection.LimitPrice < int(req.SalePrice) {
		return errdef.SALE_COLLECTION_Limit_PRICE //寄售价不能高于限价
	}

	collection := new(models.NftBlind)
	ok, err = svc.Engine.Where("blind_id=?", req.BlindId).Get(collection)
	if !ok || err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: find user by collection err:%s, BlindId:%v", err, req.BlindId)
		return errdef.ERROR
	}
	// 开启事务 添加卖单记录、添加sale product 表
	err = svc.Engine.Begin()

	if err != nil {
		log.Log.Errorf("svc.Engine.Begin fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	total, err := svc.Engine.Table(new(models.NftBlindCasting)).Where("owner_id =? and blind_id=? and is_delete =0 ", user.UserId, req.BlindId).Count()
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: count casting fail err:%v", err)
	}
	if req.SaleCount > total {
		log.Log.Infof("req.saleCount:%d,total:%d", req.SaleCount, total)
		svc.Engine.Rollback()
		return errdef.SALE_COUNT_EXCEED_LIMIT
	}
	castings := make([]models.NftBlindCasting, 0)
	err = svc.Engine.Table(new(models.NftBlindCasting)).Limit(int(req.SaleCount)).Where("owner_id =? and blind_id=? and is_delete =0 and sale_record_id=0", user.UserId, req.BlindId).Find(&castings)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: db.Find fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	wallet := &models.WalletDetail{}
	ok, err = svc.Engine.Where("identifier=?", consts.YOP_WALLET).Get(wallet)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd:: get wallet detail fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	record := new(models.NftPlatformSaleRecord)
	record.ItemId = req.BlindId
	record.ItemType = 1
	record.OwnerId = user.UserId
	record.MobileNum = user.MobileNum
	record.SalePrice = int(req.SalePrice)
	record.Total = int(req.SaleCount)
	record.CollectionName = collection.BlindName
	record.IsCancel = 0
	record.CreateAt = time.Now().Unix()
	record.UpdateAt = time.Now().Unix()

	row, err := svc.Engine.InsertOne(record)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: InsertOne fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	if row != 1 {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: InsertOne NftPlatformSaleRecord row !=1 row:%d", row)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	ids := ""
	if wallet != nil {
		walletIds := make([]int, 0)
		walletIds = append(walletIds, wallet.Id)
		ids, _ = util.JsonFast.MarshalToString(walletIds)
	}

	products := make([]models.NftBlindConsignmentSaleProduct, 0)
	for _, o := range castings {
		row, err := svc.Engine.Table(new(models.NftBlindCasting)).Where("id=? and sale_record_id=0", o.Id).Update(map[string]interface{}{
			"sale_record_id": record.Id,
		})
		if err != nil {
			log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: db.Update casting fail err:%v", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
		if row == 0 {
			log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: db.Update casting row is zero")
			svc.Engine.Rollback()
			return errdef.ERROR
		}
		products = append(products, models.NftBlindConsignmentSaleProduct{
			BlindId:      o.BlindId,
			BlindNo:      o.BlindNo,
			BlindHash:    o.BlindHash,
			OwnerId:      o.OwnerId,
			OwnerType:    o.OwnerType,
			SaleOut:      0,
			CreateAt:     time.Now().Unix(),
			OrderNum:     o.OrderNum,
			SalePrice:    int(req.SalePrice),
			IsLock:       0,
			CastingId:    o.Id,
			SaleRecordId: record.Id,
			WalletIds:    ids,
		})
	}
	rows, err := svc.Engine.InsertMulti(products)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: InsertMulti fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	if rows != req.SaleCount {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: insert rows:%d,req.SaleCount:%d", rows, req.SaleCount)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	err = svc.Engine.Commit()
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordAdd: db.Commit fail err:%v", err)
		return errdef.ERROR
	}
	return errdef.SUCCESS
}
func (svc *BlindSaleModule) SaleRecordCancel(req *mblind.CommonIdRequest) int {
	// 开启事务 添加卖单记录、添加sale product 表
	err := svc.Engine.Begin()
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordCancel: svc.Engine.Begin fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	//更新记录为撤单
	record := new(models.NftPlatformSaleRecord)
	row, err := svc.Engine.Table(record).Where("id=? and is_cancel=0", req.ID).Update(map[string]interface{}{
		"is_cancel": 1,
		"update_at": time.Now().Unix(),
	})
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordCancel: db.Update fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	if row != 1 {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordCancel: db.Update row!=1 row:%d", row)
		return errdef.ERROR
	}
	product := new(models.NftBlindConsignmentSaleProduct)
	rows, err := svc.Engine.Where("sale_record_id=? and sale_out=0 and is_lock=0", req.ID).Delete(product)
	// 删除未售卖的商品表
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordCancel: db.Delete fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	_, err = svc.Engine.Table(new(models.NftBlindCasting)).Where("sale_record_id=?", req.ID).Update(map[string]interface{}{
		"sale_record_id": 0,
	})
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordCancel: db.update fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	log.Log.Infof("[blind_box_sale_trace] SaleRecordCancel: SaleRecordCancel rows:%d", rows)
	err = svc.Engine.Commit()
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] SaleRecordCancel: db.Commit fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	svc.Engine.Commit()
	return errdef.SUCCESS
}
func (svc *BlindSaleModule) PlatformUserBlindList(mobileNum string) (int, *mblind.PlatformUserBlindListResponse) {
	user := new(models.User)
	ok, err := svc.Engine.Where("mobile_num=?", mobileNum).Get(user)
	if !ok || err != nil {
		log.Log.Errorf("[blind_box_sale_trace] PlatformUserBlindList: find user by mobile_num err:%s, mobile_num:%v", err, mobileNum)
		return errdef.ERROR, nil
	}

	if user.AccountType != consts.OWNER_TYPE_OFFICIAL {
		log.Log.Errorf("[blind_box_sale_trace] PlatformUserBlindList: user not official, err:%s, mobile_num:%v", err, mobileNum)
		return errdef.ERROR, nil
	}

	type CastingReport struct {
		BlindId string `json:"blindId"`
		Total   int64  `json:"total"`
	}
	castings := make([]CastingReport, 0)
	castingMap := make(map[string]CastingReport)
	err = svc.Engine.SQL("select count(1) as total, blind_id from nft_blind_casting where owner_id=? and is_delete=0 group by blind_id", user.UserId).Find(&castings)
	//err = svc.Engine.Table(new(models.NftCollectionCasting)).Where("owner_id=?", user.UserId).
	//	Select("item_id,count(1) as total").GroupBy("item_id").Find(&castings)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] PlatformUserBlindList: db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	itemIds := make([]string, 0)
	for _, o := range castings {
		itemIds = append(itemIds, o.BlindId)
		castingMap[o.BlindId] = o
	}
	collectionMap := make(map[string]models.NftBlind)
	if len(itemIds) > 0 {
		collections := make([]models.NftBlind, 0)
		err = svc.Engine.In("blind_id", itemIds).Find(&collections)
		if err != nil {
			log.Log.Errorf("[blind_box_sale_trace] PlatformUserBlindList: db.Find fail err:%v", err)
			return errdef.ERROR, nil
		}

		for _, o := range collections {
			collectionMap[o.BlindId] = o
		}
	}

	reslults := make([]mblind.PlatformUserBlindListModel, 0)
	for _, itemId := range itemIds {
		reslults = append(reslults, mblind.PlatformUserBlindListModel{
			BlindId:   itemId,
			BlindName: collectionMap[itemId].BlindName,
			Total:     castingMap[itemId].Total,
		})
	}
	return errdef.SUCCESS, &mblind.PlatformUserBlindListResponse{
		List: reslults,
	}
}

// 平台用户卖单列表
func (svc *BlindSaleModule) PlatformUserSaleList(req *mblind.SaleBlindListRequest) (int, *mblind.PlatformUserSaleListResponse) {
	dataList := make([]models.NftPlatformSaleRecord, 0)
	datarMap := make(map[int64]models.NftPlatformSaleRecord)
	resultList := make([]mblind.PlatformUserSaleRecordModel, 0)
	ids := make([]int64, 0)
	err := svc.Engine.Where("item_type = 1").Limit(req.Size, (req.Page-1)*req.Size).OrderBy("create_at desc").Find(&dataList)
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] PlatformUserSaleList: db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	total, err := svc.Engine.Where("item_type = 1").Count(new(models.NftPlatformSaleRecord))
	if err != nil {
		log.Log.Errorf("[blind_box_sale_trace] PlatformUserSaleList: db.Count fail err:%v", err)
		return errdef.ERROR, nil
	}
	for i, _ := range dataList {
		o := dataList[i]
		datarMap[o.Id] = o
		ids = append(ids, o.Id)
	}

	type UserSaleProductReport struct {
		SaleRecordId       int64 `json:"sale_record_id"`
		SaleCount          int64 `json:"sale_count"`            //当前卖单量
		SaleOutTotalCount  int64 `json:"sale_out_total_count"`  //总成交量
		SaleOutDailyCount  int64 `json:"sale_out_daily_count"`  //当日成交量
		SaleOutTotalAmount int64 `json:"sale_out_total_amount"` // 总成交额
		SaleOutDailyAmount int64 `json:"sale_out_daily_amount"` // 当日成交额
	}

	//type UserBlindSaleProductReport struct {
	//	UserId    string `json:"userId"` //uid
	//	BlindId   string `json:"blindId"`
	//	SaleCount int64  `json:"saleCount"` //当前卖单量
	//	BlindName string `json:"blindName"`
	//}

	//type CastingReport struct {
	//	UserId    string `json:"userId"`    //uid
	//	ItemTotal int64  `json:"itemTotal"` //藏品总数
	//}
	userSaleProductReportMap := make(map[int64]UserSaleProductReport)
	if len(ids) > 0 {
		saleProduct := new(models.NftBlindConsignmentSaleProduct)
		userSaleProductReportList := make([]UserSaleProductReport, 0)
		err = svc.Engine.Table(saleProduct).
			Select("sale_record_id ,count(if(sale_out=0,1,null)) as sale_count,count(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),1,null)) as sale_out_daily_count,count(if(sale_out=1,1,null)) as sale_out_total_count,sum(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),sale_price,0)) as sale_out_daily_amount,sum(if(sale_out=1,sale_price,0)) as sale_out_total_amount").
			In("sale_record_id", ids).GroupBy("sale_record_id").Find(&userSaleProductReportList)
		//Select("sale_record_id ,count(if(sale_out=0,1,null)) as sale_count,count(if(sale_out=1,1,null)) as sale_out_total_count,sum(if(sale_out=1,sale_price,0)) as sale_out_total_amount").
		//In("sale_record_id", ids).GroupBy("sale_record_id").Find(&userSaleProductReportList)
		if err != nil {
			log.Log.Errorf("[blind_box_sale_trace] PlatformUserSaleList: db.Find fail err:%v", err)
		}
		log.Log.Infof("[blind_box_sale_trace] PlatformUserSaleList: saleProductReportList:%+v", userSaleProductReportList)
		for i, _ := range userSaleProductReportList {
			o := userSaleProductReportList[i]
			userSaleProductReportMap[o.SaleRecordId] = o
		}
	}
	for _, id := range ids {
		resultList = append(resultList, mblind.PlatformUserSaleRecordModel{
			Id:                 id,
			UserId:             datarMap[id].OwnerId,
			MobileNum:          datarMap[id].MobileNum,
			BlindName:          datarMap[id].CollectionName,
			SaleTotal:          int64(datarMap[id].Total),
			SalePrice:          int64(datarMap[id].SalePrice),
			SaleOutTotalCount:  userSaleProductReportMap[id].SaleOutTotalCount,
			RemainSaleTotal:    userSaleProductReportMap[id].SaleCount,
			SaleOutTotalAmount: userSaleProductReportMap[id].SaleOutTotalAmount,
			SaleTime:           datarMap[id].CreateAt,
			IsCancel:           datarMap[id].IsCancel,
			//todo 增加限价
		})
	}

	return errdef.SUCCESS, &mblind.PlatformUserSaleListResponse{
		List:  resultList,
		Total: total,
	}
}
