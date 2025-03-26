package sale

import (
	"cmart-service/server/app/controller/collection"
	"cmart-service/server/app/controller/csale"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models/msale"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"strings"
)

type WalletConf struct {
	WalletId   int    `json:"wallet_id"`
	WalletName string `json:"wallet_name"`
}

var walletConf = []WalletConf{
	{WalletId: 2, WalletName: "易宝"},
}

func SaleList(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
	defer svc.Engine.Close()

	size := c.PostForm("size")
	cursor := c.PostForm("cursor")
	seriesId := c.PostForm("seriesId")
	sortActCount := c.PostForm("sortActCount") //  通过流通量排序
	sortSalePrice := c.PostForm("sortSalePrice")
	sortSaleTime := c.PostForm("sortSaleTime")
	partition := c.PostForm("partition")

	//userId := jwt.GetUserInfo(c, consts.USER_ID)

	sizeInt, _ := strconv.Atoi(size)
	seriesIdInt, _ := strconv.Atoi(seriesId)
	partitionInt, _ := strconv.Atoi(partition)

	req := &msale.SaleListReq{
		Size:          sizeInt,
		Cursor:        cursor,
		SeriesId:      seriesIdInt,
		SortActCount:  sortActCount,
		SortSalePrice: sortSalePrice,
		SortSaleTime:  sortSaleTime,
		Partition:     partitionInt,
	}

	//log.Log.Infof("param ????????sortSaleCount:%s",sortSaleCount)
	code, detail := svc.SaleList(req)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func SaleDetailInfo(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
	collectionSvc := collection.New(c)
	defer svc.Engine.Close()
	defer collectionSvc.Engine.Close()

	itemId := c.PostForm("itemId")

	req := &msale.SaleDetailInfoReq{
		ItemId: itemId,
	}
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	if userId == "" {
		userId = c.PostForm("userid")
	}
	_, detail := collectionSvc.GetCollectionSimpleInfoByItemId(itemId)
	reply.Data["collection_detail"] = detail
	code, saleDetail := svc.SaleDetailInfo(req, userId, detail.CollectionType)
	reply.Data["sale_detail"] = saleDetail

	reply.Response(http.StatusOK, code)
}

func SaleDetailList(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
	defer svc.Engine.Close()

	itemId := c.PostForm("itemId")
	size := c.PostForm("size")
	page := c.PostForm("page")
	sortSalePrice := c.PostForm("sortSalePrice")
	sortOrderNum := c.PostForm("sortOrderNum")
	sizeInt, _ := strconv.Atoi(size)
	pageInt, _ := strconv.Atoi(page)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	req := &msale.SaleDetailListReq{
		ItemId:        itemId,
		Size:          sizeInt,
		Page:          pageInt,
		SortSalePrice: sortSalePrice,
		SortOrderNum:  sortOrderNum,
	}

	code, detail := svc.SaleDetailList(req)
	reply.Data["detail"] = detail

	reply.Data["coupon_detail"] = svc.GetBulkPurchaseCoupon(userId)
	reply.Data["wallet_conf"] = walletConf
	reply.Response(http.StatusOK, code)
}

func UserSalePub(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
	defer svc.Engine.Close()

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	itemId := c.PostForm("itemId")
	oid := c.PostForm("oid")
	dealPass := c.PostForm("dealPass")
	walletIds := c.PostForm("walletIds")
	salePrice := c.PostForm("salePrice")
	if itemId == "" || dealPass == "" || salePrice == "" {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	walletIdsArr := make([]int, 0)
	for _, walletId := range strings.Split(walletIds, ",") {
		walletIdInt, _ := strconv.Atoi(walletId)
		walletIdsArr = append(walletIdsArr, walletIdInt)
	}
	salePriceInt, _ := strconv.ParseInt(salePrice, 10, 64)
	req := &msale.UserSalePubReq{
		UserId:    userId,
		ItemId:    itemId,
		SalePrice: salePriceInt,
		WalletIds: walletIdsArr,
		Oid:       oid,
		DealPass:  dealPass,
	}

	code, detail := svc.UserSalePub(req)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func UserSaleUnPub(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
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

func SaleSelfOrderList(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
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
	req := &msale.SaleSelfOrderListRequest{
		Page:     pageInt,
		Size:     sizeInt,
		UserId:   userId,
		SaleStat: saleStatInt,
	}
	code, response := svc.SelfSaleOrderList(req)
	reply.Data["list"] = response.List

	reply.Response(http.StatusOK, code)
}

// Partitions 分区列表
func Partitions(c *gin.Context) {
	reply := errdef.New(c)
	svc := csale.New(c)
	defer svc.Engine.Close()
	response, code := svc.PartitionList()
	reply.Data["list"] = response

	reply.Response(http.StatusOK, code)
}
