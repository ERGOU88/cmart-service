package stat

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/backend/controller/cstat"
	"cmart-service/server/global/backend/errdef"
)

func HomePageInfo(c *gin.Context) {
	reply := errdef.New(c)
	svc := cstat.New(c)
	defer svc.Engine.Close()
	minDate := c.Query("min_date")
	maxDate := c.Query("max_date")
	code, detail := svc.GetHomePageInfo(minDate, maxDate)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}
