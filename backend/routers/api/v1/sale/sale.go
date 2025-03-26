package sale

import (
	"cmart-service/server/backend/controller/csale"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models/common"
	"cmart-service/server/models/msale"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func AddSaleCollection(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.AddSaleCollectionRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.AddSaleCollection(params)

	reply.Response(http.StatusOK, code)
}

func UpdateSaleCollectionLimitPrice(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.UpdateSaleCollectionLimitPriceRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.UpdateSaleCollectionLimitPrice(params)

	reply.Response(http.StatusOK, code)
}

func UpdateSaleCollectionTurnWeight(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.UpdateSaleCollectionTurnWeightRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.UpdateSaleCollectionTurnWeight(params)

	reply.Response(http.StatusOK, code)
}

func CloseSaleCollection(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.CloseSaleCollectionRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	if params.Status != 0 && params.Status != 1 {
		log.Log.Errorf("collection_trace: CloseSaleCollection status invalid, status:%d", params.Status)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.CloseSaleCollection(params)

	reply.Response(http.StatusOK, code)
}

func SaleCollectionList(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.SaleCollectionListRequest{}

	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	params.Page = page
	params.Size = size
	partitionID, _ := strconv.Atoi(c.Query("partition"))
	params.Partition = partitionID
	svc := csale.New(c)
	defer svc.Engine.Close()
	code, response := svc.SaleCollectionList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Total
	}

	reply.Response(http.StatusOK, code)
}

func PlatformUserList(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.SaleCollectionListRequest{}
	params.Mobile = c.Query("mobile")
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	params.Page = page
	params.Size = size
	svc := csale.New(c)
	defer svc.Engine.Close()
	code, response := svc.PlatformUserList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Total
	}

	reply.Response(http.StatusOK, code)
}

func PlatformUserSaleList(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.SaleCollectionListRequest{}

	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	params.Page = page
	params.Size = size
	svc := csale.New(c)
	defer svc.Engine.Close()
	code, response := svc.PlatformUserSaleList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Total
	}

	reply.Response(http.StatusOK, code)
}

func SaleOrderList(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.SaleOrderListRequest{OrderType: "collection"}

	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	start, end := c.Query("start"), c.Query("end")
	orderId := c.Query("orderId")
	sortPaidTime := c.DefaultQuery("sortPaidTime", "desc")

	mobileNum := c.Query("mobileNum")
	saleMobile := c.Query("saleMobileNum")
	collectionName := c.Query("collectionName")
	itemNo := c.Query("itemNo")
	payStatus := c.Query("payStatus")

	payChannel := c.Query("payChannel")
	//

	startInt, _ := strconv.ParseInt(start, 10, 64)
	endInt, _ := strconv.ParseInt(end, 10, 64)
	params.Page = page
	params.Size = size
	params.Start = startInt
	params.End = endInt
	params.OrderId = orderId
	params.SortPaidTime = sortPaidTime
	params.MobileNum = mobileNum
	params.CollectionName = collectionName
	params.ItemNo = itemNo
	params.PayStatus = payStatus
	params.SaleMobile = saleMobile
	params.PayChannel = payChannel
	params.IsTradeAccount = c.Query("isTradeAccount")
	params.TradeType = c.Query("tradeType")
	params.SourceType = c.Query("sourceType")

	if params.IsTradeAccount == "1" && params.MobileNum == "" && params.TradeType == "1" {
		params.MobileNum = "18339336622,18669377763,15138292999,13562180012,13611924386,13555323444,16645505921,18245874789,13845592992,15945585455,13177656222,13372863526,13677110281,17666001812"
	}

	if params.IsTradeAccount == "1" && params.SaleMobile == "" && params.TradeType == "2" {
		params.SaleMobile = "18339336622,18669377763,15138292999,13562180012,13611924386,13555323444,16645505921,18245874789,13845592992,15945585455,13177656222,13372863526,13677110281,17666001812"
	}

	svc := csale.New(c)
	defer svc.Engine.Close()
	code, response := svc.SaleOrderList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Total
		reply.Data["amount"] = response.Amount
		reply.Data["user_total"] = response.UserTotal
	}

	reply.Response(http.StatusOK, code)
}

