package sandepay

import (
	"cmart-service/server/global/app/log"
	blog "cmart-service/server/global/backend/log"
	"cmart-service/server/tools/sande/util"
	"crypto"
	"crypto/rsa"
	"encoding/base64"
	"net/url"
	"time"
	"fmt"
	"encoding/json"
	"errors"
)

type SandePayClient struct {
	PublicKey      *rsa.PublicKey
	PrivateKey     *rsa.PrivateKey
	Domain         string
	Mid            string
}

func NewSandePayClient(publicPath, privatePath, mid string, isProd bool) *SandePayClient {
	domain := "https://smp-uat01.sand.com.cn"
	if isProd == true {
		domain = "https://cashier.sandpay.com.cn"
	}
	
	pubKey := util.LoadPublicKey(publicPath)
	prvKey := util.LoadPrivateKey(privatePath)
	return &SandePayClient{
		PublicKey: pubKey,
		PrivateKey: prvKey,
		Domain: domain,
		Mid: mid,
	}
}

type SandePayNotify struct {
	Head struct {
		Version  string `json:"version"`
		RespTime string `json:"respTime"`
		RespCode string `json:"respCode"`
		RespMsg  string `json:"respMsg"`
	} `json:"head"`
	Body struct {
		Mid                 string `json:"mid"`
		OrderCode           string `json:"orderCode"`
		TradeNo             string `json:"tradeNo"`
		ClearDate           string `json:"clearDate"`
		TotalAmount         string `json:"totalAmount"`
		OrderStatus         string `json:"orderStatus"`
		PayTime             string `json:"payTime"`
		SettleAmount        string `json:"settleAmount"`
		BuyerPayAmount      string `json:"buyerPayAmount"`
		DiscAmount          string `json:"discAmount"`
		TxnCompleteTime     string `json:"txnCompleteTime"`
		PayOrderCode        string `json:"payOrderCode"`
		AccLogonNo          string `json:"accLogonNo"`
		AccNo               string `json:"accNo"`
		MidFee              string `json:"midFee"`
		ExtraFee            string `json:"extraFee"`
		SpecialFee          string `json:"specialFee"`
		PlMidFee            string `json:"plMidFee"`
		Bankserial          string `json:"bankserial"`
		ExternalProductCode string `json:"externalProductCode"`
		CardNo              string `json:"cardNo"`
		CreditFlag          string `json:"creditFlag"`
		Bid                 string `json:"bid"`
		BenefitAmount       string `json:"benefitAmount"`
		RemittanceCode      string `json:"remittanceCode"`
		Extend              string `json:"extend"`
		AccountAmt          string `json:"accountAmt"`
		MasterAccount       string `json:"masterAccount"`
	} `json:"body"`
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

func (c *SandePayClient) GenAmountParam(totalAmount int) string {
	return fmt.Sprintf("%012d", totalAmount)
}

func GenerateSignString(body interface{}, header interface{}) (str string) {
	signData := make(map[string]interface{}, 2)
	signData["body"] = body
	signData["head"] = header
	signDataJson, err := json.Marshal(signData)
	if err != nil {
		return
	}
	return string(signDataJson[:])
}
type CreateOrderResp struct {
	Head struct {
		RespTime string `json:"respTime"`
		RespMsg  string `json:"respMsg"`
		Version  string `json:"version"`
		RespCode string `json:"respCode"`
	} `json:"head"`
	Body struct {
		AuthWay     string `json:"authWay"`
		PasswordURL string `json:"passwordURL"`
	} `json:"body"`
}

// 云账户下单
func (c *SandePayClient) CreateOrder(totalAmount int, orderNo, masterAccount, subject, body, txnTimeOut, notifyUrl, frontUrl string) (error, string) {
	timeString := time.Now().Format("20060102150405")
	
	header := util.Header{}
	header.SetMethod(`sandPay.cloud.acc.pay.createOrder`).SetVersion(`1.0`).SetAccessType("1")
	header.SetChannelType("07").SetMid(c.Mid).SetProductId("00002046").SetReqTime(timeString)
	ps := OrderPayBody{
		PayTool:     "0409",
		OrderCode:   orderNo,
		TotalAmount: c.GenAmountParam(totalAmount),
		MasterAccount: masterAccount,
		AccountAmt:  c.GenAmountParam(totalAmount),
		Subject:     subject,
		Body:        body,
		TxnTimeOut:  txnTimeOut,
		//PayMode:     params.PayMode,
		//PayExtra:    params.PayExtra.ToJson(),
		//ClientIp:    params.ClientIp,
		NotifyUrl:   notifyUrl,
		FrontUrl:    frontUrl,
		//Extends:     params.Extends,
	}
	
	data := GenerateSignString(ps, header)
	//sign, _ := pay.PrivateSha1SignData(data)
	sign, err := FormSign(data, c.PrivateKey)
	if err != nil {
		return err, ""
	}
	
	postData := util.GeneratePostData(data, sign)
	fmt.Println(postData)
	log.Log.Infof("wallet_trace: params:", util.HttpBuildQuery(postData))
	res, err := util.PayPost(c.Domain +"/gw/cloudAcc/createOrder", postData)
	if err != nil {
		log.Log.Infof("wallet_trace: payPost err:", err)
		return err, ""
	}
	
	//res.SetData(res.Data)
	log.Log.Infof("wallet_trace: orderId:%s, pay res:%s", orderNo, res.Data)
	log.Log.Infof("sandeBody_trace: 云账户下单 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", data, orderNo, timeString, res.Data)
	resp := &CreateOrderResp{}
	if err := json.Unmarshal([]byte(res.Data), resp); err != nil {
		return err, ""
	}
	
	if resp.Head.RespMsg != "成功" {
		return errors.New("request sande fail, err:" + resp.Head.RespMsg + "code:" + resp.Head.RespCode), ""
	}
	
	return nil, resp.Body.PasswordURL
}

type OrderQueryBody struct {
	OrderCode string `json:"orderCode"`
}

type OrderQueryResp struct {
	Head struct {
		RespTime string `json:"respTime"`
		RespMsg  string `json:"respMsg"`
		Version  string `json:"version"`
		RespCode string `json:"respCode"`
	} `json:"head"`
	Body struct {
		OrderMsg            string `json:"orderMsg"`
		ClearDate           string `json:"clearDate"`
		ExternalProductCode string `json:"externalProductCode"`
		OriOrderCode        string `json:"oriOrderCode"`
		MasterAccount       string `json:" masterAccount"`
		PlMidFee            string `json:"plMidFee"`
		PayTime             string `json:"payTime"`
		OriRespMsg          string `json:"oriRespMsg"`
		SettleAmount        string `json:"settleAmount"`
		AccNo               string `json:"accNo"`
		MidFee              string `json:"midFee"`
		OrderStatus         string `json:"orderStatus"`  // 00 成功 01 处理中 02 失败 03 已撤销 04 已退货 05 退款处理中
		SpecialFee          string `json:"specialFee"`
		OriRespCode         string `json:"oriRespCode"`
		TotalAmount         string `json:"totalAmount"`
		BuyerPayAmount      string `json:"buyerPayAmount"`
		OriTradeNo          string `json:"oriTradeNo"`
		Bankserial          string `json:"bankserial"`
		TxnCompleteTime     string `json:"txnCompleteTime"`
		PayDetail           string `json:"payDetail"`
		DiscAmount          string `json:"discAmount"`
		ExtraFee            string `json:"extraFee"`
	} `json:"body"`
}

func (c *SandePayClient) QueryOrder(orderNo string) (error, string, string) {
	timeString := time.Now().Format("20060102150405")
	
	header := util.Header{}
	header.SetMethod(`sandpay.trade.query`).SetVersion(`1.0`).SetAccessType("1")
	header.SetChannelType("07").SetMid(c.Mid).SetProductId("00002046").SetReqTime(timeString)
	ps := OrderPayBody{
		OrderCode: orderNo,
	}
	
	data := GenerateSignString(ps, header)
	//sign, _ := pay.PrivateSha1SignData(data)
	sign, err := FormSign(data, c.PrivateKey)
	if err != nil {
		return err, "", ""
	}
	
	postData := util.GeneratePostData(data, sign)
	fmt.Println(postData)
	log.Log.Infof("wallet_trace: params:", util.HttpBuildQuery(postData))
	res, err := util.PayPost(c.Domain +"/gw/api/order/query", postData)
	if err != nil {
		log.Log.Infof("wallet_trace: payPost err:", err)
		return err, "", ""
	}
	
	//res.SetData(res.Data)
	log.Log.Infof("wallet_trace: orderId:%s, pay res:%s", orderNo, res.Data)
	blog.Log.Infof("sandeBody_trace: 订单查询 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", data, orderNo, timeString, res.Data)
	resp := &OrderQueryResp{}
	if err := json.Unmarshal([]byte(res.Data), resp); err != nil {
		return err, "", ""
	}
	
	if resp.Head.RespMsg != "订单未支付" {
		return nil, "-1", ""
	}
	
	if resp.Head.RespMsg != "成功" {
		return errors.New("request sande fail, err:" + resp.Head.RespMsg + "code:" + resp.Head.RespCode), "", ""
	}
	
	return nil, resp.Body.OrderStatus, resp.Body.PayTime
}

// 验签
func (c *SandePayClient) VerifySandeNotifySign(vals url.Values) (res interface{}, err error) {
	var signature string
	var str string
	length := len(vals) - 1
	kvs := make(map[string]string, length)
	for k := range vals {
		if k == "sign" {
			signature = vals.Get(k)
			continue
		}
		if k == "data" {
			str = vals.Get(k)
		}
		if vals.Get(k) == "" {
			continue
		}
		kvs[k] = vals.Get(k)
	}
	
	//log.Println("vals", vals)
	
	hash := crypto.Hash.New(crypto.SHA1)
	hash.Write([]byte(str))
	hashed := hash.Sum(nil)
	
	var inSign []byte
	inSign, err = base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return nil, fmt.Errorf("解析返回signature失败 %v", err)
	}
	
	err = rsa.VerifyPKCS1v15(c.PublicKey, crypto.SHA1, hashed, inSign)
	//log.Println("PublicSha1Verify  111 ", err)
	if err != nil {
		return "", err
	}
	return kvs, nil
}
