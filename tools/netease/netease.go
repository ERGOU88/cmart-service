package netease

import (
	"cmart-service/server/global/consts"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

type NetEase struct {
	AppKey      string   `json:"app_key"`
	AppSecret   string   `json:"app_secret"`
}

func NewNetEaseCli(appKey, appSecret string) *NetEase {
	if appKey == "" || appSecret == "" {
		appKey = APP_KEY
		appSecret = APP_SECRET
	}
	
	return &NetEase{
		AppKey:    appKey,
		AppSecret: appSecret,
	}
}

const (
	APP_KEY    = "f85b4d3a8dbcc4e94d0459544918cad6"
	APP_SECRET = "0b69b4c109a1"
	// 自定义模版短信
	SEND_TEMPLATE_SMS_URL = "https://api.netease.im/sms/sendtemplate.action"
	// 验证码短信
	SEND_SMS_CODE_URL     = "https://api.netease.im/sms/sendcode.action"
	// 登录
	MODEL_ID_LOGIN = "19517366"
	// 账号相关短信模版ID
	MODEL_ID_ACCOUNT = "19517367"
	// 购买藏品短信模版ID
	MODEL_ID_PURCHASED = "19517368"
	// 预约藏品短信模版ID
	MODEL_ID_APPOINTMENT = "19512380"
	// 转赠/赠送 藏品短信模版ID
	MODEL_ID_TRANSFER = "19511429"
	// 空投藏品短信模版ID
	MODEL_ID_PARADROP = "19511429"
	// 优先购中签短信模版ID
	MODEL_ID_WIN_LOTTERY = "19511428"
	
	
	//// 账号相关短信模版ID
	//MODEL_ID_ACCOUNT     = "1475218"
	//// 购买藏品短信模版ID
	//MODEL_ID_PURCHASED   = "1475208"
	//// 预约藏品短信模版ID
	//MODEL_ID_APPOINTMENT = "1475206"
	//// 转赠藏品短信模版ID
	//MODEL_ID_TRANSFER    = "1475210"
)

type (
	BaseResponse struct {
		Code int    `json:"code"` // code	int	状态码
		Msg  string `json:"msg"`  // msg	String	错误信息
		Obj  int    `json:"obj"`  // 返回此次发送的sendid
	}
	
	requestSendSms struct {
		Mobiles     []string   `json:"mobiles"`
		Params      []string   `json:"params"`
		Templateid  string     `json:"templateid"`
	}
)

// 获取模版id
func (ne *NetEase) GetModelID(modelType string) string {
	switch modelType {
	case consts.ACCOUNT_LOGIN_OR_REG_TYPE, consts.BIND_BANK_ACCOUNT_TYPE:
		return MODEL_ID_LOGIN
	case consts.ACCOUNT_VERIFY_OLD_MOBILE_NUM, consts.ACCOUNT_CHANGE_MOBILE_NUM_TYPE, consts.ACCOUNT_CANCEL_TYPE:
		return MODEL_ID_ACCOUNT
	case consts.COLLECTION_APPOINTMENT_TYPE:
		return MODEL_ID_APPOINTMENT
	case consts.COLLECTION_PURCHASED_TYPE:
		return MODEL_ID_PURCHASED
	case consts.COLLECTION_TRANSFER_TYPE:
		return MODEL_ID_TRANSFER
	case consts.COLLECTION_PARADROP_TYPE:
		return MODEL_ID_PARADROP
	case consts.ADVANCE_PURCHASE_WIN_LOTTERY:
		return MODEL_ID_WIN_LOTTERY
	}
	
	return ""
}

func (ne *NetEase) SendSms(mobiles, params []string, modelType string) (*BaseResponse, error) {
	modelId := ne.GetModelID(modelType)
	if modelId == "" {
		return nil, errors.New("invalid modelType")
	}
	
	mobilesStr, _ := JsonFast.MarshalToString(mobiles)
	paramStr, _ := JsonFast.MarshalToString(params)
	// 构造POST请求，传入请求参数
	client := &http.Client{}
	values := url.Values{}
	values.Add("templateid", modelId)
	values.Add("mobiles", mobilesStr)
	values.Add("params", paramStr)
	fmt.Println(values.Encode())
	
	req, err := http.NewRequest("POST", SEND_TEMPLATE_SMS_URL, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, fmt.Errorf("Failed to new http request! error: %s", err.Error())
	}
	
	SetReqHeader(ne.AppKey, ne.AppSecret, req)
	
	fmt.Println(req)
	//执行请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to excute http request! error: %s", err.Error())
	}
	defer resp.Body.Close()
	
	// 解析返回数据
	respData, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("resp.Body:%s, Failed to get response data! error: %s", string(respData), err.Error())
	}
	
	fmt.Println(string(respData))
	
	var response BaseResponse
	if err = JsonFast.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("unmarshal fail, err:%s", err)
	}
	
	if response.Code != 200 {
		return &response, fmt.Errorf("code != 200, response:%+v", response)
	}
	
	return &response, nil
}

func (ne *NetEase) SendSmsCode(mobile, authCode, modelType string) (*BaseResponse, error) {
	modelId := ne.GetModelID(modelType)
	if modelId == "" {
		return nil, errors.New("invalid modelType")
	}
	
	// 构造POST请求，传入请求参数
	client := &http.Client{}
	values := url.Values{}
	values.Add("templateid", modelId)
	values.Add("mobile", mobile)
	values.Add("authCode", authCode)
	
	req, err := http.NewRequest("POST", SEND_SMS_CODE_URL, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, fmt.Errorf("Failed to new http request! error: %s", err.Error())
	}
	
	SetReqHeader(ne.AppKey, ne.AppSecret, req)
	
	fmt.Println(values.Encode())
	fmt.Println(req)
	//执行请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to excute http request! error: %s", err.Error())
	}
	defer resp.Body.Close()
	
	// 解析返回数据
	respData, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("resp.Body:%s, Failed to get response data! error: %s", string(respData), err.Error())
	}
	
	var response BaseResponse
	if err = JsonFast.Unmarshal(respData, &response); err != nil {
		return nil, fmt.Errorf("unmarshal fail, err:%s", err)
	}
	
	if response.Code != 200 {
		return &response, fmt.Errorf("code != 200, response:%+v", response)
	}
	
	return &response, nil
}
