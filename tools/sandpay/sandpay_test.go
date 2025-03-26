package sandpay

import (
	"cmart-service/server/global/consts"
	"cmart-service/server/util"
	"github.com/shop-r1/sandpay/pay/params"
	"testing"
	"time"
)


func TestSandPay(t *testing.T) {
	cli := NewSandPayClient("68888TS120900", "https://www.baidu.com",
		"/Users/jelly/go/src/cmart-service/server/tools/sandpay/test/server.key",
		"/Users/jelly/go/src/cmart-service/server/tools/sandpay/test/key.cert", "/Users/jelly/go/src/cmart-service/server/tools/sandpay/test/68888TS120900.cer",
		"https://smp-uat01.sand.com.cn",
				"https://www.baidu.com",
		)
	tm := time.Now().Add(time.Hour * 4).Format(consts.FORMAT_WX_TM)
	orderId := util.NewOrderId()
	param := params.OrderPayParams{
		//商户订单号
		OrderNo: orderId,
		//2. 订单金额
		TotalAmount: 10,
		//3. 订单标题
		Subject: "test",
		//4. 订单描述
		Body: "test",
		//5. 订单超时时间
		TxnTimeOut: tm,
		//	8. 客户端 IP
		//ClientIp: "127.0.0.1",
		////支付模式
		//PayMode: ,
		//	7. 支付扩展域  ANS0.1024 C 具体格式根据 payMode 确定,
		//19. 扩展域
		//Extends: extends,
	}
	res, err := cli.CloudAccCreateOrder(param)
	if err != nil {
		t.Logf("pay fail, err:%s", err)
	}

	t.Logf("res:%+v", res)
}
