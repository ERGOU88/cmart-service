package blockchain

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"github.com/parnurzeal/gorequest"
	"io/ioutil"
	"log"
	"time"
)

const (
	APP_ID  = "Jp8OTFKeqBa5"
	APP_KEY = "JUQlbNVKjn8LE7Sp"

	//// 发行商用户信息
	//DEVELOP_USER_ID     = "666666"
	//DEVELOP_USER_HASH   = "SHU3a6e201c7d5ec7a3765dabfd597c4b187160c8a26d816d3f9270e1b0113cdc7c"
	//DEVELOP_USER_SECRET = "LuUwERqsKgnRaRBa"
	//DEVELOP_NAME        = "上海博物馆"
	//
	//// 系统账号[上海博物馆 馆藏]用户信息
	//SYSTEM_USER_ID      = "888888"
	//SYSTEM_USER_HASH    = "SHU2294a333ca6ed2e0696af5513d42c191a58759f78c80ffb36c7891a693ed6456"
	//SYSTEM_USER_SECRET  = "7eNJNX5f695Zhthk"
	//SYSTEM_USER_NAME    = "上海博物馆数字藏品馆"
	// 发行商ANIMETA 用户信息 todo
	DEVELOP_USER_ID     = "666666"
	DEVELOP_USER_HASH   = "0x5e6632dccf7ebdea07a876050e435b54749cd33b"
	DEVELOP_USER_SECRET = "htl8nxl6mxgwqs7c"
	DEVELOP_NAME        = "京华数藏"
	
	// 系统账号[上海博物馆 馆藏]用户信息
	SYSTEM_USER_ID      = "888888"
	SYSTEM_USER_HASH    = "0x7e11eeda08753ff409c132e94dec97202f8ce66c"
	SYSTEM_USER_SECRET  = "mtky5gc1jmujxaxt"
	SYSTEM_USER_NAME    = "首都博物馆数字藏品馆"
)

var JsonFast = jsoniter.ConfigCompatibleWithStandardLibrary

// 生成签名
func BuildSign(uri, appId, appKey string, t int64) string {
	return Md5(fmt.Sprintf("%sapp_id=%stimestamp=%d%s", uri, appId, t, appKey))
}

func Md5(str string) string {
	data := []byte(str)
	hash := md5.New()
	hash.Write(data)
	md := hash.Sum(nil)
	mdStr := hex.EncodeToString(md)
	return mdStr
}

// 生成请求url todo:
func GenRequestUrl(host, uri string) string {
	return fmt.Sprintf("%s%s", host, uri)
}

type NftTokenParam struct {
	No        string     `json:"no"`             // 商品唯一编号例：SHM2001#888/1000
	Name      string     `json:"name"`           // 商品名称
	Creator   string     `json:"creator"`        // 创作者
	Platform  string     `json:"platform"`       // 发行平台
	Detail    string     `json:"detail"`         // 商品文字介绍
	Image     string     `json:"image"`          // 商品封面图
	Source    string     `json:"source"`         // 商品资源 图片/视频/音频/3d模型
	Type      int        `json:"type"`           // 1:图片 2:2D 3:3D 4:音频 5:视频 |
	SaleTime  int        `json:"sale_time"`      // 发售时间戳
	Extend    string     `json:"extend"`         // 拓展字段
	Price     int        `json:"price"`          // RMB单位（分）
}

// 生成nft token
func GenNftToken(params *NftTokenParam) string {
	bts, _ := JsonFast.Marshal(params)
	return base64.StdEncoding.EncodeToString(bts)
}

// post请求
func HttpPostBody(url string, msg map[string]interface{}) ([]byte, error) {
	request := gorequest.New()
	resp, body, errs := request.Post(url).Timeout(4 * time.Second).Type("multipart").SendMap(msg).End()
	log.Printf("resp:%+v", resp)
	if errs != nil {
		log.Printf("bc_trace: request err:%+v, body:%s", errs, body)
		return nil, errs[0]
	}
	//
	//if resp.Status != "200" {
	//	return nil, errors.New("request error  status:" + resp.Status)
	//}
	
	return ioutil.ReadAll(resp.Body)
}

// get请求
func HttpGet(url string, msg map[string]interface{}) ([]byte, error) {
	request := gorequest.New()
	resp, body, errs := request.Get(url).Type("multipart").SendMap(msg).End()
	if errs != nil {
		log.Printf("bc_trace: request err:%+v, body:%s", errs, body)
		return nil, errs[0]
	}
	
	return ioutil.ReadAll(resp.Body)
}
