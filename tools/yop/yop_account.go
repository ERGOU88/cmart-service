package yop

import (
	"cmart-service/server/global/app/log"
	"cmart-service/server/tools/sande/util"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/yop-platform/yop-go-sdk/yop/client"
	"github.com/yop-platform/yop-go-sdk/yop/constants"
	"github.com/yop-platform/yop-go-sdk/yop/request"
	//"strings"
	"time"
)

// 参考文档：https://open.yeepay.com/docs/solutions/scjsfa/apis/others/options__rest__v1.0__m-wallet__member__query
type YopClient struct {
	PublicKey  *rsa.PublicKey
	PrivateKey string
	//Domain         string
	AppID string
	Mid   string
}

// 查询会员状态
type QueryStatus struct {
	Result struct {
		Code           string `json:"code"` //返回码 000000 请求成功
		Message        string `json:"message"`
		MemberNo       string `json:"memberNo"`       //会员号
		ExternalUserId string `json:"externalUserId"` //商户用户ID
		/*
			钱包账户状态
			可选项如下:
			UNACTIVED:未激活
			AVAILABLY:正常
			FREEZE:冻结
			CANCEL:已注销
		*/
		WalletStatus string `json:"walletStatus"`
		/*
			钱包账户等级
			可选项如下:
			ONE_CATEGORY:一类
			TWO_CATEGORY:二类
			THREE_CATEGORY:三类
		*/
		WalletCategory string `json:"walletCategory"`
		/*
			续费状态
			可选项如下:
			VALID:有效
			INVALID:失效
		*/
		RenewStatus string `json:"renewStatus"`
	}
}

/*
	{
	  "result" : {
	    "url" : "https://member.yeepay.com/yeepay-NSTD-wallet/register.html#/register?session=82ec2e0d97664e4aae9cee1d170c784c&requestNo=yop2306252157066981000_274",
	    "token" : "82ec2e0d97664e4aae9cee1d170c784c"
	  }
	}
*/
type OpenCountResp struct {
	Result struct {
		Url   string `json:"url"`
		Token string `json:"token"`
	} `json:"result"`
}

type PayNotify struct {
	ParentMerchantNo     string `json:"parentMerchantNo"`     //交易发起方的商编
	MerchantNo           string `json:"merchantNo"`           //收款商户编号
	OrderId              string `json:"orderId"`              //交易下单传入的商户收款请求号
	UniqueOrderNo        string `json:"uniqueOrderNo"`        //易宝收款订单号
	ChannelOrderId       string `json:"channelOrderId"`       //该笔订单在微信、支付宝或银行侧系统生成的单号
	SubOrderInfoList     string `json:"subOrderInfoList"`     //以Json形式返回
	OrderAmount          string `json:"orderAmount"`          //单位:元
	PayAmount            string `json:"payAmount"`            //单位:元商户承担手续费:支付金额=订单金额用户承担手续费:支付金额= 订单金额+手续费金额
	Status               string `json:"status"`               //SUCCESS（订单支付成功）
	PaySuccessDate       string `json:"paySuccessDate"`       //例：2021-01-01 00:00:00
	PayWay               string `json:"payWay"`               //USER_SCAN：用户扫码MERCHANT_SCAN：商家扫码JS_PAY：JS支付MINI_PROGRAM：小程序支付WECHAT_OFFIACCOUNT：微信公众号支付ALIPAY_LIFE：生活号支付FACE_SCAN_PAY：刷脸支付SDK_PAY：SDK支付H5_PAY：H5支付ONEKEYPAY：一键支付BINDCARDPAY：绑卡支付E_BANK：网银支付ENTERPRISE_ACCOUNT_PAY：企业账户支付ACCOUNT_BOOK_PAY: 记帐簿支付
	Channel              string `json:"channel"`              //WECHAT：微信ALIPAY：支付宝UNIONPAY：银联APPLEPAY：苹果支付仅聚合支付返回该参数。
	PayerInfo            string `json:"payerInfo"`            //付款信息
	RealPayAmount        string `json:"realPayAmount"`        //用户实际支付金额
	ChannelPromotionInfo string `json:"channelPromotionInfo"` //渠道侧优惠列表
	YpPromotionInfo      string `json:"ypPromotionInfo"`      //易宝侧优惠列表
	FailCode             string `json:"failCode"`             //支付失败的code码
	FailReason           string `json:"failReason"`           //支付失败的失败原因
	TerminalInfo         string `json:"terminalInfo"`         //终端信息
}

