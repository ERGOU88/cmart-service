package mfinance

// 流水记录
type RevenueFlowRecord struct {
	Id              int       `json:"id"`
	MobileNum       string    `json:"mobile_num"`
	OrderId         string    `json:"order_id"`
	CreateAt        string    `json:"create_at"`
	ProductType     string    `json:"product_type"`
	OriginalAmount  string    `json:"original_amount"`
	Amount          string    `json:"amount"`
	ProductHash     string    `json:"product_hash"`         // 藏品hash
	Status          int       `json:"status"`
	StatusCn        string    `json:"status_cn"`
	PayChannel      string    `json:"pay_channel"`
	ProductName     string    `json:"product_name"`         // 藏品名称
}
