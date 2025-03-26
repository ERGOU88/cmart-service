package paylianlian

import (
	"cmart-service/server/global/consts"
	"testing"
	"time"
)

func TestGenSig(t *testing.T) {
	_, err := NewLianLianPay("2020042200284052", "/Users/jelly/go/src/cmart-service/server/app/config/merchant_rsa_private_key.pem",
		"/Users/jelly/go/src/cmart-service/server/app/config/merchant_rsa_public_key.pem", "on", false)
	t.Logf("err:%s", err)
	loc,_:=time.LoadLocation("Asia/Shanghai")
	tm := time.Now().In(loc).Format(consts.FORMAT_WX_TM)
	res, err := TradeCreate(tm, "2020042200284052", "USER_TOPUP", "2000001", "REGISTERED",
		"https://www.baidu.com/notify", "https://h5.onsear.art/notify", "6",  "23042516463716385763", tm, "", "", 0.01)
	t.Logf("res:%+v, err:%s", res, err)
}

//func TestUnifiedOrder(t *testing.T) {
//	_, err := NewLianLianPay("2020042200284052", "/Users/jelly/go/src/cmart-service/server/app/config/merchant_rsa_private_key.pem",
//		"/Users/jelly/go/src/cmart-service/server/app/config/merchant_rsa_public_key.pem", "on", false)
//	t.Logf("err:%s", err)
//	loc,_:=time.LoadLocation("Asia/Shanghai")
//	tm := time.Now().In(loc).Format(consts.FORMAT_WX_TM)
//	res, err := UnifiedOrder(tm,"测试001", "123456", "", "https://h5.onsear.art/notify", "2020042200284052", 2001, 10.01)
//	t.Logf("res:%+v, err:%s", res, err)
//}
