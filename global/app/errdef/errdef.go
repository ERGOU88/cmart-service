package errdef

import (
	"cmart-service/server/global/backend/errdef"
	"time"

	"github.com/gin-gonic/gin"
)

type Gin struct {
	Context *gin.Context
	Data    map[string]interface{}
}

func New(c *gin.Context) *Gin {
	return &Gin{
		Context: c,
		Data:    make(map[string]interface{}, 0),
	}
}

func (g *Gin) Response(httpCode, errCode int) {
	var data interface{}
	data = g.Data
	g.Context.JSON(httpCode, gin.H{
		"code": errCode,
		"msg":  GetMsg(errCode),
		"data": data,
		"tm":   time.Now().Unix(),
	})

	return
}

func (g *Gin) ZhiTanResponse(httpCode, errCode int, data interface{}) {
	h := gin.H{
		"code": errCode,
	}
	if errCode != errdef.SUCCESS {
		h["msg"] = GetMsg(errCode)
	}
	if g.Data != nil {
		h["data"] = data
	}
	g.Context.JSON(httpCode, h)

	return
}
