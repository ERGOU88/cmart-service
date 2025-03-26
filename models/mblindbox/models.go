package mblindbox

import "cmart-service/server/models/mannouncement"

type SaleProduct struct {
	BlindId    string `json:"blindId"`
	SeriesId   int    `json:"series_id" xorm:"not null default 0 comment('盲盒系列id') index INT(11)"`
	SaleCount  int64  `json:"saleCount"` //寄售量
	BlindName  string `json:"blind_name" xorm:"not null default '' comment('盲盒名称') VARCHAR(255)"`
	BlindImage string `json:"blind_image" xorm:"not null default '' comment('盲盒主图路径') VARCHAR(512)"`
	BlindType  int    `json:"blind_type" xorm:"not null default 0 comment('盲盒类型 0 售卖盲盒 1 空投盲盒 2 合成盲盒') TINYINT(2)"`
	SalePrice  int64  `json:"salePrice"` //售价
	SaleTime   int64  `json:"saleTime"`  //售卖时间
	// 增加 流通量
	ActCount   int64 `json:"actCount"`   // 流通量
	Stat       int   `json:"stat"`       // 1售卖中 2已退市
	LimitPrice int64 `json:"limitPrice"` //限价
	Quantity   int   `json:"quantity"`   // 限量
}

type SaleListReq struct {
	Size          int    `json:"size"`          //每页数量
	Cursor        string `json:"cursor"`        //游标
	SeriesId      int    `json:"seriesId"`      //盲盒系列id
	SortActCount  string `json:"sortActCount"`  //asc desc
	SortSalePrice string `json:"sortSalePrice"` // asc desc
	SortSaleTime  string `json:"sortSaleTime"`  //asc desc
}

type SaleDetailInfoReq struct {
	BlindId string `json:"blindId"`
}

type SaleDetailListReq struct {
	BlindId       string `json:"blindId"`
	Size          int    `json:"size"` //每页数量
	Page          int    `json:"page"` //页码
	SortSalePrice string `json:"sortSalePrice"`
	SortOrderNum  string `json:"sortOrderNum"`
}

type UserSalePubReq struct {
	UserId    string `json:"userId"`
	BlindId   string `json:"blindId"`
	SalePrice int64  `json:"salePrice"`
	WalletIds []int  `json:"walletIds"`
	Oid       string `json:"oid"`
	DealPass  string `json:"dealPass"`
}
type Cursor struct {
	Slot int `json:"slot"`
	Idx  int `json:"idx"`
}

type SaleListResponse struct {
	Cursor string        `json:"cursor"` //游标
	List   []SaleProduct `json:"list"`
}

type SaleDetailInfoResponse struct {
	SaleCount                  int64                            `json:"saleCount"` //寄售量
	MinPrice                   int64                            `json:"minPrice"`
	ActCount                   int64                            `json:"actCount"`   //流通量
	Stat                       int                              `json:"stat"`       // 1售卖中 2已退市
	LimitPrice                 int64                            `json:"limitPrice"` //限价
	LimitPriceAnnouncementList []mannouncement.AnnouncementList `json:"limitPriceAnnouncementList"`
}

type LimitPriceAnnouncement struct {
	Title      string `json:"title"`
	Creator    string `json:"creator"`
	CreateTime int64  `json:"createTime"`
	BlindImage string `json:"blindImage"`
}

type SaleDetailListResponse struct {
	List  []SaleDetail `json:"list"`
	Total int64        `json:"total"`
}

type SaleDetail struct {
	SaleId     int64  `json:"saleId"`
	IsLock     int    `json:"isLock"` //0 未锁定 1锁定
	WalletName string `json:"wallet_name"`
	Wallet     []int  `json:"wallet"` //返回绑定钱包的idß
	BlindName  string `json:"blind_name" xorm:"not null default '' comment('盲盒名称') VARCHAR(255)"`
	SalePrice  int64  `json:"salePrice"`
	OrderNum   int    `json:"order_num" xorm:"not null default 0 comment('盲盒序号') INT(11)"`
}

type Wallet struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type SaleSelfOrderListRequest struct {
	Page     int    `json:"page"`
	Size     int    `json:"size"`
	UserId   string `json:"userId"`
	SaleStat int    `json:"saleStat"` //0 全部 1 寄售中 2已售
}

type SaleSelfOrderListResponse struct {
	List []SaleSelfOrderList `json:"list"`
}

type SaleSelfOrderList struct {
	Id         int64  `json:"id"`
	BlindName  string `json:"blindName"`
	BlindImage string `json:"blindImage"`
	Stat       int    `json:"stat"`      // 1寄售中 2寄售中已锁定  3已售
	CreateAt   int64  `json:"createAt"`  // 时间
	SalePrice  int    `json:"salePrice"` // 寄售价/成交价
	CostPrice  int64  `json:"costPrice"` // 成本价
	WalletIds  string `json:"wallet_ids" xorm:"not null comment('盲盒唯一编号') VARCHAR(128)"`
}
