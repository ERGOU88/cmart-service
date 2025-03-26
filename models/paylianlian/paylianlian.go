package paylianlian

import (
	lianlian "cmart-service/server/tools/pay_lianlian"
	"context"
	"fmt"
	"io/ioutil"
)

var PayLianLian *lianlian.Client

func NewLianLianPay(oidPartner, privateKeyPath, publicKeyPath, debug string, isProd bool) (*lianlian.Client, error) {
	publickKey, err := ioutil.ReadFile(publicKeyPath)
	if err != nil {
		return nil, err
	}
	
	privateKey, err := ioutil.ReadFile(privateKeyPath)
	if err != nil {
		return nil, err
	}
	
	fmt.Printf("privateKey:%s", string(privateKey))
	
	PayLianLian = lianlian.NewClient(oidPartner, privateKey, publickKey, isProd, debug)
	//PayLianLian.SetCountry()
	
	return PayLianLian, nil
}

// busi_partner 必传
// 虚拟商品销售：101001。
// 实物商品销售：109001
func UnifiedOrder(tm, goodsName, tradeNum, expire, notifyUrl, partner string, userId int, payMoney float64) (*lianlian.UnifiedOrderResponse, error) {
	//timeStamp := time.Now().Format(consts.FORMAT_WX_TM)
	//初始化参数Map
	bm := make(lianlian.BodyMap)
	bm.Set("api_version", "1.0").
		Set("time_stamp", tm).
		Set("platform", "").
		Set("user_id", userId).
		Set("busi_partner", "101001").
		Set("no_order", tradeNum).
		Set("dt_order", tm).
		Set("name_goods", goodsName).
		Set("money_order", payMoney).
		Set("notify_url", notifyUrl).
		Set("risk_item", fmt.Sprintf("{\"user_info_bind_phone\":\"19933610000\",\"user_info_dt_register\":\"%s\",\"frms_ware_category \":\"1009\"}", tm)).
		Set("flag_pay_product", "0").
		Set("flag_chnl", "H5").
		Set("bank_code", "0100000")
	//Set("card_type", "")
	resp, err := PayLianLian.UnifiedOrder(context.Background(), bm)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

//参数名	是否必传	类型	长度	描述
//timestamp	必传	Date	14	时间戳，格式yyyyMMddHHmmss HH以24小时为准，如20170309143712。timestamp 与连连服务器的时间(北京时间)之间的误差不能超过30分钟。
//oid_partner	必传	String	16	商户号，ACCP系统分配给平台商户的唯一编号。测试环境商户号
//txn_type	必传	String	不限	交易类型。
//用户充值：USER_TOPUP
//商户充值：MCH_TOPUP
//普通消费：GENERAL_CONSUME
//担保消费：SECURED_CONSUME
//注意：当使用余额、优惠券、银行卡等组合支付方式且收款方为多个时，选择担保消费：SECURED_CONSUME
//user_id	可选	String	64	用户在商户系统中的唯一编号。交易类型非商户充值时必传。
//user_type	可选	String	不限	用户类型。默认：注册用户。
//注册用户：REGISTERED
//匿名用户：ANONYMOUS
//notify_url	可选	String	512	交易结果异步通知接收地址，建议HTTPS协议。
//return_url	可选	String	255	交易返回地址，支付结果页面返回地址。默认返回方式为post请求。
//若想更改为get请求，可在返回地址增加jump=page字段，例如:https://open.lianlianpay.com?jump=page
//pay_expire	可选	String	不限	支付有效期，逾期将会关闭交易。单位：分钟，默认3天；
//建议:最短失效时间间隔大于5分钟。

//商户订单信息orderInfo
//参数名	是否必传	类型	长度	描述
//txn_seqno	必传	String	64	商户系统唯一交易流水号。由商户自定义。
//txn_time	必传	String	14	商户系统交易时间。
//格式：yyyyMMddHHmmss。
//total_amount	必传	Number	(8,2)	订单总金额，单位为元，精确到小数点后两位。
//fee_amount	可选	Number	(8,2)	手续费金额。单位为元，精确到小数点后两位。会自动收取到平台商户的自有资金账户。金额设定支持低于订单总金额的20%，或者低于10元但不高于订单金额。
//order_info	可选	String	255	订单信息，在查询API和支付通知中原样返回，可作为自定义参数使用。
//goods_name	可选	String	256	商品描述信息。
//goods_url	可选	String	1024	订单及商品展示地址。
//coupon_pay_mode	可选	String	不限	优惠券支付模式：默认，CONSUME_SUCCESS_PAY。
//CONSUME_SUCCESS_PAY：支付成功后，转到担保账户。
//SECURED_CONFIRM_AUTO：担保确认后转到担保账户，优惠券金额由系统计算。
//SECURED_CONFIRM_SUBMIT：担保确认后转到担保账户，优惠券金额由商户上送。
func TradeCreate(timestamp, oidPartner, txnType, userId, userType, notifyUrl, returnUrl, payExpire, txnSeqno, txnTime, payeeId, payeeType string, totalAmount float64) (*lianlian.TradeCreateResponse, error) {
	orderMp := make(map[string]interface{}, 0)
	orderMp["txn_seqno"] = txnSeqno
	orderMp["txn_time"] = txnTime
	orderMp["total_amount"] = totalAmount
	orderMp["order_info"] = "ssss"
	orderMp["goods_name"] = "vvvv"
	//orderInfo, err := util.JsonFast.Marshal(orderMp)
	//if err != nil {
	//	log.Log.Errorf("lianlian_trace: marshal order info fail, err:%s, orderInfo:%s", err, orderInfo)
	//}
	
	
	//初始化参数Map
	bm := make(lianlian.BodyMap)
	bm.Set("timestamp", timestamp).
		Set("oid_partner", oidPartner).
		Set("user_id", userId).
		Set("txn_type", txnType).
		Set("user_type", userType).
		Set("notify_url", notifyUrl).
		Set("return_url", returnUrl).
		Set("pay_expire", payExpire).
		//Set("txn_seqno", txnSeqno).
		//Set("txn_time", txnTime).
		//Set("risk_item", fmt.Sprintf("{\"user_info_bind_phone\":\"19933610000\",\"user_info_dt_register\":\"%s\",\"frms_ware_category \":\"1009\"}", timestamp)).
		//Set("total_amount", totalAmount).
		Set("orderInfo", orderMp)
		//Set("payee_id", payeeId).
		//Set("payee_type", payeeType)
	//Set("card_type", "")
	resp, err := PayLianLian.TradeCreate(context.Background(), bm)
	if err != nil {
		return resp, err
	}
	
	return resp, nil
}

// 获取随机密码因子
func GetRandom(timestamp, oidPartner, flagChanel, pkgName, appName, userId string) (*lianlian.GetRandomResponse, error) {
	//初始化参数Map
	bm := make(lianlian.BodyMap)
	bm.Set("timestamp", timestamp).
		Set("oid_partner", oidPartner).
		Set("user_id", userId).
		Set("flag_chnl", flagChanel).
		Set("pkg_name", pkgName).
		Set("app_name", appName)
	
	resp, err := PayLianLian.GetPasswordRandom(context.Background(), bm)
	if err != nil {
		return resp, err
	}
	
	return resp, nil
}

// 银行卡快捷支付
func PaymentBankCard(timestamp, oidPartner, riskItem, userId, txnSeqno, totalAmount, password, randomKey,
	linkedAcctno, linkedPhone, linkedAcctname, idType, idNo, linkedAgrtno, method, amount string) (*lianlian.PaymentBankCardResponse, error) {
	//初始化参数Map
	bm := make(lianlian.BodyMap)
	bm.Set("timestamp", timestamp).
		Set("oid_partner", oidPartner).
		Set("txn_seqno", txnSeqno).
		Set("total_amount", totalAmount).
		Set("risk_item", riskItem).
		Set("user_id", userId).
		Set("amount", amount).
		Set("method", method)
	
	if password != "" {
		bm.Set("password", password)
	}
	
	if randomKey != "" {
		bm.Set("random_key", randomKey)
	}
	
	if linkedAcctno != "" {
		bm.Set("linked_acctno", linkedAcctno)
	}
	
	if linkedPhone != "" {
		bm.Set("linked_phone", linkedPhone)
	}
	
	if linkedAcctname != "" {
		bm.Set("linked_acctname", linkedAcctname)
	}
	
	if idType != "" {
		bm.Set("id_type", idType)
	}
	
	if idNo != "" {
		bm.Set("id_no", idNo)
	}
	
	if linkedAgrtno != "" {
		bm.Set("linked_agrtno", linkedAgrtno)
	}
	
	resp, err := PayLianLian.PaymentBankCard(context.Background(), bm)
	if err != nil {
		return resp, err
	}
	
	return resp, nil
}

// 交易二次短信验证
func ValidationSms(timestamp, oidPartner, payerType, payerId, txnSeqno, totalAmount, token, verifyCode string) (*lianlian.ValidationSmsResponse, error) {
	//初始化参数Map
	bm := make(lianlian.BodyMap)
	bm.Set("timestamp", timestamp).
		Set("oid_partner", oidPartner).
		Set("payer_type", payerType).
		Set("payer_id", payerId).
		Set("txn_seqno", txnSeqno).
		Set("total_amount", totalAmount).
		Set("token", token).
		Set("verify_code", verifyCode)
	
	resp, err := PayLianLian.ValidationSms(context.Background(), bm)
	if err != nil {
		return resp, err
	}
	
	return resp, nil
}
