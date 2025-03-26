package sandepay

import (
	"cmart-service/server/tools/sande/util"
	//"cmart-service/server/global/app/log"
	//blog "cmart-service/server/global/backend/log"
	utils "cmart-service/server/util"
	"crypto"
	"encoding/base64"
	"net/url"
	"sort"
	"strings"
	//"time"
	"fmt"
	
	//"crypto"
	"crypto/rsa"
	//"encoding/base64"
	//"io/ioutil"
	//"net/http"
	//"net/url"
	//"sort"
	//"strings"
	//"sync"
	//"time"
	//"fmt"
	//"encoding/json"
	//"errors"
)

type SandeCashClient struct {
	PublicKey      *rsa.PublicKey
	PrivateKey     *rsa.PrivateKey
	Domain         string
	Mid            string
}

// 杉德新收银台
func NewSandeCashClient(publicPath, privatePath, mid string, isProd bool) *SandeCashClient {
	domain := "https://sandcash-uat01.sand.com.cn"
	if isProd == true {
		domain = "https://sandcash.mixienet.com.cn"
	}
	
	pubKey := util.LoadPublicKey(publicPath)
	prvKey := util.LoadPrivateKey(privatePath)
	return &SandeCashClient{
		PublicKey: pubKey,
		PrivateKey: prvKey,
		Domain: domain,
		Mid: mid,
	}
}

func (c *SandeCashClient) DoRequest(method string, param map[string]string) (results string, err error) {
	//var buf io.Reader
	var p url.Values
	if param != nil {
		p, err = c.URLValues(param)
		if err != nil {
			return "", err
		}
		
		//buf = strings.NewReader(p.Encode())
	}
	
	return fmt.Sprintf("%s%s?%s", c.Domain, method, p.Encode()), err
}

func (c *SandeCashClient) URLValues(param map[string]string) (value url.Values, err error) {
	var p = url.Values{}
	p.Add("mer_no", c.Mid)
	p.Add("store_id", "000000")
	p.Add("sign_type", "RSA")
	p.Add("jump_scheme", "sandcash://scpay")
	p.Add("meta_option", `[{"s":"Android","n":"","id":"","sc":""},{"s":"IOS","n":"","id":"","sc":""}]`)
	p.Add("version", "10")
	//p.Add("notify_url", config.AppConfig.KouBeiNotifyUrl)
	//p.Add("timeout_express", consts.K_TIMEOUT)
	
	
	for key, value := range param {
		value = strings.TrimSpace(value)
		if len(value) > 0 {
			p.Add(key, value)
		}
	}
	
	sign, err := c.signWithPKCS1v15(p)
	if err != nil {
		return nil, err
	}
	
	
	p.Add("sign", sign)
	return p, nil
}

func (c *SandeCashClient) signWithPKCS1v15(param url.Values) (s string, err error) {
	if param == nil {
		param = make(url.Values, 0)
	}
	
	strArr := []string{"expire_time", "goods_name", "product_code", "clear_cycle", "sign", "jump_scheme", "meta_option", "extend_params"}
	var pList = make([]string, 0, 0)
	for key := range param {
		var value = strings.TrimSpace(param.Get(key))
		if len(value) > 0 && !c.in(key, strArr) {
			pList = append(pList, key+"="+value)
		}
	}
	sort.Strings(pList)
	var src = strings.Join(pList, "&")
	//model.Log.Debug("sign src:%s, privateKey:%s", src, privateKey)
	sig, err := util.SignSand(c.PrivateKey, src)
	if err != nil {
		return "", err
	}
	
	return sig, nil
}

func (c *SandeCashClient) in(target string, strArray []string) bool {
	if len(strArray) == 0 {
		return false
	}
	
	sort.Strings(strArray)
	index := sort.SearchStrings(strArray, target)
	if index < len(strArray) && strArray[index] == target {
		return true
	}
	
	return false
}


func verifyData(data []byte, signType, sign string, key []byte) (ok bool, err error) {
	sign = strings.Replace(sign, " ", "+", -1)
	signBytes, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return false, err
	}
	
	if signType == "RSA" {
		err = utils.VerifyPKCS1v15(string(data), string(signBytes), string(key), crypto.SHA1)
	} else {
		err = utils.VerifyPKCS1v15(string(data), string(signBytes), string(key), crypto.SHA256)
	}
	if err != nil {
		return false, err
	}
	
	return true, nil
}

func (c *SandeClient) signWithPKCS1v15(param url.Values, privateKey []byte, hash crypto.Hash) (s string, err error) {
	if param == nil {
		param = make(url.Values, 0)
	}
	
	var pList = make([]string, 0, 0)
	for key := range param {
		var value = strings.TrimSpace(param.Get(key))
		if len(value) > 0 {
			pList = append(pList, key+"="+value)
		}
	}
	sort.Strings(pList)
	var src = strings.Join(pList, "&")
	sig, err := utils.SignPKCS1v15([]byte(src), privateKey, hash)
	if err != nil {
		return "", err
	}
	
	s = base64.StdEncoding.EncodeToString(sig)
	return s, nil
}


