package epay

import (
	//"flag"

	"cmart-service/server/app/config"
	"fmt"
	//"net/url"
	"testing"
	"time"
)

func init()  {
	if err := config.Global.Load("/Users/jelly/go/src/cmart-service/server/app/config/app_dev.yaml"); err != nil {
		fmt.Printf("Load config error %v\n", err)

	}

	if config.Global.Debug {
		fmt.Println(fmt.Sprintf("conf is %+v\n", config.Global))
	}


}

//func TestEPayCreate(t *testing.T) {
//	cli := NewPayClient("https://api.woocpay.com", "oPF1vWrCIYgQZSGnszRUjiMu2TcLX0pD", "jUMkLFdhrs7i17Eg")
//	orderId := util.NewOrderId()
//	param := TradePreCreate{
//		Amount: "1",
//		MerchantId: "jUMkLFdhrs7i17Eg",
//		NotifyUrl: config.Global.EpayNotifyUrl,
//		OrderNo: orderId,
//		PaymentType: 4,
//		ReturnUrl: fmt.Sprintf(config.Global.EpayReturnUrl, orderId),
//		Timestamp: fmt.Sprint(time.Now().Unix()),
//		Telephone: "13188888888",
//		IdNo: "310232199802020087",
//		CardNo: "6228009802120989827",
//		RealName: "张三",
//	}
//
//	param.Telephone = "13552535506"
//	param.CardNo = "5200831111111113"
//	param.RealName = "全渠道"
//	param.IdNo = "341126197709218366"
//
//	result, err := cli.TradePreCreate(param)
//	t.Logf("result:%+v, err:%s", result, err)
//}

func TestEPayQuery(t *testing.T) {
	cli := NewPayClient("https://api.woocpay.com", "xFMUcYZNAer2SHDPuzLCa79Ks5dR0X1l", "FqCPRgBk1d8WKhH")
	param := TradeQuery{
		MerchantId: "FqCPRgBk1d8WKhH",
		OrderNo: "2305061532154068968",
		Timestamp: fmt.Sprint(time.Now().Unix()),
	}

	result, err := cli.TradeQuery(param)
	t.Logf("result:%+v, err:%s", result, err)
}
