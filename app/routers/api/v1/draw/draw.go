package draw

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/app/controller/cdraw"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
)

// 发起助力
func InitiateAssistance(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	// 藏品id
	itemId := c.PostForm("item_id")
	// 活动id
	activityId := c.PostForm("activity_id")
	svc := cdraw.New(c)
	defer svc.Engine.Close()

	code, assistanceUrl := svc.InitAssistance(userId, itemId, activityId)
	reply.Data["assistance_url"] = assistanceUrl
	reply.Response(http.StatusOK, code)
	return
}

func FriendAssistance(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	params := c.Param("param")

	svc := cdraw.New(c)
	defer svc.Engine.Close()

	reply.Response(http.StatusOK, svc.FriendAssistance(userId, params))
	return
}

func AssistanceDetail(c *gin.Context) {
	reply := errdef.New(c)
	//params := c.Query("id")
	params := c.Param("param")

	svc := cdraw.New(c)
	defer svc.Engine.Close()
	code, detail := svc.GetAssistanceDetail(params)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
	return
}

func DrawLotteryProcess(c *gin.Context) {
	reply := errdef.New(c)
	activityId := c.Query("activity_id")
	itemId := c.Query("item_id")
	svc := cdraw.New(c)

	svc.GetDrawResult(activityId, itemId)
	reply.Response(http.StatusOK, errdef.SUCCESS)
}
