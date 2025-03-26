package wechat

import (
	"context"
	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/pkg/xlog"
	"github.com/go-pay/gopay/wechat"
	"math/rand"
	"reflect"
	"strconv"
	"time"
	"unsafe"
)

const (
	MERCHANT_ID    = "1634826213"
	WECHAT_APP_ID  = "wx7576107187d706fb"
	WECHAT_SECRET  = "55f5323c074de4f0b3c0857c32d71d41"
	
	// 小程序appid
	APPLET_APPID   = "wx668f0f98d65655ae"
	// 小程序secret
	APPLET_SECRET  = "2360683db36bb132de7b8ef0b0e8c05a"
	
	OFFICIAL_ACCOUNT_APPID         = "wx77579451707b16e3"
	//OFFICIAL_ACCOUNT_SECRET        = "9ba9f132f5d011025589dbaf7519d264"
)

type WechatPayClient struct {
	Client       *wechat.Client
	OutTradeNo   string             // 订单号
	TotalAmount  int                // 金额（分）
	Subject      string             // 商品名称
	CreateIp     string             // 请求ip
	NotifyUrl    string             // 付款回调地址
	TimeStart    string             // 交易生成时间
	TimeExpire   string             // 交易结束时间
	RefundAmount int                // 退款金额
	RefundNotify string             // 退款回调地址
	OutRefundNo  string             // 退款单号
	Attach       string             // 附加数据，在查询API和支付通知中原样返回，可作为自定义参数使用
	OpenId       string             // trade_type=JSAPI时（即JSAPI支付），此参数必传，此参数为微信用户在商户对应appid下的唯一标识
	Ctx          context.Context
}

// 初始化微信客户端
// appId：应用ID
// mchId：商户ID
// apiKey：API秘钥值
// isProd：是否是正式环境
func NewWechatPay(isProd bool, appId, merchantId, secret string) *WechatPayClient {
	wx := &WechatPayClient{}
	wx.Client = wechat.NewClient(appId, merchantId, secret, isProd)
	wx.Ctx = context.Background()
	// 设置国家
	wx.Client.SetCountry(wechat.China)
	return wx
}

// 微信app支付
func (c *WechatPayClient) TradeAppPay() (map[string]interface{}, error){
	mp := make(map[string]interface{}, 0)
	// 初始化参数Map
	bm := make(gopay.BodyMap)
	bm.Set("nonce_str", GetRandomString(32)).
		Set("body", c.Subject).
		Set("out_trade_no", c.OutTradeNo).
		Set("total_fee", c.TotalAmount).
		Set("spbill_create_ip", c.CreateIp).
		Set("notify_url", c.NotifyUrl).
		Set("trade_type", wechat.TradeType_App).
		Set("sign_type", wechat.SignType_MD5)

	if c.TimeStart != "" {
		bm.Set("time_start", c.TimeStart)
	}

	if c.TimeExpire != "" {
		bm.Set("time_expire", c.TimeExpire)
	}
	
	if c.Attach != "" {
		bm.Set("attach", c.Attach)
	}

	// 请求支付下单，成功后得到结果
	wxRsp, err := c.Client.UnifiedOrder(c.Ctx, bm)
	if err != nil {
		return nil, err
	}

	timeStamp := strconv.FormatInt(time.Now().Unix(), 10)
	// 获取App支付需要的paySign
	paySign := wechat.GetAppPaySign(c.Client.AppId, c.Client.MchId, wxRsp.NonceStr, wxRsp.PrepayId, wechat.SignType_MD5,
		timeStamp, c.Client.ApiKey)

	mp["partner_id"] = c.Client.MchId
	mp["sign"] = paySign
	mp["time_stamp"] = timeStamp
	mp["nonce_str"] = wxRsp.NonceStr
	mp["prepay_id"] = wxRsp.PrepayId
	mp["pkg_name"] = "Sign=WXPay"

	return mp, nil
}

