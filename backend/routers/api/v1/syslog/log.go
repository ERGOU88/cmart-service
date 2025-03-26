package syslog

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/backend/controller/csyslog"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/util"
)

func OperationList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	searchType := c.Query("search_type")
	keyword := c.Query("keyword")
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	logType := c.Query("log_type")
	svc := csyslog.New(c)
	defer svc.Engine.Close()
	code, list := svc.SysemLogListBackend(page, size, searchType, keyword, logType, startTime, endTime)
	reply.Data["list"] = list

	reply.Data["total"] = svc.SysemLogListBackendTotal(searchType, keyword, logType, startTime, endTime)
	reply.Response(http.StatusOK, code)
}
