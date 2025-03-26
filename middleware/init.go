package middleware

import (
  "github.com/gin-gonic/gin"
  "cmart-service/server/log"
  "cmart-service/server/middleware/header"
)

// 初始化部分中间件
func InitMiddleware(engine *gin.Engine, log log.ILogger, showColor bool) {
  // 跨域处理
  engine.Use(header.Cors)
  // 日志中间件
  //engine.Use(engineLog.EngineLog(log, showColor))
}
