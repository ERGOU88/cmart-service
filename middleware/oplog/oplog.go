package oplog

import (
	"github.com/gin-gonic/gin"
	"cmart-service/server/dao"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"strconv"
	"time"
	"cmart-service/server/global/backend/log"
	"strings"
)

// 记录后台操作日志 仅记录增删改
func RecordOpLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		path := c.Request.URL.Path
		if c.Request.Method == "GET" || strings.Contains(path, "/backend/v1/admin/ad/login") ||
			strings.Contains(path, "/backend/v1/admin/login") {
			c.Next()
			return
		}

		var (
			sysId int
			logType, logCont string
		)

		adminId := jwt.GetUserInfo(c, consts.IDENTIFY)
		if adminId != "" {
			sysId, _ = strconv.Atoi(adminId)
		}

		opType, ok := c.Get(consts.ADMIN_OP_TYPE)
		if ok {
			logType = opType.(string)
		}

		logContent, has := c.Get(consts.LOG_CONTENT)
		if has {
			logCont = logContent.(string)
		}

		if adminId == "" || logType == "" || logContent == "" {
			c.Next()
			return
		}

		sysLog := &models.SystemLog{
			SysId: int64(sysId),
			SysRole: jwt.GetUserInfo(c, consts.ROLE_NAME),
			SysUser: jwt.GetUserInfo(c, consts.USER_NAME),
			LogType: logType,
			LogCont: logCont,
			CreateAt: int(time.Now().Unix()),
		}

		if _, err := dao.AppEngine.InsertOne(sysLog); err != nil {
			log.Log.Errorf("opLog_trace: add sysLog fail, err:%s", err)
			c.Abort()
			return
		}
	}
}
