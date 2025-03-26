package huifu

type CommonResponseField struct {
	RespCode string `json:"resp_code"` //返回码
	RespDesc string `json:"resp_desc"` //返回描述
}

// OpenWalletResulet 钱包开通结果（同步和异步结果相同）
type OpenWalletNotify struct {
	CommonResponseField
	OrderDate string `json:"order_date"` //订单日期
	OrderId   string `json:"order_id"`   //订单号
	UserName  string `json:"user_name"`  //用户姓名
	IdCard    string `json:"Id_card"`    //证件号
	//以下参数可选
	IdCardType string `json:"id_card_type"` //证件类型
	UserId     string `json:"user_id"`      //用户ID
	UserMobile string `json:"user_mobile"`  //手机号
	MerPriv    string `json:"mer_priv"`     //商户私有域
	Extension  string `json:"extension"`    //扩展域
	UserCustId string `json:"user_cust_id"` //钱包用户客户号
	AcctId     string `json:"acct_id"`      //钱包子账户号
	FeeCustId  string `json:"fee_cust_id"`  //手续费用户客户号
	FeeAcctId  string `json:"fee_acct_id"`  //手续费子账户号
	FeeAmt     string `json:"fee_amt"`      //手续费金额
}

type WalletPayResponse struct {
	CommonResponseField
	MerCustId string `json:"mer_cust_id"` //商户客户号
	OrderId   string `json:"order_id"`
	OrderDate string `json:"order_date"`
	TransAmt  string `json:"trans_amt"`
	MerPriv   string `json:"mer_priv"`
	Uuid      string `json:"uuid"`
	PayUrl    string `json:"pay_url"`
}

// WalletPayNotify 钱包支付响应
type WalletPayNotify struct {
	CommonResponseField
	MerCustId     string `json:"mer_cust_id"`   //商户客户号
	UserCustId    string `json:"user_cust_id"`  //用户客户号
	TransStat     string `json:"trans_stat"`    //交易状态  S：成功，C：交易关闭
	DivDetails    string `json:"div_details"`   //分账账户串
	OrderId       string `json:"order_id"`      //订单号
	OrderDate     string `json:"order_date"`    //订单日期
	TransAmt      string `json:"trans_amt"`     //订单金额
	PlatformSeqId string `json:"platformSeqId"` //平台交易唯一标识号
	PayType       string `json:"pay_type"`      //交易类型
}

// DelayPayResponse 延迟分账响应
type DelayPayResponse struct {
	CommonResponseField
	MerCustId     string `json:"mer_cust_id"`     //商户客户号
	OrderId       string `json:"order_id"`        //订单号
	OrderDate     string `json:"order_date"`      //订单日期
	PlatformSeqId string `json:"platform_seq_id"` //本平台交易唯一标识号
	OrgOrderId    string `json:"org_order_id"`    //原订单号
	OrgOrderDate  string `json:"org_order_date"`  //原订单日期
	OrgTransType  string `json:"org_trans_type"`  //原交易类型
	TransAmt      string `json:"trans_amt"`       //订单确认金额
	DivDetails    string `json:"div_details"`     //入账明细
	InAcctId      string `json:"in_acct_id"`      //入账账户号
	InCustId      string `json:"in_cust_id"`      //入账客户号
}

type CommonResponse struct {
	CheckValue string `json:"check_value"`
}

type OpenWalletResponse struct {
	RespCode    string `json:"resp_code"`
	RespDesc    string `json:"resp_desc"`
	RedirectUrl string `json:"redirect_url"`
}

type HuiFuNotify struct {
	CheckValue string `form:"check_value" binding:"required"`
}

type WalletQueryResponse struct {
	CommonResponseField
	UserCustId   string `json:"user_cust_id"` //用户客户号
	AcctInfoList string `json:"acct_info_list"`
}

type AcctInfoList struct {
	AcctId        string `json:"acct_id"`
	AcctUsageType string `json:"acct_usage_type"`
	StatFlag      string `json:"stat_flag"` //0：注销 1：正常
}

type WalletOpenStatusQueryResponse struct {
	RespCode      string `json:"resp_code"`
	RespDesc      string `json:"resp_desc"`
	MerCustId     string `json:"mer_cust_id"`
	UserCustId    string `json:"user_cust_id"`
	OrderDate     string `json:"order_date"`
	OrderId       string `json:"order_id"`
	TransType     string `json:"trans_type"`
	TransStat     string `json:"trans_stat"` //I：初始 P：处理中 S：成功 F：失败
	TransRespCode string `json:"trans_resp_code"`
	TransRespDesc string `json:"trans_resp_desc"`
	AcctId        string `json:"acct_id"` //默认账号
}
