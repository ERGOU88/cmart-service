package netease

import (
	jsoniter "github.com/json-iterator/go"
	"net/http"
	"strconv"
	"time"
	"crypto/rand"
	"encoding/hex"
)

var JsonFast = jsoniter.ConfigCompatibleWithStandardLibrary
var AuthKey *Key

func GetCheckSum(appKey, appSecret, md5, curTime string) string {
	if AuthKey == nil {
		AuthKey = &Key{AppKey: appKey, AppSecret: appSecret}
	}
	return AuthKey.GetCheckSum(md5, curTime)
}

func SetReqHeader(appKey, appSecret string, req *http.Request) {
	nonce := GenUUID32()
	curTimeStr := strconv.FormatInt(time.Now().Unix(), 10)
	if AuthKey == nil {
		AuthKey = &Key{AppKey: appKey, AppSecret: appSecret}
	}
	checkSum := AuthKey.GetCheckSum(nonce, curTimeStr)
	req.Header.Add("AppKey", appKey)
	req.Header.Add("Nonce", nonce)
	req.Header.Add("CurTime", curTimeStr)
	req.Header.Add("CheckSum", checkSum)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")
	
}

func SetReqHeaderJSON(appKey, appSecret string, req *http.Request) {
	nonce := GenUUID32()
	curTimeStr := strconv.FormatInt(time.Now().Unix(), 10)
	if AuthKey == nil {
		AuthKey = &Key{AppKey: appKey, AppSecret: appSecret}
	}
	checkSum := AuthKey.GetCheckSum(nonce, curTimeStr)
	req.Header.Add("APP_KEY", appKey)
	req.Header.Add("Nonce", nonce)
	req.Header.Add("CurTime", curTimeStr)
	req.Header.Add("CheckSum", checkSum)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")
}


func GenUUID32() string {
	uuid := make([]byte, 16)
	n, err := rand.Read(uuid)
	if n != len(uuid) || err != nil {
		return ""
	}
	// TODO: verify the two lines implement RFC 4122 correctly
	uuid[4] = 0x40 // version 4 Pseudo Random, see page 7
	uuid[8] = 0x80 // variant bits see page 5
	
	return hex.EncodeToString(uuid)
}
