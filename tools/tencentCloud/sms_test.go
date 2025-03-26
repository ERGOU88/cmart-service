package tencentCloud

import (
	"cmart-service/server/global/consts"
	"testing"
)

// 发送短信
func TestSendSms(t *testing.T) {
	client := New(consts.TX_CLOUD_SMS_SECRET_ID, consts.TX_CLOUD_SMS_SECRET_KEY, consts.TX_API_DOMAIN)
	b, err := client.SendSms("13177656222", "1", []string{"1001", "5"})
	if err != nil {
		t.Errorf("text moderation err:%s", err)
		return
	}

	t.Logf("text moderation pass:%v", b)
}
