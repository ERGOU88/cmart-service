package information

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/backend/controller/cinformation"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/models"
	"cmart-service/server/util"
	"cmart-service/server/global/backend/log"
)

func InformationList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	svc := cinformation.New(c)
	defer svc.Engine.Close()

	code, list, total := svc.GetInformationList(page, size)

	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func AddInformation(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.BenefitInformation{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("info_trace: invalid params, params:%+v, err:%s", params, err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cinformation.New(c)
	defer svc.Engine.Close()

	reply.Response(http.StatusOK, svc.AddInformation(params))
}

func UpdateInformation(c *gin.Context) {
	reply := errdef.New(c)
	params := &models.BenefitInformation{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("info_trace: invalid params, params:%+v, err:%s", params, err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cinformation.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.UpdateInformation(params))
}