type CSNotify struct {
	ParentMerchantNo string `json:"parentMerchantNo"` //交易发起方的商编
	MerchantNo       string `json:"merchantNo"`       //收款商户编号
	OrderId          string `json:"orderId"`          //交易下单传入的商户收款请求号
	UniqueOrderNo    string `json:"uniqueOrderNo"`    //易宝收款订单号
	Status           string `json:"status"`           //SUCCESS（订单清算成功）
	OrderAmount      string `json:"orderAmount"`      //下单请求收款的金额
	CsSuccessDate    string `json:"csSuccessDate"`    //清算完成时间。格式：yyyy-MM-dd HH:mm:ss
	MerchantFee      string `json:"merchantFee"`      //商户手续费
	YpSettleAmount   string `json:"ypSettleAmount"`   //收款订单清算后给商户的入账金额
}

type PayResp struct {
	Result struct {
		Code          string `json:"code"` //返回码 请求失败时返回 00000
		Message       string `json:"message"`
		UniqueOrderNo string `json:"uniqueOrderNo"` //易宝收款订单号
		CashierUrl    string `json:"cashierUrl"`    //银台链接
	} `json:"result"`
}

type WalletNotify struct {
	BusinessNo     string `json:"businessNo"`     //易宝唯一订单号
	MerchantNo     string `json:"merchantNo"`     //商户编号 易宝支付分配的商户唯一标识 示例值：1001234567
	MerchantUserNo string `json:"merchantUserNo"` //商户用户标识 用户在商户侧的用户id 示例值：User89849
	WalletUserNo   string `json:"walletUserNo"`   //钱包账户ID 已开立成功的会员则返回同一钱包账户ID。用户在易宝钱包生成的唯一编号
	WalletCategory string `json:"walletCategory"` //钱包账户等级 ONE_CATEGORY:一类 TWO_CATEGORY:二类 THREE_CATEGORY:三类
}

type WalletReOpenNotify struct {
	MerchantNo string      `json:"merchantNo"` //易宝支付分配的商户唯一标识
	Type       string      `json:"type"`       //交易能力开启或者关闭:开启ENABLE ;关闭 DISABLE
	changeTime string      `json:"changeTime"` //格式yyyy-MM-dd HH:mm:ss SSS (到期:到期时间; 会员手工开启:接收到扣款成功通知时间)
	UserList   []UserModel `json:"userList"`   //
}
type PayerInfo struct {
	BankCardNo    string `json:"bankCardNo,omitempty"`
	CardName      string `json:"cardName,omitempty"`
	IdCardNo      string `json:"idCardNo,omitempty"`
	MobilePhoneNo string `json:"mobilePhoneNo,omitempty"`
	UserID        string `json:"userID,omitempty"`
}
type UserModel struct {
	MerchantUserNo string `json:"merchantUserNo"` //用户在商户侧的用户id
	WalletUserNo   string `json:"walletUserNo"`   //用户在易宝钱包生成的唯一编号	212468325997
}

/*
分账详情:
JSON字符串；
ledgerNoFrom：分账发起方编号，非必填。不填默认为收款商编。
ledgerNo：分账接收方编号，必填。分账属性为分账给商户时，为接收分账资金的易宝商户编号；分账属性为分账给个人会员时，为接收分账资金的易宝会员
amount ：分账金额，必填，两位小数 divideDetailDesc ：分账说明，非必填。
ledgerType：分账属性，非必填。可选项如下：MERCHANT2MERCHANT（分账给商户），MERCHANT2MEMBER（分账给个人会员）。不填默认分账给商户。只支持分账给一个个人会员。
*/
type DivideParam struct {
	List []DivideDetail `json:"list"`
}

