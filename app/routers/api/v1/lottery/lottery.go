package lottery

import (
	"cmart-service/server/app/controller/clottery"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
)

func LotteryProcess(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := clottery.New(c)
	defer svc.Engine.Close()

	opType := c.PostForm("op_type")
	lotteryType := c.PostForm("lottery_type")
	if lotteryType != "0" && lotteryType != "1" {
		log.Log.Errorf("lottery_trace: invalid lottery type, lotteryType:%s", lotteryType)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	code, result, remain := svc.UserLottery(userId, opType, lotteryType)
	//code, result, remain := svc.UserLotteryByMinGuarantee(userId, opType, lotteryType)
	reply.Data["list"] = result
	reply.Data["remain"] = remain
	reply.Response(http.StatusOK, code)
}

func LotteryRemainTimes(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := clottery.New(c)
	defer svc.Engine.Close()

	lotteryType := c.PostForm("lottery_type")

	remain := svc.GetUserLotteryRemainTimes(userId, lotteryType)
	reply.Data["remain"] = remain
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

func LotteryUserRecord(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	page, size := util.PageInfo(c.PostForm("page"), c.PostForm("size"))

	svc := clottery.New(c)
	defer svc.Engine.Close()

	list, code, total := svc.GetLotteryRecord(userId, page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)

}
