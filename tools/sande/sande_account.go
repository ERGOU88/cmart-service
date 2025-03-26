package sandepay

import (
	"bytes"
	"cmart-service/server/global/app/log"
	blog "cmart-service/server/global/backend/log"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"cmart-service/server/tools/sande/util"
	"strings"
	"errors"
	//"strings"
	"time"
)

type SandeClient struct {
	PublicKey      *rsa.PublicKey
	PrivateKey     *rsa.PrivateKey
	Domain         string
	Mid            string
}

func NewSandeAccountClient(publicPath, privatePath, mid string, isProd bool) *SandeClient {
	domain := "https://ceas-uat01.sand.com.cn/v4/elecaccount"
	if isProd == true {
		domain = "https://cap.sandpay.com.cn/v4/elecaccount"
	}

	pubKey := util.LoadPublicKey(publicPath)
	prvKey := util.LoadPrivateKey(privatePath)
	return &SandeClient{
		PublicKey: pubKey,
		PrivateKey: prvKey,
		Domain: domain,
		Mid: mid,
	}
}

type SandeResp struct {
	Data     string `json:"data"`
	Response CloudAccountResp `json:"response"`
	Sign        string `json:"sign"`
	SignType    string `json:"signType"`
	EncryptKey  string `json:"encryptKey"`
	EncryptType string `json:"encryptType"`
}

type CloudAccountResp struct {
	ResponseDesc    string `json:"responseDesc"`
	ResponseTime    string `json:"responseTime"`
	Mid             string `json:"mid"`
	SandSerialNo    string `json:"sandSerialNo"`
	ResponseStatus  string `json:"responseStatus"`
	CustomerOrderNo string `json:"customerOrderNo"`
	Version         string `json:"version"`
	ResponseCode    string `json:"responseCode"`
	Url             string `json:"url"`
	AccountList     []*AccountInfo `json:"accountList"`
}

type AccountInfo struct {
	AccountStatus string `json:"accountStatus"`
	AvailableBal  string `json:"availableBal"`
	FrozenBal     string `json:"frozenBal"`
	AccountName   string `json:"accountName"`
	AccountType   string `json:"accountType"`
}

// 杉德云账户接入
func (c *SandeClient) CloudAccount(orderNo, bizUserNo, bizType, notifyUrl, nickName, name, idType, idNo, mobile string) (error, string) {
	sanDe := util.SandAES{}
	key := sanDe.RandStr(16)

	param := c.Params(orderNo, bizUserNo, bizType, notifyUrl, nickName, name, idType, idNo, mobile)
	dataJson, err := json.Marshal(param)
	if err != nil {
		fmt.Println("sande_trace: marshal fail, err:", err)
		return err, ""
	}

	log.Log.Infof("sande_trace: dataStr:%s", string(dataJson))

	// 使用16位随机数 给data加密
	crypted := AesEncrypt(string(dataJson), key)
	data := base64.StdEncoding.EncodeToString(crypted)
	fmt.Println("#####crypted:", string(crypted))
	//ddata, _ := base64.StdEncoding.DecodeString(data)
	//decrypted := AesDecrypt(ddata, []byte(key))
	//fmt.Println("#####decrypted:%s", string(decrypted))


	//data, _ := FormData(param, key)
	// 杉德公钥加密key
	param["encryptKey"], _ = FormEncryptKey(key, c.PublicKey)

	//encryptKey, _ := param["encryptKey"]
	//fmt.Println("\r\nencryptKey:", encryptKey)
	//str, err := base64.StdEncoding.DecodeString(encryptKey.(string))
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Println("\r\nstr:", string(str))

	// 商户私钥 解密出加密key
	//decrKey, err := util.RsaDecrypt("LctAaFOwQbyNrwBF6rNNbISQzZLZx89S0g7Q7wFLSRq3VCL50wj0CwNKTXf++RBm2leiNCR0INCIVYcXsvv2qUFV2IH6T3SXGd1m4YTnQj+LjPTJN4Ud1aRqAx48ld+jE/orDCFBe5XZ9r35P5xAGM9C8HploZloqVGvE37uSkvnELxl64zlPrB0OnugBiCdQiHoDqrKGgDwCpz7JTU3Hr8VV0UOIna8JfyBzqoilFNkYTOuMd5rQHd+ZwXAmrbukK5PtWlwjK4szK9QvtvKsvZ3P/c3MoK3T172W7QON+bxe49tW2mODV+z//dXBDl/LqAwlXqI2dA+QtH40y3E4A==", c.PrivateKey)
	//if err != nil {
	//	return err
	//}
	//fmt.Println("#######################decrkey:", decrKey)

	// 商户私钥做签名
	sign, err := FormSign(data, c.PrivateKey)
	if err != nil {
		return err, ""
	}

	param["sign"] = sign
	param["data"] = data
	//param["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	param["version"] = "1.0.0"
	param["signType"] = "SHA1WithRSA"
	param["encryptType"] = "AES"
	display(param)

	//res := sanDe.EcbDecrypt([]byte(data), sanDe.Key)
	//fmt.Println("decrypt res:", res)

	DataByte, _ := json.Marshal(param)

	//fmt.Println("result:", string(DataByte))
	//if err := util.Verification(data, sign,  pubKey); err != nil {
	//	fmt.Println("verifycation fail, err:", err)
	//}
	//
	//res, err := sanDe.DecryptByAES(string(DataByte))
	//if err != nil {
	//	fmt.Println("decryptByAES fail, err:", err)
	//}

	//fmt.Println("res:", res)


	//str, err := util.RsaDecrypt(string(DataByte), prvKey)
	//fmt.Printf("str:%s, err:%s", str, err)
	log.Log.Infof("sande_trace: userId:%s, orderId:%s, data:%s", bizUserNo, orderNo, string(DataByte))
	resp, err := util.Do(c.Domain, "/ceas.elec.account.onekey.access", string(DataByte))
	if err != nil {
		return err, ""
	}

	fmt.Println(err)
	fmt.Println(string(DataByte))
	d := make(map[string]interface{})
	if err := json.Unmarshal(resp, &d); err != nil {
		fmt.Println(err.Error())
		return err, ""
	}

	fmt.Println("杉德回调解析结果:" + string(resp))

	result := &SandeResp{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return err, ""
	}

	decrKey, err := util.RsaDecrypt(result.EncryptKey, c.PrivateKey)
	if err != nil {
		return err, ""
	}

	rData, err := base64.StdEncoding.DecodeString(result.Data)
	if err != nil {
		return err, ""
	}

	decrypted := AesDecrypt(rData, []byte(decrKey))

	res := CloudAccountResp{}
	if err := json.Unmarshal(decrypted, &res); err != nil {
		return err, ""
	}

	if res.ResponseDesc != "成功" {
		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), ""
	}

	fmt.Printf("unmarshal info:%+v", result)

	log.Log.Infof("sandeBody_trace: 云账户一键接入 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))


	return nil, res.Url
}

