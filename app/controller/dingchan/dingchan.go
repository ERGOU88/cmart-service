package dingchan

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

type DingChnaModule struct {
	context *gin.Context
	user    *muser.UserModel
	Engine  *xorm.Session
}

func New(c *gin.Context) DingChnaModule {
	socket := dao.AppEngine.NewSession()

	return DingChnaModule{
		context: c,
		user:    muser.NewUserModel(socket),
		Engine:  socket,
	}
}

func (svc *DingChnaModule) FirmOffer() (int, []FirmOfferResponse) {
	// saleConfig
	var saleConfigs []models.NftCollectionConsignmentSale
	err := svc.Engine.Where("is_consignment_sale = 1").Find(&saleConfigs)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] query NftCollectionConsignmentSale fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var saleConfigsMap = make(map[string]models.NftCollectionConsignmentSale)
	var itemIDs []string
	for _, saleConfig := range saleConfigs {
		saleConfigsMap[saleConfig.ItemId] = saleConfig
		itemIDs = append(itemIDs, saleConfig.ItemId)
	}
	//藏品信息
	var collections []models.NftCollection
	err = svc.Engine.In("item_id", itemIDs).Select("item_id,collection_name,collection_image,sale_time,cur_price").Find(&collections)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] query NftCollection fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var collectionInfoMap = make(map[string]models.NftCollection)
	for _, collection := range collections {
		collectionInfoMap[collection.ItemId] = collection
	}

	//寄售数据
	var products []ConsignmentSaleProductInfo
	err = svc.Engine.Table("nft_collection_consignment_sale_product").Select("item_id,MIN(sale_price) AS min_price").Where("sale_out = 0").GroupBy("item_id").In("item_id", itemIDs).Find(&products)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] query nft_collection_consignment_sale_product fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var productsMap = make(map[string]ConsignmentSaleProductInfo)
	for _, product := range products {
		productsMap[product.ItemID] = product
	}
	//流通数据
	var castings []CastingActCount
	err = svc.Engine.Table(new(models.NftCollectionCasting)).Where("is_delete = 0").Select("item_id,count(1) as act_count").In("item_id", itemIDs).GroupBy("item_id").Find(&castings)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] query NftCollectionConsignmentSale fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var actCountMap = make(map[string]CastingActCount)
	for _, casting := range castings {
		actCountMap[casting.ItemId] = casting
	}
	now := time.Now()
	//5分钟交易数据
	countFor5Minite := svc.orderCount(now.Add(-5*time.Minute), itemIDs)
	//1小时订单数据
	countFor1Hour := svc.orderCount(now.Add(-1*time.Hour), itemIDs)
	//24小时交易量
	countFor24Hour := svc.orderCount(now.Add(-24*time.Hour), itemIDs)
	//当天交易量
	countForToday := svc.orderCount(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), itemIDs)
	var response []FirmOfferResponse
	for _, itemId := range itemIDs {
		var price = float64(productsMap[itemId].MinPrice) / 100
		if productsMap[itemId].MinPrice == 0 && saleConfigsMap[itemId].IsLimitPrice == 1 {
			price = float64(saleConfigsMap[itemId].LimitPrice) / 100
		}
		response = append(response, FirmOfferResponse{
			Name:           collectionInfoMap[itemId].CollectionName,
			Image:          collectionInfoMap[itemId].CollectionImage,
			Price:          price,
			CirculateCount: int(actCountMap[itemId].ActCount) + saleConfigsMap[itemId].TurnWeight,
			TxCount5M:      countFor5Minite[itemId].OrderCount,
			TxAmount5M:     float64(countFor5Minite[itemId].OrderAmount) / 100,
			TxCount1H:      countFor1Hour[itemId].OrderCount,
			TxAmount1H:     float64(countFor1Hour[itemId].OrderAmount) / 100,
			TxCount24H:     countFor24Hour[itemId].OrderCount,
			TxAmount24H:    float64(countFor24Hour[itemId].OrderAmount) / 100,
			TxCountToday:   countForToday[itemId].OrderCount,
			TxAmountToday:  float64(countForToday[itemId].OrderAmount) / 100,
			ComputeTime:    time.Now().Unix(),
		})
	}
	return errdef.SUCCESS, response
}

