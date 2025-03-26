package msale

import (
	"cmart-service/server/models"
	"cmart-service/server/models/mannouncement"
)

type SaleProduct struct {
	ItemId          string `json:"itemId"`
	SeriesId        int    `json:"series_id" xorm:"not null default 0 comment('藏品系列id') index INT(11)"`
	SaleCount       int64  `json:"saleCount"` //寄售量
	CollectionName  string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	CollectionImage string `json:"collection_image" xorm:"not null default '' comment('藏品主图路径') VARCHAR(512)"`
	CollectionType  int    `json:"collection_type" xorm:"not null default 0 comment('藏品类型 0 售卖藏品 1 空投藏品 2 合成藏品') TINYINT(2)"`
	SalePrice       int64  `json:"salePrice"` //售价
	SaleTime        int64  `json:"saleTime"`  //售卖时间
	// 增加 流通量
	ActCount         int64 `json:"actCount"`         // 流通量
	Stat             int   `json:"stat"`             // 1售卖中 2已退市
	LimitPrice       int64 `json:"limitPrice"`       //限价
	LimitLowestPrice int64 `json:"limitLowestPrice"` //最低限价
	Quantity         int   `json:"quantity"`         // 限量
	Partitions       []int `json:"partitions"`       //分区
}

type SaleListReq struct {
	Size          int    `json:"size"`          //每页数量
	Cursor        string `json:"cursor"`        //游标
	SeriesId      int    `json:"seriesId"`      //藏品系列id
	SortActCount  string `json:"sortActCount"`  //asc desc
	SortSalePrice string `json:"sortSalePrice"` // asc desc
	SortSaleTime  string `json:"sortSaleTime"`  //asc desc
	Partition     int    `json:"partition"`     //分区id
}

type SaleDetailInfoReq struct {
	ItemId string `json:"itemId"`
}

type SaleDetailListReq struct {
	ItemId        string `json:"itemId"`
	Size          int    `json:"size"` //每页数量
	Page          int    `json:"page"` //页码
	SortSalePrice string `json:"sortSalePrice"`
	SortOrderNum  string `json:"sortOrderNum"`
}

type UserSalePubReq struct {
	UserId    string `json:"userId"`
	ItemId    string `json:"itemId"`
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
	Title           string `json:"title"`
	Creator         string `json:"creator"`
	CreateTime      int64  `json:"createTime"`
	CollectionImage string `json:"collectionImage"`
}

type SaleDetailListResponse struct {
	List  []SaleDetail `json:"list"`
	Total int64        `json:"total"`
}

type SaleDetail struct {
	SaleId         int64  `json:"saleId"`
	IsLock         int    `json:"isLock"` //0 未锁定 1锁定
	WalletName     string `json:"wallet_name"`
	Wallet         []int  `json:"wallet"` //返回绑定钱包的idß
	CollectionName string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	SalePrice      int64  `json:"salePrice"`
	OrderNum       int    `json:"order_num" xorm:"not null default 0 comment('藏品序号') INT(11)"`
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
	Id              int64  `json:"id"`
	CollectionName  string `json:"collectionName"`
	CollectionImage string `json:"collectionImage"`
	Stat            int    `json:"stat"`      // 1寄售中 2寄售中已锁定  3已售
	CreateAt        int64  `json:"createAt"`  // 时间
	SalePrice       int    `json:"salePrice"` // 寄售价/成交价
	CostPrice       int64  `json:"costPrice"` // 成本价
	WalletIds       string `json:"wallet_ids" xorm:"not null comment('藏品唯一编号') VARCHAR(128)"`
}

type PartitionListResponse struct {
	Id      int    `json:"id"`
	Name    string `json:"name"`
	Banners []models.Banner
}
