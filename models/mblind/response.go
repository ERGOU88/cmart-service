package mblind

type ListBlindBoxResponse struct {
	ID            int             `json:"id"`
	BlindId       string          `json:"blindId"`
	BlindName     string          `json:"blindName"`
	TotalStock    int             `json:"totalStock"`
	AirDrop       int             `json:"airDrop"`
	SaleNum       int             `json:"saleNum"`
	Price         int             `json:"price"`
	OpenCount     int             `json:"openCount"`
	CoverImage    string          `json:"coverImage"`
	Prize         []PrizeResponse `json:"prize"`
	BlindSeries   string          `json:"blindSeries"`
	Sort          int             `json:"sort"`
	Status        int             `json:"status"`
	CastingStatus int             `json:"castingStatus"`
	LastAction    string          `json:"lastAction"`
	OpenTime      int             `json:"openTime"`
	SaleOut       int             `json:"saleOut"`
}

type PrizeResponse struct {
	BlindId  string `json:"-" xorm:"'blind_id'"`
	ItemName string `json:"itemName" xorm:"'item_name'"`
	Limit    int    `json:"limit" xorm:"'limit'"`
	Rate     int    `json:"rate" xorm:"'rate'"`
}

type OpenCount struct {
	BlindId   string `xorm:"'blind_id'"`
	OpenCount int    `xorm:"'open_count'"`
}
type DropCount struct {
	BlindId   string `xorm:"'blind_id'"`
	DropCount int    `xorm:"'drop_count'"`
}
type BlindBoxInfoResponse struct {
	Id                 int                   `json:"id"`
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
	OpeningMedia       int                   `json:"openingMedia"`
	OpenBackground     int                   `json:"openBackground"`
	OpenTime           int                   `json:"open_time"`
}

// PrizeConfigResponse 奖品编辑
type PrizeConfigResponse struct {
	Id         int    `json:"id"`
	PrizeType  int    `json:"prizeType,omitempty"`
	ItemId     string `json:"itemId" xorm:"'prize_id'"`
	Rate       int    `json:"rate" xorm:"'rate'"`
	MinNum     int    `json:"minNum,omitempty"`
	MaxNum     int    `json:"maxNum,omitempty"`
	Limit      int    `json:"limit" xorm:"'limit'"`
	IsProtect  int    `json:"isProtect" xorm:"'is_protect'"`
	PrizeLevel int    `json:"prizeLevel" xorm:"'prize_level'"`
}

type SaleBlindResponseResponse struct {
	List  []SaleBlindModel `json:"list"`
	Total int64            `json:"total"`
}

type SaleBlindModel struct {
	BlindName         string  `json:"blindName" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	SaleCount         int64   `json:"saleCount"`         //当前寄售数量
	SaleMinPrice      int64   `json:"saleMinPrice"`      //寄售最低价
	SaleAvgPrice      int64   `json:"saleAvgPrice"`      //寄售最均价
	Begin             int64   `json:"begin"`             //寄售开始时间
	End               int64   `json:"end"`               //寄售结束时间
	SaleTotal         int64   `json:"saleTotal"`         //发行量
	UserHoldCount     int64   `json:"userHoldCount"`     //用户持有量
	PlatformHoldCount int64   `json:"platformHoldCount"` //平台持有量
	ActCount          int64   `json:"actCount"`          //流通量
	BlockchainCount   int64   `json:"blockchainCount"`   //区块链存量
	PlatformCost      string  `json:"platformCost"`      //todo 平台成本
	UserCost          string  `json:"userCost"`          //todo 用户成本
	TurnOverRate      float64 `json:"turnOverRate"`      //藏品换手率
	Stat              int     `json:"stat"`              //1寄售中   2已退市
	BlindId           string  `json:"blindId"`
	LimitPrice        int     `json:"limitPrice"`
	Id                int64   `json:"id"`
	IsConsignmentSale int     `json:"isConsignmentSale"` //是否关闭寄售
	TurnWeight        int     `json:"turnWeight"`        //调整权重
}

type BlindOpenRecordListResponse struct {
	ID        int    `json:"id" xorm:"'id'"`
	BlindId   string `json:"blindId" xorm:"'blind_id'"`
	BlindName string `json:"blindName" xorm:"'blind_name'"`
	PrizeName string `json:"prizeName" xorm:"'prize_name'"`
	MobileNum string `json:"mobileNum" xorm:"'mobile_num'"`
	UserId    string `json:"userId" xorm:"'user_id'"`
	Hash      string `json:"hash" xorm:"'hash'"`
	OpenTime  int64  `json:"openTime" xorm:"'open_time'"`
}

type PlatformUserBlindListModel struct {
	BlindId   string `json:"blindId"`
	BlindName string `json:"blindName"`
	Total     int64  `json:"total"`
}

type PlatformUserBlindListResponse struct {
	List  []PlatformUserBlindListModel `json:"list"`
	Total int64                        `json:"total"`
}

type PlatformUserSaleRecordModel struct {
	Id                 int64  `json:"id"`
	UserId             string `json:"userId"`             //uid
	MobileNum          string `json:"mobileNum"`          //手机号
	BlindName          string `json:"blindName"`          //盲盒名称
	SaleTotal          int64  `json:"saleTotal"`          //总卖单量
	SaleOutTotalCount  int64  `json:"saleOutTotalCount"`  //总成交量
	RemainSaleTotal    int64  `json:"remainSaleTotal"`    //剩余卖单量
	SalePrice          int64  `json:"salePrice"`          //卖单价格
	SaleOutTotalAmount int64  `json:"saleOutTotalAmount"` //成交额
	SaleTime           int64  `json:"saleTime"`           //挂单时间
	IsCancel           int    `json:"is_cancel"`
}

type PlatformUserSaleListResponse struct {
	List  []PlatformUserSaleRecordModel `json:"list"`
	Total int64                         `json:"total"`
}

type SoldBlindBoxResponse struct {
	Id              int    `json:"id"`
	BlindNo         string `json:"blindNo"`
	MobileNum       string `json:"mobileNum"`
	UserId          string `json:"userId"`
	ReceiveAt       int    `json:"-"`
	ReceiveAtString string `json:"receiveAtString"`
}
