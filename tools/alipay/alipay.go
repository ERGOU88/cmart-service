package alipay

import (
	"context"
	"crypto"
	"errors"
	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"
	"cmart-service/server/app/config"
	"cmart-service/server/global/app/log"
	"cmart-service/server/util"
)

const (
	ALIPAY_APP_ID          = "2021003127673938"
	// 应用私钥
	ALIPAY_APP_PRIVATE_KEY = "MIIEpAIBAAKCAQEA29Ozn6SdfeqlCmsnNQ/rk6gvZr1jjkhDzOrYJXfOq/MGZOla3ymRSN8+6P0UV0o6QQDINNU/5ZtrJPtJzMOg7bQt8Z1ATidk/OhUjC9sTyBgwXxwjaikB73n9o/fgcgesz1ofkjDpZJeV76Cn5j4JENzaQP3xjvade3B307ReJOzEKVHjyyqfJ25DcGHqYEtdnbuYt9ijfaCfB0oEXJuUxUsIQQALzbfgTCVjdXKHjqCrRFKs1et8k12d0m2xoPTWf2YX72oFbRWqEZD13VhzL/Q2hU32/ENNXbHHrTZtTb3yFHw5Uj67pUmPzNhZFiHek0BkPVvKD89uErvIFpyWQIDAQABAoIBACoRo6iDmlhElX0e8IvpFg5V+2xQBkNudPs8Xk0dVoH1ql2Zgvh+Pf2SK7nu5Puniupxud7SiL3qNmEHbiIvthaHittYWrwaMetskvGZCcNC0QF2TRvvECUjJMc81WtC3w0yTVMNndOL5V4paVodri9ScT3BsqNPRQmYjKetr8zBLII6cpjRbT339RD7Z1FrNSKKQQWPGYH6JAd2sJR+hLHHylSvtpD2IVD3RJgVw11Ge9CKiDmCD6BkHIL5zPe3YErEWAscWsBnjF9sBdTLbkzlF83AIsDipS89dNF/WCCKejCj6A7Rl5kddu5jPSLfwCF6z0YJp7DCAzVZJXg1pgECgYEA9en/Krg9iHU5kP2d58OooHMz73srmtLhJiMINw7098r+1or309MqeSmlB4HGFUdl1D/zd5eQm3VJlixXSmlo5Ew+0xlalL2n+9fNJnbQjEieUFHKdPaBMRW7FQ7pD0UmaTWot1HxZeAt3rkNA0e6oxYPPtOjpswEP/nnvkS17mECgYEA5NfM6xdvB5aITe1uHsIn8KAoBVFuUZu9GgTZgKQgR/JW1QZ5Ba/DCRSK/gmQWbOQHhi6hyLqcUUNaQbuA/1T7ByNCCdk9Mr/zmehyh+BdYj12SQ8i3Af2H45l4xX3JDAXa9l+ba+HuaJ5W4FJcYiynGnG+uNgxNTsI+OckTxVvkCgYEAt0jWZDK5uhEU/NnqbSlJb30twlpdH6H5KYGGx/Kf5mgoFCOznu+Ogovlcnjo+EckwFOB1SrkHtoGJKWb0dxKz418bb5B4waQQ4aOYxK/US92v4qWiSKJG9qEe6eHUVhKzrOtsiSi9TlnNs9ZwY4erxrr9fmryc/Zgw1yCkAQEUECgYEA464hXzUtbmtCqeW0Tj315t4xczkVfXRprF1u2SJyS6K86a1K83FvprUdpKp3SAfzNz57NsByaMe/E+OlI6sDuEKfvqETPMpLwFwzCBpYf0wI7kWzRzgDNy4+tp0XPYd3HL7Jwq0iczQDtpTD4lVDgA+bp5ewb9zmwx/RJbeaNmECgYAaooellJxLAXT0HFsKWmIMn/ckQu+wXcg+sqFOkhKCOMXNnGiADWT5LcyEVcejWQAru3QsvTzPdundFbQR+0hSWDFiPITUopINLATDW0zvSUcbL27Z30HZUXd+LASmU/EC0I6rNbsTZ/nyImpfOul7v2T/BS+eVRjevDrFMGtoeQ=="
	// 应用公钥
	ALIPAY_APP_PUBLIC_KEY  = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA29Ozn6SdfeqlCmsnNQ/rk6gvZr1jjkhDzOrYJXfOq/MGZOla3ymRSN8+6P0UV0o6QQDINNU/5ZtrJPtJzMOg7bQt8Z1ATidk/OhUjC9sTyBgwXxwjaikB73n9o/fgcgesz1ofkjDpZJeV76Cn5j4JENzaQP3xjvade3B307ReJOzEKVHjyyqfJ25DcGHqYEtdnbuYt9ijfaCfB0oEXJuUxUsIQQALzbfgTCVjdXKHjqCrRFKs1et8k12d0m2xoPTWf2YX72oFbRWqEZD13VhzL/Q2hU32/ENNXbHHrTZtTb3yFHw5Uj67pUmPzNhZFiHek0BkPVvKD89uErvIFpyWQIDAQAB"
    // 支付宝公钥
    //ALIPAY_PUBLIC_KEY      = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEApIeMVVtMbEXrnjv2X/bzdCnxhfklueUVQKMPivLKIenn3lxeZZGZScl75eb+J3x1nrWSAMbTlNjMZGQ1AfBz8uXvgsi0aGWJ7VdqV4tvK4mTxAS7ULWddAIeHfKjFdAsuYdBiy2SavhjfSvb1ShYjvtU+zSSFSQSnPaUxeLrVW5A5JvX7rL1P/ufBKV8frfEd+A8/wb3qYoROBKm6ZnhlGuIdjCsRUtHySk/47z5GAXu0Z/tvLLFs5ez7e82mdntsi4JjF4a0dbpbKSEvQmsODs5JniI0Jlv1PxvGqJQfwXHqwFdqFCwQedEwnGrfDZQWU8maZIeB9sObxIfk77XlQIDAQAB"
    ALIPAY_PUBLIC_KEY        = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAxqUTNlss5cJ8NM1+MeCceP6LxEGvGVE9ho8QZdggGig+E47zBUp7bVTdtD0VkK+ev2mQEsMt+WCUhPCSsc9MeyEFy2I9KrhsbtrMNM7wQ6wxFt7AA3d3s6eoUr5G7MwcbDZmvP3GnYjWzgTZ/fy9mVNoWXB5l7ffwGIfbKL4Jp/G1WLP/Q48zktCYw4Kla8gDWue1xqlI6s8z8YmWjYuPq2Dnd2q8/3iQlPNIOH5RntRMGjoBaK9YFLek9GVaE6YeF2qFt6EQZCPy0vUcb391bdM43nfZJRLv/eMNVBVus3xbpVsY/vHQ6NbRcqmfzi0wu0PrKtF0AXY8qkkX5+PkwIDAQAB"
)

