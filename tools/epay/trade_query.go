package epay

// epay查询订单请求参数
type TradeQuery struct {
	MerchantId      string    `json:"merchant_id"`     // 商户id
	OrderNo         string    `json:"order_no"`        // 订单id
	Sign            string    `json:"sign"`            // 签名
	Timestamp       string    `json:"timestamp"`       // 时间戳
}

// 聚合支付查询订单返回参数
type TradeQueryResponse struct {
	Code         int         `json:"code"`
	Msg          string      `json:"msg"`
	Data         interface{} `json:"data"`
}

type QueryResp struct {
	MerchantId      string    `json:"merchant_id"`
	OrderNo         string    `json:"order_no"`        // 订单id
	Amount          float64   `json:"amount"`
	OrderStatus     int       `json:"order_status"`     // 2支付,3表示成功，4支付失败,5已过期
	Timestamp       string    `json:"timestamp"`
	FailureReason   string    `json:"failure_reason"`
	Sign            string    `json:"sign"`
}

func (pay TradeQuery) APIName() string {
	return "v2/order/query"
}

func (pay TradeQuery) Params() map[string]interface{} {
	return structToMap(pay, 0)
}
