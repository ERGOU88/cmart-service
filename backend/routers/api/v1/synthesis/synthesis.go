package synthesis

import (
	"cmart-service/server/backend/controller/csynthesis"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models/msynthesis"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"cmart-service/server/global/backend/errdef"
	"net/http"
)

func AddActivity(c *gin.Context) {
	reply := errdef.New(c)
	params := &msynthesis.ActivityParams{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("synthesis_trace: invalid params, err:%s", err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	
	svc := csynthesis.New(c)
	defer svc.Engine.Close()
	
	reply.Response(http.StatusOK, svc.AddSynthesisActivity(params))
}

func ActivityDetail(c *gin.Context) {
	reply := errdef.New(c)
	acId := c.Query("id")
	
	svc := csynthesis.New(c)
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
	
	svc := csynthesis.New(c)
	defer svc.Engine.Close()
	
	reply.Response(http.StatusOK, svc.SetActivityStatus(param))
}

func ActivityList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	
	
	svc := csynthesis.New(c)
	defer svc.Engine.Close()
	
	code, total, list := svc.GetActivityList(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func DestructionSummary(c *gin.Context) {
	reply := errdef.New(c)
	
	svc := csynthesis.New(c)
	defer svc.Engine.Close()
	
	code, list := svc.DestructionSummary()
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func SynthesisRecord(c *gin.Context) {
	reply := errdef.New(c)
	
	svc := csynthesis.New(c)
	defer svc.Engine.Close()
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	code, list, total := svc.GetSynthesisRecord(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func DestructionRecord(c *gin.Context) {
	reply := errdef.New(c)
	
	id := c.Query("id")
	svc := csynthesis.New(c)
	defer svc.Engine.Close()
	
	code, list := svc.GetDestructionRecord(id)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}
