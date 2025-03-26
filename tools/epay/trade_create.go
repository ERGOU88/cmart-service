package epay

// 聚合支付下单请求参数
type TradePreCreate struct {
	Amount          string    `json:"amount"`
	CardNo          string    `json:"card_no"`         // 银行卡号-如果填了会自动在支付页面填入输入框
	IdNo            string    `json:"id_no"`           // 身份证号-如果填了会自动在支付页面填入输入框
	MerchantId      string    `json:"merchant_id"`     // 商户id
	NotifyUrl       string    `json:"notify_url"`      // 回调地址
	OrderNo         string    `json:"order_no"`        // 订单id
	PaymentType     int       `json:"payment_type"`    // 4快捷1，6=快捷支付2，其他等后续更新
	ReturnUrl       string    `json:"return_url"`      // 同步返回地址
	RealName        string    `json:"real_name"`       // 真实姓名-如果填了会自动在支付页面填入输入框
	Sign            string    `json:"sign"`            // 签名
	Timestamp       string    `json:"timestamp"`       // 时间戳
	Telephone       string    `json:"telephone"`       // 手机号-如果填了会自动在支付页面填入输入框
}

// 聚合支付下单返回
type TradePreCreateResponse struct {
	Code         int         `json:"code"`
	Msg          string      `json:"msg"`
	Data         interface{} `json:"data"`
}

type Data struct {
	MerchantId      string    `json:"merchant_id"`
	PayUrl          string    `json:"pay_url"`
	Time            string    `json:"time"`
	Sign            string    `json:"sign"`
}

func (pay TradePreCreate) APIName() string {
	return "v2/order/create"
}

func (pay TradePreCreate) Params() map[string]interface{} {
	return structToMap(pay, 0)
}