// SaleBlindOrderList 盲盒二级订单
func SaleBlindOrderList(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.SaleOrderListRequest{OrderType: "blind"}

	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	start, end := c.Query("start"), c.Query("end")
	orderId := c.Query("orderId")
	sortPaidTime := c.DefaultQuery("sortPaidTime", "desc")

	mobileNum := c.Query("mobileNum")
	saleMobile := c.Query("saleMobileNum")
	collectionName := c.Query("collectionName")
	itemNo := c.Query("itemNo")
	payStatus := c.Query("payStatus")

	payChannel := c.Query("payChannel")
	//

	startInt, _ := strconv.ParseInt(start, 10, 64)
	endInt, _ := strconv.ParseInt(end, 10, 64)
	params.Page = page
	params.Size = size
	params.Start = startInt
	params.End = endInt
	params.OrderId = orderId
	params.SortPaidTime = sortPaidTime
	params.MobileNum = mobileNum
	params.CollectionName = collectionName
	params.ItemNo = itemNo
	params.PayStatus = payStatus
	params.SaleMobile = saleMobile
	params.PayChannel = payChannel
	params.IsTradeAccount = c.Query("isTradeAccount")
	params.TradeType = c.Query("tradeType")
	params.SourceType = c.Query("sourceType")

	if params.IsTradeAccount == "1" && params.MobileNum == "" && params.TradeType == "1" {
		params.MobileNum = "18339336622,18669377763,15138292999,13562180012,13611924386,13555323444,16645505921,18245874789,13845592992,15945585455,13177656222,13372863526,13677110281,17666001812"
	}

	if params.IsTradeAccount == "1" && params.SaleMobile == "" && params.TradeType == "2" {
		params.SaleMobile = "18339336622,18669377763,15138292999,13562180012,13611924386,13555323444,16645505921,18245874789,13845592992,15945585455,13177656222,13372863526,13677110281,17666001812"
	}

	svc := csale.New(c)
	defer svc.Engine.Close()
	code, response := svc.SaleOrderList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Total
		reply.Data["amount"] = response.Amount
		reply.Data["user_total"] = response.UserTotal
	}

	reply.Response(http.StatusOK, code)
}
func SaleCirculationList(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.SaleOrderListRequest{}

	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	start, end := c.Query("start"), c.Query("end")
	orderId := c.Query("orderId")
	sortPaidTime := c.Query("sortPaidTime")

	//

	startInt, _ := strconv.ParseInt(start, 10, 64)
	endInt, _ := strconv.ParseInt(end, 10, 64)
	params.Page = page
	params.Size = size
	params.Start = startInt
	params.End = endInt
	params.OrderId = orderId
	params.SortPaidTime = sortPaidTime
	params.SourceType = c.Query("sourceType")
	svc := csale.New(c)
	defer svc.Engine.Close()
	code, response := svc.SaleCirculationList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["totalProfit"] = response.TotalProfit
		reply.Data["total"] = response.Total
	}

	reply.Response(http.StatusOK, code)
}

func saleRecordAdd(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.SaleRecordAddRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.SaleRecordAdd(params)

	reply.Response(http.StatusOK, code)
}

func saleRecordCancel(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.SaleRecordCancelRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.SaleRecordCancel(params)

	reply.Response(http.StatusOK, code)
}

func platformUserCollectionList(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.PlatformUserCollectionListRequest{}
	mobileNum := c.Query("mobileNum")
	params.MobileNum = mobileNum
	svc := csale.New(c)
	defer svc.Engine.Close()
	code, response := svc.PlatformUserCollectionList(params)
	if response != nil {
		reply.Data["list"] = response.List
		//reply.Data["total"] = response.Total
	}
	reply.Response(http.StatusOK, code)
}