// 杉德云账户协议签约
//func (c *SandeClient) CloudAccountProtocolSign(orderNo, bizUserNo, bizType, notifyUrl, nickName, name, idType, idNo, mobile string) (error, string) {
//	sanDe := util.SandAES{}
//	key := sanDe.RandStr(16)
//
//	param := c.Params(orderNo, bizUserNo, bizType, notifyUrl, nickName, name, idType, idNo, mobile)
//	dataJson, err := json.Marshal(param)
//	if err != nil {
//		fmt.Println("sande_trace: marshal fail, err:", err)
//		return err, ""
//	}
//
//	// 使用16位随机数 给data加密
//	crypted := AesEncrypt(string(dataJson), key)
//	data := base64.StdEncoding.EncodeToString(crypted)
//	fmt.Println("#####crypted:%s", string(crypted))
//	//ddata, _ := base64.StdEncoding.DecodeString(data)
//	//decrypted := AesDecrypt(ddata, []byte(key))
//	//fmt.Println("#####decrypted:%s", string(decrypted))
//
//
//	//data, _ := FormData(param, key)
//	// 杉德公钥加密key
//	param["encryptKey"], _ = FormEncryptKey(key, c.PublicKey)
//
//	//encryptKey, _ := param["encryptKey"]
//	//fmt.Println("\r\nencryptKey:", encryptKey)
//	//str, err := base64.StdEncoding.DecodeString(encryptKey.(string))
//	//if err != nil {
//	//	panic(err)
//	//}
//	//fmt.Println("\r\nstr:", string(str))
//
//	// 商户私钥 解密出加密key
//	//decrKey, err := util.RsaDecrypt("LctAaFOwQbyNrwBF6rNNbISQzZLZx89S0g7Q7wFLSRq3VCL50wj0CwNKTXf++RBm2leiNCR0INCIVYcXsvv2qUFV2IH6T3SXGd1m4YTnQj+LjPTJN4Ud1aRqAx48ld+jE/orDCFBe5XZ9r35P5xAGM9C8HploZloqVGvE37uSkvnELxl64zlPrB0OnugBiCdQiHoDqrKGgDwCpz7JTU3Hr8VV0UOIna8JfyBzqoilFNkYTOuMd5rQHd+ZwXAmrbukK5PtWlwjK4szK9QvtvKsvZ3P/c3MoK3T172W7QON+bxe49tW2mODV+z//dXBDl/LqAwlXqI2dA+QtH40y3E4A==", c.PrivateKey)
//	//if err != nil {
//	//	return err
//	//}
//	//fmt.Println("#######################decrkey:", decrKey)
//
//	// 商户私钥做签名
//	sign, err := FormSign(data, c.PrivateKey)
//	if err != nil {
//		return err, ""
//	}
//
//	param["sign"] = sign
//	param["data"] = data
//	param["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
//	param["version"] = "1.0.0"
//	param["signType"] = "SHA1WithRSA"
//	param["encryptType"] = "AES"
//	display(param)
//
//	//res := sanDe.EcbDecrypt([]byte(data), sanDe.Key)
//	//fmt.Println("decrypt res:", res)
//
//	DataByte, _ := json.Marshal(param)
//
//	//fmt.Println("result:", string(DataByte))
//	//if err := util.Verification(data, sign,  pubKey); err != nil {
//	//	fmt.Println("verifycation fail, err:", err)
//	//}
//	//
//	//res, err := sanDe.DecryptByAES(string(DataByte))
//	//if err != nil {
//	//	fmt.Println("decryptByAES fail, err:", err)
//	//}
//
//	//fmt.Println("res:", res)
//
//
//	//str, err := util.RsaDecrypt(string(DataByte), prvKey)
//	//fmt.Printf("str:%s, err:%s", str, err)
//
//	resp, err := util.Do(c.Domain, "/ceas.elec.account.protocol.sign", string(DataByte))
//	if err != nil {
//		return err, ""
//	}
//
//	fmt.Println(err)
//	fmt.Println(string(DataByte))
//	d := make(map[string]interface{})
//	if err := json.Unmarshal(resp, &d); err != nil {
//		fmt.Println(err.Error())
//		return err, ""
//	}
//
//	fmt.Println("杉德回调解析结果:" + string(resp))
//
//	result := &SandeResp{}
//	if err := json.Unmarshal(resp, &result); err != nil {
//		return err, ""
//	}
//
//	decrKey, err := util.RsaDecrypt(result.EncryptKey, c.PrivateKey)
//	if err != nil {
//		return err, ""
//	}
//
//	rData, err := base64.StdEncoding.DecodeString(result.Data)
//	if err != nil {
//		return err, ""
//	}
//
//	decrypted := AesDecrypt(rData, []byte(decrKey))
//
//	res := CloudAccountResp{}
//	if err := json.Unmarshal(decrypted, &res); err != nil {
//		return err, ""
//	}
//
//	if res.ResponseCode != "00000" {
//		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), ""
//	}
//
//	fmt.Printf("unmarshal info:%+v", result)
//
//	return nil, res.Url
//}

