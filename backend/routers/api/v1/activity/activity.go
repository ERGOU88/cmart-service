package activity

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/backend/controller/cactivity"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/util"
)

// 活动列表
func ActivityList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	svc := cactivity.New(c)
	defer svc.Engine.Close()

	code, list, total := svc.GetActivityList(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
	return
}

// 活动中签用户列表
func ActivityWinLotteryUsers(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	activityId := c.Query("activity_id")
	svc := cactivity.New(c)
	defer svc.Engine.Close()

	code, list, total := svc.GetLuckyUserByActivityId(activityId, page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
	return

}