// 查询订单数据
func (svc *DingChnaModule) orderCount(start time.Time, itemIds []string) map[string]OrderCount {
	var (
		orders []OrderCount
		res    = make(map[string]OrderCount)
	)
	err := svc.Engine.Table(new(models.NftOrders)).Alias("o").Join("INNER", "nft_collection_consignment_sale as s", "o.item_id = s.item_id").Where("o.product_type = 1").
		//临时采用订单创建时间作为交易订单
		In("o.item_id", itemIds).
		Where("o.create_at >= ?", start.Unix()).
		Select("o.item_id,count(o.id) as order_count,SUM(pay_amount) as order_amount").
		GroupBy("o.item_id").
		Find(&orders)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] [TradeList] query order fail, err:%s", err)
		return res
	}
	for _, count := range orders {
		res[count.ItemId] = count
	}
	return res
}
func (svc *DingChnaModule) OrderList(req *OrderListRequest) (int, []OrderListResponse) {
	var orders []models.NftOrders
	err := svc.Engine.Alias("o").Join("INNER", "nft_collection_consignment_sale as s", "o.item_id = s.item_id").Where("o.product_type = 1").
		Where("o.create_at >= ?", req.Start/1000).
		Where("o.create_at <= ?", req.End/1000).
		Select("s.id,o.order_id,o.item_id,o.item_no,o.user_id,o.pay_amount,o.create_at,o.consignment_sale_id").
		//OrderBy("o.id asc").
		Find(&orders)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] [OrderList] query order fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var (
		orderIds                  []string
		ItemIds                   []string
		userIds                   []string
		consignmentSaleProductIds []int64
	)
	for _, order := range orders {
		orderIds = append(orderIds, order.OrderId)
		ItemIds = append(ItemIds, order.ItemId)
		userIds = append(userIds, order.UserId)
		consignmentSaleProductIds = append(consignmentSaleProductIds, order.ConsignmentSaleId)
	}
	//藏品信息
	var collections []models.NftCollection
	err = svc.Engine.In("item_id", ItemIds).Select("item_id,collection_name,collection_image").Find(&collections)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] query NftCollection fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var collectionInfoMap = make(map[string]models.NftCollection)
	for _, collection := range collections {
		collectionInfoMap[collection.ItemId] = collection
	}
	//获取流转hash
	var circulationRecords []models.NftCirculationRecord
	err = svc.Engine.In("order_id", orderIds).Select("order_id,transfer_hash,casting_id").Find(&circulationRecords)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] [OrderList] query NftCirculationRecord fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var circulationRecordMap = make(map[string]models.NftCirculationRecord)
	var castingIds []int64
	for _, circulationRecord := range circulationRecords {
		circulationRecordMap[circulationRecord.OrderId] = circulationRecord
		castingIds = append(castingIds, circulationRecord.CastingId)
	}
	//获取卖家userId
	var products []models.NftCollectionConsignmentSaleProduct
	err = svc.Engine.In("id", consignmentSaleProductIds).Cols("owner_id,id,order_num").Find(&products)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] [OrderList] query consignmentSaleProductIds fail, err:%s", err)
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
	err = svc.Engine.In("user_id", userIds).Cols("user_id,user_hash,nick_name").Find(&userInfos)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] [OrderList] query user fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var userHashMap = make(map[string]models.User)
	for _, user := range userInfos {
		userHashMap[user.UserId] = user
	}
	//组装数据
	var res []OrderListResponse
	for _, order := range orders {
		res = append(res, OrderListResponse{
			TxID:         order.OrderId,
			AlbumName:    collectionInfoMap[order.ItemId].CollectionName,
			AlbumImage:   collectionInfoMap[order.ItemId].CollectionImage,
			ItemNo:       order.ItemNo,
			BuyerID:      order.UserId,
			BuyerName:    userHashMap[order.UserId].NickName,
			BuyerWallet:  userHashMap[order.UserId].UserHash,
			SellerID:     userHashMap[productsOwnerMap[order.ConsignmentSaleId]].UserId,
			SellerName:   userHashMap[productsOwnerMap[order.ConsignmentSaleId]].NickName,
			SellerWallet: userHashMap[productsOwnerMap[order.ConsignmentSaleId]].UserHash,
			Date:         int64(order.CreateAt * 1000),
			Count:        1,
			TotalAmount:  order.PayAmount,
		})
	}

	return errdef.SUCCESS, res
}

