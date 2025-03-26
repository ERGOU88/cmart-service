package blindbox

import (
	"cmart-service/server/app/controller/cblindbox"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models/mblindbox"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"strings"
)

func BlindBoxList(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()

	size := c.PostForm("size")
	cursor := c.PostForm("cursor")
	seriesId := c.PostForm("seriesId")
	sortActCount := c.PostForm("sortActCount") //  通过流通量排序
	sortSalePrice := c.PostForm("sortSalePrice")
	sortSaleTime := c.PostForm("sortSaleTime")

	sizeInt, _ := strconv.Atoi(size)
	seriesIdInt, _ := strconv.Atoi(seriesId)

	req := &mblindbox.SaleListReq{
		Size:          sizeInt,
		Cursor:        cursor,
		SeriesId:      seriesIdInt,
		SortActCount:  sortActCount,
		SortSalePrice: sortSalePrice,
		SortSaleTime:  sortSaleTime,
	}

	//log.Log.Infof("param ????????sortSaleCount:%s",sortSaleCount)
	code, detail := svc.SaleList(req)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func BlindBoxDetailInfo(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()

	blindId := c.PostForm("blindId")

	req := &mblindbox.SaleDetailInfoReq{
		BlindId: blindId,
	}
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	if userId == "" {
		userId = c.PostForm("userid")
	}
	// todo 查盲盒基础信息
	_, detail := svc.GetBlindBoxSimpleInfoByBlindId(blindId)
	reply.Data["blindbox_detail"] = detail
	code, saleDetail := svc.SaleDetailInfo(req, userId)
	reply.Data["sale_detail"] = saleDetail

	reply.Response(http.StatusOK, code)
}

func BlindBoxDetailList(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()

	BlindId := c.PostForm("blindId")
	size := c.PostForm("size")
	page := c.PostForm("page")
	sortSalePrice := c.PostForm("sortSalePrice")
	sortOrderNum := c.PostForm("sortOrderNum")
	sizeInt, _ := strconv.Atoi(size)
	pageInt, _ := strconv.Atoi(page)
	req := &mblindbox.SaleDetailListReq{
		BlindId:       BlindId,
		Size:          sizeInt,
		Page:          pageInt,
		SortSalePrice: sortSalePrice,
		SortOrderNum:  sortOrderNum,
	}

	code, detail := svc.SaleDetailList(req)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func BlindBoxSalePub(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	BlindId := c.PostForm("blindId")
	oid := c.PostForm("oid")
	dealPass := c.PostForm("dealPass")
	walletIds := c.PostForm("walletIds")
	salePrice := c.PostForm("salePrice")
	if BlindId == "" || dealPass == "" || salePrice == "" {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	walletIdsArr := make([]int, 0)
	for _, walletId := range strings.Split(walletIds, ",") {
		walletIdInt, _ := strconv.Atoi(walletId)
		walletIdsArr = append(walletIdsArr, walletIdInt)
	}
	salePriceInt, _ := strconv.ParseInt(salePrice, 10, 64)
	req := &mblindbox.UserSalePubReq{
		UserId:    userId,
		BlindId:   BlindId,
		SalePrice: salePriceInt,
		WalletIds: walletIdsArr,
		Oid:       oid,
		DealPass:  dealPass,
	}

	code, detail := svc.UserSalePub(req)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func BlindBoxSaleUnPub(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	id := c.PostForm("id")
	idInt, _ := strconv.ParseInt(id, 10, 64)
	if idInt == 0 {
		log.Log.Errorf("UserSaleUnPub id is zero")
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	code := svc.UserSaleUnPub(userId, idInt)
	reply.Response(http.StatusOK, code)
}

func BlindBoxSelfOrderList(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	if userId == "" {
		userId = c.PostForm("userid")
	}
	size := c.PostForm("size")
	page := c.PostForm("page")
	saleStat := c.PostForm("saleStat")

	sizeInt, _ := strconv.Atoi(size)
	pageInt, _ := strconv.Atoi(page)
	saleStatInt, _ := strconv.Atoi(saleStat)
	req := &mblindbox.SaleSelfOrderListRequest{
		Page:     pageInt,
		Size:     sizeInt,
		UserId:   userId,
		SaleStat: saleStatInt,
	}
	code, response := svc.SelfSaleOrderList(req)
	reply.Data["list"] = response.List

	reply.Response(http.StatusOK, code)
}

func UserBlindBoxList(c *gin.Context) {
	reply := errdef.New(c)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	uid := c.PostForm("uid")

	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, list, total := svc.UserBlindBoxList(uid, page, limit)

	reply.Data["total"] = total
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func UserBlindBoxListByBlindId(c *gin.Context) {
	reply := errdef.New(c)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	blindId := c.PostForm("blind_id")

	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, list, costPrice := svc.GetBlindBoxListByBlindId(blindId, page, limit)

	reply.Data["list"] = list
	reply.Data["cost_price"] = costPrice
	reply.Response(http.StatusOK, code)
}

func UserBlindBoxDetail(c *gin.Context) {
	reply := errdef.New(c)
	// 铸造表id
	id := c.PostForm("oid")
	userId := c.PostForm("user_id")
	viewType := c.DefaultPostForm("view_type", "0")
	if id == "" {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	//token := c.PostForm("token")
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, detail := svc.UserBlindBoxDetail(id, userId, viewType)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func UserOpenBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()

	opType := c.PostForm("op_type")
	oid := c.PostForm("oid")
	code, result := svc.UserOpenBoxByMinGuarantee(userId, oid, opType)
	//code, result, remain := svc.UserLotteryByMinGuarantee(userId, opType, lotteryType)
	reply.Data["list"] = result
	reply.Response(http.StatusOK, code)
}

func UserOpenBlindBoxRecord(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	result, code, total := svc.GetOpenBlindBoxRecord(userId, "", page, limit)
	reply.Data["total"] = total
	reply.Data["list"] = result
	reply.Response(http.StatusOK, code)
}

func OpenBlindBoxByAll(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))
	blindId := c.PostForm("blind_id")
	if blindId == "" {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	userId := "all"

	result, code, total := svc.GetOpenBlindBoxRecord(userId, blindId, page, limit)
	reply.Data["total"] = total
	reply.Data["list"] = result
	reply.Response(http.StatusOK, code)
}

func BlindBoxSaleList(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))
	//userId := jwt.GetUserInfo(c, consts.USER_ID)

	code, list := svc.GetBlindBoxSaleList(page, limit)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func BlindBoxSaleDetail(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()

	blindId := c.PostForm("blind_id")
	userId := c.PostForm("user_id")

	code, detail := svc.GetBlindBoxSaleDetail(userId, blindId)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

// 预约藏品
func AppointmentBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	method := c.PostForm("method")
	blindId := c.PostForm("blind_id")

	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code := svc.BlindBoxAppointment(userId, method, blindId)
	reply.Response(http.StatusOK, code)
}
