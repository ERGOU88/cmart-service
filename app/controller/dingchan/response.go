package dingchan

// FirmOfferResponse 交易实盘响应
type FirmOfferResponse struct {
	Name           string  `json:"name"`
	Image          string  `json:"image"`
	Price          float64 `json:"price"`
	CirculateCount int     `json:"circulateCount"`
	TxCount5M      int     `json:"txCount5m"`
	TxAmount5M     float64 `json:"txAmount5m"`
	TxCount1H      int     `json:"txCount1h"`
	TxAmount1H     float64 `json:"txAmount1h"`
	TxCount24H     int     `json:"txCount24h"`
	TxAmount24H    float64 `json:"txAmount24h"`
	TxCountToday   int     `json:"txCountToday"`
	TxAmountToday  float64 `json:"txAmountToday"`
	ComputeTime    int64   `json:"computeTime"`
}

type ConsignmentSaleProductInfo struct {
	ItemID   string `json:"item_id" xorm:"item_id"`
	MinPrice int    `json:"min_price" xorm:"min_price"`
}

type CastingActCount struct {
	ItemId   string `xorm:"item_id"`
	ActCount int64  `xorm:"act_count"`
}

type OrderCount struct {
	ItemId      string `json:"item_id"`
	OrderCount  int    `json:"order_count"`
	OrderAmount int    `json:"order_amount"`
}

// OrderListResponse 交易列表响应
type OrderListResponse struct {
	TxID         string `json:"txId"`
	AlbumName    string `json:"albumName"`
	AlbumImage   string `json:"albumImage"`
	ItemNo       string `json:"itemNo"`
	BuyerID      string `json:"buyerId"`
	BuyerName    string `json:"buyerName"`
	BuyerWallet  string `json:"buyerWallet"`
	SellerID     string `json:"sellerId"`
	SellerName   string `json:"sellerName"`
	SellerWallet string `json:"sellerWallet"`
	Date         int64  `json:"date"`
	Count        int    `json:"count"`
	TotalAmount  int    `json:"totalAmount"`
}

// NoticeListResponse 公告列表
type NoticeListResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Link  string `json:"link"`
}

// UserOrdersResponse 一键导入响应
type UserOrdersResponse struct {
	GNum     string  `json:"gNum"`
	BoughtAt int64   `json:"boughtAt"`
	Cost     float64 `json:"cost"`
	Name     string  `json:"name"`
	ImageURL string  `json:"imageUrl"`
}
