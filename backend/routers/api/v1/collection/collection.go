package collection

import (
	"cmart-service/server/backend/controller/collection"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"encoding/base64"
	"github.com/gin-gonic/gin"
	"net/http"
	//"cmart-service/server/util"
)

func AddCollection(c *gin.Context) {
	reply := errdef.New(c)
	params := &mcollection.NftCollectionParams{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.AddCollection(params)

	reply.Response(http.StatusOK, code)
}

func UpdateCollection(c *gin.Context) {
	reply := errdef.New(c)
	params := &mcollection.NftCollectionParams{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft collection fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.UpdateCollection(params)

	reply.Response(http.StatusOK, code)
}

func EditCollectionStatus(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcollection.EditCollectionStatus{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: edit nft collection status fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.EditCollectionStatus(param)

	reply.Response(http.StatusOK, code)
}

func CollectionList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	collectionName := c.Query("collection_name")
	creatorName := c.Query("creator_name")
	hasCast := c.Query("has_cast")
	tagName := c.Query("tag_name")
	orderName := c.Query("order_name")
	orderType := c.Query("order_type")
	status := c.Query("status")
	collectionType := c.Query("collection_type")

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list := svc.CollectionList(page, size, creatorName, collectionName, hasCast, tagName, orderName, orderType, status, collectionType)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetCollectionTotal(creatorName, collectionName, hasCast, tagName)
	reply.Response(http.StatusOK, code)
}

func CollectionDetail(c *gin.Context) {
	reply := errdef.New(c)
	itemId := c.Query("item_id")

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, detail := svc.GetCollectionDetail(itemId)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func CastingCollection(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcollection.CastingParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: casting param fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.CastingCollection(param.ItemId))
}

func AddSeries(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.NftCollectionSeries{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add series fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddSeries(params))
}

func UpdateSeries(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.NftCollectionSeries{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add series fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.UpdateSeries(params))
}

func SeriesList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	seriesName := c.Query("series_name")
	creatorName := c.Query("creator_name")
	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetSeriesList(page, size, seriesName, creatorName)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetSeriesTotal(seriesName, creatorName)
	reply.Response(http.StatusOK, code)
}

func AddTag(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.NftCollectionTag{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft tag fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.AddTag(params)

	reply.Response(http.StatusOK, code)
}

func TagList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetTagList(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetTagTotal()
	reply.Response(http.StatusOK, code)
}

func AddCreator(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.NftCreator{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft creator fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.AddCreator(params)
	reply.Response(http.StatusOK, code)
}

func UpdateCreator(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.NftCreator{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: add nft creator fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.UpdateCreator(params)
	reply.Response(http.StatusOK, code)
}

func CreatorList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetCreatorList(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetCreatorTotal()
	reply.Response(http.StatusOK, code)
}

func CollectionTransfer(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcollection.CollectionTransfer{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, res := svc.SystemTransferCollection(param.ItemId, param.ToMobileNum)
	reply.Data["list"] = res
	reply.Response(http.StatusOK, code)
}

func CancelCast(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcollection.CancelCast{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.CancelCast(param)
	reply.Response(http.StatusOK, code)
}

func CastingResult(c *gin.Context) {
	reply := errdef.New(c)
	itemId := c.Query("item_id")
	if itemId == "" {
		log.Log.Errorf("collection_trace: invalid param, itemId: %s", itemId)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, isOk := svc.GetCastingResult(itemId)

	reply.Data["is_ok"] = isOk
	reply.Response(http.StatusOK, code)
}

func SetSoldOut(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcollection.SetSoldOut{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.SetSoldOut(param)
	reply.Response(http.StatusOK, code)
}

// 藏品空投
func CollectionParadrop(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcollection.CollectionTransfer{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, res := svc.SystemParaDropCollection(param.ItemId, param.ToMobileNum)
	reply.Data["list"] = res
	reply.Response(http.StatusOK, code)
}

// UpdateSort 修改藏品权重
func UpdateSort(c *gin.Context) {
	reply := errdef.New(c)

	params := &mcollection.UpdateSortParam{}

	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.UpdateCollectionSort(params)

	reply.Response(http.StatusOK, code)
}

// OwnerCollectionList 用户名下藏品数量明细
func OwnerCollectionList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	ownerId := c.Query("owner_id")

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetCollectionListByOwnerid(page, size, ownerId)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetCollectionTotalByOwnerId(ownerId)
	reply.Response(http.StatusOK, code)
}

func SoldOutCollectionList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	itemId := c.Query("item_id")
	searchType := c.Query("search_type")
	//keyword := c.Query("keyword")
	keyword, _ := base64.StdEncoding.DecodeString(c.Query("keyword"))
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetSoldOutCollectionByItemId(page, size, itemId, searchType, string(keyword), startTime, endTime)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetSoldOutCollectionTotalByItemId(itemId, searchType, string(keyword), startTime, endTime)
	reply.Response(http.StatusOK, code)
}

// AirdropCollection 批量空投藏品
func AirdropCollection(c *gin.Context) {
	reply := errdef.New(c)
	param := &muser.AirdropCollectionParams{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	sysId := jwt.GetUserInfo(c, consts.IDENTIFY)
	userName := jwt.GetUserInfo(c, consts.USER_NAME)
	roleName := jwt.GetUserInfo(c, consts.ROLE_NAME)
	code := svc.AirdropCollection(param.ItemId, param.ToItemId, sysId, userName, roleName, param.Count)
	reply.Response(http.StatusOK, code)
}

func AirdropUserCollection(c *gin.Context) {
	reply := errdef.New(c)
	param := &muser.AirdropUserCollectionParams{}

	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, res := svc.AirdropUserCollection(param.UserId, param.ToItemId)
	reply.Data["list"] = res
	reply.Response(http.StatusOK, code)
}

func SetSpecial(c *gin.Context) {
	reply := errdef.New(c)
	params := &mcollection.SetSpecialParams{}

	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", params, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.SetSpecial(params.ItemId, params.IsSpecial)
	reply.Response(http.StatusOK, code)
}

func SingleAirdropCollection(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcollection.SingleAirdropCollectionParams{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	sysId := jwt.GetUserInfo(c, consts.IDENTIFY)
	userName := jwt.GetUserInfo(c, consts.USER_NAME)
	roleName := jwt.GetUserInfo(c, consts.ROLE_NAME)
	code := svc.SingleAirdropCollection(param.ItemId, param.ToItemId, sysId, userName, roleName)
	reply.Response(http.StatusOK, code)
}

func AirdropNewCollection(c *gin.Context) {
	reply := errdef.New(c)
	param := &mcollection.AirdropNewCollectionParams{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	sysId := jwt.GetUserInfo(c, consts.IDENTIFY)
	userName := jwt.GetUserInfo(c, consts.USER_NAME)
	roleName := jwt.GetUserInfo(c, consts.ROLE_NAME)
	code := svc.AirdropNewCollection(param.OpertionUniqueId, param.ToItemId, sysId, userName, roleName)
	reply.Response(http.StatusOK, code)
}

func SummaryRecordList(c *gin.Context) {
	reply := errdef.New(c)
	svc := collection.New(c)
	defer svc.Engine.Close()
	opertionUniqueId := c.Query("opertion_unique_id")

	code, list := svc.GetFailSummaryRecordByOpId(opertionUniqueId)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func AirdropCollectionList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	svc := collection.New(c)
	defer svc.Engine.Close()
	searchType := c.Query("search_type")
	keyword, _ := base64.StdEncoding.DecodeString(c.Query("keyword"))
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	itemId := c.Query("item_id")
	// 2 后台赠送 3 后台空投
	recordType := c.DefaultQuery("record_type", "3")

	code, list := svc.GetTransferCollectionList(page, size, recordType, itemId, searchType, string(keyword), startTime, endTime)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetTransferCollectionListTotal(recordType, itemId, searchType, string(keyword), startTime, endTime)
	reply.Response(http.StatusOK, code)
}

// 组合空投
func AirdropCombined(c *gin.Context) {
	reply := errdef.New(c)
	params := &mcollection.CombinedAirDrop{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v", params)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AirdropCombined(params.Ids, params.ToItemId))
}

func TransferCollectionList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	searchType := c.Query("search_type")
	keyword, _ := base64.StdEncoding.DecodeString(c.Query("keyword"))
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	itemId := c.Query("item_id")
	// 2 后台赠送
	recordType := c.DefaultQuery("record_type", "2")

	svc := collection.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetTransferCollectionList(page, size, recordType, itemId, searchType, string(keyword), startTime, endTime)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetTransferCollectionListTotal(recordType, itemId, searchType, string(keyword), startTime, endTime)
	reply.Response(http.StatusOK, code)
}

func BlockchainQuery(c *gin.Context) {
	reply := errdef.New(c)
	nftHash := c.PostForm("nft_hash")
	if nftHash == "" {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	//txHash := c.PostForm("tx_hash")
	//if txHash == "" {
	//	reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
	//	return
	//}

	page, size := util.PageInfo(c.PostForm("page"), c.PostForm("size"))
	svc := collection.New(c)
	defer svc.Engine.Close()

	code, detail := svc.BlockchainQuery(nftHash, page, size)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func DestructionCollection(c *gin.Context) {
	reply := errdef.New(c)
	params := &mcollection.DestructionCollectionParams{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v", params)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()
	//sysId := jwt.GetUserInfo(c, consts.IDENTIFY)
	//userName := jwt.GetUserInfo(c, consts.USER_NAME)
	//roleName := jwt.GetUserInfo(c, consts.ROLE_NAME)
	code := svc.DestructionCollection(params.ItemId)
	reply.Response(http.StatusOK, code)
}