type AliPayClient struct {
	Client       *alipay.Client
	Subject      string // 商品名称
	OutTradeNo   string // 订单号
	TotalAmount  string // 金额   （元）
	TimeExpire   string // 订单超时时间
	RefundAmount string // 退款金额 (元)
	RefundReason string // 退款理由
	OutRequestNo string // 退款请求号(部分退款必填)
	PassbackParams string // 公用回传参数 本参数必须进行UrlEncode
	QuitUrl        string // 用户付款中途退出返回商户网站的地址
	Ctx            context.Context
}

// appId：应用ID
// privateKey：应用私钥，支持PKCS1和PKCS8
// isProd：是否是正式环境
func NewAliPay(isProd bool, appId, privateKey, returnUrl string) (*AliPayClient, error) {
	ali := &AliPayClient{}
	var err error
	ali.Client, err = alipay.NewClient(appId, privateKey, isProd)
	if err != nil {
		return nil, err
	}
	
	ali.Ctx = context.Background()
	// 配置公共参数
	ali.Client.SetCharset("utf-8").
		SetSignType(alipay.RSA2).
		SetPrivateKeyType(alipay.PKCS1).SetNotifyUrl(config.Global.AlipayNotifyUrl).SetReturnUrl(returnUrl)
	return ali, nil
}

