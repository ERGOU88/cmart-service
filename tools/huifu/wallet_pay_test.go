package huifu

import (
	"cmart-service/server/models"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpay"
	"fmt"
	"testing"
	"time"
)

func TestHuifuPay_WalletPay(t *testing.T) {
	svc := NewHuifuPay("https://hfpay.testpnr.com", "6666000100049770", "/usr/share/ca-certificate/certs/HF0704.pfx", "123456", "/usr/share/ca-certificate/certs/CFCA_ACS_TEST_OCA31.cer")
	order := mpay.PayReqParam{
		ProductType: 1,
		Extra: &morder.OrderResp{
			ClientIp:       "113.57.152.160",
			CollectionName: "测试藏品",
		},
		Amount: 100,
		//OrderId:  util.NewOrderId(),
		OrderId:  "23090615392015664847",
		CreateAt: int(time.Now().Add(-100 * time.Minute).Unix()),
	}
	wallet := models.UserBindWallet{
		MasterAccount: "B00047691",
		BizUserNo:     "6666000100050029",
	}
	gotPayUrl, err := svc.WalletPay(&order, &wallet, fmt.Sprintf("https://h5-qa.animeta.cn/subPackages/home/payResultBySD?id=%s", order.OrderId), "https://app-api-qa.animeta.cn/api/v1/pay/hf/pay/notify")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("pay URL: %s", gotPayUrl)
}
