package huifu

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"time"
)

type HuifuPay struct {
	Host        string //请求域名
	MerCustID   string //商户号
	PfxFileName string //pfx证书路径
	PfxPass     string //pfx密码
	CertFile    string //解密证书
}

func NewHuifuPay(host, merCustID, pfxFile, pass, certFile string) *HuifuPay {
	return &HuifuPay{
		Host:        host,
		MerCustID:   merCustID,
		PfxFileName: pfxFile,
		PfxPass:     pass,
		CertFile:    certFile,
	}
}
func orderData() string {
	return time.Now().Format("20060102")
}

func genIMEI() string {
	// 创建MD5哈希对象
	hash := md5.New()

	// 将字符串转换为字节数组并计算哈希值
	hash.Write([]byte(fmt.Sprintf("%d", time.Now().Unix())))

	// 获取哈希值的字节数组
	hashBytes := hash.Sum(nil)

	// 将字节数组转换为十六进制字符串
	var desBt = make([]byte, 32)
	hex.Encode(desBt, hashBytes)
	return string(desBt[:16])
}
