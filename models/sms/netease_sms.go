package sms

import (
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/tools/netease"
	"errors"
	
)

// 发送短信验证码
func (m *SmsModel) SendSms(mobiles, params []string, sendType string) (error, int) {
	client := netease.NewNetEaseCli(netease.APP_KEY, netease.APP_SECRET)
	rsp, err := client.SendSms(mobiles, params, sendType)
	if err != nil {
		log.Log.Errorf("sms_trace: send sms fail, rsp:%+v, err:%s", rsp, err)
		return err, errdef.SMS_CODE_SEND_FAIL
	}
	
	if rsp.Code != 200 {
		return errors.New("send sms fail"), errdef.SMS_CODE_SEND_FAIL
	}
	
	return nil, errdef.SUCCESS
}
