package epay

import (
	"bytes"
	"cmart-service/server/global/app/log"
	"github.com/go-pay/gopay"
	"io/ioutil"
	"time"

	//"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	//"io/ioutil"
	"net/http"
	"strconv"

	//"net/url"
	"sort"
	"strings"
	//"time"
	"errors"
)

type EPay struct {
	apiDomain  string
	client     *http.Client
	secret     string
	merchantId string
}

func NewPayClient(apiDomain, secret, merchantId string) (client *EPay) {
	client = &EPay{}
	if apiDomain == "" {
		apiDomain = "https://api.woocpay.com"
	}

	client.client = http.DefaultClient
	client.secret = secret
	client.apiDomain = apiDomain
	client.merchantId = merchantId
	return client
}

func (pay *EPay) doRequest(method string, param PayParam, results interface{}) error {
	var err error
	var b []byte
	if param != nil {
		b, err = pay.GetReqParams(param)
		if err != nil {
			return err
		}

		//buf = strings.NewReader(p.Encode())
	}

	fmt.Println(string(b))

	//d := strings.ReplaceAll(string(b), "/", "\\/")
	//fmt.Println("\r\b d:", d)
	req, err := http.NewRequest(method, fmt.Sprintf("%s/%s", pay.apiDomain, param.APIName()),  bytes.NewBufferString(string(b)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json;charset=utf-8")

	fmt.Println(req)

	pay.client.Timeout = 5 * time.Second
	resp, err := pay.client.Do(req)
	if resp != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return err
	}

	//fmt.Println(resp)

	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	fmt.Println(string(data))
	//body := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf\xef\xbb\xbf")) // Or []byte{239, 187, 191, 239, 187, 191}
	//fmt.Println("\nresp:", data)


	if err = json.Unmarshal(data, results); err != nil {
		return err
	}

	fmt.Println("unmarshal success, result:", results)

	return err
}

func Json2map(data []byte) (s map[string]interface{}, err error) {
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (pay *EPay) GetReqParams(param PayParam) (b []byte, err error) {
	b, err = pay.signWithMd5(param.Params())
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (pay *EPay) CheckSign(mp gopay.BodyMap, sign string) (bool, error) {
	//mp := make(map[string]interface{}, 0)
	//if err := json.Unmarshal([]byte(msg), &mp); err != nil {
	//	return false, err
	//}

	for key := range mp {
		//fmt.Println("\r\nkey:", key)
		val := mp[key]
		if val == "" {
			delete(mp, key)
		}

		if key == "sign" {
			delete(mp, key)
		}
	}

	mp["api_token"] = pay.secret
	src, _ := json.Marshal(mp)
	log.Log.Infof("epay_trace: src %s", string(src))
	md5sum := md5.New()
	md5sum.Write(src)

	svcSign := strings.ToUpper(hex.EncodeToString(md5sum.Sum([]byte(nil))))
	if svcSign != sign {
		return false, errors.New("sign not match, svcSign:" + svcSign + ",sign:" + sign)
	}

	return true, nil
}

func (pay *EPay) signWithMd5(mp map[string]interface{}) (s []byte, err error) {
	for key := range mp {
		//fmt.Println("\r\nkey:", key)
		val := mp[key]
		if val == "" {
			delete(mp, key)
		}
	}

	mp["api_token"] = pay.secret
	src, _ := json.Marshal(mp)
	fmt.Println("src:", string(src))


	str := strings.ReplaceAll(string(src), "/", "\\/")
	fmt.Println("\r\nstr:", str)
	md5sum := md5.New()
	md5sum.Write([]byte(str))

	sign := strings.ToUpper(hex.EncodeToString(md5sum.Sum([]byte(nil))))
	mp["sign"] = sign
	delete(mp, "api_token")

	res, _ := json.Marshal(mp)
	return res, nil
}

type escapeString string

func (esc escapeString) MarshalJSON() ([]byte, error) {
	return []byte(strconv.QuoteToASCII(string(esc))), nil
}

func (pay *EPay) in(target string, strArray []string) bool {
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
