package netease

import (
	"crypto/sha1"
	"fmt"
	"io"
)

type Key struct {
	AppKey    string
	AppSecret string
}

/* 构造访问凭证对象 */
func New(appKey string, appSecret string) *Key {
	key := Key{appKey, appSecret}
	return &key
}

/* 设置accessKey */
func (key *Key) SetAppKey(appKey string) {
	key.AppKey = appKey
}

/* 设置secretKey */
func (key *Key) SetSecretKey(appSecret string) {
	key.AppSecret = appSecret
}

/* 获取accessKey */
func (key *Key) GetAppKey() string {
	return key.AppKey
}

/* 获取secretKey */
func (key *Key) GetAppSecret() string {
	return key.AppSecret
}

/* 将appSecret、 nonce、 curTime 按照SHA-1加密算法生成 checkSum */
func (key *Key) GetCheckSum(nonce string, curTime string) string {
	value := key.GetAppSecret() + nonce + curTime
	
	ec := encode(value)
	return ec
}

/* 对字符串进行SHA1哈希 */
func encode(data string) string {
	t := sha1.New()
	io.WriteString(t, data)
	return fmt.Sprintf("%x", t.Sum(nil))
}

