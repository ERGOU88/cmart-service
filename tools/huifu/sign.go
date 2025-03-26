package huifu

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const (
	signURL   = "http://127.0.0.1:8080/hfpcfca/cfca/makeSign"
	verifyURL = "http://127.0.0.1:8080/hfpcfca/cfca/verifySign"
)

type SignRequest struct {
	Data   string `json:"data"`
	Params string `json:"params"`
}

type SignRequestData struct {
	PfxFileName   string `json:"pfx_file_name"`
	PfxFilePwd    string `json:"pfx_file_pwd"`
	RsaPrivateKey string `json:"rsa_private_key"`
}

type SignResponse struct {
	RespCode   string `json:"resp_code"`
	RespDesc   string `json:"resp_desc"`
	SignType   string `json:"sign_type"`
	CheckValue string `json:"check_value"`
	JsonData   string `json:"json_data"`
	RsaSign    string `json:"rsa_sign"`
	RsaData    string `json:"rsa_data"`
	MerCustId  string `json:"mer_cust_id"`
	Version    string `json:"version"`
}

// Sign 加密https://api.cloudpnr.com/hfpay/introduceAppplus.html#id12
func (svc *HuifuPay) Sign(params interface{}) (signData *SignResponse, err error) {
	paramsStr, err := json.Marshal(&params)
	if err != nil {
		return nil, err
	}
	dataStr, err := json.Marshal(&SignRequestData{
		PfxFileName:   svc.PfxFileName,
		PfxFilePwd:    svc.PfxPass,
		RsaPrivateKey: "",
	})
	//data, err := json.Marshal(&SignRequest{
	//	Data:   string(dataStr),
	//	Params: string(paramsStr),
	//})
	//if err != nil {
	//	return
	//}
	formData := url.Values{}
	formData.Set("data", string(dataStr))
	formData.Set("params", string(paramsStr))
	resp, err := http.PostForm(signURL, formData)
	if err != nil {
		fmt.Println("发送POST请求时出错:", err)
		return
	}

	defer resp.Body.Close()
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	err = json.Unmarshal(respData, &signData)
	if err != nil {
		return nil, err
	}
	return
}

type VerifyRequest struct {
	CertFile   string `json:"cert_file"`
	CheckValue string `json:"check_value"`
}

type VerifyResponse struct {
	RespCode string `json:"resp_code"`
	RespDesc string `json:"resp_desc"`
	SignType string `json:"sign_type"`
	Params   string `json:"params"`
}

// Verify 调解密接口解密
func (svc *HuifuPay) Verify(checkValue string, result interface{}) (err error) {

	params, err := json.Marshal(&VerifyRequest{
		CertFile:   svc.CertFile,
		CheckValue: checkValue,
	})
	if err != nil {
		return
	}
	formData := url.Values{}
	formData.Set("params", string(params))
	resp, err := http.PostForm(verifyURL, formData)
	if err != nil {
		fmt.Println("发送POST请求时出错:", err)
		return
	}

	defer resp.Body.Close()
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	var response VerifyResponse
	err = json.Unmarshal(respData, &response)
	if err != nil {
		return
	}
	err = json.Unmarshal([]byte(response.Params), &result)
	return
}
