package user

import (
	"cmart-service/server/backend/controller/cuser"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mrank"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

// UserList 获取用户列表
func UserList(c *gin.Context) {
	searchType := c.Query("search_type")
	keyword := c.Query("keyword")
	status := c.Query("status")
	cancelStatus := c.Query("cancel_status")
	orderName := c.Query("order_name")
	orderType := c.Query("order_type")
	itemId := c.Query("item_id")
	channelId := c.Query("channel_id")
	invites := c.Query("invites")
	beginTm := c.Query("begin_tm")
	endTm := c.Query("end_tm")
	count := c.Query("count")
	total := 0
	if count != "" {
		total, _ = strconv.Atoi(count)
	}
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))

	userIds := make([]string, 0)
	if invites != "" {
		if err := util.JsonFast.Unmarshal([]byte(invites), &userIds); err != nil {
			log.Log.Errorf("user_trace: unmarshal invites fail, invites:%+v", invites)
		}
	}
	log.Log.Infof("user_trace: userIds:%+v", userIds)

	var minTm, maxTm int
	if beginTm != "" && endTm != "" {
		timeStamp, err := time.ParseInLocation(consts.FORMAT_DATE, beginTm, time.Local)
		if err != nil {
			log.Log.Errorf("user_trace: invalid begin time, err:%s", err)
		}

		minTm = int(timeStamp.Unix())

		timeStamp, err = time.ParseInLocation(consts.FORMAT_DATE, endTm, time.Local)
		if err != nil {
			log.Log.Errorf("user_trace: invalid end time, err:%s", err)
		}

		maxTm = int(timeStamp.Unix())
	}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	list, _ := svc.GetUserListByKeyWord(searchType, keyword, status, cancelStatus, orderType, orderName, itemId, channelId, minTm, maxTm, page, size, total, userIds)
	reply.Data["list"] = list
	reply.Data["total"] = svc.GetUserTotalCountByKeyWord(searchType, keyword, status, cancelStatus, orderType, orderName, itemId, channelId, minTm, maxTm, total, userIds)
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 封禁用户
func ForbidUser(c *gin.Context) {
	reply := errdef.New(c)
	param := new(muser.ForbidUserParam)
	if err := c.BindJSON(param); err != nil {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	syscode := svc.ForbidUser(param.Id)
	reply.Response(http.StatusOK, syscode)
}

// 解封用户
func UnForbidUser(c *gin.Context) {
	reply := errdef.New(c)
	param := new(muser.UnForbidUserParam)
	if err := c.BindJSON(param); err != nil {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	syscode := svc.UnForbidUser(param.Id)
	reply.Response(http.StatusOK, syscode)
}

// 渠道列表
func ChannelList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	svc := cuser.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetChannelList(page, size)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

// 添加渠道
func AddChannel(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.ChannelInfo{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("user_trace: invalid params, params:%+v, err:%s", params, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddChannel(params))
}

func ModifyWalletStatus(c *gin.Context) {
	reply := errdef.New(c)
	userId := c.Query("user_id")

	svc := cuser.New(c)
	defer svc.Engine.Close()
	code, pUrl := svc.ModifyUserWalletStatus(userId)
	reply.Data["url"] = pUrl
	reply.Response(http.StatusOK, code)
}

func ModifyWalletConfirm(c *gin.Context) {
	reply := errdef.New(c)
	orderId := c.Query("order_id")
	code := c.Query("code")
	userId := c.Query("user_id")

	svc := cuser.New(c)
	defer svc.Engine.Close()

	reply.Response(http.StatusOK, svc.ModifyUserWalletConfirm(userId, orderId, code))
}

func SetRankByInvite(c *gin.Context) {
	reply := errdef.New(c)
	params := &mrank.SetInviteRank{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("user_trace: invalid params, params:%+v, err:%s", params, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	if len(params.MobileNum) != 11 {
		log.Log.Errorf("user_trace: invalid params, params:%+v", params)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	//if params.MobileNum[0:8] != "19999999" {
	//	log.Log.Errorf("user_trace: mobileNum:%s", params.MobileNum)
	//	reply.Response(http.StatusOK, errdef.USER_MOBILE_FAIL)
	//	return
	//}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.SetInviteRank(params.MobileNum, params.InviteNum))
}

func ResetDealPass(c *gin.Context) {
	reply := errdef.New(c)
	param := new(muser.ResetUserDealPassRequest)
	if err := c.BindJSON(param); err != nil {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	if param.Pass == "" {
		param.Pass = "111111"
	}
	svc := cuser.New(c)
	defer svc.Engine.Close()
	syscode := svc.ResetDealPass(param)
	reply.Response(http.StatusOK, syscode)
}

func ResetSMSLimit(c *gin.Context) {
	reply := errdef.New(c)
	param := new(muser.CommonUserIDRequest)
	if err := c.BindJSON(param); err != nil {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	syscode := svc.ResetSMSLimit(param)
	reply.Response(http.StatusOK, syscode)
}
