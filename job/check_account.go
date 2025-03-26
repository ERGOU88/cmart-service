package job

import (
	"fmt"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models/muser"
	"time"
)

// 检测用户账户是否已到注销期限
func CheckUserAccount() {
	ticker := time.NewTicker(time.Minute * 60)
	defer ticker.Stop()

	for {
		select {
		case <- ticker.C:
			checkCancelAccount()
		}
	}
}

// 检测申请注销的账户
func checkCancelAccount() error {
	session := dao.AppEngine.NewSession()
	defer session.Close()

	uModel := muser.NewUserModel(session)
	list, err := uModel.FindCancelAccountUser()
	if err != nil {
		log.Log.Errorf("userJob_trace: find cancel account user fail, err:%s", err)
		return err
	}

	if len(list) == 0 {
		log.Log.Error("userJob_trace: list is nil")
		return nil
	}

	now := int(time.Now().Unix())
	for _, user := range list {
		if user.CancelTm > now {
			continue
		}

		// 已到注销期限 将用户置为 已注销 并将手机号设置为不可用
		now := int(time.Now().Unix())
		user.UpdateAt = now
		user.MobileNum = fmt.Sprintf("X%s", user.MobileNum)
		user.CancelStatus = consts.ALREADY_LOGGED_OUT
		if _, err := uModel.CancelUserAccount(user); err != nil {
			log.Log.Errorf("userJob_trace: update user cancel status fail, userId:%s, err:%s", user.UserId, err)
			continue
		}
	}

	return nil
}
