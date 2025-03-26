package huifu

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type HuiFuCommonField struct {
	Version   string `json:"version"`     //版本号  目前固定为10
	MerCustId string `json:"mer_cust_id"` //商户客户号  商户的唯一标识
	OrderDate string `json:"order_date"`  //订单日期 格式为YYYYMMDD，例如：20160307
	OrderId   string `json:"order_id"`    //由商户生成，必须保证唯一，50位内的字母或数字组合
	RetUrl    string `json:"ret_url"`     //(同步跳转地址
	BgRetUrl  string `json:"bg_ret_url"`  //异步通知
	MerPriv   string `json:"mer_priv"`    //为商户的自定义字段，该字段在交易完成后由本平台原样返回
	Extension string `json:"extension"`   //用于扩展请求参数
}
type OpenWalletRequest struct {
	HuiFuCommonField
	UserName      string `json:"user_name"`       //用户的真实姓名
	MarketType    string `json:"market_type"`     //应用市场
	AcctUsageType string `json:"acct_usage_type"` //账户用途 buyers_wallet：买家钱包户 wallet：买卖钱包户 买家钱包户：只能用于钱包支付； 买卖钱包户：既可以用于钱包支付，也可以用于钱包收款或分账
	IdCard        string `json:"id_card"`         //证件号
	UserId        string `json:"user_id"`         //外部用户id，必须唯一
	//以下参数可选
	IdCardType string `json:"id_card_type"` //证件类型
	UserMobile string `json:"user_mobile"`  //手机号

}

// WalletPayRequest 统一下单钱包支付
type WalletPayRequest struct {
	HuiFuCommonField
	UserCustId      string `json:"user_cust_id"`
	UserName        string `json:"user_name"`
	IdCardType      string `json:"id_card_type"`
	IdCard          string `json:"id_card"`
	DivType         string `json:"div_type"`          //分账区分  延时分账=1；实时分账=0
	DivDetails      string `json:"div_details"`       //分账账户串
	TransAmt        string `json:"trans_amt"`         //交易金额 带2位小数，格式：12.00
	OrderExpireTime string `json:"order_expire_time"` //订单超时时间
	// goods_tag       string     `json:"goods_tag"` //微信使用
	// mer_cust_id       string     `json:"mer_cust_id"`//微信支付参数
	GoodsDesc   string `json:"goods_desc"`    //商品描述
	GoodsType   string `json:"goods_type"`    //商品类型
	DevInfoJson string `json:"dev_info_json"` //设备信息
	ObjectInfo  string `json:"object_info"`   //藏品信息
	TermType    string `json:"term_type"`     //term_type	终端类型  1：微信小程序2：支付宝小程序3：APP4：H5  如果不传值默认为H5
	LimitPay    string `json:"limit_pay"`     //禁用贷记卡  1为禁用，否则可不填
}

// DivDetails 分账账户串div_details
type DivDetails struct {
	DivCustId   string `json:"divCustId"`   //收款人的客户号，只有卖家账户、买卖家账户、分销员户能够收款
	DivAcctId   string `json:"divAcctId"`   //收款人的账户号，只有卖家账户、买卖家账户、分销员户能够收款
	DivAmt      string `json:"divAmt"`      //分账金额  金额格式必须是###.00
	RiskDivType string `json:"riskDivType"` //分账用途  1：主交易金额:2：商户服务费:3：其他费用
}
type DivideParam struct {
	List []DivDetails
}

func (d *DivideParam) AddDivideDetail(detail DivDetails) {
	d.List = append(d.List, detail)
}
func (d *DivideParam) Encoding() string {
	b, _ := json.Marshal(d.List)
	return string(b)
}

// DevInfoJson 设备信息 dev_info_json
type DevInfoJson struct {
	DevType string `json:"devType"` //设备类型 1-电脑；2-手机。
	IpAddr  string `json:"ipAddr"`  //IP地址
	MAC     string `json:"MAC"`     //与IMEI二选一  去掉特殊的连接符号，如冒号、连接符 如：F0E1D2C3B4A5
	IMEI    string `json:"IMEI"`    //与MAC二选一 移动终端设备的唯一标识
}

// ObjectInfo 藏品信息object_info
type ObjectInfo struct {
	MarketType string `json:"marketType"` //1:一级市场 2:二级市场
}

// DelayPay 延时分账请求
type DelayPay struct {
	Version      string `json:"version"`        //版本号  目前固定为10
	MerCustId    string `json:"mer_cust_id"`    //商户客户号  商户的唯一标识
	OrderDate    string `json:"order_date"`     //订单日期 格式为YYYYMMDD，例如：20160307
	OrderId      string `json:"order_id"`       //由商户生成，必须保证唯一，50位内的字母或数字组合
	OrgOrderId   string `json:"org_order_id"`   //原支付时传入的订单号
	OrgOrderDate string `json:"org_order_date"` //原支付时传入的订单日期
	OrgTransType string `json:"org_trans_type"` //原交易类型
	TransAmt     string `json:"trans_amt"`      //订单确认金额 share_fee_mode=0(非手续费分摊模式)时，以各支付接口返回值的real_trans_amt为准； share_fee_mode=1(手续费分摊模式)时，以各支付接口请求参数的trans_amt为准
	DivDetails   string `json:"div_details"`    //分账账户串
	// DevInfoJson  string       `json:"dev_info_json"`  //设备信息
	ShareFeeMode string `json:"share_fee_mode"` //手续费分摊模式标志 0：非手续费分摊模式 1：手续费分摊模式 默认：0

	MerPriv   string `json:"mer_priv"`  //为商户的自定义字段，该字段在交易完成后由本平台原样返回
	Extension string `json:"extension"` //用于扩展请求参数
}

type HuiFuRequest struct {
	MerCustId  string `json:"mer_cust_id"`
	Version    string `json:"version"`
	CheckValue string `json:"check_value"`
}

func (svc *HuifuPay) DoRequest(url string, params url.Values) (respData []byte, err error) {
	resp, err := http.PostForm(url, params)
	if err != nil {
		fmt.Println("发送POST请求时出错:", err)
		return
	}

	defer resp.Body.Close()
	respData, err = io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	return
}

type WalletStatusQueryRequest struct {
	MerCustId string `json:"mer_cust_id"`
	Version   string `json:"version"`
	OrderDate string `json:"order_date"` //订单日期 格式为YYYYMMDD，例如：20160307
	OrderId   string `json:"order_id"`   //由商户生成，必须保证唯一，50位内的字母或数字组合
	TransType string `json:"trans_type"`
}

type WalletBalanceRequest struct {
	MerCustId  string `json:"mer_cust_id"`
	Version    string `json:"version"`
	UserCustId string `json:"user_cust_id"`
}
type WalletManageRequest struct {
	MerCustId  string `json:"mer_cust_id"`
	Version    string `json:"version"`
	UserCustId string `json:"user_cust_id"` //和userID二选一
	UserId     string `json:"user_id"`
	OrderId    string `json:"order_id"`
	OrderDate  string `json:"order_date"`
}