func (svc *DingChnaModule) NoticeList() (int, []NoticeListResponse) {
	// 公告列表
	resultList := make([]NoticeListResponse, 0)
	db := svc.Engine.In("typ", []int{1, 2, 4, 5})
	announcementList := make([]models.NftAnnouncement, 0)

	db = db.Where("is_pub=1").Where("create_at >= ?", time.Now().AddDate(0, 0, -2).Unix()).Select("id,title")
	db = db.Desc("is_top", "id")
	// Limit(req.PageSize, (req.Page-1)*req.PageSize)
	err := db.Find(&announcementList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	for _, v := range announcementList {

		resultList = append(resultList, NoticeListResponse{
			ID:    fmt.Sprintf("%d", v.Id),
			Title: v.Title,
			Link:  fmt.Sprintf(config.Global.InformationDetailUrl, v.Id) + "&type=2",
		})
	}

	return errdef.SUCCESS, resultList
}

func (svc *DingChnaModule) UserOrders(req *UserOrdersRequest) (int, []UserOrdersResponse) {
	//用户信息
	var user models.User
	has, err := svc.Engine.Where("user_hash = ?", req.UserAddress).Select("user_id").Get(&user)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] [UserHoldList] query user fail, err:%s", err)
		return errdef.ERROR, nil
	}
	if !has {
		log.Log.Errorf("[zhitan_trace] [UserHoldList] user not exist,user hash", req.UserAddress)
		return errdef.ERROR, nil
	}
	//用户藏品
	var castings []models.NftCollectionCasting
	err = svc.Engine.Alias("c").Join("LEFT", "nft_collection_consignment_sale as s", "c.item_id = s.item_id").Where("owner_id = ?", user.UserId).Where("c.is_delete = 0").Where("s.id != 0").Select("s.id,c.item_id,c.item_no,c.receive_at,c.price,c.order_num").Find(&castings)
	if err != nil {
		log.Log.Errorf("[zhitan_trace] [UserHoldList] query NftCollectionCasting fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var itemIds []string
	for _, casting := range castings {
		itemIds = append(itemIds, casting.ItemId)
	}
	//藏品信息
	var collections []models.NftCollection
	err = svc.Engine.In("item_id", itemIds).Select("item_id,collection_name,collection_image").Find(&collections)
	if err != nil {
		log.Log.Errorf("[dingchan_trace] query NftCollection fail, err:%s", err)
		return errdef.ERROR, nil
	}
	var collectionInfoMap = make(map[string]models.NftCollection)
	for _, collection := range collections {
		collectionInfoMap[collection.ItemId] = collection
	}
	var res []UserOrdersResponse
	for _, casting := range castings {
		res = append(res, UserOrdersResponse{
			GNum:     casting.ItemNo,
			BoughtAt: time.Unix(int64(casting.ReceiveAt), 0).UnixMilli(),
			Cost:     float64(casting.Price) / 100,
			Name:     collectionInfoMap[casting.ItemId].CollectionName,
			ImageURL: collectionInfoMap[casting.ItemId].CollectionImage,
		})
	}

	return errdef.SUCCESS, res
}