func (d *DivideParam) AddDivideDetail(m DivideDetail) {
	d.List = append(d.List, m)
}

func (d *DivideParam) Encode() string {
	b, _ := json.Marshal(d.List)
	return string(b)
}

//func (d *DivideParam) Decode(data string) error {
//	err := json.Unmarshal([]byte(data),d)
//	return err
//}

func (d *DivideParam) Decode(data string) error {
	err := json.Unmarshal([]byte(data), &d.List)
	return err
}

type DivideDetail struct {
	LedgerNoFrom string `json:"divideDetailNo"` //分账发起方编号，非必填。不填默认为收款商编
	LedgerNo     string `json:"ledgerNo"`       //分账接收方编号，必填。分账属性为分账给商户时，为接收分账资金的易宝商户编号；分账属性为分账给个人会员时，为接收分账资金的易宝会员
	Amount       string `json:"amount"`         //分账金额，必填，两位小数 divideDetailDesc ：分账说明，非必填。
	LedgerType   string `json:"ledgerType"`     //分账属性，非必填。可选项如下：MERCHANT2MERCHANT（分账给商户），MERCHANT2MEMBER（分账给个人会员）。不填默认分账给商户。只支持分账给一个个人会员。
}

type DivideResp struct {
	Result struct {
		Code            string `json:"code"` //返回码,OPR00000 成功
		Message         string `json:"message"`
		OrderId         string `json:"orderId"`         //商户收款请求号
		UniqueOrderNo   string `json:"uniqueOrderNo"`   //易宝收款订单号
		DivideRequestId string `json:"divideRequestId"` //商户分账请求号
		UniqueDivideNo  string `json:"uniqueDivideNo"`  //分账订单号
		/*
			分账状态
			PROCESSING:处理中
			SUCCESS:分账成功
			FAIL:分账失败
		*/
		Status string `json:"status"`
		/*
			分账详情:
			JSON字符串；
			divideDetailNo:易宝分账明细单号
			ledgerNo  分账接收方编号
			amount 分账金额
			divideDetailDesc 分账说明

		*/
		DivideDetail string `json:"divideDetail"`
	} `json:"result"`
}

