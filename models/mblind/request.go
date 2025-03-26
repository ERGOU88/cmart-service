package mblind

import common "cmart-service/server/models/common"

// AddRequest 添加盲盒请求
type AddRequest struct {
	BlindName          string        `json:"blindName" binding:"required"`
	CoverImage         string        `json:"coverImage" binding:"required"`
	Gif                string        `json:"gif"`
	DetailImage        string        `json:"detailImage" binding:"required"`
	TotalStock         int           `json:"totalStock" binding:"required"` //发行总量
	Stock              int           `json:"stock" `                        //销售的库存数量
	BeginAppointmentTm int           `json:"beginAppointmentTm"`
	EndAppointmentTm   int           `json:"endAppointmentTm"`
	SaleTime           int           `json:"saleTime" binding:"required"`
	Price              int           `json:"price"  binding:"required"`
	ProductID          string        `json:"productId" binding:"required"`
	BlindSeries        int           `json:"blindSeries"`
	Prize              []PrizeConfig `json:"prize" binding:"required"`
	CreatorId          int           `json:"creatorId" form:"creatorId"`
	OpenMedia          int           `json:"openMedia" binding:"required"`
	OpenBackground     int           `json:"openBackground" binding:"required"`
	OpenTime           int           `json:"openTime" form:"openTime" binding:"required"`
}

type PrizeConfig struct {
	PrizeType  int    `json:"prizeType,omitempty"`
	ItemId     string `json:"itemId" xorm:"'prize_id'"`
	Rate       int    `json:"rate" xorm:"'rate'"`
	MinNum     int    `json:"minNum,omitempty"`
	MaxNum     int    `json:"maxNum,omitempty"`
	Limit      int    `json:"limit" xorm:"'limit'"`
	IsProtect  int    `json:"isProtect" xorm:"'is_protect'"`
	PrizeLevel int    `json:"prizeLevel" xorm:"'prize_level'"`
}

// CommonIdRequest id请求
type CommonIdRequest struct {
	ID int `json:"id" form:"id" binding:"required"`
}

// CommonBlindID 盲盒id查询
type CommonBlindID struct {
	BlindID string `json:"blindID" form:"blindID" binding:"required"`
}

// ListBlindBox 盲盒了列表接口
type ListBlindBox struct {
	Name string `form:"name"`
	common.PageListRequest
}

// EditRequest 编辑请求
type EditRequest struct {
	CommonIdRequest
	BlindName          string                `json:"blindName" binding:"required"`
	CoverImage         string                `json:"coverImage" binding:"required"`
	Gif                string                `json:"gif"`
	DetailImage        string                `json:"detailImage" binding:"required"`
	TotalStock         int                   `json:"totalStock" binding:"required"` //发行总量
	Stock              int                   `json:"stock" `                        //销售的库存数量
	BeginAppointmentTm int                   `json:"beginAppointmentTm"`
	EndAppointmentTm   int                   `json:"endAppointmentTm"`
	SaleTime           int                   `json:"saleTime" binding:"required"`
	Price              int                   `json:"price"  binding:"required"`
	ProductID          string                `json:"productId" binding:"required"`
	BlindSeries        int                   `json:"blindSeries"`
	Prize              []PrizeConfigResponse `json:"prize" binding:"required"`
	CreatorId          int                   `json:"creatorId" form:"creatorId"`
	OpenMedia          int                   `json:"openMedia" binding:"required"`
	OpenBackground     int                   `json:"openBackground" binding:"required"`
	OpenTime           int                   `json:"openTime" form:"openTime" binding:"required"`
}

// OnAndOffShelvesRequest 上下架
type OnAndOffShelvesRequest struct {
	BlindId string `json:"blindId" binding:"required"`
	BuyType int    `json:"buy_type"` // 0 无需预约购买 1 需要
	Status  int    `json:"status"`   //0下架，1上架
}

// AirDropRequest 空投请求
type AirDropRequest struct {
	OpType      int      `json:"opType"`
	BlindId     string   `json:"blindId" binding:"required"`
	ToMobileNum []string `json:"toMobileNum" binding:"required"`
	//Times       int      `json:"times" binding:"required"` //空投次数

}

type SetSoldOut struct {
	Status   int    `json:"status"` // 1 售罄 0 正常
	BlindId  string `json:"blindId" binding:"required"`
	SeriesId int    `json:"series_id"`
}

// SortRequest 排序
type SortRequest struct {
	BlindId string `json:"blindId" binding:"required"`
	Sort    int    `json:"sort"`
}

type OpenRecordRequest struct {
	common.PageListRequest
	Mobile  string `form:"mobile"`
	UserId  string `form:"userId"`
	BlindId string `form:"blindId"`
	StartAt int64  `form:"startAt"`
	EndAt   int64  `form:"endAt"`
}

// AddSaleBlindRequest 盲盒添加寄售
type AddSaleBlindRequest struct {
	BlindId    string `json:"blindId" binding:"required"`    //藏品id
	Begin      int64  `json:"begin" binding:"required"`      //售卖开始时间
	End        int64  `json:"end" binding:"required"`        //售卖结束时间
	LimitPrice int64  `json:"limitPrice" binding:"required"` //限价
}

// UpdateSaleBlindLimitPriceRequest 盲盒调整限价
type UpdateSaleBlindLimitPriceRequest struct {
	ID         int64 `json:"id" binding:"required"`         //id
	LimitPrice int64 `json:"limitPrice" binding:"required"` //限价

}

// UpdateSaleBlindTurnWeightRequest 修改流通量
type UpdateSaleBlindTurnWeightRequest struct {
	ID         int `json:"id" binding:"required"` //itemId
	TurnWeight int `json:"turnWeight"`            //+/- 流通量
}

// CloseSaleBlindRequest 关闭寄售
type CloseSaleBlindRequest struct {
	ID     int `json:"id" binding:"required"` //itemId
	Status int `json:"status"`                //状态
}

// SaleBlindListRequest 盲盒列表
type SaleBlindListRequest struct {
	common.PageListRequest
	Mobile string `json:"mobile" form:"mobile"`
}

// CombinedAirDropRequest 组合空投
type CombinedAirDropRequest struct {
	Ids      []string `json:"ids" binding:"required"`        // 筛选条件藏品id列表
	ToItemId string   `json:"to_item_id" binding:"required"` // 赠送的藏品id
}

// SaleRecordAddRequest 卖单请求
type SaleRecordAddRequest struct {
	MobileNum string `json:"mobileNum"`
	BlindId   string `json:"blindId"`
	SalePrice int64  `json:"salePrice"`
	SaleCount int64  `json:"saleCount"`
}

type ListBlindBoxSoldOutRequest struct {
	common.PageListRequest
	BlindId   string `form:"blindId" binding:"required"`
	MobileNum string `form:"mobileNum"`
	UserId    string `form:"userId"`
	BlindNo   string `form:"blindNo"`
	StartAt   int    `form:"startAt"`
	EndAt     int    `form:"endAt"`
}