// 校验签名
func (c *WechatPayClient) VerifySign(body interface{}) (bool, error) {
	ok, err := wechat.VerifySign(c.Client.ApiKey, wechat.SignType_MD5, body)
	if !ok || err != nil {
		return false, err
	}

	return true, nil
}

// 微信退款
//func (c *WechatPayClient) TradeRefund() (*wechat.RefundResponse, error) {
//	// 初始化参数结构体
//	bm := make(gopay.BodyMap)
//	bm.Set("out_trade_no", c.OutTradeNo).
//		Set("nonce_str", GetRandomString(32)).
//		Set("sign_type", wechat.SignType_MD5).
//		Set("out_refund_no", c.OutRefundNo).
//		Set("total_fee", c.TotalAmount).
//		Set("refund_fee", c.RefundAmount).
//		Set("notify_url", c.RefundNotify)
//
//
//	err := c.Client.AddCertFilePath(config.Global.CertFilePath, config.Global.KeyFilePath, config.Global.Pkcs12FilePath)
//	if err != nil {
//		return nil, err
//	}
//
//	wxRsp, _, err := c.Client.Refund(c.Ctx, bm)
//	if err != nil {
//		return nil, err
//	}
//
//	log.Log.Info("wxRsp:", *wxRsp)
//
//	if wxRsp.ReturnCode != "SUCCESS" || wxRsp.ResultCode != "SUCCESS" {
//		return nil, errors.New("wx refund fail")
//	}
//
//	return wxRsp, nil
//}

// 微信小程序支付
func (c *WechatPayClient) TradeJsAPIPay() (map[string]interface{}, error){
	mp := make(map[string]interface{}, 0)
	// 初始化参数Map
	bm := make(gopay.BodyMap)
	bm.Set("nonce_str", GetRandomString(32)).
		Set("body", c.Subject).
		Set("out_trade_no", c.OutTradeNo).
		Set("total_fee", c.TotalAmount).
		Set("spbill_create_ip", c.CreateIp).
		Set("notify_url", c.NotifyUrl).
		Set("trade_type", wechat.TradeType_Mini).
		Set("sign_type", wechat.SignType_MD5).
		Set("openid", c.OpenId)
	
	if c.TimeStart != "" {
		bm.Set("time_start", c.TimeStart)
	}
	
	if c.TimeExpire != "" {
		bm.Set("time_expire", c.TimeExpire)
	}
	
	// 请求支付下单，成功后得到结果
	wxRsp, err := c.Client.UnifiedOrder(c.Ctx, bm)
	if err != nil {
		return nil, err
	}
	xlog.Debug("wxRsp::", wxRsp)
	timeStamp := strconv.FormatInt(time.Now().Unix(), 10)
	// 获取JsAPI支付需要的paySign
	pac := "prepay_id=" + wxRsp.PrepayId
	paySign := wechat.GetJsapiPaySign(c.Client.AppId, wxRsp.NonceStr, pac, wechat.SignType_MD5, timeStamp, c.Client.ApiKey)
	xlog.Debug("paySign:", paySign)
	
	mp["partner_id"] = c.Client.MchId
	mp["sign"] = paySign
	mp["time_stamp"] = timeStamp
	mp["nonce_str"] = wxRsp.NonceStr
	mp["prepay_id"] = wxRsp.PrepayId
	mp["pkg_name"] = "Sign=WXPay"
	
	return mp, nil
}