// app支付
func (c *AliPayClient) TradeAppPay() (string, error) {
	// 请求参数
	body := make(gopay.BodyMap)
	body.Set("subject", c.Subject)
	body.Set("out_trade_no", c.OutTradeNo)
	body.Set("total_amount", c.TotalAmount)
	if c.TimeExpire != "" {
		body.Set("time_expire", c.TimeExpire)
	}
	
	if c.PassbackParams != "" {
		body.Set("passback_params", c.PassbackParams)
	}

	// 手机APP支付参数请求
	payParam, err := c.Client.TradeAppPay(c.Ctx, body)
	if err != nil {
		log.Log.Errorf("ali_trace: trade app pay fail, err:%s, orderId:%s", err, c.OutTradeNo)
		return "", err
	}

	return payParam, nil
}

// 手机网站支付
func (c *AliPayClient) TradeWapPay() (string, error) {
	body := make(gopay.BodyMap)
	body.Set("subject", c.Subject)
	body.Set("out_trade_no", c.OutTradeNo)
	body.Set("total_amount", c.TotalAmount)
	body.Set("product_code", "QUICK_WAP_WAY")
	if c.TimeExpire != "" {
		body.Set("time_expire", c.TimeExpire)
	}
	
	if c.PassbackParams != "" {
		body.Set("passback_params", c.PassbackParams)
	}
	
	if c.QuitUrl != "" {
		body.Set("quit_url", c.QuitUrl)
	}
	
	// 手机网站支付请求
	payUrl, err := c.Client.TradeWapPay(c.Ctx, body)
	if err != nil {
		return "", err
	}
	
	return payUrl, nil
}

// 校验签名
func (c *AliPayClient) VerifySign(body interface{}) (bool, error) {
	ok, err := alipay.VerifySign(ALIPAY_PUBLIC_KEY, body)
	if !ok || err != nil {
		return false, err
	}

	return true, nil
}

// 校验签名
func (c *AliPayClient) VerifyData(data, signType, sign string) (ok bool, err error) {
	if signType == "RSA" {
		if err = util.VerifyPKCS1v15(data, sign, ALIPAY_PUBLIC_KEY, crypto.SHA1); err != nil {
			return false, err
		}
	} else {
		// rsa2
		if err = util.VerifyPKCS1v15(data, sign, ALIPAY_PUBLIC_KEY, crypto.SHA256); err != nil {
			return false, err
		}
	}

	return true, nil
}

// 支付宝退款
func (c *AliPayClient) TradeRefund() (*alipay.TradeRefundResponse, error) {
	// 请求参数
	body := make(gopay.BodyMap)
	body.Set("out_trade_no", c.OutTradeNo)
	body.Set("refund_amount", c.RefundAmount)
	body.Set("refund_reason", c.RefundReason)
	body.Set("out_request_no", c.OutRequestNo)
	// 发起退款请求
	aliRsp, err := c.Client.TradeRefund(c.Ctx, body)
	if err != nil {
		return nil, err
	}

	log.Log.Info("aliRsp:", *aliRsp)

	if aliRsp.Response.Code != "10000" || aliRsp.Response.Msg != "Success" {
		return nil, errors.New("refund fail")
	}

	return aliRsp, nil
}

// 交易查询
func (c *AliPayClient) TradeQuery() (*alipay.TradeQueryResponse, error) {
	// 请求参数
	body := make(gopay.BodyMap)
	body.Set("out_trade_no", c.OutTradeNo)
	
	// 查询订单
	aliRsp, err := c.Client.TradeQuery(c.Ctx, body)
	if err != nil {
		return aliRsp, err
	}
	
	return aliRsp, nil
}
