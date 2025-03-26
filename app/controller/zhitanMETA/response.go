package zhitanMETA

// ArtListResponse 藏品列表响应
type ArtListResponse struct {
	ID            int    `json:"id"`
	TokenId       string `json:"token_id"`
	Name          string `json:"name"`
	ImgUrl        string `json:"img_url"`
	ReleasePrice  string `json:"release_price"`
	ReleaseTime   string `json:"release_time"`
	MinPrice      string `json:"min_price"`
	CreatorName   string `json:"creator_name"`
	CreatorAvatar string `json:"creator_avatar"`
	ReleaseNum    string `json:"release_num"`
	SaleNum       string `json:"sale_num"`
	LocksNum      string `json:"locks_num"`
}

// TradeListResponse 实时交易
type TradeListResponse struct {
	ID         int    `json:"id"`
	No         int    `json:"no"`
	TxHash     string `json:"tx_hash"`
	To         string `json:"to"`
	From       string `json:"from"`
	TradePrice string `json:"trade_price"`
	TradeTime  string `json:"trade_time"`
}

// UserHoldeListResponse 用户持仓
type UserHoldeListResponse struct {
	ID       int    `json:"id"`
	No       int    `json:"no"`
	BuyPrice string `json:"buy_price"`
	BuyTime  string `json:"buy_time"`
}

// NoticListResponse 公告列表
type NoticListResponse struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Time    string `json:"time"`
	ImgURL  string `json:"img_url"`
	URL     string `json:"url"`
}

// QuickBuyListResponse 快捷跳转
type QuickBuyListResponse struct {
	ID     int    `json:"id"`
	No     int    `json:"no"`
	Price  int    `json:"price"`
	Status int    `json:"status"`
	URL    string `json:"url"`
}

type CastingActCount struct {
	ItemId   string
	ActCount int64
}

type ConsignmentSaleProductInfo struct {
	ItemID   string `xorm:"'item_id'"`
	MinPrice int    `xorm:"'min_price'"`
	LocksNum string `xorm:"'locks_num'"`
}
