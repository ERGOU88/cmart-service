package collection

import (
	"cmart-service/server/app/config"
	"cmart-service/server/app/controller/collection"
	"cmart-service/server/global/app/log"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"

	//"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/consts"
	//"cmart-service/server/global/rdskey"
	"cmart-service/server/middleware/jwt"
	//"cmart-service/server/models/mconfigure"
	"cmart-service/server/util"
)

// 系列主题
func CollectionSeries(c *gin.Context) {
	reply := errdef.New(c)
	svc := collection.New(c)
	defer svc.Engine.Close()

	channel, _ := c.Get(consts.CHANNEL)
	channelInt, _ := strconv.Atoi(channel.(string))
	log.Log.Infof("client_trace: channel:%s, version:%+v", channel, c.Request.Header["Version"])
	isReview := 0
	if channelInt == consts.PLT_TYPE_IOS {
		var versions []string
		versions = c.Request.Header["Version"]
		var version string
		if len(versions) > 0 {
			version = versions[0]
		}

		// 如果是苹果审核版本
		if version == config.Global.AppleReviewVer {
			isReview = 1
		}
	}

	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))
	code, list := svc.GetCollectionSeries(page, limit, isReview)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

// banner
func Banners(c *gin.Context) {
	reply := errdef.New(c)
	svc := collection.New(c)
	defer svc.Engine.Close()

	list := svc.GetRecommendBanners()
	reply.Data["list"] = list
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

func SeriesDetail(c *gin.Context) {
	reply := errdef.New(c)

	seriesId := c.PostForm("id")
	if seriesId == "" {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()

	code, detail := svc.GetSeriesDetail(seriesId)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func CollectionDetail(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	if userId == "" {
		userId = c.PostForm("userid")
	}

	itemId := c.PostForm("itemid")
	if itemId == "" {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := collection.New(c)
	defer svc.Engine.Close()

	channel, _ := c.Get(consts.CHANNEL)
	log.Log.Infof("client_trace: channel:%s, version:%+v", channel, c.Request.Header["Version"])
	isReview := false
	if channel == consts.PLT_TYPE_IOS {
		var versions []string
		versions = c.Request.Header["Version"]
		var version string
		if len(versions) > 0 {
			version = versions[0]
		}

		// 如果是苹果审核版本
		if version == config.Global.AppleReviewVer {
			isReview = true
		}
	}

	code, detail := svc.GetCollectionDetailByItemId(userId, itemId, isReview)

	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func UserCollectionList(c *gin.Context) {
	reply := errdef.New(c)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	uid := c.PostForm("uid")

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list, total := svc.UserCollectionList(uid, page, limit)

	reply.Data["total"] = total
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func UserCollectionListV2(c *gin.Context) {
	reply := errdef.New(c)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	uid := c.PostForm("uid")

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list, total := svc.UserCollectionListV2(uid, page, limit)

	reply.Data["total"] = total
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func UserCollectionListByItemId(c *gin.Context) {
	reply := errdef.New(c)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	itemId := c.PostForm("item_id")

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list, costPrice := svc.GetUserCollectionListByItemId(itemId, page, limit)

	reply.Data["list"] = list
	reply.Data["cost_price"] = costPrice
	reply.Response(http.StatusOK, code)
}

func UserCollectionDetail(c *gin.Context) {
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
	svc := collection.New(c)
	defer svc.Engine.Close()
	code, detail := svc.UserCollectionDetail(id, userId, viewType)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

// 预约藏品
func AppointmentCollection(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	method := c.PostForm("method")
	itemId := c.PostForm("itemid")

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.CollectionAppointment(userId, method, itemId)

	reply.Response(http.StatusOK, code)
}

func CheckAppointment(c *gin.Context) {
	reply := errdef.New(c)
	userId := c.PostForm("user_id")
	itemId := c.PostForm("itemid")
	svc := collection.New(c)
	defer svc.Engine.Close()
	code, has := svc.HasAppointment(userId, itemId)
	mp := make(map[string]bool)
	mp["has"] = has
	reply.Data["detail"] = mp
	reply.Response(http.StatusOK, code)
}

func LatestLaunchList(c *gin.Context) {
	reply := errdef.New(c)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	svc := collection.New(c)
	defer svc.Engine.Close()

	channel, _ := c.Get(consts.CHANNEL)
	channelInt, _ := strconv.Atoi(channel.(string))
	log.Log.Infof("collection_trace: channel:%v", channel)
	if channelInt == consts.PLT_TYPE_IOS {
		log.Log.Info("collection_trace: platform is ios")
		var versions []string
		versions = c.Request.Header["Version"]
		var version string
		if len(versions) > 0 {
			version = versions[0]
		}
		// 如果是苹果审核版本
		if version == config.Global.AppleReviewVer {
			reply.Data["list"] = []interface{}{}
			reply.Response(http.StatusOK, errdef.SUCCESS)
			return
		}
		//code, list := svc.GetLatestLaunchListByAppleView(page, limit)
	}

	code, list := svc.GetLatestLaunchList(page, limit)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

// 藏品排行榜
func CollectionRankList(c *gin.Context) {
	reply := errdef.New(c)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))
	svc := collection.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetCollectionRankList(page, limit)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func VerifyTransfer(c *gin.Context) {
	reply := errdef.New(c)
	id := c.PostForm("id")
	if id == "" {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := collection.New(c)
	defer svc.Engine.Close()

	code, can := svc.VerifyTransfer(userId, id)
	mp := make(map[string]bool, 0)
	mp["enable"] = can
	reply.Data["detail"] = mp
	reply.Response(http.StatusOK, code)
}

func TransferRecord(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))
	svc := collection.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetTransferRecordList(userId, page, limit)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func CollectionRecord(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))
	svc := collection.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetCollectionRecordList(userId, page, limit)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func CollectionTransfer(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	id := c.PostForm("oid")
	toHashAddr := c.PostForm("to")

	svc := collection.New(c)
	defer svc.Engine.Close()
	code := svc.CollectionTransfer(userId, id, toHashAddr)
	reply.Response(http.StatusOK, code)
}

// 转赠结算数据
func TransferSettlement(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	castingId := c.PostForm("casting_id")
	toUserHash := c.PostForm("to_user_hash")
	couponIds := c.PostForm("coupon_ids")
	// 0 查询抵扣数据 1 执行抵扣并转赠
	opType := c.PostForm("op_type")

	log.Log.Infof("castingId:%s, toUserHash:%s, opType:%s", castingId, toUserHash, opType)

	svc := collection.New(c)
	defer svc.Engine.Close()
	code, detail := svc.TransferSettlement(castingId, userId, couponIds, opType, toUserHash)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func CollectionList(c *gin.Context) {
	reply := errdef.New(c)
	svc := collection.New(c)
	defer svc.Engine.Close()

	page, limit := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))

	channel, _ := c.Get(consts.CHANNEL)
	channelInt, _ := strconv.Atoi(channel.(string))
	log.Log.Infof("collection_trace: channel:%v", channel)
	if channelInt == consts.PLT_TYPE_IOS {
		log.Log.Info("collection_trace: platform is ios")
		var versions []string
		versions = c.Request.Header["Version"]
		var version string
		if len(versions) > 0 {
			version = versions[0]
		}
		// 如果是苹果审核版本
		if version == config.Global.AppleReviewVer {
			code, list := svc.GetAppleReviewList(page, limit)
			reply.Data["list"] = list
			reply.Response(http.StatusOK, code)
			return
		}
	}

	code, list := svc.CollectionList(page, limit)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func BlockchainQuery(c *gin.Context) {
	reply := errdef.New(c)
	nftHash := c.PostForm("nft_hash")
	if nftHash == "" {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	// todo: 暂时不让查询
	if nftHash != "" {
		mp := make(map[string]interface{}, 0)
		mp["nfts"] = []interface{}{}
		reply.Data["query_type"] = 1
		reply.Data["detail"] = mp
		reply.Response(http.StatusOK, errdef.SUCCESS)
		return
	}

	if nftHash == config.Global.BlockChainDevUserHash || nftHash == "0x6C33EF2e1F2070ff4B921914D41c154deD9a05Ae" ||
		nftHash == "0x94445057c6a103841Dd81265a7de76c6A593309c" || nftHash == "0x06247aDBA773B979b47176FF5A891ec95142EA70" {
		reply.Data["query_type"] = 1
		mp := make(map[string]interface{}, 0)
		mp["nfts"] = []interface{}{}
		reply.Data["detail"] = mp
		reply.Response(http.StatusOK, errdef.SUCCESS)
		return
	}

	//txHash := c.PostForm("tx_hash")
	//if txHash == "" {
	//	reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
	//	return
	//}
	//
	page := c.PostForm("page")
	size, _ := strconv.Atoi(c.PostForm("size"))
	svc := collection.New(c)
	defer svc.Engine.Close()

	code, detail, info, queryType := svc.BlockchainQuery(nftHash, page, size)
	reply.Data["detail"] = detail
	if info != nil {
		reply.Data["info"] = info
	}

	reply.Data["query_type"] = queryType
	if detail == nil {
		mp := make(map[string]interface{}, 0)
		mp["nfts"] = []interface{}{}
		reply.Data["detail"] = mp
		reply.Response(http.StatusOK, errdef.SUCCESS)
		return
	}

	reply.Response(http.StatusOK, code)
}
