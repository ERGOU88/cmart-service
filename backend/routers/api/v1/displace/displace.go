package displace

import (
	"cmart-service/server/backend/controller/cdisplace"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	md "cmart-service/server/models/mdisplace"
	"cmart-service/server/models/msynthesis"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"net/http"
)

func AddActivity(c *gin.Context) {
	reply := errdef.New(c)
	params := &md.ActivityParams{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("displace_trace: invalid params, err:%s", err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cdisplace.New(c)
	defer svc.Engine.Close()

	reply.Response(http.StatusOK, svc.AddDisplaceActivity(params))
}

func ActivityDetail(c *gin.Context) {
	reply := errdef.New(c)
	acId := c.Query("id")

	svc := cdisplace.New(c)
	defer svc.Engine.Close()

	code, detail := svc.GetActivityInfo(acId)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func SetActivityStatus(c *gin.Context) {
	reply := errdef.New(c)
	param := &msynthesis.SetStatusParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("synthesis_trace: invalid params, err:%s", err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cdisplace.New(c)
	defer svc.Engine.Close()

	reply.Response(http.StatusOK, svc.SetActivityStatus(param))
}

func ActivityList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))

	svc := cdisplace.New(c)
	defer svc.Engine.Close()

	code, total, list := svc.GetActivityList(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func DestructionSummary(c *gin.Context) {
	reply := errdef.New(c)

	svc := cdisplace.New(c)
	defer svc.Engine.Close()

	code, list := svc.DestructionSummary()
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func SynthesisRecord(c *gin.Context) {
	reply := errdef.New(c)

	svc := cdisplace.New(c)
	defer svc.Engine.Close()
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	code, list, total := svc.GetDisplaceRecord(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func DestructionRecord(c *gin.Context) {
	reply := errdef.New(c)

	id := c.Query("id")
	svc := cdisplace.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetDestructionRecord(id)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}
