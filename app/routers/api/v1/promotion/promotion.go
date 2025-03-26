package promotion

import (
	"cmart-service/server/app/controller/cpromotion"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"cmart-service/server/global/app/errdef"
	"net/http"
)

func UserProfit(c *gin.Context) {
	reply := errdef.New(c)
	svc := cpromotion.New(c)
	defer svc.Engine.Close()
	
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	code, detail := svc.GetPromotionInfo(userId)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func UserInvite(c *gin.Context) {
	reply := errdef.New(c)
	svc := cpromotion.New(c)
	defer svc.Engine.Close()
	
	page, size := util.PageInfo(c.PostForm("page"),c.PostForm("size"))
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	code, list := svc.GetUserInviteList(userId, page, size)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}
