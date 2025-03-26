package dingchan

// OrderListRequest 交易列表请求
type OrderListRequest struct {
	Start int64 `json:"start" form:"start" binding:"required"`
	End   int64 `json:"end"  form:"end" binding:"required"`
}

// UserOrdersRequest 一键导入
type UserOrdersRequest struct {
	UserAddress string `form:"userAddress" binding:"required"`
}
