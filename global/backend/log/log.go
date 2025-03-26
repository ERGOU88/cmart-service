package log

import (
	"cmart-service/server/log"
	"cmart-service/server/log/default"
)

func init() {
	Log = _default.InitDefaultLog()
}

var (
	// Log 第三方日志接口
	Log log.ILogger
)


