package job

import (
	"cmart-service/server/app/controller/csale"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"time"
)

func DividerOrderTask() {
	ticker := time.NewTicker(time.Second * 5)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Log.Infof("DividerOrderTask start....")
			rds := dao.NewRedisDao()
			key := rdskey.JOB_SALE_DIVIDE_ORDER_LOCK
			setSuccess, err := rds.SETNX(key)
			if err != nil {
				log.Log.Errorf("SETNX fail err:%v", err)
				return
			}
			if !setSuccess {
				return
			}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			rds.EXPIRE(key, 60)
			log.Log.Info("yopCSNotifyJob_trace: exec begin~")
			svc := csale.New(c)
			defer svc.Engine.Close()
			if err := svc.RunDivideOrderTask(); err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: err:%s", err)
			}
			rds.Del(rdskey.JOB_SALE_DIVIDE_ORDER_LOCK)
		}
	}
}

func DividerBulkPurchaseOrderTask() {
	ticker := time.NewTicker(time.Second * 10)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Log.Infof("DividerBulkOrderTask start....")
			rds := dao.NewRedisDao()
			key := rdskey.JOB_SALE_DIVIDE_BULK_ORDER_LOCK
			setSuccess, err := rds.SETNX(key)
			if err != nil {
				log.Log.Errorf("SETNX fail err:%v", err)
				return
			}
			if !setSuccess {
				return
			}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			rds.EXPIRE(key, 600)
			log.Log.Info("yopCSNotifyJob_trace: exec begin~")
			svc := csale.New(c)
			defer svc.Engine.Close()
			if err := svc.RunDivideBulkPurchaseOrderTask(); err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: err:%s", err)
			}
			rds.Del(rdskey.JOB_SALE_DIVIDE_BULK_ORDER_LOCK)
		}
	}
}

func DividerOrderForMerchant() {
	ticker := time.NewTicker(time.Second * 5)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Log.Infof("DividerMerchantOrderTask start....")
			rds := dao.NewRedisDao()
			key := rdskey.JOB_SALE_DIVIDE_MERCHANT_ORDER_LOCK
			setSuccess, err := rds.SETNX(key)
			if err != nil {
				log.Log.Errorf("SETNX fail err:%v", err)
				return
			}
			if !setSuccess {
				return
			}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			rds.EXPIRE(key, 90)
			log.Log.Info("yopCSNotifyJob_trace: exec begin~")
			svc := csale.New(c)
			defer svc.Engine.Close()
			if err := svc.RunDivideOrderForMerchantTask(); err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: err:%s", err)
			}
			rds.Del(rdskey.JOB_SALE_DIVIDE_MERCHANT_ORDER_LOCK)
		}
	}
}
