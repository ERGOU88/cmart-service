package zhitanMETA

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/models"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
)

// doc:  https://www.ztan.art/open.html?target_id=f456ede5-c5f3-41cd-876a-d540b603d51a
type ZhiTanModule struct {
	context *gin.Context
	user    *muser.UserModel
	Engine  *xorm.Session
}

func New(c *gin.Context) ZhiTanModule {
	socket := dao.AppEngine.NewSession()

	return ZhiTanModule{
		context: c,
		user:    muser.NewUserModel(socket),
		Engine:  socket,
	}
}

// ArtList 藏品列表
func (svc *ZhiTanModule) ArtList(req *ArtListRequest) (int, []ArtListResponse) {
	//saleConfig
	var saleConfigs []models.NftCollectionConsignmentSale
	err := svc.Engine.Where("is_consignment_sale = 1").Limit(req.PageSize, req.PageSize*(req.Page-1)).Find(&saleConfigs)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] query NftCollectionConsignmentSale fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var saleConfigsMap = make(map[string]models.NftCollectionConsignmentSale)
	var itemIDs []string
	for _, saleConfig := range saleConfigs {
		saleConfigsMap[saleConfig.ItemId] = saleConfig
		itemIDs = append(itemIDs, saleConfig.ItemId)
	}

	//寄售数据
	var products []ConsignmentSaleProductInfo
	err = svc.Engine.Table("nft_collection_consignment_sale_product").Select("item_id,MIN(sale_price) AS min_price,count(IF(sale_out=0,IF(is_lock=1,1,NULL),NULL)) AS locks_num").Where("sale_out = 0").GroupBy("item_id").In("item_id", itemIDs).Find(&products)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] query nft_collection_consignment_sale_product fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var productsMap = make(map[string]ConsignmentSaleProductInfo)
	for _, product := range products {
		productsMap[product.ItemID] = product
	}
	//藏品信息
	var collections []models.NftCollection
	err = svc.Engine.In("item_id", itemIDs).Select("item_id,collection_name,collection_image,sale_time,cur_price").Find(&collections)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] query NftCollection fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var collectionInfoMap = make(map[string]models.NftCollection)
	for _, collection := range collections {
		collectionInfoMap[collection.ItemId] = collection
	}
	//发行数据
	var collectionsStock []models.NftCollectionStock
	err = svc.Engine.In("item_id", itemIDs).Select("item_id,total_stock").Find(&collectionsStock)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] query NftCollectionStock fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var collectionsStockMap = make(map[string]models.NftCollectionStock)
	for _, stock := range collectionsStock {
		collectionsStockMap[stock.ItemId] = stock
	}

	//流通数据
	var castings []CastingActCount
	err = svc.Engine.Table(new(models.NftCollectionCasting)).Where("is_delete = 0").Select("item_id,count(1) as act_count").In("item_id", itemIDs).GroupBy("item_id").Find(&castings)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] query NftCollectionConsignmentSale fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var actCountMap = make(map[string]CastingActCount)
	for _, casting := range castings {
		actCountMap[casting.ItemId] = casting
	}
	var res []ArtListResponse
	for _, configs := range saleConfigs {
		item := ArtListResponse{}
		item.ID = int(saleConfigsMap[configs.ItemId].Id)
		item.SaleNum = fmt.Sprintf("%d", actCountMap[configs.ItemId].ActCount+int64(configs.TurnWeight))
		item.Name = collectionInfoMap[configs.ItemId].CollectionName
		item.ImgUrl = collectionInfoMap[configs.ItemId].CollectionImage
		item.ReleasePrice = fmt.Sprintf("%.2f", float64(collectionInfoMap[configs.ItemId].CurPrice)/100)
		item.ReleaseTime = time.Unix(int64(collectionInfoMap[configs.ItemId].SaleTime), 0).Format("2006-01-02 15:04:05")
		item.ReleaseNum = fmt.Sprintf("%d", collectionsStockMap[configs.ItemId].TotalStock)
		minPrice := productsMap[configs.ItemId].MinPrice
		if productsMap[configs.ItemId].MinPrice == 0 {
			minPrice = configs.LimitPrice
		}
		//金额单位转换成元
		item.MinPrice = fmt.Sprintf("%.2f", float64(minPrice)/100)
		item.LocksNum = productsMap[configs.ItemId].LocksNum
		res = append(res, item)
	}

	return errdef.SUCCESS, res
}

