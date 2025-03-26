package zhitanMETA

type CommonPageRequest struct {
	Page     int `form:"page"`
	PageSize int `form:"page-size"`
}
type CommonSignRequest struct {
	Time int    `form:"time"`
	Sign string `form:"sign"`
}
type ArtListRequest struct {
	CommonPageRequest
	CommonSignRequest
}

type TradeListRequest struct {
	StartTime int `form:"start-time"`
	Limit     int `form:"limit"`
	CommonSignRequest
}

type UserHoldListRequest struct {
	Addr string `form:"addr"`
	CommonPageRequest
	CommonSignRequest
}

type NoticListRequest struct {
	CommonPageRequest
	CommonSignRequest
}

type QuickBuyListRequest struct {
	ID int `form:"id"`
	CommonPageRequest
}
