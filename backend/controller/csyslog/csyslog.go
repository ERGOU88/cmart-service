package csyslog

import (
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models/msystemlog"
	"cmart-service/server/util"
	"strconv"
	"time"
)

type SysLogModule struct {
	context   *gin.Context
	Engine    *xorm.Session
	systemLog *msystemlog.SystemLogModel
}

func New(c *gin.Context) SysLogModule {
	socket := dao.AppEngine.NewSession()

	return SysLogModule{
		context:   c,
		systemLog: msystemlog.NewSystemLogModel(socket),
		Engine:    socket,
	}
}

func (svc *SysLogModule) SysemLogListBackend(page, size int, searchType string, keyword string, logType string, startTime string, endTime string) (int, []*msystemlog.SystemLog) {
	offset := (page - 1) * size

	timeObj := util.TimeS{}

	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	list, err := svc.systemLog.SysemLogListBackend(offset, size, searchType, keyword, logType, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)))
	if err != nil {
		log.Log.Errorf("systemlog_trace: get log list by backend fail, err:%s", err)
		return errdef.SYSTEM_LOG_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*msystemlog.SystemLog{}
	}

	for _, item := range list {
		item.CreateAtStr = time.Unix(int64(item.CreateAt), 0).Format(consts.FORMAT_TM)
	}

	return errdef.SUCCESS, list
}

func (svc *SysLogModule) SysemLogListBackendTotal(searchType string, keyword string, logType string, startTime string, endTime string) int64 {
	timeObj := util.TimeS{}
	var startUnixTime int64
	var endUnixTime int64
	if startTime != "" {
		startUnixTime = timeObj.GetTimeStrOrStamp(startTime, "Ymd").(int64)
	}

	if endTime != "" {
		endUnixTime = timeObj.GetTimeStrOrStamp(endTime+" 23:59:59", "YmdHis").(int64)
	}

	total, err := svc.systemLog.SysemLogListBackendTotal(searchType, keyword, logType, strconv.Itoa(int(startUnixTime)), strconv.Itoa(int(endUnixTime)))
	if err != nil {
		log.Log.Errorf("systemlog_trace: get total fail, err:%s", err)
		return 0
	}

	return total
}