type QueryOrderResp struct {
	Result struct {
		Code             string `json:"code"` //返回码,OPR00000 成功
		Message          string `json:"message"`
		ParentMerchantNo string `json:"parentMerchantNo"` //交易发起方商编
		MerchantNo       string `json:"merchantNo"`       //收款商户编号
		OrderId          string `json:"orderId"`          //商户收款请求号
		UniqueOrderNo    string `json:"uniqueOrderNo"`    //易宝收款订单号
		/*订单状态
		PROCESSING：订单待支付
		SUCCESS：订单支付成功
		TIME_OUT：订单已过期
		FAIL:订单支付失败
		CLOSE:订单关闭*/
		Status         string  `json:"status"`
		OrderAmount    float64 `json:"orderAmount"`    //订单金额.单位:元
		PayAmount      float64 `json:"payAmount"`      //用户支付金额,单位:元
		MerchantFee    float64 `json:"merchantFee"`    //商户手续费 商户承担的手续费金额.单位:元
		CustomerFee    float64 `json:"customerFee"`    //用户手续费,用户付费场景下返回.单位:元
		PaySuccessDate string  `json:"paySuccessDate"` //支付成功时间
		Memo           string  `json:"memo"`           //对账备注
		/*
			支付方式
			USER_SCAN：用户扫码MERCHANT_SCAN：商家扫码JS_PAY：JS支付MINI_PROGRAM：小程序支付WECHAT_OFFIACCOUNT：微信公众号支付ALIPAY_LIFE：生活号支付FACE_SCAN_PAY：刷脸支付SDK_PAY：SDK支付H5_PAY：H5支付ONEKEYPAY：一键支付BINDCARDPAY：绑卡支付E_BANK：网银支付ENTERPRISE_ACCOUNT_PAY：企业账户支付
			ACCOUNT_BOOK_PAY: 记帐簿支付
		*/
		PayWay string `json:"payWay"`
		Token  string `json:"token"` //支付授权token，用于调用支付
		/*
			分账都订单标识
			分账订单标识:
			DELAY_SETTLE:分账
			REAL_TIME:不分账
		*/
		FundProcessType string `json:"fundProcessType"`
		/*
			银行订单号
			支付机构在银网联侧的单号,该单号也是支付机构在微信侧的外部商户订单号.
			使用场景:
			(1) 跨境报关
			(2) 服务商用于点金计划商户小票功能
		*/
		BankOrderId    string `json:"bankOrderId"`
		ChannelOrderId string `json:"channelOrderId"` //渠道订单号
		/*渠道类型:
		WECHAT：微信
		ALIPAY：支付宝
		UNIONPAY：银联
		APPLEPAY：苹果支付
		DCEP:数字人民币
		仅聚合支付会返回该参数*/
		Channel           string  `json:"channel"`
		RealPayAmount     float64 `json:"realPayAmount"` //用户实际支付金额
		UnSplitAmount     float64 `json:"unSplitAmount"`
		TotalRefundAmount float64 `json:"totalRefundAmount"`
		FailReason        string  `json:"failReason"`
		FailCode          string  `json:"failCode"`
		/*
			清算状态
			订单状态为成功时有值
			可选项如下:
			SUCCESS:成功
			PROCESSING:处理中
		*/
		ClearStatus string `json:"clearStatus"`
	} `json:"result"`
}

type BusinessInfo struct {
	CollectionSeries   string `json:"collectionSeries"`
	CollectionName     string `json:"collectionName"`
	CollectionId       string `json:"collectionId"`
	MarketType         string `json:"marketType"`
	UserRegisterMobile string `json:"userRegisterMobile"`
	RegistTime         string `json:"registTime"`
	RegistIp           string `json:"registIp"`
	UserRegisterIdNo   string `json:"userRegisterIdNo"`
	RegistId           string `json:"registId"`
}

type DivideBackResp struct {
	Result struct {
		Code             string `json:"code"` //返回码,OPR00000 成功
		Message          string `json:"message"`
		ParentMerchantNo string `json:"parentMerchantNo"` //交易发起方商编
		MerchantNo       string `json:"merchantNo"`       //收款商户编号
		OrderId          string `json:"orderId"`          //商户收款请求号
		UniqueOrderNo    string `json:"uniqueOrderNo"`    //易宝收款订单号
		/*分账资金归还状态
		PROCESSING 处理中
		SUCCESS 归还成功
		FAIL 归还失败*/
		Status string `json:"status"`
	} `json:"result"`
}

func NewYopClient(mid, appID, privatePath string) *YopClient {
	//domain := "https://ceas-uat01.sand.com.cn/v4/elecaccount"
	//if isProd == true {
	//	domain = "https://cap.sandpay.com.cn/v4/elecaccount"
	//}

	//pubKey := util.LoadPublicKey(publicPath)
	log.Log.Infof("privatePath:%s", privatePath)
	prvKey := util.LoadPrivateKeyBody(privatePath)
	log.Log.Infof("prvKey:%s", prvKey)
	return &YopClient{
		AppID:      appID,
		PrivateKey: prvKey,
		//Domain: domain,
		Mid: mid,
	}
}

