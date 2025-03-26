package coupon

import (
	"cmart-service/server/backend/controller/coupon"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
)

func AddTransferCoupon(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcoupon.AddCouponBatchParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("coupon_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := coupon.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddTransferCoupon(param))
}

func AddElectronicCoupon(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcoupon.AddCouponBatchParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("coupon_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := coupon.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddElectronicCoupon(param))
}

func AddLotteryCoupon(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcoupon.AddCouponBatchParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("coupon_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := coupon.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddTransferCoupon(param))
}

func AddBulkCoupon(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcoupon.AddCouponBatchParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("coupon_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := coupon.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddTransferCoupon(param))
}

func AddDrawCoupon(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcoupon.AddCouponBatchParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("coupon_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := coupon.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddTransferCoupon(param))
}

func CouponBatchList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	//0 生成中 1 生效 2强制失效
	status := c.Query("status")
	couponType := c.Query("coupon_type")

	svc := coupon.New(c)
	defer svc.Engine.Close()
	list, code := svc.GetCouponBatchList(page, size, couponType, status)
	reply.Data["total"] = svc.GetCouponBatchTotal(couponType, status)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func CouponList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))

	svc := coupon.New(c)
	defer svc.Engine.Close()
	couponType := c.Query("coupon_type")
	batchId := c.Query("batch_id")
	// 默认查询所有 0 查询已送出的卡券 1 查询剩余未送出的卡券
	queryType := c.DefaultQuery("query_type", "")
	list, code := svc.GetCouponList(page, size, couponType, batchId, queryType)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetCouponTotal(batchId, queryType, "", "", couponType)
	reply.Response(http.StatusOK, code)
}

func AirDropCoupon(c *gin.Context) {
	reply := errdef.New(c)
	params := &mcoupon.AirDropCouponReq{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("coupon_trace: invalid params, params:%+v, err:%s", params, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := coupon.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AirDropCoupon(params))
}

func SetBatchStatus(c *gin.Context) {
	reply := errdef.New(c)
	params := &mcoupon.SetStatusReq{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("coupon_trace: invalid params, params:%+v, err:%s", params, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := coupon.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.SetBatchStatus(params))
}

func ListAirDrop(c *gin.Context) {
	reply := errdef.New(c)
	params := &mcoupon.AirDropReq{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("coupon_trace: invalid params, params:%+v, err:%s", params, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := coupon.New(c)
	defer svc.Engine.Close()

	reply.Response(http.StatusOK, svc.AirDrop(params))
}
