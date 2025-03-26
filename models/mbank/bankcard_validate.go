package mbank

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	gourl "net/url"
	"strings"
	"time"
	"errors"
	"cmart-service/server/global/app/log"
)

/*
{
    "msg": "成功",
    "code": 200,
    "taskNo": "04646996064764611663",
    "data": {
        "result": 0,  // 验证结果  0：一致；1：不一致；2：卡状态异常
        "msg": "一致", // 验证结果描述
        "bank_info": { // 银行卡信息，只有当验证一致或不一致时返回
            "bank": "工商银行", //银行名称
            "abbreviation": "ICBC", //银行英文简写
            "province": "湖南", //银行卡开户省
            "city": "永州",  // 银行卡开户市
            "card_name": "牡丹卡普卡", //银行卡名称
            "type": "借记卡", // 银行卡类型
            "card_digits": 19, //银行卡号长度
            "weburl": "www.icbc.com.cn", //银行官方网站
            "logo": "https://img.jumdata.com/bankcard/logo/ICBC.png", //银行logo网址，部分银行不返回该字段
            "tel": "95588", //银行官方客服电话
            "isLuhn": true, //是否支持luhn校验
            "card_bin": "621226", //银行卡bin码
             "bin_digits": 6 // 银行卡bin码长度
        }
    }
}
*/
type BankValidateResp struct {
	Msg    string `json:"msg"`
	Code   int    `json:"code"`
	TaskNo string `json:"taskNo"`
	Data   struct {
		Result   int    `json:"result"`
		Msg      string `json:"msg"`
		BankInfo struct {
			Bank         string `json:"bank"`
			Abbreviation string `json:"abbreviation"`
			Province     string `json:"province"`
			City         string `json:"city"`
			CardName     string `json:"card_name"`
			Type         string `json:"type"`
			CardDigits   int    `json:"card_digits"`
			Weburl       string `json:"weburl"`
			Logo         string `json:"logo"`
			Tel          string `json:"tel"`
			IsLuhn       bool   `json:"isLuhn"`
			CardBin      string `json:"card_bin"`
			BinDigits    int    `json:"bin_digits"`
		} `json:"bank_info"`
	} `json:"data"`
}

func calcAuthorization(source string, secretId string, secretKey string) (auth string, datetime string, err error) {
	timeLocation, _ := time.LoadLocation("Etc/GMT")
	datetime = time.Now().In(timeLocation).Format("Mon, 02 Jan 2006 15:04:05 GMT")
	fmt.Printf("timeLocation:%+v, dateTime:%s", timeLocation, datetime)
	signStr := fmt.Sprintf("x-date: %s\nx-source: %s", datetime, source)
	
	// hmac-sha1
	mac := hmac.New(sha1.New, []byte(secretKey))
	mac.Write([]byte(signStr))
	sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	
	auth = fmt.Sprintf("hmac id=\"%s\", algorithm=\"hmac-sha1\", headers=\"x-date x-source\", signature=\"%s\"",
		secretId, sign)
	
	return auth, datetime, nil
}

func urlencode(params map[string]string) string {
	var p = gourl.Values{}
	for k, v := range params {
		p.Add(k, v)
	}
	return p.Encode()
}

const (
	APP_CODE = "cf04a706130645149e27d50ba57d271a"
)
func (m *BankModel) ValidateBankCard(bankCardNo, idCardNum, mobileNum, realName string) (*BankValidateResp, error)  {
	// 请求方法
	method := "POST"
	// 请求头
	headers := map[string]string{"Authorization": "APPCODE " + APP_CODE}
	
	// 查询参数
	queryParams := make(map[string]string)
	
	// body参数
	bodyParams := make(map[string]string)
	bodyParams["bankcard_number"] = bankCardNo
	bodyParams["name"] = realName
	
	if idCardNum != "" {
		bodyParams["idcard_number"] = idCardNum
	}
	
	if mobileNum != "" {
		bodyParams["mobile_number"] = mobileNum
	}
	// url参数拼接
	url := "https://jmbank.market.alicloudapi.com/bankcard/validate"
	if len(queryParams) > 0 {
		url = fmt.Sprintf("%s?%s", url, urlencode(queryParams))
	}
	
	bodyMethods := map[string]bool{"POST": true, "PUT": true, "PATCH": true}
	var body io.Reader = nil
	if bodyMethods[method] {
		body = strings.NewReader(urlencode(bodyParams))
		fmt.Println(body)
		headers["Content-Type"] = "application/x-www-form-urlencoded"
	}
	
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	
	request, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	
	for k, v := range headers {
		request.Header.Set(k, v)
	}
	
	fmt.Println(request)
	
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	
	bodyBytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	log.Log.Errorf("body:%s", string(bodyBytes))
	
	
	info := &BankValidateResp{}
	if err := json.Unmarshal(bodyBytes, info); err != nil {
		return nil, err
	}
	
	if info.Code != 200 {
		return info, errors.New("bank validate fail")
	}
	
	return info, nil
}
