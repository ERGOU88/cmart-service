package util

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"io/ioutil"
	"strings"
)

func LoadPrivateKey(pemPath string) *rsa.PrivateKey {

	key, _ := ioutil.ReadFile(pemPath)
	block, _ := pem.Decode(key)
	if block == nil {
		return nil
	}
	p, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil
	} else {
		pk := p.(*rsa.PrivateKey)
		keyBytes, err := x509.MarshalPKCS8PrivateKey(pk)
		if err != nil {
			return pk
		}
		pemBlock := pem.Block{
			Type:  "PRIVATE KEY",
			Bytes: keyBytes,
		}
		keyBody := string(pem.EncodeToMemory(&pemBlock))

		fmt.Println(keyBody)
		fmt.Println("============================== PRIVATE KEY  私钥===================")
		return pk
	}
	return nil
}

func LoadPrivateKeyBody(pemPath string) string {
	key, _ := ioutil.ReadFile(pemPath)
	block, _ := pem.Decode(key)
	if block == nil {
		return ""
	}
	//p, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	//if err != nil {
	//	return ""
	//} else {
	//	pk := p.(*rsa.PrivateKey)
	//	keyBytes, err := x509.MarshalPKCS8PrivateKey(pk)
	//	if err != nil {
	//		fmt.Println(err)
	//		return ""
	//	}
	//	keyBody := string(keyBytes)
	//
	body := base64.StdEncoding.EncodeToString(block.Bytes)
	fmt.Println(body)
	fmt.Println("============================== PRIVATE KEY  私钥===================")
	//	return keyBody
	//}
	return body
}

func LoadPublicKey(pemPath string) *rsa.PublicKey {
	key, _ := ioutil.ReadFile(pemPath)
	block, _ := pem.Decode(key)
	if block == nil {
		return nil
	}

	certBody, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil
	}
	publicKeyDer, err := x509.MarshalPKIXPublicKey(certBody.PublicKey)
	if err != nil {
		fmt.Print(err.Error())
		return nil
	}
	publickeyBlock := pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyDer,
	}
	publicKeyPem := string(pem.EncodeToMemory(&publickeyBlock))
	fmt.Println(publicKeyPem)
	fmt.Println("============================== PUBLIC KEY ===================")
	pb := certBody.PublicKey.(*rsa.PublicKey)
	return pb
}

func LoadPublicKeyBody(pemPath string) string {
	key, _ := ioutil.ReadFile(pemPath)
	block, _ := pem.Decode(key)
	if block == nil {
		return ""
	}

	body := base64.StdEncoding.EncodeToString(block.Bytes)
	fmt.Println(body)
	fmt.Println("============================== PUBLIC KEY ===================")
	return body
}

func GetPublicKey(certPath string) (publicKey *rsa.PublicKey) {
	certContent, _ := ioutil.ReadFile(certPath)
	fmt.Println("\r\ncerContent:", string(certContent))
	//certSlc, errCert := base64.StdEncoding.DecodeString(string(certContent))
	//if errCert != nil {
	//	panic(errCert)
	//	return
	//}
	//if errCert != nil {
	//	return
	//}
	certDecode, _ := pem.Decode(certContent)
	fmt.Println("\r\ncerDecode:", certDecode)
	fmt.Println("\r\ncerDecode.Btes:", certDecode.Bytes)
	x509Cert, err := x509.ParseCertificate(certDecode.Bytes)
	if err != nil {
		fmt.Println("\r\n parsecertificate fail, err:", err)
		return nil
	}
	//解析支付宝公钥证书内容
	//if pub, ok := x509Cert.PublicKey.(*rsa.PublicKey); ok {
	//	publicKeybyte := x509.MarshalPKCS1PublicKey(pub)
	//	publicKeyString := base64.StdEncoding.EncodeToString(publicKeybyte)
	//	fmt.Println(publicKeyString)
	//}

	//通过rsa.VerifyPKCS1v15验签需要此参数
	fmt.Println(x509Cert.PublicKey.(*rsa.PublicKey))
	fmt.Println("\r\n============================== PUBLIC KEY ===================")
	return x509Cert.PublicKey.(*rsa.PublicKey)
}

// 签名
func SignSand(privateKey *rsa.PrivateKey, data string) (string, error) {

	h := crypto.SHA1.New()
	h.Write([]byte(data))

	sign, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA1, h.Sum(nil))
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(sign), err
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

func SandVerification(data, signature []byte, publicKey *rsa.PublicKey) error {
	hash := crypto.SHA1
	if !hash.Available() {
		return fmt.Errorf("crypto: requested hash function (%s) is unavailable", hash.String())
	}

	h := hash.New()
	h.Write(data)

	return rsa.VerifyPKCS1v15(publicKey, hash, h.Sum(nil), signature)
}

// 验签
func Verification(data, signStr string, PublickKeyP *rsa.PublicKey) error {
	sign, err := base64.StdEncoding.DecodeString(strings.Replace(signStr, " ", "+", -1))
	if err != nil {
		return err
	}
	return SandVerification([]byte(data), sign, PublickKeyP)
}

//func VerifyNotify(data, signStr string, PublickKeyP *rsa.PublicKey) error {
//	sign, err := base64.StdEncoding.DecodeString(strings.Replace(signStr, " ", "+", -1))
//	if err != nil {
//		return err
//	}
//	return SandVerification([]byte(data), sign, PublickKeyP)
//}
