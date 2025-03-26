package sandpay

import (
	"github.com/shop-r1/sandpay"
	"github.com/shop-r1/sandpay/pay"
	"github.com/shop-r1/sandpay/pay/params"
	"github.com/shop-r1/sandpay/pay/request"
	"github.com/shop-r1/sandpay/pay/response"
	"fmt"
	"time"
)

type SandPayClient struct {
	Conf  pay.Config
	//// 版本号 默认5.1.0
	//Version string
	//// 商户代码
	//MerId string
	//// 前台通知地址
	//FrontUrl string
	//// 验签私钥证书地址，传入pfx此路径可不传
	//// openssl pkcs12 -in xxxx.pfx -nodes -out server.pem 生成为原生格式pem 私钥
	//// openssl rsa -in server.pem -out server.key  生成为rsa格式私钥文件
	//PrivatePath string
	//// 验签证书地址,传入pfx此路径可以不传
	//// openssl pkcs12 -in xxxx.pfx -clcerts -nokeys -out key.cert
	//CertPath string
	//// wind导出的加密证书地址
	//EncryptCertPath string
	////API 网关地址
	//ApiHost string
	//
	//NotifyUrl string
}

func NewSandPayClient(merId, frontUrl, privatePath, certPath, encryptCertPath, ApiHost, notifyUrl string) *SandPayClient {
	conf := pay.Config{
		Version: "5.1.0",
		MerId: merId,
		FrontUrl: frontUrl,
		PrivatePath: privatePath,
		CertPath: certPath,
		EncryptCertPath: encryptCertPath,
		ApiHost: ApiHost,
		NotifyUrl: notifyUrl,
	}

	if err := pay.LoadCertInfo(&conf); err != nil {
		fmt.Println("load cert info err:", err)
		panic(err)
		return nil
	}

	return &SandPayClient{
		Conf: conf,
	}
}

func (c *SandPayClient) OrderPayH5(orderNo, subject, body, txnTimeOut, clientIp, payMode, extends string, totalAmount int) (*response.OrderPayResponse, error) {
	sandPay := &sandpay.SandPay{
		Config: c.Conf,
	}
	fmt.Printf("sandPay:%+v", sandPay)
	param := params.OrderPayParams{
		//商户订单号
		OrderNo: orderNo,
		//2. 订单金额
		TotalAmount: totalAmount,
		//3. 订单标题
		Subject: subject,
		//4. 订单描述
		Body: body,
		//5. 订单超时时间
		TxnTimeOut: txnTimeOut,
		//	8. 客户端 IP
		ClientIp: clientIp,
		//支付模式
		PayMode: payMode,
		//	7. 支付扩展域  ANS0.1024 C 具体格式根据 payMode 确定,
		//19. 扩展域
		Extends: extends,
	}

	resp, err := sandPay.OrderPayH5K(param)
	if err != nil {
		return nil, err
	}

	fmt.Println("resp:", resp)
	return &resp, nil

	//gotResp, err := sandPay.OrderPayQr(tt.args.params)
	//if (err != nil) != tt.wantErr {
	//	t.Errorf("SandPay.OrderPay() error = %v, wantErr %v", err, tt.wantErr)
	//	return
	//}
}

type OrderPayBody struct {
	//商户订单号
	OrderCode string `json:"orderCode"`
	//2. 订单金额
	TotalAmount string `json:"totalAmount"`
	MasterAccount string `json:"masterAccount"`
	
	AccountAmt    string `json:"accountAmt"`
	//3. 订单标题
	Subject string `json:"subject"`
	//4. 订单描述
	Body string `json:"body"`
	//5. 订单超时时间
	TxnTimeOut string `json:"txnTimeOut,omitempty"`
	//支付模式
	PayMode string `json:"payMode,omitempty"`
	//支付方式列表
	PayModeList string `json:"payModeList,omitempty"`
	UserId      string `json:"userId,omitempty"`
	//	7. 支付扩展域  ANS0.1024 C 具体格式根据 payMode 确定,
	//PayExtra PayExtra `json:"payExtra"`
	PayExtra string `json:"payExtra,omitempty"`
	//	8. 客户端 IP
	ClientIp string `json:"clientIp,omitempty"`
	//9. 异步通知地址 notifyUrl ANS0.256 M \
	NotifyUrl string `json:"notifyUrl"`
	//10. 前台通知地址
	FrontUrl string `json:"frontUrl"`
	//ANS0.256 M 11. 商户门店编号
	StoreId string `json:"storeId,omitempty"`
	//12. 商户终端编号
	TerminalId string `json:"terminalId,omitempty"`
	//13. 操作员编号
	OperatorId string `json:"operatorId,omitempty"`
	//14. 清算模式
	ClearCycle string `json:"clearCycle,omitempty"`
	//	分账信息
	RoyaltyInfo string `json:"royaltyInfo,omitempty"`
	//	16. 风控信息域
	RiskRateInfo string `json:"riskRateInfo,omitempty"`
	//	17. 业务扩展参数
	BizExtendParams string `json:"bizExtendParams,omitempty"`
	//	18. 商户扩展参数
	MerchExtendParams string `json:"merchExtendParams,omitempty"`
	//19. 扩展域
	Extends string `json:"extends,omitempty"`
	//支付工具
	PayTool string `json:"payTool,omitempty"`
}

