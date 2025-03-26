package information

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/app/controller/cinformation"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/util"
)

func InformationList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.PostForm("page"), c.PostForm("size"))
	svc := cinformation.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetInformationList(page, size)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func InformationDetail(c *gin.Context) {
	reply := errdef.New(c)
	svc := cinformation.New(c)
	defer svc.Engine.Close()

	
	code, detail := svc.GetInformationDetail(c.PostForm("id"))
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

