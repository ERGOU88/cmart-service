package blindsale

import (
	"cmart-service/server/backend/controller/blindsale"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models/mblind"
	"github.com/gin-gonic/gin"
	"net/http"
)

// AddSaleBlind 添加寄售
func AddSaleBlind(c *gin.Context) {
	reply := errdef.New(c)
	params := &mblind.AddSaleBlindRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_sale_trace: AddSaleBlind fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code := svc.AddSaleBlind(params)

	reply.Response(http.StatusOK, code)
}

// UpdateSaleBlindLimitPrice 更新限价
func UpdateSaleBlindLimitPrice(c *gin.Context) {
	reply := errdef.New(c)
	params := &mblind.UpdateSaleBlindLimitPriceRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_sale_trace: UpdateSaleBlindLimitPrice fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code := svc.UpdateSaleBlindLimitPrice(params)

	reply.Response(http.StatusOK, code)
}

// UpdateSaleBlindTurnWeight 更新流通量
func UpdateSaleBlindTurnWeight(c *gin.Context) {
	reply := errdef.New(c)
	params := &mblind.UpdateSaleBlindTurnWeightRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_sale_trace: UpdateSaleBlindTurnWeight fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code := svc.UpdateSaleBlindTurnWeight(params)

	reply.Response(http.StatusOK, code)
}