// 微信h5支付
func (c *WechatPayClient) TradeH5Pay() (map[string]interface{}, error){
	mp := make(map[string]interface{}, 0)
	// 初始化参数Map
	bm := make(gopay.BodyMap)
	bm.Set("nonce_str", GetRandomString(32)).
		Set("body", c.Subject).
		Set("out_trade_no", c.OutTradeNo).
		Set("total_fee", c.TotalAmount).
		Set("spbill_create_ip", c.CreateIp).
		Set("notify_url", c.NotifyUrl).
		Set("trade_type", wechat.TradeType_H5).
		Set("sign_type", wechat.SignType_MD5)
	
	if c.TimeStart != "" {
		bm.Set("time_start", c.TimeStart)
	}
	
	if c.TimeExpire != "" {
		bm.Set("time_expire", c.TimeExpire)
	}
	
	// 请求支付下单，成功后得到结果
	wxRsp, err := c.Client.UnifiedOrder(c.Ctx, bm)
	if err != nil {
		return nil, err
	}
	xlog.Debug("wxRsp::", wxRsp)
	timeStamp := strconv.FormatInt(time.Now().Unix(), 10)
	// 获取JsAPI支付需要的paySign
	pac := "prepay_id=" + wxRsp.PrepayId
	paySign := wechat.GetH5PaySign(c.Client.AppId, wxRsp.NonceStr, pac, wechat.SignType_MD5, timeStamp, c.Client.ApiKey)
	xlog.Debug("paySign:", paySign)
	
	mp["partner_id"] = c.Client.MchId
	mp["sign"] = paySign
	mp["time_stamp"] = timeStamp
	mp["nonce_str"] = wxRsp.NonceStr
	mp["prepay_id"] = wxRsp.PrepayId
	mp["pkg_name"] = "Sign=WXPay"
	mp["mweb_url"] = wxRsp.MwebUrl
	
	return mp, nil
}

// Native支付
func (c *WechatPayClient) TradeNativePay() (map[string]interface{}, error) {
	mp := make(map[string]interface{}, 0)
	// 初始化参数Map
	bm := make(gopay.BodyMap)
	bm.Set("nonce_str", GetRandomString(32)).
		Set("body", c.Subject).
		Set("out_trade_no", c.OutTradeNo).
		Set("total_fee", c.TotalAmount).
		Set("spbill_create_ip", c.CreateIp).
		Set("notify_url", c.NotifyUrl).
		Set("trade_type", wechat.TradeType_Native).
		Set("sign_type", wechat.SignType_MD5)
	
	if c.TimeStart != "" {
		bm.Set("time_start", c.TimeStart)
	}
	
	if c.TimeExpire != "" {
		bm.Set("time_expire", c.TimeExpire)
	}
	
	// 请求支付下单，成功后得到结果
	wxRsp, err := c.Client.UnifiedOrder(c.Ctx, bm)
	if err != nil {
		return nil, err
	}
	
	mp["partner_id"] = c.Client.MchId
	mp["nonce_str"] = wxRsp.NonceStr
	mp["prepay_id"] = wxRsp.PrepayId
	mp["code_url"] = wxRsp.CodeUrl
	mp["mweb_url"] = wxRsp.MwebUrl
	
	return mp, nil
}

func (c *WechatPayClient) TradeQuery() (*wechat.QueryOrderResponse, gopay.BodyMap, error) {
	// 初始化参数结构体
	bm := make(gopay.BodyMap)
	bm.Set("out_trade_no", c.OutTradeNo).
		Set("nonce_str", GetRandomString(32)).
		Set("sign_type", wechat.SignType_MD5)
	
	wxRsp, resBm, err := c.Client.QueryOrder(c.Ctx, bm)
	if err != nil {
		return nil, nil, err
	}
	
	return wxRsp, resBm, nil
}

//随机生成字符串
func GetRandomString(l int) string {
	str := "0123456789AaBbCcDdEeFfGgHhIiJjKkLlMmNnOoPpQqRrSsTtUuVvWwXxYyZz"
	bytes := []byte(str)
	var result = make([]byte, 0, l)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < l; i++ {
		result = append(result, bytes[r.Intn(len(bytes))])
	}
	return BytesToString(result)
}

// BytesToString 0 拷贝转换 slice byte 为 string
func BytesToString(b []byte) (s string) {
	_bptr := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	_sptr := (*reflect.StringHeader)(unsafe.Pointer(&s))
	_sptr.Data = _bptr.Data
	_sptr.Len = _bptr.Len
	return s
}
