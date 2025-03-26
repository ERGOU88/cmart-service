package coupon

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/app/controller/coupon"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/util"
)

func UserCouponList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.PostForm("page"), c.PostForm("size"))
	couponType := c.DefaultPostForm("coupon_type", "0")
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	svc := coupon.New(c)
	defer svc.Engine.Close()

	list, code := svc.GetUserCouponList(page, size, userId, couponType)
	reply.Data["list"] = list

	reply.Response(http.StatusOK, code)
}