// TradeList 实时交易
func (svc *ZhiTanModule) TradeList(req *TradeListRequest) (int, []TradeListResponse) {
	var orders []models.NftOrders
	err := svc.Engine.Alias("o").Join("INNER", "nft_collection_consignment_sale as s", "o.item_id = s.item_id").Where("o.product_type = 1").
		//Where("pay_status = 2").
		//Where("pay_time >= ?", req.StartTime).
		//临时采用订单创建时间作为交易订单
		Where("o.create_at >= ?", req.StartTime).
		//Select("s.id,o.order_id,o.item_id,o.user_id,o.pay_amount,o.pay_time,o.consignment_sale_id").
		Select("s.id,o.order_id,o.item_id,o.user_id,o.pay_amount,o.create_at,o.consignment_sale_id").
		//OrderBy("o.pay_time asc").
		OrderBy("o.create_at asc").
		Limit(req.Limit).Find(&orders)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] [TradeList] query order fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var orderIds []string
	var userIds []string
	var consignmentSaleProductIds []int64
	for _, order := range orders {
		orderIds = append(orderIds, order.OrderId)
		userIds = append(userIds, order.UserId)
		consignmentSaleProductIds = append(consignmentSaleProductIds, order.ConsignmentSaleId)
	}
	//获取流转hash
	var circulationRecords []models.NftCirculationRecord
	err = svc.Engine.In("order_id", orderIds).Select("order_id,transfer_hash,casting_id").Find(&circulationRecords)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] [TradeList] query NftCirculationRecord fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var circulationRecordMap = make(map[string]models.NftCirculationRecord)
	var castingIds []int64
	for _, circulationRecord := range circulationRecords {
		circulationRecordMap[circulationRecord.OrderId] = circulationRecord
		castingIds = append(castingIds, circulationRecord.CastingId)
	}
	//获取casting表的order_num
	//var castings []models.NftCollectionCasting
	//err = svc.Engine.In("id", castingIds).Select("id,order_num").Find(&castings)
	//if err != nil {
	//	log.Log.Errorf("[zhitan_trace] [TradeList] query NftCollectionCasting fail, err:%s", err)
	//	return errdef.ERROR, nil
	//}
	//var castingMap = make(map[int64]models.NftCollectionCasting)
	//for _, casting := range castings {
	//	castingMap[casting.Id] = casting
	//}
	//获取卖家userId
	var products []models.NftCollectionConsignmentSaleProduct
	err = svc.Engine.In("id", consignmentSaleProductIds).Cols("owner_id,id,order_num").Find(&products)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] [TradeList] query consignmentSaleProductIds fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var productsOwnerMap = make(map[int64]string)
	var orderNums = make(map[int64]int)
	for _, product := range products {
		productsOwnerMap[product.Id] = product.OwnerId
		userIds = append(userIds, product.OwnerId)
		orderNums[product.Id] = product.OrderNum
	}
	//user_id去重
	userIds = util.UniqueStringArr(userIds)
	var userInfos []models.User
	//用户钱包地址
	err = svc.Engine.In("user_id", userIds).Cols("user_id,user_hash").Find(&userInfos)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] [TradeList] query user fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var userHashMap = make(map[string]string)
	for _, user := range userInfos {
		userHashMap[user.UserId] = user.UserHash
	}
	//组装数据
	var res []TradeListResponse
	for _, order := range orders {
		res = append(res, TradeListResponse{
			ID: order.Id,
			//No:         castingMap[circulationRecordMap[order.OrderId].CastingId].OrderNum,
			No:         orderNums[order.ConsignmentSaleId],
			TxHash:     circulationRecordMap[order.OrderId].TransferHash,
			To:         userHashMap[order.UserId],
			From:       userHashMap[productsOwnerMap[order.ConsignmentSaleId]],
			TradePrice: fmt.Sprintf("%.2f", float64(order.PayAmount)/100),
			//TradeTime:  time.Unix(int64(order.PayTime), 0).Format("2006-01-02 15:04:05"),
			// TODO: 临时使用create_at
			TradeTime: time.Unix(int64(order.CreateAt), 0).Format("2006-01-02 15:04:05"),
		})
	}

	return errdef.SUCCESS, res
}

