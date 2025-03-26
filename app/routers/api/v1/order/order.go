package order

import (
	"cmart-service/server/app/controller/corder"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models/morder"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func PlaceOrder(c *gin.Context) {
	reply := errdef.New(c)
	itemId := c.PostForm("itemId")
	if itemId == "" {
		log.Log.Errorf("itemId:%s", itemId)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	productType := c.PostForm("productType")
	productTypeInt, _ := strconv.Atoi(productType)

	IsAutoLock := c.PostForm("isAutoLock")
	IsAutoLockInt, _ := strconv.Atoi(IsAutoLock)

	saleId := c.PostForm("saleId")
	if saleId == "" {
		//log.Log.Errorf("saleId:%s", saleId)
		//reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		//return
	}

	walletId := c.PostForm("walletId")
	wid := 0
	var err error
	if walletId != "" {
		wid, err = strconv.Atoi(walletId)
		if err != nil {
			log.Log.Errorf("placeOrder_trace: invalid walletId:%s", walletId)
			reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
			return
		}

	}

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	channel, _ := c.Get(consts.CHANNEL)
	channelInt, _ := strconv.Atoi(channel.(string))
	param := &morder.PlaceOrderReq{
		UserId:      userId,
		Channel:     channelInt,
		ItemId:      itemId,
		ClientIp:    c.ClientIP(),
		ProductType: productTypeInt,
		SaleId:      saleId,
		IsAutoLock:  IsAutoLockInt,
		WalletId:    wid,
	}
	var code int
	var resp *morder.OrderResp
	svc := corder.New(c)
	defer svc.Engine.Close()
	switch param.ProductType {
	case 1:
		//寄售
		code, resp = svc.SalePlaceOrder(param)
	case 0:
		//一级市场商品
		code, resp = svc.PlaceOrder(param)
	}

	reply.Data["detail"] = resp
	reply.Response(http.StatusOK, code)

}

func OrderCancel(c *gin.Context) {
	reply := errdef.New(c)
	orderId := c.PostForm("orderId")
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	param := &morder.ChangeOrderReq{
		OrderId: orderId,
		UserId:  userId,
	}

	svc := corder.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.OrderCancel(param))
}

func OrderList(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	reqType := c.PostForm("reqType")
	orderType := c.DefaultPostForm("orderType", "0")
	page, size := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	svc := corder.New(c)
	defer svc.Engine.Close()
	code, list := svc.OrderList(userId, reqType, orderType, page, size)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

// 订单详情
func OrderDetail(c *gin.Context) {
	reply := errdef.New(c)
	orderId := c.PostForm("orderId")
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	svc := corder.New(c)
	defer svc.Engine.Close()
	code, detail := svc.OrderDetail(userId, orderId)

	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func PlaceBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	blindId := c.PostForm("blindId")
	if blindId == "" {
		log.Log.Errorf("blindId:%s", blindId)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	productType := c.PostForm("productType")
	productTypeInt, _ := strconv.Atoi(productType)

	IsAutoLock := c.PostForm("isAutoLock")
	IsAutoLockInt, _ := strconv.Atoi(IsAutoLock)

	saleId := c.PostForm("saleId")
	if saleId == "" {
		//log.Log.Errorf("saleId:%s", saleId)
		//reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		//return
	}

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	channel, _ := c.Get(consts.CHANNEL)
	channelInt, _ := strconv.Atoi(channel.(string))
	param := &morder.PlaceBlindBoxReq{
		UserId:      userId,
		Channel:     channelInt,
		BlindId:     blindId,
		ClientIp:    c.ClientIP(),
		ProductType: productTypeInt,
		SaleId:      saleId,
		IsAutoLock:  IsAutoLockInt,
	}
	var code int
	var resp *morder.OrderResp
	svc := corder.New(c)
	defer svc.Engine.Close()
	switch param.ProductType {
	case 1:
		//寄售
		code, resp = svc.SalePlaceBlindBoxOrder(param)
	case 0:
		//一级市场商品
		//reply.Response(http.StatusOK, errdef.ERROR)
		//return
		code, resp = svc.PlaceOrderByBlindBox(param)
	}

	reply.Data["detail"] = resp
	reply.Response(http.StatusOK, code)

}

// 二级市场批量购
func BulkPurchase(c *gin.Context) {
	reply := errdef.New(c)
	itemId := c.PostForm("itemId")
	if itemId == "" {
		log.Log.Errorf("itemId:%s", itemId)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	productType := c.DefaultPostForm("productType", "1")
	productTypeInt, _ := strconv.Atoi(productType)

	minPrice := c.PostForm("minPrice")
	maxPrice := c.PostForm("maxPrice")

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	minInt, err := strconv.Atoi(minPrice)
	if err != nil {
		log.Log.Errorf("bulk_trace: invalid price, min:%d, max:%d, userId:%s", minInt, userId)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	maxInt, err := strconv.Atoi(maxPrice)
	if err != nil {
		log.Log.Errorf("bulk_trace: invalid price, min:%d, max:%d, userId:%s", minInt, maxInt, userId)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	if minInt > maxInt {
		log.Log.Errorf("bulk_trace: invalid price, min:%d, max:%d, userId:%s", minInt, maxInt, userId)
		reply.Response(http.StatusOK, errdef.SALE_INVALID_PRICE_RANGE)
		return
	}

	walletId := c.DefaultPostForm("walletId", "2")
	if walletId == "" {
		log.Log.Errorf("bulk_trace: invalid walletId, walletId:%s, userId:%s", walletId, userId)
		reply.Response(http.StatusOK, errdef.SALE_INVALID_PRICE_RANGE)
		return
	}

	wid, err := strconv.Atoi(walletId)
	if err != nil {
		log.Log.Errorf("bulk_trace: invalid walletId:%s", walletId)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	//
	//walletId = fmt.Sprintf("[%d]", wid)

	count := c.PostForm("count")
	countInt, _ := strconv.Atoi(count)
	if countInt < 2 || countInt > 100 {
		log.Log.Errorf("bulk_trace: invalid count, itemId:%s, count:%d", itemId, countInt)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	channel, _ := c.Get(consts.CHANNEL)
	channelInt, _ := strconv.Atoi(channel.(string))
	param := &morder.PlaceOrderReq{
		UserId:      userId,
		Channel:     channelInt,
		ItemId:      itemId,
		ClientIp:    c.ClientIP(),
		ProductType: productTypeInt,
		Count:       countInt,
		WalletId:    wid,
		MinPrice:    minInt,
		MaxPrice:    maxInt,
	}

	svc := corder.New(c)
	defer svc.Engine.Close()
	switch param.ProductType {
	case 1:
		//寄售
		code, orderId, hasPreOrder := svc.SaleBulkPurchase(param)
		if code == errdef.SUCCESS {
			mp := make(map[string]interface{}, 0)
			mp["order_id"] = orderId
			mp["user_id"] = param.UserId
			mp["has_pre_order"] = hasPreOrder
			reply.Data["detail"] = mp
			reply.Response(http.StatusOK, code)
			return
		}

		reply.Response(http.StatusOK, code)
		return
	}

	reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
}
