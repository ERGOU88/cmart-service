package lottery

import (
	"cmart-service/server/backend/controller/clottery"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models"
	"cmart-service/server/models/mlottery"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
)

func SetPrize(c *gin.Context) {
	reply := errdef.New(c)
	param := &mlottery.AddPrizeParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("lottery_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	
	
	svc := clottery.New(c)
	defer svc.Engine.Close()
	
	reply.Response(http.StatusOK, svc.SetPrize(param.Prizes, param.LotteryType))
}

func PrizeList(c *gin.Context) {
	reply := errdef.New(c)
	svc := clottery.New(c)
	defer svc.Engine.Close()
	
	lotteryType := c.Query("lottery_type")
	
	code, list := svc.GetPrizeList(lotteryType)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func LotteryRecord(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	userId := c.Query("user_id")
	status := c.Query("status")
	
	svc := clottery.New(c)
	defer svc.Engine.Close()
	
	list, code, total := svc.GetLotteryRecord(page, size, userId, status)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func UpdateRecord(c *gin.Context) {
	reply := errdef.New(c)
	param := &models.WinningResult{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("lottery_trace: invalid param, param:%+v", param)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	
	svc := clottery.New(c)
	defer svc.Engine.Close()
	
	code := svc.UpdateRecord(param)
	reply.Response(http.StatusOK, code)
}

func LotteryTotalByPrize(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	
	svc := clottery.New(c)
	defer svc.Engine.Close()
	
	list, total, code := svc.GetLotteryTotalByPrize(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func SetLotteryStatus(c *gin.Context) {
	reply := errdef.New(c)
	status := c.Query("status")
	svc := clottery.New(c)
	defer svc.Engine.Close()
	
	code := svc.SetLotteryStatus(status)
	reply.Response(http.StatusOK, code)
}

func GetLotteryStatus(c *gin.Context) {
	reply := errdef.New(c)
	svc := clottery.New(c)
	defer svc.Engine.Close()
	
	code, status := svc.GetLotteryStatus()
	reply.Data["status"] = status
	reply.Response(http.StatusOK, code)
}
