package huifu

import (
	"cmart-service/server/models"
	"fmt"
	"testing"
	"time"
)

func TestOpenWallet(t *testing.T) {
	realAuth := models.UserRealAuth{
		RealName: "秦金明",
		UserId:   "200316888",
		IdCard:   "420115198906216612",
	}
	pay := NewHuifuPay("https://hfpay.testpnr.com", "6666000100049770", "/usr/share/ca-certificate/certs/HF0704.pfx", "123456", "/usr/share/ca-certificate/certs/CFCA_ACS_TEST_OCA31.cer")
	openUrl, err := pay.OpenWallet(&OpenAccountConfig{
		OrderNo:   fmt.Sprintf("%d", time.Now().Unix()),
		ReturnURL: "",
		NotifyURL: "https://app-api-qa.animeta.cn/api/v1/wallet/hf/notify",
	}, &realAuth)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("openUrl:", openUrl)
}

func TestHuifuPay_WalletManage(t *testing.T) {
	pay := NewHuifuPay("https://hfpay.testpnr.com", "6666000100049770", "/usr/share/ca-certificate/certs/HF0704.pfx", "123456", "/usr/share/ca-certificate/certs/CFCA_ACS_TEST_OCA31.cer")
	pay.WalletManage("20000793", "")
}
