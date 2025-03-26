package sandepay

import (
	"cmart-service/server/global/app/log"
	"cmart-service/server/tools/sande/util"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type SandeTransClient struct {
	PublicKey  *rsa.PublicKey
	PrivateKey *rsa.PrivateKey
	Domain     string
	Mid        string
}

func NewSandeTransClient(publicPath, privatePath, mid string, isProd bool) *SandeTransClient {
	domain := "https://ceas-uat01.sand.com.cn/v4/electrans"
	if isProd == true {
		domain = "https://cap.sandpay.com.cn/v4/electrans"
	}

	pubKey := util.LoadPublicKey(publicPath)
	prvKey := util.LoadPrivateKey(privatePath)
	return &SandeTransClient{
		PublicKey:  pubKey,
		PrivateKey: prvKey,
		Domain:     domain,
		Mid:        mid,
	}
}

type SandeTransResp struct {
	Data        string    `json:"data"`
	Response    TransResp `json:"response"`
	Sign        string    `json:"sign"`
	SignType    string    `json:"signType"`
	EncryptKey  string    `json:"encryptKey"`
	EncryptType string    `json:"encryptType"`
}

type TransResp struct {
	PasswordURL     string  `json:"passwordURL"`
	UserFeeAmt      string  `json:"userFeeAmt"`
	AuthWay         string  `json:"authWay"`
	ResponseDesc    string  `json:"responseDesc"`
	ResponseTime    string  `json:"responseTime"`
	Mid             string  `json:"mid"`
	SandSerialNo    string  `json:"sandSerialNo"`
	ResponseStatus  string  `json:"responseStatus"`
	CustomerOrderNo string  `json:"customerOrderNo"`
	Version         string  `json:"version"`
	FeeAmt          float64 `json:"feeAmt"`
	ResponseCode    string  `json:"responseCode"`
}

type SandeTransNotify struct {
	Amount      float64 `json:"amount"`
	FeeAmt      float64 `json:"feeAmt"`
	Mid         string  `json:"mid"`
	OrderNo     string  `json:"orderNo"`
	OrderStatus string  `json:"orderStatus"`
	PayeeInfo   struct {
		PayeeAccName string `json:"payeeAccName"`
		PayeeAccNo   string `json:"payeeAccNo"`
		PayeeMemID   string `json:"payeeMemID"`
	} `json:"payeeInfo"`
	PayerInfo struct {
		PayerAccName string `json:"payerAccName"`
		PayerAccNo   string `json:"payerAccNo"`
		PayerMemID   string `json:"payerMemID"`
	} `json:"payerInfo"`
	RespCode     string  `json:"respCode"`
	RespMsg      string  `json:"respMsg"`
	RespTime     string  `json:"respTime"`
	SandSerialNo string  `json:"sandSerialNo"`
	TransType    string  `json:"transType"`
	UserFeeAmt   float64 `json:"userFeeAmt"`
}

// 转账申请（会员转出）
func (c *SandeTransClient) TransferApply(orderNo, payerBizUserNo, payerName, payeeBizUserNo, payeeName, notifyUrl, frontUrl, orderAmt, userFeeAmt, orderTimeOut string) (error, *TransResp) {
	sanDe := util.SandAES{}
	key := sanDe.RandStr(16)

	param := c.TransferApplyParams(orderNo, payerBizUserNo, payerName, payeeBizUserNo, payeeName, notifyUrl, frontUrl, orderAmt, userFeeAmt, orderTimeOut)
	dataJson, err := json.Marshal(param)
	if err != nil {
		fmt.Println("sande_trace: marshal fail, err:", err)
		return err, nil
	}

	log.Log.Infof("sande_trace: dataStr:%s", string(dataJson))

	// 使用16位随机数 给data加密
	crypted := AesEncrypt(string(dataJson), key)
	data := base64.StdEncoding.EncodeToString(crypted)
	fmt.Println("#####crypted:", string(crypted))
	// 杉德公钥加密key
	param["encryptKey"], _ = FormEncryptKey(key, c.PublicKey)

	// 商户私钥做签名
	sign, err := FormSign(data, c.PrivateKey)
	if err != nil {
		return err, nil
	}

	param["sign"] = sign
	param["data"] = data
	//param["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	param["version"] = "1.0.0"
	param["signType"] = "SHA1WithRSA"
	param["encryptType"] = "AES"
	displayParam(param)

	DataByte, _ := json.Marshal(param)

	log.Log.Infof("sande_trace: userId:%s, orderId:%s, data:%s", payerBizUserNo, orderNo, string(DataByte))
	resp, err := util.Do(c.Domain, "/ceas.elec.trans.transfer.apply", string(DataByte))
	if err != nil {
		return err, nil
	}

	fmt.Println(err)
	fmt.Println(string(DataByte))
	d := make(map[string]interface{})
	if err := json.Unmarshal(resp, &d); err != nil {
		fmt.Println(err.Error())
		return err, nil
	}

	fmt.Println("杉德转账解析结果:" + string(resp))

	result := &SandeResp{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return err, nil
	}

	decrKey, err := util.RsaDecrypt(result.EncryptKey, c.PrivateKey)
	if err != nil {
		return err, nil
	}

	rData, err := base64.StdEncoding.DecodeString(result.Data)
	if err != nil {
		return err, nil
	}

	decrypted := AesDecrypt(rData, []byte(decrKey))
	log.Log.Infof("sandeBody_trace: 会员转账 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))

	res := &TransResp{}
	if err := json.Unmarshal(decrypted, res); err != nil {
		return err, nil
	}

	if res.ResponseStatus != "00" {
		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), nil
	}

	fmt.Printf("unmarshal info:%+v", result)

	return nil, res
}

func displayParam(fd map[string]interface{}) {
	for k, v := range fd {
		fmt.Println(k, "->", v)
		if k == "bizType" || k == "bizUserNo" || k == "idNo" || k == "idType" || k == "mobile" || k == "name" ||
			k == "nickName" || k == "notifyUrl" || k == "frontUrl" || k == "protocolNo" || k == "openAccountInfo" || k == "accountType" ||
			k == "orderAmt" || k == "payer" || k == "payee" || k == "userFeeAmt" || k == "orderTimeOut" {
			delete(fd, k)
		}
	}
}

type CloudAccount struct {
	BizUserNo string `json:"biz_user_no"`
	Name      string `json:"name"`
}

func (c *SandeTransClient) TransferApplyParams(orderNo, payerBizUserNo, payerName, payeeBizUserNo, payeeName, notifyUrl, frontUrl, orderAmt, userFeeAmt, orderTimeOut string) map[string]interface{} {
	paraMap := make(map[string]interface{})
	paraMap["bizType"] = "REALTIME"
	paraMap["accountType"] = "01"
	paraMap["orderAmt"] = orderAmt
	paraMap["frontUrl"] = frontUrl
	paraMap["payer"] = CloudAccount{
		BizUserNo: payerBizUserNo,
		Name:      payerName,
	}

	paraMap["payee"] = CloudAccount{
		BizUserNo: payeeBizUserNo,
		Name:      payeeName,
	}

	paraMap["mid"] = c.Mid
	paraMap["customerOrderNo"] = orderNo
	paraMap["userFeeAmt"] = userFeeAmt
	paraMap["orderTimeOut"] = orderTimeOut
	paraMap["notifyUrl"] = notifyUrl
	return paraMap
}
