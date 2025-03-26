package job

import (
	"cmart-service/server/app/controller/cuser"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
)

func CreateUser() {
	rds := dao.NewRedisDao()
	ok, err := rds.SETNX(rdskey.JOB_CREATE_USER_LOCK)
	if !ok || err != nil {
		return
	}

	createUser()
}

// 创建账户
func createUser() {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := cuser.New(c)
	defer svc.Engine.Close()

	mobileNum := 19999999000
	for i := 1; i <= 999; i++ {
		newMobile := fmt.Sprintf("%d", mobileNum+i)
		if len(newMobile) != 11 {
			continue
		}
		code := fmt.Sprintf("0110%s", newMobile[9:11])
		sysCode, _ := svc.SmsCodeLogin(newMobile, code, "0", "", 0)
		if sysCode != errdef.SUCCESS {
			log.Log.Errorf("create_job: create fail, mobile:%s, code:%s", newMobile, code)
		}
	}
}