// 易宝云账户接入
func (c *YopClient) CloudAccount(orderNo, bizUserNo, notifyUrl, returnUrl, idCard, mobile string) (error, string) {
	var priKey = request.IsvPriKey{Value: c.PrivateKey, CertType: request.RSA2048}
	var yopRequest = &request.YopRequest{}
	yopRequest.AppId = c.AppID
	yopRequest.ApiUri = "/rest/v2.0/m-wallet/wallet/index"
	yopRequest.HttpMethod = constants.POST_HTTP_METHOD
	yopRequest.IsvPriKey = priKey
	yopRequest.AddParam("parentMerchantNo", c.Mid)
	yopRequest.AddParam("merchantNo", c.Mid)
	yopRequest.AddParam("merchantUserNo", bizUserNo)
	yopRequest.AddParam("certificateNo", idCard)
	yopRequest.AddParam("mobile", mobile)

	yopRequest.AddParam("returnUrl", returnUrl)
	yopRequest.AddParam("notifyUrl", notifyUrl)
	yopRequest.AddParam("requestNo", orderNo)

	yopResp, err := client.DefaultClient.Request(yopRequest)
	if nil != err {
		// request failed
	}
	//yopResp.Result为请求结果
	res := &OpenCountResp{}
	if err := json.Unmarshal(yopResp.Content, res); err != nil {
		return err, ""
	}

	fmt.Printf("unmarshal info:%+v", res)
	log.Log.Infof("yopBody_trace: 云账户状态查询 请求报文data:%s, 返回报文：%s, 商户订单:%s, 请求时间：%s", yopRequest, string(yopResp.Content), orderNo, time.Now().Format("2006-01-02 15:04:05"))

	return nil, res.Result.Url
}

// 查询易宝账户会员状态
func (c *YopClient) QueryAccountStatus(bizUserNo string) (error, *QueryStatus) {
	var priKey = request.IsvPriKey{Value: c.PrivateKey, CertType: request.RSA2048}
	var yopRequest = &request.YopRequest{}
	yopRequest.AppId = c.AppID
	yopRequest.ApiUri = "/rest/v1.0/m-wallet/member/query"
	yopRequest.HttpMethod = constants.GET_HTTP_METHOD
	yopRequest.IsvPriKey = priKey
	yopRequest.AddParam("parentMerchantNo", c.Mid)
	yopRequest.AddParam("merchantNo", c.Mid)
	yopRequest.AddParam("externalUserId", bizUserNo)
	//yopRequest.AddParam("memberNo", bizUserNo)
	yopResp, err := client.DefaultClient.Request(yopRequest)
	if nil != err {
		// request failed
		log.Log.Errorf("yop Request fail err:%v", err)
		return err, nil
	}
	log.Log.Infof("yopBody_trace: 云账户状态查询 请求报文data:%s,返回报文：%s,  请求时间：%s", yopRequest, string(yopResp.Content), time.Now().Format("2006-01-02 15:04:05"))

	//yopResp.Result为请求结果
	res := &QueryStatus{}
	if err := json.Unmarshal(yopResp.Content, res); err != nil {
		return err, nil
	}

	if res.Result.Code != "000000" {
		return errors.New("request sande fail, err:" + res.Result.Message), nil
	}
	fmt.Printf("unmarshal info:%+v", res)

	return nil, res

}

