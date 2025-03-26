package notify

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/app/controller/cnotify"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/util"
)

// 未读数量
func UnreadNum(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := cnotify.New(c)
	defer svc.Engine.Close()

	info := svc.GetUnreadNum(userId)
	reply.Data["detail"] = info
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 系统通知
func SystemNotify(c *gin.Context) {
	reply := errdef.New(c)
	userId := c.PostForm("user_id")
	page, size := util.PageInfo(c.PostForm("page"), c.PostForm("limit"))
	svc := cnotify.New(c)
	defer svc.Engine.Close()

	list := svc.GetSystemNotify(userId, page, size)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 系统消息详情
func SystemMessageDetail(c *gin.Context) {
	reply := errdef.New(c)
	systemId := c.Query("system_id")
	svc := cnotify.New(c)
	defer svc.Engine.Close()

	msg := svc.GetSystemMsgById(systemId)
	reply.Data["detail"] = msg
	reply.Response(http.StatusOK, errdef.SUCCESS)
}