// UserHoldList 用户持仓
func (svc *ZhiTanModule) UserHoldList(req *UserHoldListRequest) (int, []UserHoldeListResponse) {
	//用户信息
	var user models.User
	has, err := svc.Engine.Where("user_hash = ?", req.Addr).Select("user_id").Get(&user)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] [UserHoldList] query user fail, err:%s", err)
		return errdef.ERROR, nil
	}
	if !has {
		log.Log.Errorf("[zhitan_trace] [UserHoldList] user not exist,user hash", req.Addr)
		return errdef.ERROR, nil
	}
	//用户藏品
	var castings []models.NftCollectionCasting
	err = svc.Engine.Alias("c").Join("LEFT", "nft_collection_consignment_sale as s", "c.item_id = s.item_id").Where("owner_id = ?", user.UserId).Where("c.is_delete = 0").Where("s.id != 0").Select("s.id,c.item_id,c.receive_at,c.price,c.order_num").Limit(req.PageSize, (req.Page-1)*req.PageSize).Find(&castings)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] [UserHoldList] query NftCollectionCasting fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var res []UserHoldeListResponse
	for _, casting := range castings {
		res = append(res, UserHoldeListResponse{
			ID:       int(casting.Id),
			No:       casting.OrderNum,
			BuyPrice: fmt.Sprintf("%.2f", float64(casting.Price)/100),
			BuyTime:  time.Unix(int64(casting.ReceiveAt), 0).Format("2006-01-02 15:04:05"),
		})
	}

	return errdef.SUCCESS, res
}

// NoticList 公告列表
func (svc *ZhiTanModule) NoticList(req *NoticListRequest) (int, []NoticListResponse) {
	//公告列表
	resultList := make([]NoticListResponse, 0)
	db := svc.Engine.In("typ", []int{1, 2, 4, 5})
	announcementList := make([]models.NftAnnouncement, 0)

	db = db.Where("is_pub=1")
	db = db.Desc("is_top", "id").Limit(req.PageSize, (req.Page-1)*req.PageSize)
	err := db.Find(&announcementList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	itemIds := make([]string, 0)
	for i, _ := range announcementList {
		o := announcementList[i]
		itemIds = append(itemIds, o.ItemId)
	}
	//藏品信息
	collectionMap := make(map[string]models.NftCollection)
	if len(itemIds) > 0 {
		collections := make([]models.NftCollection, 0)
		err = svc.Engine.In("item_id", itemIds).Find(&collections)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
			return errdef.ERROR, nil
		}
		for i, _ := range collections {
			o := collections[i]
			collectionMap[o.ItemId] = o
		}
	}
	for i, _ := range announcementList {
		o := announcementList[i]
		if o.Cover == "" {
			o.Cover = collectionMap[o.ItemId].CollectionImage
		}
		resultList = append(resultList, NoticListResponse{
			ID:      int(o.Id),
			Title:   o.Title,
			Content: o.Content,
			Time:    time.Unix(o.CreateAt, 0).Format("2006-01-02 15:04:05"),
			ImgURL:  o.Cover,
			URL:     fmt.Sprintf(config.Global.InformationDetailUrl, o.Id) + "&type=2",
		})
	}

	return errdef.SUCCESS, resultList
}

// QuickBuyList 快捷跳转
func (svc *ZhiTanModule) QuickBuyList(req *QuickBuyListRequest) (int, []QuickBuyListResponse) {
	var res []QuickBuyListResponse
	return errdef.SUCCESS, res
}