func AnnouncementAdd(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.AnnouncementAddRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.AnnouncementAdd(params)
	reply.Response(http.StatusOK, code)
}

func AnnouncementEdit(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.AnnouncementEditRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.AnnouncementEdit(params)
	reply.Response(http.StatusOK, code)
}

func AnnouncementTop(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.AnnouncementTopRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.AnnouncementTop(params)
	reply.Response(http.StatusOK, code)
}

func AnnouncementList(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.AnnouncementListRequest{}
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	title := c.Query("title")
	sortTyp := c.Query("sortTyp")
	sortTop := c.Query("sortTop")
	params.Title = title
	params.Page = page
	params.Size = size
	params.SortTop = sortTop
	params.SortTyp = sortTyp

	svc := csale.New(c)
	defer svc.Engine.Close()
	code, response := svc.AnnouncementList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Total
	}
	reply.Response(http.StatusOK, code)
}

// OrderLockInfo
//
//	@Description: 执行中的锁单任务
//	@param c
//	@return {}
func OrderLockInfo(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
	defer svc.Engine.Close()
	data, code := svc.OrderLockInfo()
	reply.Data["detail"] = data
	reply.Response(http.StatusOK, code)
}

// OrderLockAdd
//
//	@Description: 添加锁单任务
//	@param c
//	@return {}
func OrderLockAdd(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.AddLockOrderRequest{}
	err := c.BindJSON(&params)
	if err != nil {
		log.Log.Errorf("collection_trace: add order lock fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.OrderLockAdd(params)
	reply.Response(http.StatusOK, code)
}

// OrderLockCancel
//
//	@Description: 取消锁单任务
//	@param c
//	@return {}
func OrderLockCancel(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.CancelLockOrderRequest{}
	err := c.BindJSON(&params)
	if err != nil {
		log.Log.Errorf("collection_trace: cancel order lock fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.OrderLockCancel(params)
	reply.Response(http.StatusOK, code)
}

// OrderLockProduct
//
//	@Description: 用于锁单的产品列表
//	@param c
//	@return {}
func OrderLockProduct(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
	defer svc.Engine.Close()
	data, code := svc.OrderLockProduct()
	reply.Data["list"] = data
	reply.Response(http.StatusOK, code)
}

// PartitionAdd 添加分区
func PartitionAdd(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.PartitionAddRequest{}
	err := c.BindJSON(&params)
	if err != nil {
		log.Log.Errorf("collection_trace: add partition fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.AddPartition(params)
	reply.Response(http.StatusOK, code)
}

// PartitionList 分区列表
func PartitionList(c *gin.Context) {
	reply := errdef.New(c)
	params := &common.PageListRequest{}
	err := c.BindQuery(&params)
	if err != nil {
		log.Log.Errorf("collection_trace: list partition fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	params.InitDefault()
	svc := csale.New(c)
	defer svc.Engine.Close()
	response, code := svc.ListPartition(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Paginator.Total
	}
	reply.Response(http.StatusOK, code)
}

// PartitionSort 分区排序
func PartitionSort(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.PartitionSortRequest{}
	err := c.BindJSON(&params)
	if err != nil {
		log.Log.Errorf("collection_trace: sort partition fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.SortPartition(params)
	reply.Response(http.StatusOK, code)
}

// PartitionOptions 分区选项
func PartitionOptions(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
	defer svc.Engine.Close()
	options, code := svc.PartitionOptions()
	reply.Data["data"] = options
	reply.Response(http.StatusOK, code)
}

// PartitionEdit 修改分区
func PartitionEdit(c *gin.Context) {
	reply := errdef.New(c)
	params := &msale.PartitionEditRequest{}
	err := c.BindJSON(&params)
	if err != nil {
		log.Log.Errorf("collection_trace: edit partition fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := csale.New(c)
	defer svc.Engine.Close()
	code := svc.PartitionEdit(params)
	reply.Response(http.StatusOK, code)
}