// 账户余额查询
func (c *SandeClient) AccountBalanceQuery(orderNo, bizUserNo, bizType string) (error, []*AccountInfo) {
	sanDe := util.SandAES{}
	key := sanDe.RandStr(16)

	param := c.QueryParams(orderNo, bizUserNo, bizType)
	dataJson, err := json.Marshal(param)
	if err != nil {
		fmt.Println("sande_trace: marshal fail, err:", err)
		return err, nil
	}

	// 使用16位随机数 给data加密
	crypted := AesEncrypt(string(dataJson), key)
	data := base64.StdEncoding.EncodeToString(crypted)
	fmt.Println("#####crypted:", string(crypted))
	//ddata, _ := base64.StdEncoding.DecodeString(data)
	//decrypted := AesDecrypt(ddata, []byte(key))
	//fmt.Println("#####decrypted:%s", string(decrypted))


	//data, _ := FormData(param, key)
	// 杉德公钥加密key
	param["encryptKey"], _ = FormEncryptKey(key, c.PublicKey)

	//encryptKey, _ := param["encryptKey"]
	//fmt.Println("\r\nencryptKey:", encryptKey)
	//str, err := base64.StdEncoding.DecodeString(encryptKey.(string))
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Println("\r\nstr:", string(str))

	// 商户私钥 解密出加密key
	//decrKey, err := util.RsaDecrypt("LctAaFOwQbyNrwBF6rNNbISQzZLZx89S0g7Q7wFLSRq3VCL50wj0CwNKTXf++RBm2leiNCR0INCIVYcXsvv2qUFV2IH6T3SXGd1m4YTnQj+LjPTJN4Ud1aRqAx48ld+jE/orDCFBe5XZ9r35P5xAGM9C8HploZloqVGvE37uSkvnELxl64zlPrB0OnugBiCdQiHoDqrKGgDwCpz7JTU3Hr8VV0UOIna8JfyBzqoilFNkYTOuMd5rQHd+ZwXAmrbukK5PtWlwjK4szK9QvtvKsvZ3P/c3MoK3T172W7QON+bxe49tW2mODV+z//dXBDl/LqAwlXqI2dA+QtH40y3E4A==", c.PrivateKey)
	//if err != nil {
	//	return err
	//}
	//fmt.Println("#######################decrkey:", decrKey)

	// 商户私钥做签名
	sign, err := FormSign(data, c.PrivateKey)
	if err != nil {
		return err, nil
	}

	param["sign"] = sign
	param["data"] = data
	param["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	param["version"] = "1.0.0"
	param["signType"] = "SHA1WithRSA"
	param["encryptType"] = "AES"
	display(param)

	//res := sanDe.EcbDecrypt([]byte(data), sanDe.Key)
	//fmt.Println("decrypt res:", res)

	DataByte, _ := json.Marshal(param)

	//fmt.Println("result:", string(DataByte))
	//if err := util.Verification(data, sign,  pubKey); err != nil {
	//	fmt.Println("verifycation fail, err:", err)
	//}
	//
	//res, err := sanDe.DecryptByAES(string(DataByte))
	//if err != nil {
	//	fmt.Println("decryptByAES fail, err:", err)
	//}

	//fmt.Println("res:", res)


	//str, err := util.RsaDecrypt(string(DataByte), prvKey)
	//fmt.Printf("str:%s, err:%s", str, err)

	resp, err := util.Do(c.Domain, "/ceas.elec.account.balance.query", string(DataByte))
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

	fmt.Println("杉德回调解析结果:" + string(resp))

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

	res := CloudAccountResp{}
	if err := json.Unmarshal(decrypted, &res); err != nil {
		return err, nil
	}

	if res.ResponseDesc != "成功" {
		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), nil
	}

	fmt.Printf("unmarshal info:%+v", result)
	log.Log.Infof("sandeBody_trace: 云账户余额查询 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))


	return nil, res.AccountList
}

//以下操作类型时返回：
//SET_PASSWORD 设置密码
//CHANGE_PASSWORD 修改密码
//ONE_STOP_REGISTER_ACCOUNT 一键开户
type PasswordInfo struct {
	PwdStatus     string        `json:"pwdStatus"`    // 00:未设置 01:已设置
}

//以下操作类型时返回：
//FILE_UPLOAD 附件上传
//ONE_STOP_REGISTER_ACCOUNT 一键开户
type FileInfo struct {
	FrontImgNo          string       `json:"frontImgNo"`          // 国徽面附件编号
	ReverseImgNo        string       `json:"reverseImgNo"`        // 人像面附件编号
}

type SignProtocolInfo struct {
	ProtocolNo          string       `json:"protocolNo"`          // 签约成功的协议编号
	SignStatus          string       `json:"signStatus"`          // 01：已签约 02：未签约 03：已解约 04: 已失效 99：初始状态
	AgreementNo         string       `json:"agreementNo"`         // 签约成功后杉德生成的签约编号
}

type CardInfo struct {
	RelatedCardNo      string        `json:"relatedCardNo"`       // 绑定成功的卡编号
	RelatedCardType    string        `json:"relatedCardType"`     // 关联卡类型 00:提现卡（缺省） 01:快捷提现卡
}

type VerifyInfo struct {
	VerifyBizType      string        `json:"verifyBizType"`       // 验证操作类型 FACE_VERIFY
	VerifyState        string        `json:"verifyState"`         // 验证状态 01 认证通过 00 认证失败
}

type ResultNotify struct {
	Mid           string       `json:"mid"`            // 杉德支付分配给接入商户的商户编号
	RespCode      string       `json:"respCode"`       // 响应码
	RespMsg       string       `json:"respMsg"`        // 响应描述
	RespTime      string       `json:"respTime"`       // 杉德系统处理完成时间 格式： yyyyMMddHHmmss
	OrderNo       string       `json:"orderNo"`        // 客户订单号
	BizType       string       `json:"bizType"`        // EGISTER_ACCOUNT 注册开户 BIND_BANK_CARD 绑定银行卡 SET_PASSWORD 设置密码 CHANGE_PASSWORD 修改密码 SIGN_PROTOCOL 协议签约 FILE_UPLOAD 附件上传 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约 RESETING_USER_PHONE_NUMBER 重置会员手机号 QUICK_BIND_REGISTER_ACCOUNT 快捷绑卡开户 CLOSE_ACCOUNT 销户 FACE_VERIFICATION 人脸验证
	MasterAccount string       `json:"masterAccount"`  // 云账户主账号
	BizUserNo     string       `json:"bizUserNo"`      // 会员编号
	UserInfo      *OpenAccountInfo `json:"userInfo"`   // 用户信息域
	PwdInfo       *PasswordInfo    `json:"pwdInfo"`
	FileInfo      *FileInfo         `json:"fileInfo"`
	SignProtocolInfo []*SignProtocolInfo   `json:"signProtocolInfo"`    // 以下操作类型时返回： SIGN_PROTOCOL 协议签约 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约
	CardInfo         *CardInfo           `json:"cardInfo"`            // 以下操作类型时返回： BIND_BANK_CARD 绑定银行卡 ONE_STOP_REGISTER_ACCOUNT 一键开户
	VerifyInfo       *VerifyInfo         `json:"verifyInfo"`          // 以下操作类型时返回： FACE_VERIFICATION 人脸验证
}
//// 杉德云账户结果异步回调
//func (c *SandeClient) ResultNotify() {
//	sanDe := util.SandAES{}
//	key := sanDe.RandStr(16)
//
//	param := c.Params(orderNo, bizUserNo, bizType, notifyUrl, nickName, name, idType, idNo, mobile)
//	dataJson, err := json.Marshal(param)
//	if err != nil {
//		fmt.Println("sande_trace: marshal fail, err:", err)
//		return err, ""
//	}
//
//	// 使用16位随机数 给data加密
//	crypted := AesEncrypt(string(dataJson), key)
//	data := base64.StdEncoding.EncodeToString(crypted)
//	fmt.Println("#####crypted:%s", string(crypted))
//	//ddata, _ := base64.StdEncoding.DecodeString(data)
//	//decrypted := AesDecrypt(ddata, []byte(key))
//	//fmt.Println("#####decrypted:%s", string(decrypted))
//
//
//	//data, _ := FormData(param, key)
//	// 杉德公钥加密key
//	param["encryptKey"], _ = FormEncryptKey(key, c.PublicKey)
//
//	//encryptKey, _ := param["encryptKey"]
//	//fmt.Println("\r\nencryptKey:", encryptKey)
//	//str, err := base64.StdEncoding.DecodeString(encryptKey.(string))
//	//if err != nil {
//	//	panic(err)
//	//}
//	//fmt.Println("\r\nstr:", string(str))
//
//	// 商户私钥 解密出加密key
//	//decrKey, err := util.RsaDecrypt("LctAaFOwQbyNrwBF6rNNbISQzZLZx89S0g7Q7wFLSRq3VCL50wj0CwNKTXf++RBm2leiNCR0INCIVYcXsvv2qUFV2IH6T3SXGd1m4YTnQj+LjPTJN4Ud1aRqAx48ld+jE/orDCFBe5XZ9r35P5xAGM9C8HploZloqVGvE37uSkvnELxl64zlPrB0OnugBiCdQiHoDqrKGgDwCpz7JTU3Hr8VV0UOIna8JfyBzqoilFNkYTOuMd5rQHd+ZwXAmrbukK5PtWlwjK4szK9QvtvKsvZ3P/c3MoK3T172W7QON+bxe49tW2mODV+z//dXBDl/LqAwlXqI2dA+QtH40y3E4A==", c.PrivateKey)
//	//if err != nil {
//	//	return err
//	//}
//	//fmt.Println("#######################decrkey:", decrKey)
//
//	// 商户私钥做签名
//	sign, err := FormSign(data, c.PrivateKey)
//	if err != nil {
//		return err, ""
//	}
//
//	param["sign"] = sign
//	param["data"] = data
//	param["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
//	param["version"] = "1.0.0"
//	param["signType"] = "SHA1WithRSA"
//	param["encryptType"] = "AES"
//	display(param)
//
//	//res := sanDe.EcbDecrypt([]byte(data), sanDe.Key)
//	//fmt.Println("decrypt res:", res)
//
//	DataByte, _ := json.Marshal(param)
//
//	//fmt.Println("result:", string(DataByte))
//	//if err := util.Verification(data, sign,  pubKey); err != nil {
//	//	fmt.Println("verifycation fail, err:", err)
//	//}
//	//
//	//res, err := sanDe.DecryptByAES(string(DataByte))
//	//if err != nil {
//	//	fmt.Println("decryptByAES fail, err:", err)
//	//}
//
//	//fmt.Println("res:", res)
//
//
//	//str, err := util.RsaDecrypt(string(DataByte), prvKey)
//	//fmt.Printf("str:%s, err:%s", str, err)
//
//	resp, err := util.Do(c.Domain, "/ceas.elec.account.balance.query", string(DataByte))
//	if err != nil {
//		return err, ""
//	}
//
//	fmt.Println(err)
//	fmt.Println(string(DataByte))
//	d := make(map[string]interface{})
//	if err := json.Unmarshal(resp, &d); err != nil {
//		fmt.Println(err.Error())
//		return err, ""
//	}
//
//	fmt.Println("杉德查询余下额度解析结果:" + string(resp))
//
//	result := &SandeResp{}
//	if err := json.Unmarshal(resp, &result); err != nil {
//		return err, ""
//	}
//
//	decrKey, err := util.RsaDecrypt(result.EncryptKey, c.PrivateKey)
//	if err != nil {
//		return err, ""
//	}
//
//	rData, err := base64.StdEncoding.DecodeString(result.Data)
//	if err != nil {
//		return err, ""
//	}
//
//	decrypted := AesDecrypt(rData, []byte(decrKey))
//
//	res := CloudAccountResp{}
//	if err := json.Unmarshal(decrypted, &res); err != nil {
//		return err, ""
//	}
//
//	if res.ResponseDesc != "成功" {
//		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), ""
//	}
//
//	fmt.Printf("unmarshal info:%+v", result)
//
//	return nil, res.Url
//}


func display(fd map[string]interface{}) {
	for k, v := range fd {
		fmt.Println(k, "->", v)
		if k == "bizType" || k == "bizUserNo" || k == "idNo" || k == "idType" || k == "mobile" || k == "name" ||
			k == "nickName" || k == "notifyUrl" || k == "protocolNo" || k == "openAccountInfo" || k == "accountType" {
			delete(fd, k)
		}
	}
}

type OpenAccountInfo struct {
	NickName  string   `json:"nickName"`
	Name      string   `json:"name"`
	IdType    string   `json:"idType"`
	IdNo      string   `json:"idNo"`
	Mobile    string   `json:"mobile"`
	ProtocolNo string  `json:"protocolNo"`
}

func (c *SandeClient) GenOpenAccountInfo(nickName, name, idType, idNo, mobile string) *OpenAccountInfo {
	return &OpenAccountInfo{
		NickName: nickName,
		IdType: idType,
		Name: name,
		IdNo: idNo,
		Mobile: mobile,
		ProtocolNo: "XY001",
	}
}

// bizType ACCOUNT_OPEN：账户开通（首次会员开户传送） ACCOUNT_PAGE：我的账户首页（已开户成功用户）
func (c *SandeClient) Params(orderNo, bizUserNo, bizType, notifyUrl, nickName, name, idType, idNo, mobile string) map[string]interface{} {
	paraMap := make(map[string]interface{})
	//todo:

	//if bizType == "ACCOUNT_OPEN" {
		//paraMap["openAccountInfo"] = c.GenOpenAccountInfo("收藏家121560281", "段杰枫", "01", "42900619921224007X", "13677110281")
		paraMap["openAccountInfo"] = c.GenOpenAccountInfo(nickName, name, idType, idNo, mobile)
	//}


	paraMap["mid"] = c.Mid
	paraMap["customerOrderNo"] = orderNo
	paraMap["bizUserNo"] = bizUserNo
	//paraMap["bizUserNo"] = "20000481_6"
	//paraMap["bizType"] = bizType
	paraMap["notifyUrl"] = notifyUrl
	return paraMap
}

// 查询余额参数
func (c *SandeClient) QueryParams(orderNo, bizUserNo, accountType string) map[string]interface{} {
	paraMap := make(map[string]interface{})
	paraMap["bizUserNo"] = bizUserNo
	paraMap["accountType"] = accountType
	paraMap["mid"] = c.Mid
	paraMap["customerOrderNo"] = orderNo
	return paraMap
}

// 查询开户信息参数
func (c *SandeClient) QueryAccountParams(orderNo, bizUserNo string) map[string]interface{} {
	paraMap := make(map[string]interface{})
	paraMap["bizUserNo"] = bizUserNo
	paraMap["mid"] = c.Mid
	paraMap["customerOrderNo"] = orderNo
	return paraMap
}

func (c *SandeClient) ModifyAccountParams(orderNo, bizUserNo, bizType, notifyUrl string) map[string]interface{} {
	paraMap := make(map[string]interface{})
	paraMap["bizType"] = bizType
	paraMap["bizUserNo"] = bizUserNo
	paraMap["mid"] = c.Mid
	paraMap["customerOrderNo"] = orderNo
	paraMap["notifyUrl"] = notifyUrl
	return paraMap
}

// 校验签名
func (c *SandeClient) VerifySign(data, sign string) error {
	return util.Verification(data, sign, c.PublicKey)
}

// 校验支付回调签名
func (c *SandeClient) VerifyNotifySign(data, sign string) error {
	return util.Verification(data, sign, c.PublicKey)
}

type QueryAccountResp struct {
	Data     string `json:"data"`
	Response QueryResp `json:"response"`
	Sign        string `json:"sign"`
	SignType    string `json:"signType"`
	EncryptKey  string `json:"encryptKey"`
	EncryptType string `json:"encryptType"`
}

type QueryResp struct {
	FaceStatus     string `json:"faceStatus"`
	IDType         string `json:"idType"`
	MasterAccount  string `json:"masterAccount"`
	MemberLevel    string `json:"memberLevel"`
	NickName       string `json:"nickName"`
	ResponseTime   string `json:"responseTime"`
	Mobile         string `json:"mobile"`
	BizUserNo      string `json:"bizUserNo"`
	UploadStatus   string `json:"uploadStatus"`
	Mid            string `json:"mid"`
	SandSerialNo   string `json:"sandSerialNo"`
	ResponseStatus string `json:"responseStatus"`
	IDNo           string `json:"idNo"`
	Version        string `json:"version"`
	ResponseCode   string `json:"responseCode"`
	AccountStatus  string `json:"accountStatus"`
	ResponseDesc   string `json:"responseDesc"`
	BankList       []struct {
		CardNo string `json:"cardNo"`
	} `json:"bankList"`
	Name            string `json:"name"`
	CustomerOrderNo string `json:"customerOrderNo"`
}

// 查询杉德云账户开户信息
func (c *SandeClient) QueryAccountInfo(orderNo, bizUserNo string) (error, *QueryResp) {
	sanDe := util.SandAES{}
	key := sanDe.RandStr(16)
	
	param := c.QueryAccountParams(orderNo, bizUserNo)
	dataJson, err := json.Marshal(param)
	if err != nil {
		fmt.Println("sande_trace: marshal fail, err:", err)
		return err, nil
	}
	
	log.Log.Infof("sande_trace: query account dataStr:%s", string(dataJson))
	
	// 使用16位随机数 给data加密
	crypted := AesEncrypt(string(dataJson), key)
	data := base64.StdEncoding.EncodeToString(crypted)
	fmt.Println("#####crypted:", string(crypted))
	//ddata, _ := base64.StdEncoding.DecodeString(data)
	//decrypted := AesDecrypt(ddata, []byte(key))
	//fmt.Println("#####decrypted:%s", string(decrypted))
	
	
	//data, _ := FormData(param, key)
	// 杉德公钥加密key
	param["encryptKey"], _ = FormEncryptKey(key, c.PublicKey)
	
	//encryptKey, _ := param["encryptKey"]
	//fmt.Println("\r\nencryptKey:", encryptKey)
	//str, err := base64.StdEncoding.DecodeString(encryptKey.(string))
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Println("\r\nstr:", string(str))
	
	// 商户私钥 解密出加密key
	//decrKey, err := util.RsaDecrypt("LctAaFOwQbyNrwBF6rNNbISQzZLZx89S0g7Q7wFLSRq3VCL50wj0CwNKTXf++RBm2leiNCR0INCIVYcXsvv2qUFV2IH6T3SXGd1m4YTnQj+LjPTJN4Ud1aRqAx48ld+jE/orDCFBe5XZ9r35P5xAGM9C8HploZloqVGvE37uSkvnELxl64zlPrB0OnugBiCdQiHoDqrKGgDwCpz7JTU3Hr8VV0UOIna8JfyBzqoilFNkYTOuMd5rQHd+ZwXAmrbukK5PtWlwjK4szK9QvtvKsvZ3P/c3MoK3T172W7QON+bxe49tW2mODV+z//dXBDl/LqAwlXqI2dA+QtH40y3E4A==", c.PrivateKey)
	//if err != nil {
	//	return err
	//}
	//fmt.Println("#######################decrkey:", decrKey)
	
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
	display(param)
	
	//res := sanDe.EcbDecrypt([]byte(data), sanDe.Key)
	//fmt.Println("decrypt res:", res)
	
	DataByte, _ := json.Marshal(param)
	
	//fmt.Println("result:", string(DataByte))
	//if err := util.Verification(data, sign,  pubKey); err != nil {
	//	fmt.Println("verifycation fail, err:", err)
	//}
	//
	//res, err := sanDe.DecryptByAES(string(DataByte))
	//if err != nil {
	//	fmt.Println("decryptByAES fail, err:", err)
	//}
	
	//fmt.Println("res:", res)
	
	
	//str, err := util.RsaDecrypt(string(DataByte), prvKey)
	//fmt.Printf("str:%s, err:%s", str, err)
	log.Log.Infof("sande_trace: userId:%s, orderId:%s, data:%s", bizUserNo, orderNo, string(DataByte))
	resp, err := util.Do(c.Domain, "/ceas.elec.member.info.query", string(DataByte))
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
	
	fmt.Println("杉德回调解析结果:" + string(resp))
	
	result := &QueryAccountResp{}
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
	
	res := &QueryResp{}
	if err := json.Unmarshal(decrypted, res); err != nil {
		return err, nil
	}
	
	if res.ResponseDesc != "成功" {
		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), nil
	}
	
	fmt.Printf("unmarshal info:%+v", result)
	
	log.Log.Infof("sandeBody_trace: 云账户信息查询 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))
	
	
	return nil, res
}

// 查询会员状态
type QueryStatusResp struct {
	Data     string `json:"data"`
	Response QueryStatus `json:"response"`
	Sign        string `json:"sign"`
	SignType    string `json:"signType"`
	EncryptKey  string `json:"encryptKey"`
	EncryptType string `json:"encryptType"`
}

type QueryStatus struct {
	FaceStatus     string `json:"faceStatus"`    // 01.已识别 00.未识别
	MemberStatus   string `json:"memberStatus"`  // 00 正常 01 冻结 02 未激活 09 销户 11 风控冻结
	MasterAccount  string `json:"masterAccount"`
	MemberRegisterDate string `json:"memberRegisterDate"`
	MemberLevel    string `json:"memberLevel"`
	PasswordSetupStatus string `json:"passwordSetupStatus"` // 00-未设置 01-已设置
	UploadStatus   string      `json:"uploadStatus"`        // 01.已上传 00.未上传
	
	NickName       string `json:"nickName"`
	ResponseTime   string `json:"responseTime"`
	Mobile         string `json:"mobile"`
	BizUserNo      string `json:"bizUserNo"`
	CloseAccountInfo struct {
		CloseAccountTime     string     `json:"closeAccountTime"`  // yyyyMMddHHmmss
		Remark               string     `json:"remark"`            // 销户时填写的备注
	} `json:"closeAccountInfo"`
	
	SandSerialNo   string `json:"sandSerialNo"`
	ResponseStatus string `json:"responseStatus"`
	ResponseCode   string `json:"responseCode"`
	ResponseDesc   string `json:"responseDesc"`
	CustomerOrderNo string `json:"customerOrderNo"`
}

// 查询杉德云账户会员状态
func (c *SandeClient) QueryAccountStatus(orderNo, bizUserNo string) (error, *QueryStatus) {
	sanDe := util.SandAES{}
	key := sanDe.RandStr(16)
	
	param := c.QueryAccountParams(orderNo, bizUserNo)
	dataJson, err := json.Marshal(param)
	if err != nil {
		fmt.Println("sande_trace: marshal fail, err:", err)
		return err, nil
	}
	
	log.Log.Infof("sande_trace: query account dataStr:%s", string(dataJson))
	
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
	display(param)
	
	DataByte, _ := json.Marshal(param)
	
	log.Log.Infof("sande_trace: userId:%s, orderId:%s, data:%s", bizUserNo, orderNo, string(DataByte))
	resp, err := util.Do(c.Domain, "/ceas.elec.member.status.query", string(DataByte))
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
	
	fmt.Println("杉德回调解析结果:" + string(resp))
	
	result := &QueryAccountResp{}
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
	
	res := &QueryStatus{}
	if err := json.Unmarshal(decrypted, res); err != nil {
		return err, nil
	}
	
	if res.ResponseDesc != "成功" {
		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), nil
	}
	
	fmt.Printf("unmarshal info:%+v", result)
	
	log.Log.Infof("sandeBody_trace: 云账户状态查询 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))
	
	
	return nil, res
}
//func FormData(paraMap map[string]interface{}, key string) (string, error) {
//
//	dataJson, err := json.Marshal(paraMap)
//	if err != nil {
//		return "", err
//	}
//	aes := util.SandAES{}
//	aes.Key = []byte(key)
//
//	data := aes.Encypt5(dataJson)
//	return data, nil
//}

type ModifyAccountResp struct {
	Data     string `json:"data"`
	Response ModifyResp `json:"response"`
	Sign        string `json:"sign"`
	SignType    string `json:"signType"`
	EncryptKey  string `json:"encryptKey"`
	EncryptType string `json:"encryptType"`
}

type ModifyResp struct {
	ResponseCode   string `json:"responseCode"`
	ResponseDesc   string `json:"responseDesc"`
	BizUserNo     string   `json:"bizUserNo"`
	AuthWay       string   `json:"authWay"`  // 验证资金操作意愿的方式
	PasswordUrl   string   `json:"passwordUrl"`
}
// https://open.sandpay.com.cn/product/detail/44241/44246/44404
// 可以通过该接口进行会员销户、冻结、解冻操作
// CLOSE－销户
// 默认为销户（为之后冻结解冻功能预留）
// FREEZE-冻结会员 UNFREEZE-解冻会员
func (c *SandeClient) ModifyAccountStatus(orderNo, bizUserNo, bizType, notifyUrl string) (error, string) {
	sanDe := util.SandAES{}
	key := sanDe.RandStr(16)
	
	param := c.QueryAccountParams(orderNo, bizUserNo)
	param["bizType"] = bizType
	param["notifyUrl"] = notifyUrl
	dataJson, err := json.Marshal(param)
	if err != nil {
		fmt.Println("sande_trace: marshal fail, err:", err)
		return err, ""
	}
	
	log.Log.Infof("sande_trace: modify account dataStr:%s", string(dataJson))
	
	// 使用16位随机数 给data加密
	crypted := AesEncrypt(string(dataJson), key)
	data := base64.StdEncoding.EncodeToString(crypted)
	fmt.Println("#####crypted:", string(crypted))
	//ddata, _ := base64.StdEncoding.DecodeString(data)
	//decrypted := AesDecrypt(ddata, []byte(key))
	//fmt.Println("#####decrypted:%s", string(decrypted))
	
	
	//data, _ := FormData(param, key)
	// 杉德公钥加密key
	param["encryptKey"], _ = FormEncryptKey(key, c.PublicKey)
	
	//encryptKey, _ := param["encryptKey"]
	//fmt.Println("\r\nencryptKey:", encryptKey)
	//str, err := base64.StdEncoding.DecodeString(encryptKey.(string))
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Println("\r\nstr:", string(str))
	
	// 商户私钥 解密出加密key
	//decrKey, err := util.RsaDecrypt("LctAaFOwQbyNrwBF6rNNbISQzZLZx89S0g7Q7wFLSRq3VCL50wj0CwNKTXf++RBm2leiNCR0INCIVYcXsvv2qUFV2IH6T3SXGd1m4YTnQj+LjPTJN4Ud1aRqAx48ld+jE/orDCFBe5XZ9r35P5xAGM9C8HploZloqVGvE37uSkvnELxl64zlPrB0OnugBiCdQiHoDqrKGgDwCpz7JTU3Hr8VV0UOIna8JfyBzqoilFNkYTOuMd5rQHd+ZwXAmrbukK5PtWlwjK4szK9QvtvKsvZ3P/c3MoK3T172W7QON+bxe49tW2mODV+z//dXBDl/LqAwlXqI2dA+QtH40y3E4A==", c.PrivateKey)
	//if err != nil {
	//	return err
	//}
	//fmt.Println("#######################decrkey:", decrKey)
	
	// 商户私钥做签名
	sign, err := FormSign(data, c.PrivateKey)
	if err != nil {
		return err, ""
	}
	
	param["sign"] = sign
	param["data"] = data
	//param["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	param["version"] = "1.0.0"
	param["signType"] = "SHA1WithRSA"
	param["encryptType"] = "AES"
	display(param)
	//
	//res := sanDe.EcbDecrypt([]byte(data), sanDe.Key)
	//fmt.Println("decrypt res:", res)
	
	DataByte, _ := json.Marshal(param)
	
	//fmt.Println("result:", string(DataByte))
	//if err := util.Verification(data, sign,  pubKey); err != nil {
	//	fmt.Println("verifycation fail, err:", err)
	//}
	//
	//res, err := sanDe.DecryptByAES(string(DataByte))
	//if err != nil {
	//	fmt.Println("decryptByAES fail, err:", err)
	//}
	
	//fmt.Println("res:", res)
	
	
	//str, err := util.RsaDecrypt(string(DataByte), prvKey)
	//fmt.Printf("str:%s, err:%s", str, err)
	log.Log.Infof("sande_trace: userId:%s, orderId:%s, data:%s", bizUserNo, orderNo, string(DataByte))
	resp, err := util.Do(c.Domain, "/ceas.elec.account.member.status.modify", string(DataByte))
	if err != nil {
		fmt.Println("request err:", err)
		return err, ""
	}
	
	fmt.Println(string(DataByte))
	//d := make(map[string]interface{})
	//if err := json.Unmarshal(resp, &d); err != nil {
	//	fmt.Println(err.Error())
	//	return err, ""
	//}
	//
	fmt.Println("杉德回调解析结果:" + string(resp))
	
	result := &ModifyAccountResp{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return err, ""
	}
	
	decrKey, err := util.RsaDecrypt(result.EncryptKey, c.PrivateKey)
	if err != nil {
		return err, ""
	}
	
	rData, err := base64.StdEncoding.DecodeString(result.Data)
	if err != nil {
		return err, ""
	}
	
	decrypted := AesDecrypt(rData, []byte(decrKey))
	
	resData := ModifyResp{}
	if err := json.Unmarshal(decrypted, &resData); err != nil {
		return err, ""
	}
	
	if resData.ResponseDesc != "成功" {
		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), ""
	}
	
	fmt.Printf("unmarshal info:%+v", result)
	
	log.Log.Infof("sandeBody_trace: 云账户状态管理 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))
	blog.Log.Infof("sandeBody_trace: 云账户状态管理 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))
	
	
	return nil, resData.PasswordUrl
}

func (c *SandeClient) ModifyAccountConfirm(orderNo, bizUserNo, oriCustomerOrderNo, smsCode string) (error, string) {
	sanDe := util.SandAES{}
	key := sanDe.RandStr(16)
	
	param := c.QueryAccountParams(orderNo, bizUserNo)
	param["oriCustomerOrderNo"] = oriCustomerOrderNo
	param["smsCode"] = smsCode
	dataJson, err := json.Marshal(param)
	if err != nil {
		fmt.Println("sande_trace: marshal fail, err:", err)
		return err, ""
	}
	
	log.Log.Infof("sande_trace: modify account dataStr:%s", string(dataJson))
	
	// 使用16位随机数 给data加密
	crypted := AesEncrypt(string(dataJson), key)
	data := base64.StdEncoding.EncodeToString(crypted)
	fmt.Println("#####crypted:", string(crypted))
	//ddata, _ := base64.StdEncoding.DecodeString(data)
	//decrypted := AesDecrypt(ddata, []byte(key))
	//fmt.Println("#####decrypted:%s", string(decrypted))
	
	
	//data, _ := FormData(param, key)
	// 杉德公钥加密key
	param["encryptKey"], _ = FormEncryptKey(key, c.PublicKey)
	
	//encryptKey, _ := param["encryptKey"]
	//fmt.Println("\r\nencryptKey:", encryptKey)
	//str, err := base64.StdEncoding.DecodeString(encryptKey.(string))
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Println("\r\nstr:", string(str))
	
	// 商户私钥 解密出加密key
	//decrKey, err := util.RsaDecrypt("LctAaFOwQbyNrwBF6rNNbISQzZLZx89S0g7Q7wFLSRq3VCL50wj0CwNKTXf++RBm2leiNCR0INCIVYcXsvv2qUFV2IH6T3SXGd1m4YTnQj+LjPTJN4Ud1aRqAx48ld+jE/orDCFBe5XZ9r35P5xAGM9C8HploZloqVGvE37uSkvnELxl64zlPrB0OnugBiCdQiHoDqrKGgDwCpz7JTU3Hr8VV0UOIna8JfyBzqoilFNkYTOuMd5rQHd+ZwXAmrbukK5PtWlwjK4szK9QvtvKsvZ3P/c3MoK3T172W7QON+bxe49tW2mODV+z//dXBDl/LqAwlXqI2dA+QtH40y3E4A==", c.PrivateKey)
	//if err != nil {
	//	return err
	//}
	//fmt.Println("#######################decrkey:", decrKey)
	
	// 商户私钥做签名
	sign, err := FormSign(data, c.PrivateKey)
	if err != nil {
		return err, ""
	}
	
	param["sign"] = sign
	param["data"] = data
	//param["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	param["version"] = "1.0.0"
	param["signType"] = "SHA1WithRSA"
	param["encryptType"] = "AES"
	display(param)
	//
	//res := sanDe.EcbDecrypt([]byte(data), sanDe.Key)
	//fmt.Println("decrypt res:", res)
	
	DataByte, _ := json.Marshal(param)
	
	//fmt.Println("result:", string(DataByte))
	//if err := util.Verification(data, sign,  pubKey); err != nil {
	//	fmt.Println("verifycation fail, err:", err)
	//}
	//
	//res, err := sanDe.DecryptByAES(string(DataByte))
	//if err != nil {
	//	fmt.Println("decryptByAES fail, err:", err)
	//}
	
	//fmt.Println("res:", res)
	
	
	//str, err := util.RsaDecrypt(string(DataByte), prvKey)
	//fmt.Printf("str:%s, err:%s", str, err)
	log.Log.Infof("sande_trace: userId:%s, orderId:%s, data:%s", bizUserNo, orderNo, string(DataByte))
	resp, err := util.Do(c.Domain, "/ceas.elec.account.member.modify.confirm", string(DataByte))
	if err != nil {
		fmt.Println("request err:", err)
		return err, ""
	}
	
	fmt.Println(string(DataByte))
	//d := make(map[string]interface{})
	//if err := json.Unmarshal(resp, &d); err != nil {
	//	fmt.Println(err.Error())
	//	return err, ""
	//}
	//
	fmt.Println("杉德回调解析结果:" + string(resp))
	
	result := &ModifyAccountResp{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return err, ""
	}
	
	decrKey, err := util.RsaDecrypt(result.EncryptKey, c.PrivateKey)
	if err != nil {
		return err, ""
	}
	
	rData, err := base64.StdEncoding.DecodeString(result.Data)
	if err != nil {
		return err, ""
	}
	
	decrypted := AesDecrypt(rData, []byte(decrKey))
	
	resData := ModifyResp{}
	if err := json.Unmarshal(decrypted, &resData); err != nil {
		return err, ""
	}
	
	log.Log.Infof("sandeBody_trace: 云账户状态管理 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))
	blog.Log.Infof("sandeBody_trace: 云账户状态管理 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))
	
	if resData.ResponseDesc != "成功" {
		return errors.New("request sande fail, err:" + result.Response.ResponseDesc), ""
	}
	
	fmt.Printf("unmarshal info:%+v", result)
	
	log.Log.Infof("sandeBody_trace: 云账户状态管理 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))
	blog.Log.Infof("sandeBody_trace: 云账户状态管理 请求报文data:%s, 商户订单:%s, 请求时间：%s, 返回报文:%s", string(dataJson), orderNo, time.Now().Format("2006-01-02 15:04:05"), string(decrypted))
	
	
	return nil, ""
}

func FormEncryptKey(key string, pubKey *rsa.PublicKey) (string, error) {

	return util.RsaEncrypt(key, pubKey)
}

func FormSign(data string, priKey *rsa.PrivateKey) (string, error) {
	return util.SignSand(priKey, data)
}

func Base64URLDecode(data string) ([]byte, error) {
	var missing = (4 - len(data)%4) % 4
	data += strings.Repeat("=", missing)
	res, err := base64.URLEncoding.DecodeString(data)
	fmt.Println("  decodebase64urlsafe is :", string(res), err)
	return base64.URLEncoding.DecodeString(data)
}

func Base64UrlSafeEncode(source []byte) string {
	// Base64 Url Safe is the same as Base64 but does not contain '/' and '+' (replaced by '_' and '-') and trailing '=' are removed.
	bytearr := base64.StdEncoding.EncodeToString(source)
	safeurl := strings.Replace(string(bytearr), "/", "_", -1)
	safeurl = strings.Replace(safeurl, "+", "-", -1)
	safeurl = strings.Replace(safeurl, "=", "", -1)
	return safeurl
}

func AesDecrypt(crypted, key []byte) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		fmt.Println("err is:", err)
	}
	blockMode := NewECBDecrypter(block)
	origData := make([]byte, len(crypted))
	blockMode.CryptBlocks(origData, crypted)
	origData = PKCS5UnPadding(origData)
	fmt.Println("source is :", origData, string(origData))
	return origData
}

func AesEncrypt(src, key string) []byte {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		fmt.Println("key error1", err)
	}
	if src == "" {
		fmt.Println("plain content empty")
	}
	ecb := NewECBEncrypter(block)
	content := []byte(src)
	content = PKCS5Padding(content, block.BlockSize())
	crypted := make([]byte, len(content))
	ecb.CryptBlocks(crypted, content)
	return crypted
}

func PKCS5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

func PKCS5UnPadding(origData []byte) []byte {
	length := len(origData)
	// 去掉最后一个字节 unpadding 次
	unpadding := int(origData[length-1])
	return origData[:(length - unpadding)]
}

type ecb struct {
	b         cipher.Block
	blockSize int
}

func newECB(b cipher.Block) *ecb {
	return &ecb{
		b:         b,
		blockSize: b.BlockSize(),
	}
}

type ecbEncrypter ecb

// NewECBEncrypter returns a BlockMode which encrypts in electronic code book
// mode, using the given Block.
func NewECBEncrypter(b cipher.Block) cipher.BlockMode {
	return (*ecbEncrypter)(newECB(b))
}
func (x *ecbEncrypter) BlockSize() int { return x.blockSize }
func (x *ecbEncrypter) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		//panic("crypto/cipher: input not full blocks")
		return
	}
	if len(dst) < len(src) {
		//panic("crypto/cipher: output smaller than input")
		return
	}
	for len(src) > 0 {
		x.b.Encrypt(dst, src[:x.blockSize])
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}

type ecbDecrypter ecb

// NewECBDecrypter returns a BlockMode which decrypts in electronic code book
// mode, using the given Block.
func NewECBDecrypter(b cipher.Block) cipher.BlockMode {
	return (*ecbDecrypter)(newECB(b))
}
func (x *ecbDecrypter) BlockSize() int { return x.blockSize }
func (x *ecbDecrypter) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		//panic("crypto/cipher: input not full blocks")
		return
	}
	if len(dst) < len(src) {
		//panic("crypto/cipher: output smaller than input")
		return
	}
	for len(src) > 0 {
		x.b.Decrypt(dst, src[:x.blockSize])
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}