// CloseSaleBlind 关闭寄售
func CloseSaleBlind(c *gin.Context) {
	reply := errdef.New(c)
	params := &mblind.CloseSaleBlindRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_sale_trace: CloseSaleBlind fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	if params.Status != 0 && params.Status != 1 {
		log.Log.Errorf("blind_box_sale_trace: CloseSaleBlind status invalid, status:%d", params.Status)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code := svc.CloseSaleBlind(params)

	reply.Response(http.StatusOK, code)
}

// SaleBlindList 寄售列表
func SaleBlindList(c *gin.Context) {
	reply := errdef.New(c)
	params := &mblind.SaleBlindListRequest{}
	err := c.ShouldBindQuery(params)
	if err != nil {
		log.Log.Errorf("blind_box_sale_trace: SaleBlindList blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	params.InitDefault()
	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code, response := svc.SaleBlindList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Total
	}

	reply.Response(http.StatusOK, code)
}

//func PlatformUserList(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.SaleCollectionListRequest{}
//	params.Mobile = c.Query("mobile")
//	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
//	params.Page = page
//	params.Size = size
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code, response := svc.PlatformUserList(params)
//	if response != nil {
//		reply.Data["list"] = response.List
//		reply.Data["total"] = response.Total
//	}
//
//	reply.Response(http.StatusOK, code)
//}

func PlatformUserSaleList(c *gin.Context) {
	reply := errdef.New(c)
	params := &mblind.SaleBlindListRequest{}

	params.InitDefault()
	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code, response := svc.PlatformUserSaleList(params)
	if response != nil {
		reply.Data["list"] = response.List
		reply.Data["total"] = response.Total
	}

	reply.Response(http.StatusOK, code)
}

//func SaleOrderList(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.SaleOrderListRequest{}
//
//	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
//	start, end := c.Query("start"), c.Query("end")
//	orderId := c.Query("orderId")
//	sortPaidTime := c.DefaultQuery("sortPaidTime", "desc")
//
//	mobileNum := c.Query("mobileNum")
//	saleMobile := c.Query("saleMobileNum")
//	collectionName := c.Query("collectionName")
//	itemNo := c.Query("itemNo")
//	payStatus := c.Query("payStatus")
//
//	payChannel := c.Query("payChannel")
//	//
//
//	startInt, _ := strconv.ParseInt(start, 10, 64)
//	endInt, _ := strconv.ParseInt(end, 10, 64)
//	params.Page = page
//	params.Size = size
//	params.Start = startInt
//	params.End = endInt
//	params.OrderId = orderId
//	params.SortPaidTime = sortPaidTime
//	params.MobileNum = mobileNum
//	params.CollectionName = collectionName
//	params.ItemNo = itemNo
//	params.PayStatus = payStatus
//	params.SaleMobile = saleMobile
//	params.PayChannel = payChannel
//	params.IsTradeAccount = c.Query("isTradeAccount")
//	params.TradeType = c.Query("tradeType")
//
//	if params.IsTradeAccount == "1" && params.MobileNum == "" && params.TradeType == "1" {
//		params.MobileNum = "18339336622,18669377763,15138292999,13562180012,13611924386,13555323444,16645505921,18245874789,13845592992,15945585455,13177656222,13372863526,13677110281,17666001812"
//	}
//
//	if params.IsTradeAccount == "1" && params.SaleMobile == "" && params.TradeType == "2" {
//		params.SaleMobile = "18339336622,18669377763,15138292999,13562180012,13611924386,13555323444,16645505921,18245874789,13845592992,15945585455,13177656222,13372863526,13677110281,17666001812"
//	}
//
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code, response := svc.SaleOrderList(params)
//	if response != nil {
//		reply.Data["list"] = response.List
//		reply.Data["total"] = response.Total
//		reply.Data["amount"] = response.Amount
//		reply.Data["user_total"] = response.UserTotal
//	}
//
//	reply.Response(http.StatusOK, code)
//}

//func SaleCirculationList(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.SaleOrderListRequest{}
//
//	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
//	start, end := c.Query("start"), c.Query("end")
//	orderId := c.Query("orderId")
//	sortPaidTime := c.Query("sortPaidTime")
//
//	//
//
//	startInt, _ := strconv.ParseInt(start, 10, 64)
//	endInt, _ := strconv.ParseInt(end, 10, 64)
//	params.Page = page
//	params.Size = size
//	params.Start = startInt
//	params.End = endInt
//	params.OrderId = orderId
//	params.SortPaidTime = sortPaidTime
//	params.SourceType = c.Query("sourceType")
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code, response := svc.SaleCirculationList(params)
//	if response != nil {
//		reply.Data["list"] = response.List
//		reply.Data["totalProfit"] = response.TotalProfit
//		reply.Data["total"] = response.Total
//	}
//
//	reply.Response(http.StatusOK, code)
//}

func saleRecordAdd(c *gin.Context) {
	reply := errdef.New(c)
	params := &mblind.SaleRecordAddRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_sale_trace: saleRecordAdd bind params fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code := svc.SaleRecordAdd(params)

	reply.Response(http.StatusOK, code)
}

func saleRecordCancel(c *gin.Context) {
	reply := errdef.New(c)
	params := &mblind.CommonIdRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_sale_trace: saleRecordCancel bind params fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code := svc.SaleRecordCancel(params)

	reply.Response(http.StatusOK, code)
}

func platformUserBlindList(c *gin.Context) {
	reply := errdef.New(c)
	mobileNum := c.Query("mobileNum")
	if mobileNum == "" {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	svc := blindsale.New(c)
	defer svc.Engine.Close()
	code, response := svc.PlatformUserBlindList(mobileNum)
	if response != nil {
		reply.Data["list"] = response.List
		//reply.Data["total"] = response.Total
	}
	reply.Response(http.StatusOK, code)
}

//
//func AnnouncementAdd(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.AnnouncementAddRequest{}
//	if err := c.BindJSON(params); err != nil {
//		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
//		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
//		return
//	}
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code := svc.AnnouncementAdd(params)
//	reply.Response(http.StatusOK, code)
//}
//
//func AnnouncementEdit(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.AnnouncementEditRequest{}
//	if err := c.BindJSON(params); err != nil {
//		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
//		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
//		return
//	}
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code := svc.AnnouncementEdit(params)
//	reply.Response(http.StatusOK, code)
//}
//
//func AnnouncementTop(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.AnnouncementTopRequest{}
//	if err := c.BindJSON(params); err != nil {
//		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
//		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
//		return
//	}
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code := svc.AnnouncementTop(params)
//	reply.Response(http.StatusOK, code)
//}
//
//func AnnouncementList(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.AnnouncementListRequest{}
//	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
//	title := c.Query("title")
//	sortTyp := c.Query("sortTyp")
//	sortTop := c.Query("sortTop")
//	params.Title = title
//	params.Page = page
//	params.Size = size
//	params.SortTop = sortTop
//	params.SortTyp = sortTyp
//
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code, response := svc.AnnouncementList(params)
//	if response != nil {
//		reply.Data["list"] = response.List
//		reply.Data["total"] = response.Total
//	}
//	reply.Response(http.StatusOK, code)
//}
//
//// OrderLockInfo
////
////	@Description: 执行中的锁单任务
////	@param c
////	@return {}
//func OrderLockInfo(c *gin.Context) {
//	reply := errdef.New(c)
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	data, code := svc.OrderLockInfo()
//	reply.Data["detail"] = data
//	reply.Response(http.StatusOK, code)
//}
//
//// OrderLockAdd
////
////	@Description: 添加锁单任务
////	@param c
////	@return {}
//func OrderLockAdd(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.AddLockOrderRequest{}
//	err := c.BindJSON(&params)
//	if err != nil {
//		log.Log.Errorf("collection_trace: add order lock fail, err:%s", err)
//		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
//		return
//	}
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code := svc.OrderLockAdd(params)
//	reply.Response(http.StatusOK, code)
//}
//
//// OrderLockCancel
////
////	@Description: 取消锁单任务
////	@param c
////	@return {}
//func OrderLockCancel(c *gin.Context) {
//	reply := errdef.New(c)
//	params := &msale.CancelLockOrderRequest{}
//	err := c.BindJSON(&params)
//	if err != nil {
//		log.Log.Errorf("collection_trace: cancel order lock fail, err:%s", err)
//		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
//		return
//	}
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	code := svc.OrderLockCancel(params)
//	reply.Response(http.StatusOK, code)
//}
//
//// OrderLockProduct
////
////	@Description: 用于锁单的产品列表
////	@param c
////	@return {}
//func OrderLockProduct(c *gin.Context) {
//	reply := errdef.New(c)
//	svc := csale.New(c)
//	defer svc.Engine.Close()
//	data, code := svc.OrderLockProduct()
//	reply.Data["list"] = data
//	reply.Response(http.StatusOK, code)
//}
