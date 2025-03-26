package csale

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/backend/controller/corder"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/common"
	"cmart-service/server/models/mannouncement"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/msale"
	"cmart-service/server/models/muser"
	mq "cmart-service/server/pulsarmq/event"
	"cmart-service/server/pulsarmq/protocol"
	"cmart-service/server/util"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strings"
	"time"
)

type CSaleModule struct {
	context *gin.Context
	Engine  *xorm.Session
	user    *muser.UserModel
}

func New(c *gin.Context) CSaleModule {
	socket := dao.AppEngine.NewSession()

	return CSaleModule{
		context: c,
		user:    muser.NewUserModel(socket),
		Engine:  socket,
	}
}

// 添加藏品
func (svc *CSaleModule) AddSaleCollection(req *msale.AddSaleCollectionRequest) int {
	saleCollection := new(models.NftCollectionConsignmentSale)
	exist, err := svc.Engine.Where("item_id = ?", req.ItemId).Get(saleCollection)
	if err != nil {
		log.Log.Errorf("db.get fail err:%v", err)
		return errdef.ERROR
	}
	if exist {
		return errdef.SALE_EXIST_COLLECTION_ERROR
	}
	saleCollection.ItemId = req.ItemId
	saleCollection.ConsignmentSaleBegin = req.Begin
	saleCollection.ConsignmentSaleEnd = req.End
	//if req.LimitLowestPrice > 0 && req.LimitLowestPrice < 500 {
	//	return errdef.SALE_COLLECTION_Limit_LOWEST_PRICE_LOWER5
	//}
	if req.LimitPrice > 0 || req.LimitLowestPrice > 0 {
		saleCollection.LimitPrice = int(req.LimitPrice)
		saleCollection.IsLimitPrice = 1
		saleCollection.LimitLowestPrice = int(req.LimitLowestPrice)
	}

	saleCollection.CreateAt = time.Now().Unix()
	saleCollection.UpdateAt = time.Now().Unix()

	if time.Now().Unix() > req.Begin && time.Now().Unix() <= req.End {
		saleCollection.IsConsignmentSale = 1
	}
	//检测藏品是否存在
	collection := new(models.NftCollection)
	itemExist, err := svc.Engine.Where("item_id=?", saleCollection.ItemId).Get(collection)
	if err != nil {
		log.Log.Errorf("db.Get fail err:%v", err)
		return errdef.ERROR
	}
	if !itemExist {
		return errdef.COLLECTION_NOT_EXISTS
	}
	//开启事物
	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}
	//写入寄售
	_, err = svc.Engine.InsertOne(saleCollection)
	if err != nil {
		log.Log.Errorf("db.insert one fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	//插入公告
	_, err = svc.Engine.InsertOne(prepareAnnouncementData(saleCollection, collection, 4, 0))
	if err != nil {
		log.Log.Errorf("db.insert fail err:%g", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	//写入分区数据
	if len(req.Partitions) > 0 {
		var partitions []models.NftConsignmentPartition
		err = svc.Engine.Table(new(models.NftConsignmentPartition)).In("id", req.Partitions).Find(&partitions)
		if err != nil {
			log.Log.Errorf("check partition exist fail, err:%v", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
		if len(req.Partitions) != len(partitions) {
			svc.Engine.Rollback()
			return errdef.PARTITION_NOT_EXIST
		}
		var salePartitions []models.NftConsignmentSalePartition
		for _, partitionID := range req.Partitions {
			salePartitions = append(salePartitions, models.NftConsignmentSalePartition{
				SaleId:      int(saleCollection.Id),
				ItemId:      collection.ItemId,
				PartitionId: partitionID,
				CreateAt:    int(time.Now().Unix()),
				UpdateAt:    int(time.Now().Unix()),
			})
		}
		_, err = svc.Engine.InsertMulti(&salePartitions)
		if err != nil {
			log.Log.Errorf("insert collection partition fail, err:%v", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
	}
	svc.Engine.Commit()
	return errdef.SUCCESS
}
func prepareAnnouncementData(saleCollection *models.NftCollectionConsignmentSale, collection *models.NftCollection, typ int, isTop int) *models.NftAnnouncement {
	//获取模板
	title, content := mannouncement.GetAnnouncementTemplate(typ)
	newAnouncement := new(models.NftAnnouncement)
	newAnouncement.Typ = typ
	newAnouncement.Cover = coverList[typ]
	newAnouncement.ItemId = collection.ItemId
	newAnouncement.IsTop = isTop
	newAnouncement.IsPub = 1
	newAnouncement.Title = strings.ReplaceAll(title, "${{price}}", fmt.Sprintf("%.2f", float64(saleCollection.LimitPrice)/float64(100)))
	newAnouncement.Title = strings.ReplaceAll(newAnouncement.Title, "${{collectionName}}", collection.CollectionName)
	newAnouncement.Title = strings.ReplaceAll(newAnouncement.Title, "${{time}}", time.Now().Format("15:04:05"))
	newAnouncement.Content = strings.ReplaceAll(content, "${{price}}", fmt.Sprintf("%.2f", float64(saleCollection.LimitPrice)/float64(100)))
	newAnouncement.Content = strings.ReplaceAll(newAnouncement.Content, "${{collectionName}}", collection.CollectionName)
	newAnouncement.Content = strings.ReplaceAll(newAnouncement.Content, "${{time}}", time.Unix(saleCollection.ConsignmentSaleBegin, 0).Format("15:04:05"))
	newAnouncement.CreateAt = time.Now().Unix()
	newAnouncement.UpdateAt = time.Now().Unix()
	return newAnouncement
}

// 更新藏品限价
func (svc *CSaleModule) UpdateSaleCollectionLimitPrice(req *msale.UpdateSaleCollectionLimitPriceRequest) int {
	saleCollection := new(models.NftCollectionConsignmentSale)
	_, err := svc.Engine.Where("id = ?", req.ID).Get(saleCollection)
	if err != nil {
		log.Log.Errorf("db.get fail err:%v", err)
		return errdef.ERROR
	}
	if req.LimitPrice == 0 {
		return errdef.INVALID_PARAMS
	}
	_, err = svc.Engine.Table(saleCollection).Where("id=?", req.ID).Update(map[string]interface{}{
		"update_at":          time.Now().Unix(),
		"limit_price":        req.LimitPrice,
		"limit_lowest_price": req.LimitLowestPrice,
		"is_limit_price":     1,
	})
	if err != nil {
		log.Log.Errorf("db.insert one fail err:%v", err)
		return errdef.ERROR
	}
	collection := new(models.NftCollection)
	exist, err := svc.Engine.Where("item_id=?", saleCollection.ItemId).Get(collection)
	if err != nil {
		log.Log.Errorf("db.Get fail err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		log.Log.Errorf("db.Get collection is not exist itemId:%s", saleCollection.ItemId)
		return errdef.ERROR
	}
	anouncement := new(models.NftAnnouncement)
	exist, err = svc.Engine.Where("item_id=? and typ=3 and is_pub=1", saleCollection.ItemId).Get(anouncement)
	if err != nil {
		log.Log.Errorf("db.Get fail err:%v", err)
		return errdef.ERROR
	}
	if exist {
		newAnouncement := new(models.NftAnnouncement)
		newAnouncement.Typ = 5
		newAnouncement.Cover = coverList[5]
		newAnouncement.ItemId = anouncement.ItemId
		newAnouncement.IsTop = anouncement.IsTop
		newAnouncement.IsPub = anouncement.IsPub
		title := anouncement.Title
		title = strings.ReplaceAll(title, "${{price}}", fmt.Sprintf("%.2f", float64(saleCollection.LimitPrice)/float64(100)))
		title = strings.ReplaceAll(title, "${{collectionName}}", fmt.Sprintf("《%s》", collection.CollectionName))
		newAnouncement.Title = title
		content := anouncement.Content
		content = strings.ReplaceAll(anouncement.Content, "${{price}}", fmt.Sprintf("%.2f", float64(saleCollection.LimitPrice)/float64(100)))
		content = strings.ReplaceAll(anouncement.Content, "${{collectionName}}", fmt.Sprintf("《%s》", collection.CollectionName))
		newAnouncement.Content = content
		newAnouncement.CreateAt = time.Now().Unix()
		newAnouncement.UpdateAt = time.Now().Unix()
		_, err = svc.Engine.InsertOne(newAnouncement)
		if err != nil {
			log.Log.Errorf("db.insert fail err:%g", err)
			return errdef.ERROR
		}
	} else {
		if saleCollection.LimitPrice != int(req.LimitPrice) {
			saleCollection.LimitPrice = int(req.LimitPrice)
			newAnouncement := prepareAnnouncementData(saleCollection, collection, 5, 1)
			_, err = svc.Engine.InsertOne(newAnouncement)
			if err != nil {
				log.Log.Errorf("db.insert fail err:%g", err)
				return errdef.ERROR
			}
		}

	}
	return errdef.SUCCESS
}

// 更新藏品流通量
func (svc *CSaleModule) UpdateSaleCollectionTurnWeight(req *msale.UpdateSaleCollectionTurnWeightRequest) int {
	saleCollection := new(models.NftCollectionConsignmentSale)
	_, err := svc.Engine.Where("id = ?", req.ID).Get(saleCollection)
	if err != nil {
		log.Log.Errorf("db.get fail err:%v", err)
		return errdef.ERROR
	}
	_, err = svc.Engine.Table(saleCollection).Where("id=?", req.ID).Update(map[string]interface{}{
		"update_at":      time.Now().Unix(),
		"turn_weight":    req.TurnWeight,
		"is_limit_price": 1,
	})
	if err != nil {
		log.Log.Errorf("db.insert one fail err:%v", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

// 关闭寄售
func (svc *CSaleModule) CloseSaleCollection(req *msale.CloseSaleCollectionRequest) int {
	// 开启事务 添加卖单记录、添加sale product 表
	err := svc.Engine.Begin()
	defer svc.Engine.Rollback()
	if err != nil {
		log.Log.Errorf("svc.Engine.Begin fail err:%v", err)
		return errdef.ERROR
	}
	saleCollection := new(models.NftCollectionConsignmentSale)
	_, err = svc.Engine.Where("id = ?", req.ID).Get(saleCollection)
	if err != nil {
		log.Log.Errorf("db.get fail err:%v", err)
		return errdef.ERROR
	}
	_, err = svc.Engine.Table(saleCollection).Where("id=?", req.ID).Update(map[string]interface{}{
		"update_at":           time.Now().Unix(),
		"is_consignment_sale": req.Status,
	})
	if err != nil {
		log.Log.Errorf("db.insert one fail err:%v", err)
		return errdef.ERROR
	}

	//更新记录为撤单
	record := new(models.NftPlatformSaleRecord)
	_, err = svc.Engine.Table(record).Where("item_id =? and item_type = 0 and is_cancel=0", saleCollection.ItemId).Update(map[string]interface{}{
		"is_cancel": 1,
		"update_at": time.Now().Unix(),
	})
	if err != nil {
		log.Log.Errorf("db.Update fail err:%v", err)
		return errdef.ERROR
	}
	product := new(models.NftCollectionConsignmentSaleProduct)
	rows, err := svc.Engine.Where("item_id=? and sale_out=0 and is_lock=0", saleCollection.ItemId).Delete(product)
	// 删除未售卖的商品表
	if err != nil {
		log.Log.Errorf("db.Delete fail err:%v", err)
		return errdef.ERROR
	}
	_, err = svc.Engine.Table(new(models.NftCollectionCasting)).Where("item_id=?", saleCollection.ItemId).Update(map[string]interface{}{
		"sale_record_id": 0,
	})
	if err != nil {
		log.Log.Errorf("db.update fail err:%v", err)
		return errdef.ERROR
	}
	log.Log.Infof("SaleRecordCancel rows:%d", rows)
	err = svc.Engine.Commit()
	if err != nil {
		log.Log.Errorf("db.Commit fail err:%v", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

// 寄售列表
func (svc *CSaleModule) SaleCollectionList(req *msale.SaleCollectionListRequest) (int, *msale.SaleCollectionResponseResponse) {
	if req.Size == 0 {
		req.Size = 20
	}
	if req.Page == 0 {
		req.Page = 1
	}
	dataList := make([]models.NftCollectionConsignmentSale, 0)
	dataMap := make(map[string]models.NftCollectionConsignmentSale)
	db := svc.Engine
	if req.Partition != 0 {
		db = db.Join("LEFT", "nft_consignment_sale_partition", "nft_consignment_sale_partition.item_id = nft_collection_consignment_sale.item_id").Where("nft_consignment_sale_partition.partition_id = ?", req.Partition)
	}
	countDB := db.Clone()
	err := db.Limit(req.Size, (req.Page-1)*req.Size).Find(&dataList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	var total int64
	total, err = countDB.Count(new(models.NftCollectionConsignmentSale))
	if err != nil {
		log.Log.Errorf("db.count fail err:%v", err)
		return errdef.ERROR, nil
	}
	for i, _ := range dataList {
		o := dataList[i]
		dataMap[o.ItemId] = o
	}

	resultList := make([]msale.SaleCollectionModel, 0)
	itemIds := make([]string, 0)
	for _, o := range dataList {
		itemIds = append(itemIds, o.ItemId)
	}
	type CastingReport struct {
		ItemId            string `json:"itemId"`
		ActCount          int64  `json:"actCount"`          //流通量
		PlatformHoldCount int64  `json:"platformHoldCount"` //平台持有量
		UserHoldCount     int64  `json:"userHoldCount"`     //用户持有量
		BlockchainCount   int64  `json:"blockchain_count"`  //区块链存量
		TotalUserCost     int64  `json:"total_user_cost"`   //用户总成本
	}

	type SaleProductReport struct {
		ItemId        string  `json:"itemId"`
		SaleCount     int64   `json:"saleCount"` //当前寄售数量
		MinPrice      int64   `json:"minPrice"`
		MaxPrice      int64   `json:"maxPrice"`
		AvgPrice      float64 `json:"avgPrice"`
		Begin         int64   `json:"begin"`
		End           int64   `json:"end"`
		SaleOutCount  int64   `json:"saleOutCount"`
		TurnOverCount float64 `json:"turn_over_count"` //藏品换手率
	}
	castingMap := make(map[string]CastingReport)
	collectionMap := make(map[string]models.NftCollection)
	stockMap := make(map[string]models.NftCollectionStock)
	saleProductReportMap := make(map[string]SaleProductReport)
	if len(itemIds) > 0 {
		casting := new(models.NftCollectionCasting)
		castingReportList := make([]CastingReport, 0)
		err = svc.Engine.Table(casting).
			Select("item_id,count(if(is_delete=0,1,null)) as blockchain_count, count(if(is_delete=0,1,NULL)) as act_count,count(if(owner_type=1,1,null)) as platform_hold_count,count(if(owner_type=0,1,null)) as user_hold_count,sum(if(owner_type=0,price,null)) as total_user_cost").
			In("item_id", itemIds).Where("is_delete = 0").GroupBy("item_id").Find(&castingReportList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}
		log.Log.Infof("castingReportList:%+v", castingReportList)

		saleProduct := new(models.NftCollectionConsignmentSaleProduct)
		saleProductReportList := make([]SaleProductReport, 0)
		err = svc.Engine.Table(saleProduct).
			Select("item_id,count(if(sale_out=0,1,null)) as sale_count,max(if(sale_out=0,sale_price,null)) as max_price,min(if(sale_out=0,sale_price,null)) as min_price,avg(if(sale_out=0,sale_price,null)) as avg_price,count(if(sale_out=1,1,null)) as sale_out_count").
			In("item_id", itemIds).GroupBy("item_id").Find(&saleProductReportList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}

		for i, _ := range saleProductReportList {
			o := saleProductReportList[i]
			saleProductReportMap[o.ItemId] = o
		}

		for i, _ := range castingReportList {
			o := castingReportList[i]
			castingMap[o.ItemId] = o
		}
		//发行量 stock
		stockList := make([]models.NftCollectionStock, 0)
		err = svc.Engine.In("item_id", itemIds).Find(&stockList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}
		for i, _ := range stockList {
			o := stockList[i]
			stockMap[o.ItemId] = o
		}

		//藏品信息 collection
		collectionList := make([]models.NftCollection, 0)
		err = svc.Engine.In("item_id", itemIds).Find(&collectionList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}
		for i, _ := range collectionList {
			o := collectionList[i]
			collectionMap[o.ItemId] = o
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
		var partitions []int
		err = svc.Engine.Table(new(models.NftConsignmentSalePartition)).Where("item_id = ?", itemId).Cols("partition_id").Find(&partitions)
		if err != nil {
			log.Log.Errorf("get collection partition fail,err:%v", err)
		}
		resultList = append(resultList, msale.SaleCollectionModel{
			CollectionName:    collectionMap[itemId].CollectionName,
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
			ItemId:            itemId,
			Id:                dataMap[itemId].Id,
			IsConsignmentSale: dataMap[itemId].IsConsignmentSale,
			BlockchainCount:   castingMap[itemId].BlockchainCount,
			TurnWeight:        dataMap[itemId].TurnWeight,
			PlatformCost:      "",
			UserCost:          userCost,
			LimitLowestPrice:  dataMap[itemId].LimitLowestPrice,
			Partitions:        partitions,
		})
	}

	return errdef.SUCCESS, &msale.SaleCollectionResponseResponse{
		List:  resultList,
		Total: total,
	}
}

// 平台用户列表
func (svc *CSaleModule) PlatformUserList(req *msale.SaleCollectionListRequest) (int, *msale.PlatformUserListResponse) {
	if req.Size == 0 {
		req.Size = 20
	}
	if req.Page == 0 {
		req.Page = 1
	}
	dataList := make([]models.User, 0)
	userMap := make(map[string]models.User)
	resultList := make([]msale.PlatformSaleUserModel, 0)
	uids := make([]string, 0)
	db := svc.Engine.Where("account_type=1")
	if req.Mobile != "" {
		db = db.Where("mobile_num = ?", req.Mobile)
	}
	//total, err := db.Count(new(models.User))
	//if err != nil {
	//	log.Log.Errorf("db.Count fail err:%v", err)
	//	return errdef.ERROR, nil
	//}
	total, err := db.Limit(req.Size, (req.Page-1)*req.Size).Desc("id").FindAndCount(&dataList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	for i, _ := range dataList {
		o := dataList[i]
		uidStr := fmt.Sprint(o.UserId)
		userMap[uidStr] = o
		uids = append(uids, uidStr)
	}

	//select owner_id as user_id,count(if(sale_out=0,1,null)) as sale_count,count(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),1,null)) as sale_out_daily_count,count(if(sale_out_at>0,1,null)) as sale_out_daily_count,sum(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),sale_price,0)) as sale_out_daily_amount,sum(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')>0,sale_price,0)) as sale_out_total_amount from nft_collection_consignment_sale_product where owner_id in('20000987','20000987') group by owner_id
	type UserSaleProductReport struct {
		UserId             string `json:"userId"`             //uid
		SaleCount          int64  `json:"saleCount"`          //当前卖单量
		SaleOutTotalCount  int64  `json:"saleOutTotalCount"`  //总成交量
		SaleOutDailyCount  int64  `json:"saleOutDailyCount"`  //当日成交量
		SaleOutTotalAmount int64  `json:"saleOutTotalAmount"` //总成交额
		SaleOutDailyAmount int64  `json:"saleOutDailyAmount"` //当日成交额
	}

	type UserCollectionSaleProductReport struct {
		UserId         string `json:"userId"` //uid
		ItemId         string `json:"itemId"`
		SaleCount      int64  `json:"saleCount"` //当前卖单量
		CollectionName string `json:"collectionName"`
	}

	type CastingReport struct {
		UserId    string `json:"userId"`    //uid
		ItemTotal int64  `json:"itemTotal"` //藏品总数
	}
	type CastingItemReport struct {
		UserId    string `json:"userId"` //uid
		ItemId    string `json:"itemId"`
		ItemTotal int64  `json:"itemTotal"` //藏品总数
	}
	collectionMap := make(map[string]models.NftCollection)
	castingReportMap := make(map[string]CastingReport)
	castingItemReportMap := make(map[string]CastingItemReport)
	userSaleProductReportMap := make(map[string]UserSaleProductReport)
	userCollectionSaleProductReportMap := make(map[string][]UserCollectionSaleProductReport)
	if len(uids) > 0 {
		saleProduct := new(models.NftCollectionConsignmentSaleProduct)
		userSaleProductReportList := make([]UserSaleProductReport, 0)
		err = svc.Engine.Table(saleProduct).
			Select("owner_id as user_id,count(if(sale_out=0,1,null)) as sale_count,count(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),1,null)) as sale_out_daily_count,count(if(sale_out>0,1,null)) as sale_out_total_count,sum(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),sale_price,0)) as sale_out_daily_amount,sum(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')>0,sale_price,0)) as sale_out_total_amount").
			In("owner_id", uids).GroupBy("owner_id").Find(&userSaleProductReportList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}
		log.Log.Infof("saleProductReportList:%+v", userSaleProductReportList)
		for i, _ := range userSaleProductReportList {
			o := userSaleProductReportList[i]
			userSaleProductReportMap[o.UserId] = o
		}
		itemIds := make([]string, 0)
		userCollectionSaleProductReportList := make([]UserCollectionSaleProductReport, 0)
		err = svc.Engine.Table(saleProduct).
			Select("owner_id as user_id,item_id,count(if(sale_out=0,1,null)) as sale_count").
			In("owner_id", uids).GroupBy("owner_id,item_id").Find(&userCollectionSaleProductReportList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}
		log.Log.Infof("userCollectionSaleProductReportList:%+v", userCollectionSaleProductReportList)
		for i, _ := range userCollectionSaleProductReportList {
			o := userCollectionSaleProductReportList[i]
			if val, ok := userCollectionSaleProductReportMap[o.UserId]; ok {
				val = append(val, o)
				userCollectionSaleProductReportMap[o.UserId] = val
			} else {
				userCollectionSaleProductReportMap[o.UserId] = []UserCollectionSaleProductReport{o}
			}
			itemIds = append(itemIds, o.ItemId)
		}

		casting := new(models.NftCollectionCasting)
		castingReportList := make([]CastingReport, 0)
		err = svc.Engine.Table(casting).
			Select("owner_id as user_id,count(1) as item_total").Where("is_delete=0").
			In("owner_id", uids).GroupBy("owner_id").Find(&castingReportList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}

		castingItemReportList := make([]CastingItemReport, 0)
		err = svc.Engine.Table(casting).
			Select("owner_id as user_id,item_id,count(1) as item_total").Where("is_delete=0").
			In("owner_id", uids).GroupBy("owner_id,item_id").Find(&castingItemReportList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}

		for i, _ := range castingReportList {
			o := castingReportList[i]
			castingReportMap[o.UserId] = o

		}
		for i, _ := range castingItemReportList {
			o := castingItemReportList[i]
			castingItemReportMap[fmt.Sprintf("%s-%s", o.UserId, o.ItemId)] = o

		}

		//藏品信息 collection
		collectionList := make([]models.NftCollection, 0)
		err = svc.Engine.In("item_id", itemIds).Find(&collectionList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}
		for i, _ := range collectionList {
			o := collectionList[i]
			collectionMap[o.ItemId] = o
		}

		for _, v := range userCollectionSaleProductReportMap {
			for i, _ := range v {
				v[i].CollectionName = collectionMap[v[i].ItemId].CollectionName
			}
		}
	}
	for _, uid := range uids {
		detail := userCollectionSaleProductReportMap[uid]
		detailResult := make([]msale.CollectionSaleDetail, 0)
		for _, o := range detail {
			detailResult = append(detailResult, msale.CollectionSaleDetail{
				ItemId:         o.ItemId,
				CollectionName: o.CollectionName,
				SaleCount:      o.SaleCount,
				Total:          castingItemReportMap[fmt.Sprintf("%s-%s", o.UserId, o.ItemId)].ItemTotal,
			})
		}
		resultList = append(resultList, msale.PlatformSaleUserModel{
			UserId:                uid,
			MobileNum:             userMap[uid].MobileNum,
			Nickname:              userMap[uid].NickName,
			SaleCount:             userSaleProductReportMap[uid].SaleCount,
			SaleOutTotalCount:     userSaleProductReportMap[uid].SaleOutTotalCount,
			SaleOutDailyCount:     userSaleProductReportMap[uid].SaleOutDailyCount,
			SaleOutTotalAmount:    userSaleProductReportMap[uid].SaleOutTotalAmount,
			SaleOutDailyAmount:    userSaleProductReportMap[uid].SaleOutDailyAmount,
			ItemNumCount:          castingReportMap[uid].ItemTotal,
			CollectionSaleDetails: detailResult,
		})
	}

	return errdef.SUCCESS, &msale.PlatformUserListResponse{
		List:  resultList,
		Total: total,
	}
}

// 平台用户卖单列表
func (svc *CSaleModule) PlatformUserSaleList(req *msale.SaleCollectionListRequest) (int, *msale.PlatformUserSaleListResponse) {
	if req.Size == 0 {
		req.Size = 20
	}
	if req.Page == 0 {
		req.Page = 1
	}
	dataList := make([]models.NftPlatformSaleRecord, 0)
	datarMap := make(map[int64]models.NftPlatformSaleRecord)
	resultList := make([]msale.PlatformUserSaleRecordModel, 0)
	ids := make([]int64, 0)
	err := svc.Engine.Where("item_type = 0").Limit(req.Size, (req.Page-1)*req.Size).OrderBy("create_at desc").Find(&dataList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	total, err := svc.Engine.Where("item_type = 0").Count(new(models.NftPlatformSaleRecord))
	if err != nil {
		log.Log.Errorf("db.Count fail err:%v", err)
		return errdef.ERROR, nil
	}
	for i, _ := range dataList {
		o := dataList[i]
		datarMap[o.Id] = o
		ids = append(ids, o.Id)
	}

	//select owner_id as user_id,count(if(sale_out=0,1,null)) as sale_count,count(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),1,null)) as sale_out_daily_count,count(if(sale_out_at>0,1,null)) as sale_out_daily_count,sum(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),sale_price,0)) as sale_out_daily_amount,sum(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')>0,sale_price,0)) as sale_out_total_amount from nft_collection_consignment_sale_product where owner_id in('20000987','20000987') group by owner_id
	//type UserSaleProductReport struct {
	//	PlatformSaleRecordId int64 `json:"platformSaleRecordId"`
	//	SaleCount            int64 `json:"saleCount"`          //当前卖单量
	//	SaleOutTotalCount    int64 `json:"saleOutTotalCount"`  //总成交量
	//	SaleOutDailyCount    int64 `json:"saleOutDailyCount"`  //当日成交量
	//	SaleOutTotalAmount   int64 `json:"saleOutTotalAmount"` //总成交额
	//	SaleOutDailyAmount   int64 `json:"saleOutDailyAmount"` //当日成交额
	//}

	type UserSaleProductReport struct {
		SaleRecordId       int64 `json:"sale_record_id"`
		SaleCount          int64 `json:"sale_count"`            //当前卖单量
		SaleOutTotalCount  int64 `json:"sale_out_total_count"`  //总成交量
		SaleOutDailyCount  int64 `json:"sale_out_daily_count"`  //当日成交量
		SaleOutTotalAmount int64 `json:"sale_out_total_amount"` // 总成交额
		SaleOutDailyAmount int64 `json:"sale_out_daily_amount"` // 当日成交额
	}

	type UserCollectionSaleProductReport struct {
		UserId         string `json:"userId"` //uid
		ItemId         string `json:"itemId"`
		SaleCount      int64  `json:"saleCount"` //当前卖单量
		CollectionName string `json:"collectionName"`
	}

	type CastingReport struct {
		UserId    string `json:"userId"`    //uid
		ItemTotal int64  `json:"itemTotal"` //藏品总数
	}
	userSaleProductReportMap := make(map[int64]UserSaleProductReport)
	if len(ids) > 0 {
		saleProduct := new(models.NftCollectionConsignmentSaleProduct)
		userSaleProductReportList := make([]UserSaleProductReport, 0)
		err = svc.Engine.Table(saleProduct).
			Select("sale_record_id ,count(if(sale_out=0,1,null)) as sale_count,count(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),1,null)) as sale_out_daily_count,count(if(sale_out=1,1,null)) as sale_out_total_count,sum(if(FROM_UNIXTIME(sale_out_at,'%Y年%m月%d')=FROM_UNIXTIME(unix_timestamp(),'%Y年%m月%d'),sale_price,0)) as sale_out_daily_amount,sum(if(sale_out=1,sale_price,0)) as sale_out_total_amount").
			In("sale_record_id", ids).GroupBy("sale_record_id").Find(&userSaleProductReportList)
		//Select("sale_record_id ,count(if(sale_out=0,1,null)) as sale_count,count(if(sale_out=1,1,null)) as sale_out_total_count,sum(if(sale_out=1,sale_price,0)) as sale_out_total_amount").
		//In("sale_record_id", ids).GroupBy("sale_record_id").Find(&userSaleProductReportList)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
		}
		log.Log.Infof("saleProductReportList:%+v", userSaleProductReportList)
		for i, _ := range userSaleProductReportList {
			o := userSaleProductReportList[i]
			userSaleProductReportMap[o.SaleRecordId] = o
		}
	}
	for _, id := range ids {
		resultList = append(resultList, msale.PlatformUserSaleRecordModel{
			Id:                 id,
			UserId:             datarMap[id].OwnerId,
			MobileNum:          datarMap[id].MobileNum,
			CollectionName:     datarMap[id].CollectionName,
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

	return errdef.SUCCESS, &msale.PlatformUserSaleListResponse{
		List:  resultList,
		Total: total,
	}
}

// 平台用户卖单列表
func (svc *CSaleModule) SaleOrderList(req *msale.SaleOrderListRequest) (int, *msale.SaleOrderListResponse) {
	if req.Size == 0 {
		req.Size = 20
	}
	if req.Page == 0 {
		req.Page = 1
	}
	dataList := make([]models.NftOrders, 0)
	dataMap := make(map[int]models.NftOrders)
	resultList := make([]msale.SaleOrderListModel, 0)
	ids := make([]int, 0)
	//userDB1 := svc.Engine.Clone()
	//userDB2 := svc.Engine.Clone()
	db := svc.Engine.Where("product_type=1")
	if req.OrderType == "blind" {
		db = db.Where("order_type = 1")
	} else {
		db = db.Where("order_type = 0")
	}
	if req.SortPaidTime == "asc" {
		db = db.OrderBy("nft_orders.create_at asc")
	} else {
		db = db.OrderBy("nft_orders.create_at desc")
	}

	if req.MobileNum != "" {
		mobileNums := strings.Split(req.MobileNum, ",")
		db = db.Join("left", "user", "user.user_id = nft_orders.user_id").In("user.mobile_num", mobileNums)
	}

	if req.SaleMobile != "" {
		mobileNums := strings.Split(req.SaleMobile, ",")
		if req.OrderType == "blind" {
			db = db.Join("left", "nft_blind_consignment_sale_product", "nft_orders.consignment_sale_id = nft_blind_consignment_sale_product.id").Join("left", "user as u", "u.user_id = nft_blind_consignment_sale_product.owner_id").In("u.mobile_num", mobileNums)
		} else {
			db = db.Join("left", "nft_collection_consignment_sale_product", "nft_orders.consignment_sale_id = nft_collection_consignment_sale_product.id").Join("left", "user as u", "u.user_id = nft_collection_consignment_sale_product.owner_id").In("u.mobile_num", mobileNums)
		}

	}

	//if req.MobileNum != "" {
	//	db = db.Join("left", "user", "user.user_id = nft_orders.user_id").Where("user.mobile_num=?", req.MobileNum)
	//}
	//if req.SaleMobile != "" {
	//	db = db.Join("left", "nft_collection_consignment_sale_product", "nft_orders.consignment_sale_id = nft_collection_consignment_sale_product.id").Join("left", "user", "user.user_id = nft_collection_consignment_sale_product.owner_id").Where("user.mobile_num=?", req.SaleMobile)
	//}

	//if req.MobileNum != "" {
	//	mobileNums := strings.Split(req.MobileNum, ",")
	//	var buyUserIds []string
	//	err := userDB1.Table("user").In("mobile_num", mobileNums).Cols("user_id").Find(&buyUserIds)
	//	if err != nil {
	//		log.Log.Errorf("db.Find query officialTradeUserIds fail err:%v", err)
	//		return errdef.ERROR, nil
	//	}
	//	db = db.In("user_id", buyUserIds)
	//}
	//if req.SaleMobile != "" {
	//	saleMobileNums := strings.Split(req.SaleMobile, ",")
	//	var saleUserIds []string
	//	err := userDB2.Table("user").In("mobile_num", saleMobileNums).Cols("user_id").Find(&saleUserIds)
	//	if err != nil {
	//		log.Log.Errorf("db.Find query officialTradeUserIds fail err:%v", err)
	//		return errdef.ERROR, nil
	//	}
	//	if len(saleUserIds) == 1 {
	//		db = db.Join("left", "nft_collection_consignment_sale_product", "nft_orders.consignment_sale_id = nft_collection_consignment_sale_product.id").In("nft_collection_consignment_sale_product.owner_id", saleUserIds)
	//	}
	//
	//	if len(saleUserIds) > 1 {
	//		db = db.Join("left", "nft_collection_consignment_sale_product", "nft_orders.consignment_sale_id = nft_collection_consignment_sale_product.id").Or("nft_collection_consignment_sale_product.owner_id in (?)", strings.Join(saleUserIds, ","))
	//
	//	}
	//}

	if req.CollectionName != "" {
		if req.OrderType == "blind" {
			db = db.Join("left", "nft_blind", "nft_blind.blind_id = nft_orders.item_id").Where("nft_blind.blind_name=?", req.CollectionName)
		} else {
			db = db.Join("left", "nft_collection", "nft_collection.item_id = nft_orders.item_id").Where("nft_collection.collection_name=?", req.CollectionName)
		}
	}

	if req.ItemNo != "" {
		db = db.Where("item_no=?", req.ItemNo)

	}
	if req.PayStatus != "" {
		db = db.Where("pay_status=?", req.PayStatus)
	}
	if req.Start > 0 {
		db = db.Where("nft_orders.pay_time>=?", req.Start)
	}
	if req.End > 0 {
		db = db.Where("nft_orders.pay_time<=?", req.End)
	}
	if req.OrderId != "" {
		db = db.Where("order_id=?", req.OrderId)
	}

	// 产生形式
	if req.SourceType == "1" { //平台出货
		db = db.Where("pay_amount = platform_commission")
	} else if req.SourceType == "2" { //平台手续费
		db = db.Where("pay_amount != platform_commission")
	}

	channelIds := strings.Split(req.PayChannel, ",")
	if req.PayChannel != "" {
		db = db.In("pay_channel_id", channelIds)
	}

	db1 := db.Clone()
	db2 := db.Clone()
	db3 := db.Clone()
	err := db.Select("nft_orders.*").Limit(req.Size, (req.Page-1)*req.Size).Find(&dataList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	total, err := db1.Count(new(models.NftOrders))
	if err != nil {
		log.Log.Errorf("db.Count fail err:%v", err)
		return errdef.ERROR, nil
	}

	var sumAmount, count int64
	if req.PayStatus == "2" {

		sumAmount, err = db2.SumInt(models.NftOrders{}, "pay_amount")
		if err != nil {
			log.Log.Errorf("db.SumInt fail, err:%s", err)
		}

		count, err = db3.Distinct("nft_orders.user_id").Count(&models.NftOrders{})
		if err != nil {
			log.Log.Errorf("db.Distinct fail, err:%s", err)
		}
	}

	mp := make(map[int]string, 0)
	mobileMp := make(map[int]string, 0)
	for i, _ := range dataList {
		o := dataList[i]
		mp[o.Id] = o.ItemNo
		mobileMp[o.Id] = ""
		if o.IsBulkPurchase == 1 {
			var list []*models.NftOrderProduct
			if err := svc.Engine.Where("order_id=?", o.OrderId).Find(&list); err != nil {
				log.Log.Errorf("sale_trace: get nft order product fail, orderId:%s, err:%s", o.OrderId, err)
			}

			for _, item := range list {
				no := mp[o.Id]
				if no == "" {
					mp[o.Id] = item.ItemNo
				} else {
					mp[o.Id] += "," + item.ItemNo
				}

				user := svc.user.FindUserByUserid(item.SaleUserId)
				if user != nil {
					mobile := mobileMp[o.Id]
					if mobile == "" {
						mobileMp[o.Id] = user.MobileNum
					} else {
						mobileMp[o.Id] += "," + user.MobileNum
					}
				}
			}
		}

		dataMap[o.Id] = o
		ids = append(ids, o.Id)
	}

	type OrderExtra struct {
		CollectionName string `json:"collection_name"`
		ItemId         string `json:"item_id"`
		CurPrice       int64  `json:"cur_price"`
		SalerUserId    string `json:"saler_userId" xorm:"-"`
		SalerMobileNum string `json:"saler_mobile_num" xorm:"-"`
		Mobile         string `json:"mobile"`
	}

	for _, id := range ids {
		extra := new(OrderExtra)
		json.Unmarshal([]byte(dataMap[id].Extra), extra)
		mobiles := mobileMp[id]
		if mobiles != "" {
			extra.SalerMobileNum = mobiles
		}

		resultList = append(resultList, msale.SaleOrderListModel{
			OrderId:            dataMap[id].OrderId,
			CollectionName:     extra.CollectionName,
			ItemId:             extra.ItemId,
			PayAmount:          int64(dataMap[id].PayAmount),
			SalerMobileNum:     extra.SalerMobileNum, //todo
			PayTime:            int64(dataMap[id].PayTime),
			BuyerMobileNum:     extra.Mobile,
			PayChannelId:       dataMap[id].PayChannelId,
			Price:              extra.CurPrice,
			PayStatus:          dataMap[id].PayStatus,
			DivideStatus:       dataMap[id].DivideStatus,
			PlatformCommission: dataMap[id].PlatformCommission,
			//giItemNo:             dataMap[id].ItemNo,
			ItemNo:         mp[id],
			Count:          dataMap[id].Count,
			IsBulkPurchase: dataMap[id].IsBulkPurchase,
			CreateAt:       dataMap[id].CreateAt,
		})

	}

	return errdef.SUCCESS, &msale.SaleOrderListResponse{
		List:      resultList,
		Total:     total,
		Amount:    sumAmount,
		UserTotal: count,
	}
}

// 流水列表
func (svc *CSaleModule) SaleCirculationList(req *msale.SaleOrderListRequest) (int, *msale.SaleCirculationListResponse) {
	if req.Size == 0 {
		req.Size = 20
	}
	if req.Page == 0 {
		req.Page = 1
	}
	dataList := make([]models.NftOrders, 0)
	dataMap := make(map[int]models.NftOrders)
	resultList := make([]msale.SaleOrderListModel, 0)
	ids := make([]int, 0)
	db := svc.Engine.Where("product_type=1")
	//if req.SortPaidTime == "asc" {
	//	db = db.OrderBy("nft_orders.pay_time asc")
	//} else {
	//	db = db.OrderBy("nft_orders.pay_time desc")
	//}
	//if req.MobileNum != "" {
	//	db = db.Join("left", "user", "user.user_id = nft_orders.user_id").Where("user.mobile_num=?", req.MobileNum)
	//
	//}
	//
	//if req.CollectionName != "" {
	//	db = db.Join("left", "nft_collection", "nft_collection.item_id = nft_orders.item_id").Where("nft_collection.collection_name=?", req.CollectionName)
	//
	//}
	//
	//if req.BlindNo != "" {
	//	db = db.Where("item_no=?", req.BlindNo)
	//
	//}
	if req.Start > 0 {
		db = db.Where("pay_time>=?", req.Start)
	}
	if req.End > 0 {
		db = db.Where("pay_time<=?", req.End)
	}
	db = db.Where("pay_status=?", 2)
	if req.OrderId != "" {
		db = db.Where("order_id=?", req.OrderId)
	}
	//产生形式
	if req.SourceType == "1" { //平台出货
		db = db.Where("pay_amount = platform_commission")
	} else if req.SourceType == "2" { //平台手续费
		db = db.Where("pay_amount != platform_commission")
	}
	//db = db.Where("extra ->> '$.saler_mobile_num' like '19999999%'")
	db1 := db.Clone()
	err := db.Select("*").Limit(req.Size, (req.Page-1)*req.Size).Desc("id").Find(&dataList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}

	totalProfit, err := db1.Sum(new(models.NftOrders), "platform_commission")
	if err != nil {
		log.Log.Errorf("db.Count fail err:%v", err)
		return errdef.ERROR, nil
	}

	for i, _ := range dataList {
		o := dataList[i]
		dataMap[o.Id] = o
		ids = append(ids, o.Id)
	}

	type OrderExtra struct {
		CollectionName string `json:"collection_name"`
		ItemId         string `json:"item_id"`
		CurPrice       int64  `json:"cur_price"`
		SalerUserId    string `json:"saler_userId" xorm:"-"`
		SalerMobileNum string `json:"saler_mobile_num" xorm:"-"`
		Mobile         string `json:"mobile"`
		ItemHash       string `json:"item_hash"`
	}

	for _, id := range ids {
		extra := new(OrderExtra)
		json.Unmarshal([]byte(dataMap[id].Extra), extra)
		recordType := 0
		if dataMap[id].PayAmount == dataMap[id].PlatformCommission && dataMap[id].PayAmount > 0 {
			recordType = 1
		}
		resultList = append(resultList, msale.SaleOrderListModel{
			Id:                 id,
			OrderId:            dataMap[id].OrderId,
			CollectionName:     extra.CollectionName,
			ItemId:             extra.ItemId,
			PayAmount:          int64(dataMap[id].PayAmount),
			SalerMobileNum:     extra.SalerMobileNum, //todo
			PayTime:            int64(dataMap[id].PayTime),
			BuyerMobileNum:     extra.Mobile,
			PayChannelId:       dataMap[id].PayChannelId,
			Price:              extra.CurPrice,
			PayStatus:          dataMap[id].PayStatus,
			DivideStatus:       dataMap[id].DivideStatus,
			PlatformCommission: dataMap[id].PlatformCommission,
			ItemNo:             dataMap[id].ItemNo,
			RecordType:         recordType,
		})
	}

	total := svc.GetTotalByOrder(req)
	return errdef.SUCCESS, &msale.SaleCirculationListResponse{
		List:        resultList,
		TotalProfit: int64(totalProfit),
		Total:       total,
	}
}

func (svc *CSaleModule) GetTotalByOrder(req *msale.SaleOrderListRequest) int64 {
	db := dao.AppEngine.Where("product_type=1")
	if req.Start > 0 {
		db = db.Where("pay_time>=?", req.Start)
	}
	if req.End > 0 {
		db = db.Where("pay_time<=?", req.End)
	}
	db = db.Where("pay_status=?", 2)
	if req.OrderId != "" {
		db = db.Where("order_id=?", req.OrderId)
	}

	total, err := db.Count(&models.NftOrders{})
	if err != nil {
		log.Log.Errorf("sale_trace: get nft order total fail, err:%s", err)
	}

	return total
}

// 新增卖单
func (svc *CSaleModule) SaleRecordAdd(req *msale.SaleRecordAddRequest) int {
	// 判断item ID useid 的库存是否足够
	user := new(models.User)
	ok, err := svc.Engine.Where("mobile_num=?", req.MobileNum).Get(user)
	if !ok || err != nil {
		log.Log.Errorf("user_trace: find user by userid err:%s, userid:%v", err, req.MobileNum)
		return errdef.ERROR
	}
	//必须是官方账号才可以
	if user.AccountType != 1 {
		return errdef.USER_TYPE_NOT_MATCH
	}

	saleCollection := new(models.NftCollectionConsignmentSale)
	_, err = svc.Engine.Where("item_id = ?", req.ItemId).Desc("id").Get(saleCollection)
	if err != nil {
		log.Log.Errorf("db.get fail err:%v", err)
		return errdef.ERROR
	}

	if saleCollection.IsLimitPrice == 1 && saleCollection.LimitPrice < int(req.SalePrice) {
		return errdef.SALE_COLLECTION_Limit_PRICE
	}

	collection := new(models.NftCollection)
	ok, err = svc.Engine.Where("item_id=?", req.ItemId).Get(collection)
	if !ok || err != nil {
		log.Log.Errorf("user_trace: find user by collection err:%s, BlindId:%v", err, req.ItemId)
		return errdef.ERROR
	}
	// 开启事务 添加卖单记录、添加sale product 表
	err = svc.Engine.Begin()

	if err != nil {
		log.Log.Errorf("svc.Engine.Begin fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	total, err := svc.Engine.Table(new(models.NftCollectionCasting)).Where("owner_id =? and item_id=? and is_delete =0 ", user.UserId, req.ItemId).Count()
	if err != nil {
		log.Log.Errorf("db.Count fail err:%v", err)
	}
	if req.SaleCount > total {
		log.Log.Infof("req.saleCount:%d,total:%d", req.SaleCount, total)
		svc.Engine.Rollback()
		return errdef.SALE_COUNT_EXCEED_LIMIT
	}
	castings := make([]models.NftCollectionCasting, 0)
	err = svc.Engine.Table(new(models.NftCollectionCasting)).Limit(int(req.SaleCount)).Where("owner_id =? and item_id=? and is_delete =0 and sale_record_id=0", user.UserId, req.ItemId).Find(&castings)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	wallet := &models.WalletDetail{}
	ok, err = svc.Engine.Where("identifier=?", consts.YOP_WALLET).Get(wallet)
	if err != nil {
		log.Log.Errorf("sale_trace: get wallet detail fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	record := new(models.NftPlatformSaleRecord)
	record.ItemId = req.ItemId
	record.OwnerId = user.UserId
	record.MobileNum = user.MobileNum
	record.SalePrice = int(req.SalePrice)
	record.Total = int(req.SaleCount)
	record.CollectionName = collection.CollectionName
	record.IsCancel = 0
	record.CreateAt = time.Now().Unix()
	record.UpdateAt = time.Now().Unix()

	row, err := svc.Engine.InsertOne(record)
	if err != nil {
		log.Log.Errorf("InsertOne fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	if row != 1 {
		log.Log.Errorf("InsertOne NftPlatformSaleRecord row !=1 row:%d", row)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	ids := ""
	if wallet != nil {
		walletIds := make([]int, 0)
		walletIds = append(walletIds, wallet.Id)
		ids, _ = util.JsonFast.MarshalToString(walletIds)
	}

	products := make([]models.NftCollectionConsignmentSaleProduct, 0)
	for _, o := range castings {
		row, err := svc.Engine.Table(new(models.NftCollectionCasting)).Where("id=? and sale_record_id=0", o.Id).Update(map[string]interface{}{
			"sale_record_id": record.Id,
		})
		if err != nil {
			log.Log.Errorf("db.Update casting fail err:%v", err)
			svc.Engine.Rollback()
			return errdef.ERROR
		}
		if row == 0 {
			log.Log.Errorf("db.Update casting row is zero")
			svc.Engine.Rollback()
			return errdef.ERROR
		}
		products = append(products, models.NftCollectionConsignmentSaleProduct{
			ItemId:       o.ItemId,
			ItemNo:       o.ItemNo,
			ItemHash:     o.ItemHash,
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
		log.Log.Errorf("InsertMulti fail err:%v", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	if rows != req.SaleCount {
		log.Log.Errorf("insert rows:%d,req.SaleCount:%d", rows, req.SaleCount)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	err = svc.Engine.Commit()
	if err != nil {
		log.Log.Errorf("db.Commit fail err:%v", err)
		return errdef.ERROR
	}
	return errdef.SUCCESS
}

func (svc *CSaleModule) SaleRecordCancel(req *msale.SaleRecordCancelRequest) int {
	// 开启事务 添加卖单记录、添加sale product 表
	err := svc.Engine.Begin()
	defer svc.Engine.Rollback()
	if err != nil {
		log.Log.Errorf("svc.Engine.Begin fail err:%v", err)
		return errdef.ERROR
	}
	//更新记录为撤单
	record := new(models.NftPlatformSaleRecord)
	row, err := svc.Engine.Table(record).Where("id=? and is_cancel=0", req.Id).Update(map[string]interface{}{
		"is_cancel": 1,
		"update_at": time.Now().Unix(),
	})
	if err != nil {
		log.Log.Errorf("db.Update fail err:%v", err)
		return errdef.ERROR
	}
	if row != 1 {
		log.Log.Errorf("db.Update row!=1 row:%d", row)
		return errdef.ERROR
	}
	product := new(models.NftCollectionConsignmentSaleProduct)
	rows, err := svc.Engine.Where("sale_record_id=? and sale_out=0 and is_lock=0", req.Id).Delete(product)
	// 删除未售卖的商品表
	if err != nil {
		log.Log.Errorf("db.Delete fail err:%v", err)
		return errdef.ERROR
	}
	_, err = svc.Engine.Table(new(models.NftCollectionCasting)).Where("sale_record_id=?", req.Id).Update(map[string]interface{}{
		"sale_record_id": 0,
	})
	if err != nil {
		log.Log.Errorf("db.update fail err:%v", err)
		return errdef.ERROR
	}
	log.Log.Infof("SaleRecordCancel rows:%d", rows)
	err = svc.Engine.Commit()
	if err != nil {
		log.Log.Errorf("db.Commit fail err:%v", err)
		return errdef.ERROR
	}
	return errdef.SUCCESS
}

func (svc *CSaleModule) PlatformUserCollectionList(req *msale.PlatformUserCollectionListRequest) (int, *msale.PlatformUserCollectionListResponse) {
	user := new(models.User)
	ok, err := svc.Engine.Where("mobile_num=?", req.MobileNum).Get(user)
	if !ok || err != nil {
		log.Log.Errorf("user_trace: find user by mobile_num err:%s, mobile_num:%v", err, req.MobileNum)
		return errdef.ERROR, nil
	}

	if user.AccountType != consts.OWNER_TYPE_OFFICIAL {
		log.Log.Errorf("user_trace: user not official, err:%s, mobile_num:%v", err, req.MobileNum)
		return errdef.ERROR, nil
	}

	type CastingReport struct {
		ItemId string `json:"itemId"`
		Total  int64  `json:"total"`
	}
	castings := make([]CastingReport, 0)
	castingMap := make(map[string]CastingReport)
	err = svc.Engine.SQL("select count(1) as total, item_id from nft_collection_casting where owner_id=? and is_delete=0 group by item_id", user.UserId).Find(&castings)
	//err = svc.Engine.Table(new(models.NftCollectionCasting)).Where("owner_id=?", user.UserId).
	//	Select("item_id,count(1) as total").GroupBy("item_id").Find(&castings)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	itemIds := make([]string, 0)
	for _, o := range castings {
		itemIds = append(itemIds, o.ItemId)
		castingMap[o.ItemId] = o
	}
	collectionMap := make(map[string]models.NftCollection)
	if len(itemIds) > 0 {
		collections := make([]models.NftCollection, 0)
		err = svc.Engine.In("item_id", itemIds).Find(&collections)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
			return errdef.ERROR, nil
		}

		for _, o := range collections {
			collectionMap[o.ItemId] = o
		}
	}

	reslults := make([]msale.PlatformUserCollectionListModel, 0)
	for _, itemId := range itemIds {
		reslults = append(reslults, msale.PlatformUserCollectionListModel{
			ItemId:         itemId,
			CollectionName: collectionMap[itemId].CollectionName,
			Total:          castingMap[itemId].Total,
		})
	}
	return errdef.SUCCESS, &msale.PlatformUserCollectionListResponse{
		List: reslults,
	}
}

// coverList 公告封面
var coverList = map[int]string{
	1: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/operate_0001.png",    //运营
	2: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/activity_0001.png",   //活动
	3: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/limit_0001.png",      //限价
	4: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/collection_0001.png", //藏品
	5: "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/limit_0001.png",
}

func (svc *CSaleModule) AnnouncementAdd(req *msale.AnnouncementAddRequest) int {

	announcement := new(models.NftAnnouncement)
	announcement.Typ = req.Typ
	announcement.ItemId = req.ItemId
	announcement.IsTop = 0
	announcement.IsPub = req.IsPub
	announcement.Title = req.Title
	announcement.Content = req.Content
	announcement.CreateAt = time.Now().Unix()
	announcement.UpdateAt = time.Now().Unix()
	if cover, ok := coverList[req.Typ]; ok {
		announcement.Cover = cover
	}

	_, err := svc.Engine.InsertOne(announcement)
	if err != nil {
		log.Log.Errorf("announcementv InsertOne fail err:%v", err)
		return errdef.ERROR
	}
	return errdef.SUCCESS
}

func (svc *CSaleModule) AnnouncementEdit(req *msale.AnnouncementEditRequest) int {
	announcement := new(models.NftAnnouncement)
	announcement.Id = req.Id
	announcement.Typ = req.Typ
	announcement.ItemId = req.ItemId
	announcement.IsTop = req.IsTop
	announcement.IsPub = req.IsPub
	announcement.Title = req.Title
	announcement.Content = req.Content
	announcement.UpdateAt = time.Now().Unix()
	if cover, ok := coverList[req.Typ]; ok {
		announcement.Cover = cover
	}
	_, err := svc.Engine.Where("id = ?", req.Id).Cols("typ,item_id,is_top,is_pub,title,content,cover,update_at").Update(announcement)
	if err != nil {
		log.Log.Errorf("announcementv InsertOne fail err:%v", err)
		return errdef.ERROR
	}
	if req.IsPub == 0 {
		svc.Engine.Table(announcement).Where("template_id=?", req.Id).Update(map[string]interface{}{
			"is_pub": "0",
		})
	}
	return errdef.SUCCESS
}

func (svc *CSaleModule) AnnouncementTop(req *msale.AnnouncementTopRequest) int {

	announcement := new(models.NftAnnouncement)
	_, err := svc.Engine.Table(announcement).Where("id=?", req.ID).Update(map[string]interface{}{
		"is_top":    req.Top,
		"update_at": time.Now().Unix(),
	})
	if err != nil {
		log.Log.Errorf("announcementv Update fail err:%v", err)
		return errdef.ERROR
	}
	return errdef.SUCCESS
}

func (svc *CSaleModule) AnnouncementList(req *msale.AnnouncementListRequest) (int, *msale.AnnouncementListResponse) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Size == 0 {
		req.Size = 20
	}
	announcements := make([]models.NftAnnouncement, 0)
	db := svc.Engine
	if req.Title != "" {
		db = db.Where("title like ?", "%"+req.Title+"%")
	}
	if req.SortTyp == "asc" {
		db = db.OrderBy("typ asc")
	} else {
		db = db.OrderBy("typ desc")
	}

	if req.SortTop == "asc" {
		db = db.OrderBy("is_top asc")
	} else {
		db = db.OrderBy("is_top desc")
	}
	db1 := db.Clone()
	err := db.Limit(req.Size, (req.Page-1)*req.Size).Find(&announcements)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%f", err)
		return errdef.ERROR, nil
	}
	total, err := db1.Count(new(models.NftAnnouncement))
	itemIds := make([]string, 0)
	for _, o := range announcements {
		itemIds = append(itemIds, o.ItemId)
	}

	collectionMap := make(map[string]models.NftCollection)
	if len(itemIds) > 0 {
		collections := make([]models.NftCollection, 0)
		err = svc.Engine.In("item_id", itemIds).Find(&collections)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%f", err)
			return errdef.ERROR, nil
		}
		for _, o := range collections {
			collectionMap[o.ItemId] = o
		}
	}

	resultList := make([]msale.AnnouncementListModel, 0)
	for _, o := range announcements {
		resultList = append(resultList, msale.AnnouncementListModel{
			Id:             o.Id,
			Title:          o.Title,
			Content:        o.Content,
			Typ:            o.Typ,
			CollectionName: collectionMap[o.ItemId].CollectionName,
			ItemID:         o.ItemId,
			IsPub:          o.IsPub,
			IsTop:          o.IsTop,
			CreatedAt:      o.CreateAt,
		})
	}
	return errdef.SUCCESS, &msale.AnnouncementListResponse{List: resultList, Total: total}
}
func (svc *CSaleModule) OrderLockInfo() (*msale.LockOrderInfoResponse, int) {
	var (
		data   models.LockOrder
		result = &msale.LockOrderInfoResponse{}
	)
	exist, err := svc.Engine.Where("status in (0,1)").Desc("id").Get(&data)
	if err != nil {
		log.Log.Errorf("order_lock, query lock order fail,err :%v", err)
		return nil, errdef.ERROR
	}
	if exist {
		var product models.NftCollection
		exist, err = svc.Engine.Where("item_id = ?", data.ItemId).Select("collection_name").Get(&product)
		if err != nil {
			log.Log.Errorf("order_lock, query collection fail,err :%v", err)
			return result, errdef.INVALID_PARAMS
		}
		//在售数量
		saleCount, err := svc.Engine.Where("item_id = ?", data.ItemId).Where("sale_out = 0").Count(&models.NftCollectionConsignmentSaleProduct{})
		if err != nil {
			log.Log.Errorf("order_lock, query sale product count fail,err :%v", err)
		}
		//查询已完成数量
		finishCount, err := svc.Engine.Where("lock_order_id = ?", data.Id).Count(&models.LockOrderDetail{})
		if err != nil {
			log.Log.Errorf("order_lock, query finish count fail,err :%v", err)
		}
		result.Id = int(data.Id)
		result.ItemId = data.ItemId
		result.ItemName = product.CollectionName
		result.LockNum = data.LockQuantity
		result.SaleNum = saleCount
		result.FinishNum = finishCount
	}
	return result, errdef.SUCCESS
}
func (svc *CSaleModule) OrderLockAdd(params *msale.AddLockOrderRequest) int {
	var record = models.LockOrder{}
	exist, err := svc.Engine.Where("status in (0,1)").Desc("id").Get(&record)
	if err != nil {
		log.Log.Errorf("order_lock, order_lock_add query lock order fail,err :%v", err)
		return errdef.ERROR
	}
	if exist {
		//防止消费队列并发导致完成数量错误，再次计数一下
		var detail = models.LockOrderDetail{}
		_, err := svc.Engine.Where("lock_order_id = ?", record.Id).Desc("id").Get(&detail)
		if err != nil {
			log.Log.Errorf("order_lock count un finish request fail, err:%v", err)
		}
		count, err := svc.Engine.Where("lock_order_id = ?", record.Id).Count(&models.LockOrderDetail{})
		if int(count) < record.LockQuantity || detail.CreateAt+300 < time.Now().Unix() {
			return errdef.SALE_LOCK_ORDER_EXIST
		}
		//更新记录
		record.Status = 3
		record.UpdateAt = time.Now().Unix()
		_, err = svc.Engine.ID(record.Id).Cols("status,update_at").Update(&record)
		if err != nil {
			log.Log.Errorf("order_lock finish record fail,err:%v", err)
		}
		//重新赋值
		record = models.LockOrder{}
		//return errdef.SALE_LOCK_ORDER_EXIST
	}
	//查询所有官方子账号
	var users []models.User
	err = svc.Engine.Where("account_type = ?", 1).Select("user_id,mobile_num").Limit(params.LockNum).Find(&users)
	if err != nil {
		log.Log.Errorf("order_lock, get official users fail,err :%v", err)
		return errdef.ERROR
	}
	var data = &models.LockOrder{
		ItemId:            params.ItemID,
		LockQuantity:      params.LockNum,
		Status:            0,
		CompletedQuantity: 0,
		CreateAt:          time.Now().Unix(),
		UpdateAt:          time.Now().Unix(),
	}
	_, err = svc.Engine.InsertOne(data)
	if err != nil {
		log.Log.Errorf("order_lock, insert order lock fail, err:%v", err)
		return errdef.ERROR
	}
	for _, user := range users {
		bts, _ := util.JsonFast.Marshal(protocol.OrderLockEvent{
			ItemID:      params.ItemID,
			UserID:      user.UserId,
			UserMobile:  user.MobileNum,
			OrderLockID: data.Id,
		})
		if err = mq.PushEventMsg(mq.NewEvent(user.UserId, bts, consts.EVENT_ORDER_LOCK, int(time.Now().Unix()+10)), config.Global.PulsarOrderLockTopic, config.Global.PulsarServiceUrl, config.Global.PulsarAuthentication); err != nil {
			log.Log.Errorf("order_trace: push chased event fail, orderId:%s, err:%s", user.UserId, err)
		}
	}
	return errdef.SUCCESS
}
func (svc *CSaleModule) OrderLockCancel(params *msale.CancelLockOrderRequest) int {
	var (
		data models.LockOrder
	)
	exist, err := svc.Engine.Where("id = ?", params.Id).Where("status in (0,1)").Get(&data)
	if err != nil {
		log.Log.Errorf("order_lock, query lock order fail,err :%v", err)
		return errdef.ERROR
	}
	if !exist {
		return errdef.SALE_LOCK_ORDER_NOT_EXIST
	}
	var records []models.LockOrderDetail
	err = svc.Engine.Where("lock_order_id = ?", data.Id).Find(&records)
	if err != nil {
		log.Log.Errorf("order_lock query records fail,err :%v", err)
		return errdef.ERROR
	}
	var recordIDs []int64
	for _, record := range records {
		recordIDs = append(recordIDs, record.Id)
	}
	//循环取消订单
	cancelSvc := corder.NewOrderLockModule(svc.context)
	for _, record := range records {
		if record.Status == 2 {
			continue
		}
		code := cancelSvc.OrderCancel(&morder.ChangeOrderReq{
			OrderId:    record.OrderId,
			UserId:     record.UserId,
			PayChannel: 0,
		})
		if code != errdef.SUCCESS {
			log.Log.Errorf("order_lock cancel order local detail fail")
		}
	}
	//svc.Engine.Begin()
	affected, err := svc.Engine.In("id", recordIDs).Update(&models.LockOrderDetail{
		Status:   2,
		CreateAt: time.Now().Unix(),
	})
	if err != nil {
		log.Log.Errorf("order_lock cancel lock record fail,err:%v", err)
		//svc.Engine.Rollback()
		return errdef.ERROR
	}
	data.Status = 2
	data.UpdateAt = time.Now().Unix()
	data.CompletedQuantity = int(affected)
	_, err = svc.Engine.ID(params.Id).Cols("status, update_at, completed_quantity").Update(&data)
	if err != nil {
		log.Log.Errorf("order_lock cancel lock config fail,err%v", err)
		//svc.Engine.Rollback()
		return errdef.ERROR
	}
	//svc.Engine.Commit()
	return errdef.SUCCESS
}
func (svc *CSaleModule) OrderLockProduct() ([]msale.ProductsForLockOrder, int) {
	var sales []msale.ProductsForLockOrder
	err := svc.Engine.Table(&models.NftCollectionConsignmentSale{}).Alias("s").Join("LEFT", "nft_collection as c", "s.item_id = c.item_id").Where("is_consignment_sale = 1").Select("s.item_id as item_id,c.collection_name as item_name").Find(&sales)
	if err != nil {
		log.Log.Errorf("order_lock query sale product config fail,err%v", err)
		return nil, errdef.ERROR
	}
	var itemIds []string
	for _, item := range sales {
		itemIds = append(itemIds, item.ItemID)
	}
	type OnSellCount struct {
		ItemId    string
		SellCount int `xorm:"sell_count"`
	}
	var sellCounts []OnSellCount
	err = svc.Engine.Table(&models.NftCollectionConsignmentSaleProduct{}).In("item_id", itemIds).Where("sale_out = 0").Where("is_lock = 0").Select("item_id,count(id) as sell_count").GroupBy("item_id").Find(&sellCounts)
	if err != nil {
		log.Log.Errorf("order_lock query on sell product count fail,err%v", err)
		return nil, errdef.ERROR
	}
	var countMap = map[string]int{}
	for _, count := range sellCounts {
		countMap[count.ItemId] = count.SellCount
	}
	for i := range sales {
		sales[i].SaleNum = countMap[sales[i].ItemID]
	}
	return sales, errdef.SUCCESS
}

// AddPartition 添加分区
func (svc *CSaleModule) AddPartition(req *msale.PartitionAddRequest) int {
	exist, err := svc.Engine.Table(new(models.NftConsignmentPartition)).Where("partition_name = ?", req.Name).Exist()
	if err != nil {
		log.Log.Errorf("check partition name fail, err:%v", err)
		return errdef.ERROR
	}
	if exist {
		return errdef.PARTITION_NAME_EXIST
	}
	_, err = svc.Engine.InsertOne(&models.NftConsignmentPartition{
		PartitionName: req.Name,
		Sort:          50,
		Status:        0,
		CreateAt:      int(time.Now().Unix()),
		UpdateAt:      int(time.Now().Unix()),
	})
	if err != nil {
		log.Log.Errorf("insert partition fail, err:%v", err)
		return errdef.ERROR
	}
	return errdef.SUCCESS
}

// ListPartition 分区列表
func (svc *CSaleModule) ListPartition(req *common.PageListRequest) (*common.ListResponse, int) {
	var list []models.NftConsignmentPartition
	total, err := svc.Engine.Count(&models.NftConsignmentPartition{})
	if err != nil {
		log.Log.Errorf("count partition fail, err:%v", err)
		return nil, errdef.ERROR
	}
	err = svc.Engine.Table(new(models.NftConsignmentPartition)).OrderBy("sort desc,id desc").Limit(req.Size, (req.Page-1)*req.Size).Find(&list)
	if err != nil {
		log.Log.Errorf("list partition fail, err:%v", err)
		return nil, errdef.ERROR
	}
	return &common.ListResponse{
		Paginator: common.Paginator{
			Total: total,
			Page:  req.Page,
			Size:  req.Size,
		},
		List: list,
	}, errdef.SUCCESS
}

// SortPartition 分区排序
func (svc *CSaleModule) SortPartition(req *msale.PartitionSortRequest) int {
	var partition models.NftConsignmentPartition
	exist, err := svc.Engine.Table(new(models.NftConsignmentPartition)).ID(req.Id).Get(&partition)
	if err != nil {
		log.Log.Errorf("check partition exist fail, err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		return errdef.PARTITION_NOT_EXIST
	}
	partition.Sort = req.Sort
	_, err = svc.Engine.Cols("sort").ID(req.Id).Update(&partition)
	if err != nil {
		log.Log.Errorf("update partition sort fail, err:%v", err)
		return errdef.ERROR
	}
	return errdef.SUCCESS
}

// PartitionOptions 分区options
func (svc *CSaleModule) PartitionOptions() ([]common.Options, int) {
	var list []models.NftConsignmentPartition
	err := svc.Engine.Table(new(models.NftConsignmentPartition)).OrderBy("sort desc,id desc").Find(&list)
	if err != nil {
		log.Log.Errorf("list partition fail, err:%v", err)
		return nil, errdef.ERROR
	}
	var options []common.Options
	for _, partition := range list {
		options = append(options, common.Options{
			Label: partition.PartitionName,
			Value: partition.Id,
		})
	}
	return options, errdef.SUCCESS
}

// PartitionEdit 修改分区
func (svc *CSaleModule) PartitionEdit(req *msale.PartitionEditRequest) int {
	//检查藏品是否添加寄售
	var saleConfig models.NftCollectionConsignmentSale
	exist, err := svc.Engine.Table(new(models.NftCollectionConsignmentSale)).Where("item_id = ?", req.ItemID).Get(&saleConfig)
	if err != nil {
		log.Log.Errorf("check collection on sale fail, err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		return errdef.SALE_NOT_ON_SALE
	}
	_, err = svc.Engine.Where("item_id = ?", req.ItemID).Delete(new(models.NftConsignmentSalePartition))
	if err != nil {
		log.Log.Errorf("delete collection partitions fail, err:%v", err)
		return errdef.ERROR
	}
	var salePartitions []models.NftConsignmentSalePartition
	for _, partitionID := range req.Partitions {
		salePartitions = append(salePartitions, models.NftConsignmentSalePartition{
			SaleId:      int(saleConfig.Id),
			ItemId:      saleConfig.ItemId,
			PartitionId: partitionID,
			CreateAt:    int(time.Now().Unix()),
			UpdateAt:    int(time.Now().Unix()),
		})
	}
	_, err = svc.Engine.InsertMulti(&salePartitions)
	if err != nil {
		log.Log.Errorf("insert collection partition fail, err:%v", err)
		return errdef.ERROR
	}
	return errdef.SUCCESS
}
