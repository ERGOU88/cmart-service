package job

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models/mdraw"
	"time"
	"cmart-service/server/app/controller/cdraw"
)

// 抽签流程
func DrawProcess() {
	ticker := time.NewTicker(time.Minute * 5)
	defer ticker.Stop()

	for {
		select {
		case <- ticker.C:
			rds := dao.NewRedisDao()
			ok, err := rds.SETNX(rdskey.DRAW_JOB_EXEC)
			if !ok || err != nil {
				return
			}

			log.Log.Info("drawJob_trace: exec begin~")
			rds.EXPIRE(rdskey.DRAW_JOB_EXEC, 60)
			drawProcess()
			rds.Del(rdskey.DRAW_JOB_EXEC)
		}
	}
}

func drawProcess() {
	drawModel := mdraw.NewDrawModel()
	list, _, err := drawModel.FindActivityList("status = 1 and activity_type=0", 0, 5)
	if err != nil {
		log.Log.Errorf("drawJob_trace: get activity list fail, err:%s", err)
		return
	}

	if len(list) == 0 {
		log.Log.Infof("drawJob_trace: activity list len %d", len(list))
		return
	}

	for _, item := range list {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		svc := cdraw.New(c)
		svc.GetDrawResult(fmt.Sprint(item.Id), item.ItemId)
	}

	return
}