// 聚合统一下单接口
func (c *SandPayClient) CloudAccCreateOrder(params params.OrderPayParams) (resp response.OrderPayResponse, err error) {
	sandPay := &sandpay.SandPay{
		Config: c.Conf,
	}
	config := sandPay.Config
	timeString := time.Now().Format("20060102150405")
	
	header := request.Header{}
	header.SetMethod(`sandPay.cloud.acc.pay.createOrder`).SetVersion(`1.0`).SetAccessType("1")
	header.SetChannelType("07").SetMid(config.MerId).SetProductId("00002046").SetReqTime(timeString)
	body := OrderPayBody{
		PayTool:     "0409",
		OrderCode:   params.OrderNo,
		TotalAmount: params.GetTotalAmountToString(),
		MasterAccount: "200445000040003",
		AccountAmt:  params.GetTotalAmountToString(),
		Subject:     params.Subject,
		Body:        params.Body,
		TxnTimeOut:  params.TxnTimeOut,
		//PayMode:     params.PayMode,
		//PayExtra:    params.PayExtra.ToJson(),
		//ClientIp:    params.ClientIp,
		NotifyUrl:   sandPay.Config.NotifyUrl,
		FrontUrl:    sandPay.Config.FrontUrl,
		//Extends:     params.Extends,
	}
	
	signDataJsonString := pay.GenerateSignString(body, header)
	fmt.Println(signDataJsonString)
	sign, _ := pay.PrivateSha1SignData(signDataJsonString)
	postData := pay.GeneratePostData(signDataJsonString, sign)
	
	fmt.Println(postData)
	fmt.Println("\r\n params:",pay.HttpBuildQuery(postData))
	data, err := pay.PayPost(config.ApiHost+"/gw/cloudAcc/createOrder", postData)
	if err != nil {
		fmt.Println("\r\npayPost err:", err)
		return
	}
	resp.SetData(data.Data)
	return resp, err
}


func (c *SandPayClient) CloudAccount(orderNo, subject, body, txnTimeOut, clientIp, payMode, extends string, totalAmount int) (*response.OrderPayResponse, error) {
	sandPay := &sandpay.SandPay{
		Config: c.Conf,
	}
	fmt.Printf("sandPay:%+v", sandPay)
	param := params.OrderPayParams{
		//商户订单号
		OrderNo: orderNo,
		//2. 订单金额
		TotalAmount: totalAmount,
		//3. 订单标题
		Subject: subject,
		//4. 订单描述
		Body: body,
		//5. 订单超时时间
		TxnTimeOut: txnTimeOut,
		//	8. 客户端 IP
		ClientIp: clientIp,
		//支付模式
		PayMode: payMode,
		//	7. 支付扩展域  ANS0.1024 C 具体格式根据 payMode 确定,
		//19. 扩展域
		Extends: extends,
	}

	resp, err := sandPay.OrderPayH5(param)
	if err != nil {
		return nil, err
	}

	return &resp, nil

	//gotResp, err := sandPay.OrderPayQr(tt.args.params)
	//if (err != nil) != tt.wantErr {
	//	t.Errorf("SandPay.OrderPay() error = %v, wantErr %v", err, tt.wantErr)
	//	return
	//}
}
