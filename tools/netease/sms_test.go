package netease

import (
	"testing"
)


func TestSendSms(t *testing.T) {
	ne := NewNetEaseCli(APP_KEY, APP_SECRET)
	res, err := ne.SendSms([]string{"13177656222"}, []string{"123456"}, "1")
	t.Logf("res:%+v, err:%s", res, err)
}

//func TestSendSmsCode(t *testing.T) {
//	ne := NewNetEaseCli(APP_KEY, APP_SECRET)
//	res, err := ne.SendSmsCode("13177656222", "123453", "9")
//	t.Logf("res:%+v, err:%s", res, err)
//}
