package wechat

import (
	"testing"
	"time"
)

func TestTradeWapPay(t *testing.T) {
	client := NewWechatPay(true, OFFICIAL_ACCOUNT_APPID, MERCHANT_ID, WECHAT_SECRET)
	client.TotalAmount = 1
	client.Subject = "测试商品"
	client.NotifyUrl = "https://www.baidu.com"
	client.CreateIp = "127.0.0.1"
	client.OutTradeNo = time.Now().Format("20060102150405")
	client.OpenId = "o47fO6h2959fejj-dCyofVxu9rmw"
	mp, err := client.TradeJsAPIPay()
	if err != nil {
		t.Logf("err:%v", err)
		return
	}

	t.Logf("mp:%+v", mp)

	return
}