func (c YopClient) QueryOrder(orderId string) (*QueryOrderResp, error) {
	var priKey = request.IsvPriKey{Value: c.PrivateKey, CertType: request.RSA2048}
	var yopRequest = &request.YopRequest{}
	yopRequest.AppId = c.AppID
	yopRequest.ApiUri = "/rest/v1.0/trade/order/query"
	yopRequest.HttpMethod = constants.GET_HTTP_METHOD
	yopRequest.IsvPriKey = priKey
	yopRequest.AddParam("parentMerchantNo", c.Mid)
	yopRequest.AddParam("merchantNo", c.Mid)
	yopRequest.AddParam("orderId", orderId)
	yopResp, err := client.DefaultClient.Request(yopRequest)
	if nil != err {
		// request failed
		log.Log.Errorf("query yop order faill,orderId:%s, err:%v]", orderId, err)
		return nil, err
	}

	log.Log.Infof("job_trace: yopResp:%+v", yopResp)
	//yopResp.Result为请求结果
	res := &QueryOrderResp{}
	if err := json.Unmarshal(yopResp.Content, res); err != nil {
		log.Log.Errorf("query yop order fail, orderId:%s, err:%s,content:%s", orderId, res.Result.Message, string(yopResp.Content))
		return nil, err
	}
	log.Log.Infof("divide resp=%s", yopResp.Content)
	//if res.Result.Code != "OPR00000" {
	//	log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", orderId, res.Result.Message,string(yopResp.Content))
	//	return nil,fmt.Errorf("query yop order fail code:%s,message:%s",res.Result.Code,res.Result.Message)
	//}
	//
	//
	//if res.Result.Status != "SUCCESS" {
	//	log.Log.Errorf("query yop order fail, orderId:%s, status:%s", order.OrderId, res.Result.Status)
	//	return errdef.ORDER_YOP_NOT_PAY
	//}

	return res, nil
}

type DivideBackDetail struct {
	Amount           string `json:"amount"`
	DivideBackReason string `json:"divideBackReason"`
	DivideDetailNo   string `json:"divideDetailNo"`
}

// 申请分账资金归还
func (c YopClient) DivideBack(divideBackRequestId, divideRequestId, orderId, uniqueOrderNo, amount, divideDetailNo string) (*DivideBackResp, error) {
	var priKey = request.IsvPriKey{Value: c.PrivateKey, CertType: request.RSA2048}
	var yopRequest = &request.YopRequest{}
	yopRequest.AppId = c.AppID
	yopRequest.ApiUri = "/rest/v1.0/divide/back"
	yopRequest.HttpMethod = constants.POST_HTTP_METHOD
	yopRequest.IsvPriKey = priKey
	yopRequest.AddParam("parentMerchantNo", c.Mid)
	yopRequest.AddParam("merchantNo", c.Mid)
	yopRequest.AddParam("divideBackRequestId", divideBackRequestId)
	yopRequest.AddParam("divideRequestId", divideRequestId)
	yopRequest.AddParam("orderId", orderId)
	yopRequest.AddParam("uniqueOrderNo", uniqueOrderNo)

	info := &DivideBackDetail{
		Amount:           amount,
		DivideBackReason: "分账错误",
		DivideDetailNo:   divideDetailNo,
	}
	detail := make([]*DivideBackDetail, 0)
	detail = append(detail, info)
	bts, _ := json.Marshal(detail)

	yopRequest.AddParam("divideBackDetail", string(bts))

	log.Log.Infof("divideBack_trace: yopRequest:%+v", yopRequest)
	yopResp, err := client.DefaultClient.Request(yopRequest)
	if nil != err {
		// request failed
		log.Log.Errorf("query yop order faill,orderId:%s, err:%v]", orderId, err)
		return nil, err
	}

	log.Log.Infof("divideBack_trace: yopResp:%+v", yopResp)
	//yopResp.Result为请求结果
	res := &DivideBackResp{}
	if err := json.Unmarshal(yopResp.Content, res); err != nil {
		log.Log.Errorf("divideBack_trace: query yop order fail, orderId:%s, err:%s,content:%s", orderId, res.Result.Message, string(yopResp.Content))
		return nil, err
	}
	log.Log.Infof("divideBack_trace: divide resp=%s", yopResp.Content)
	//if res.Result.Code != "OPR00000" {
	//	log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", orderId, res.Result.Message,string(yopResp.Content))
	//	return nil,fmt.Errorf("query yop order fail code:%s,message:%s",res.Result.Code,res.Result.Message)
	//}
	//
	//
	//if res.Result.Status != "SUCCESS" {
	//	log.Log.Errorf("query yop order fail, orderId:%s, status:%s", order.OrderId, res.Result.Status)
	//	return errdef.ORDER_YOP_NOT_PAY
	//}

	return res, nil
}
