package msale

type AddSaleCollectionRequest struct {
	ItemId           string `json:"itemId"`           //藏品id
	Begin            int64  `json:"begin"`            //售卖开始时间
	End              int64  `json:"end"`              //售卖结束时间
	LimitPrice       int64  `json:"limitPrice"`       //限价
	LimitLowestPrice int64  `json:"limitLowestPrice"` //限价最低价
	Partitions       []int  `json:"partitions"`       //分区
}

type UpdateSaleCollectionLimitPriceRequest struct {
	ID               int64 `json:"id"`               //id
	LimitPrice       int64 `json:"limitPrice"`       //限价
	LimitLowestPrice int64 `json:"limitLowestPrice"` //限价最低价
}

type UpdateSaleCollectionTurnWeightRequest struct {
	ID         int `json:"id"`         //itemId
	TurnWeight int `json:"turnWeight"` //+/- 流通量
}

type CloseSaleCollectionRequest struct {
	ID     int `json:"id" binding:"required"` //itemId
	Status int `json:"status"`                //状态
}

type SaleCollectionListRequest struct {
	Page      int    `json:"page"`
	Size      int    `json:"size"`
	Mobile    string `json:"mobile"`
	Partition int    `json:"partition" form:"partition"`
}

type SaleCollectionResponseResponse struct {
	List  []SaleCollectionModel `json:"list"`
	Total int64                 `json:"total"`
}

type PlatformUserListResponse struct {
	List  []PlatformSaleUserModel `json:"list"`
	Total int64                   `json:"total"`
}

/*
当前寄售数量
寄售最低价/均价
开放时间
发行量/流通量
用户持有量/平均成本
平台持有量
平台成本
藏品换手率
状态
*/
type SaleCollectionModel struct {
	CollectionName    string  `json:"collectionName" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	SaleCount         int64   `json:"saleCount"`         //当前寄售数量
	SaleMinPrice      int64   `json:"saleMinPrice"`      //寄售最低价
	SaleAvgPrice      int64   `json:"saleAvgPrice"`      //寄售最均价
	Begin             int64   `json:"begin"`             //寄售开始时间
	End               int64   `json:"end"`               //寄售结束时间
	SaleTotal         int64   `json:"saleTotal"`         //发行量
	UserHoldCount     int64   `json:"userHoldCount"`     //用户持有量
	PlatformHoldCount int64   `json:"platformHoldCount"` //平台持有量
	ActCount          int64   `json:"actCount"`          //流通量
	BlockchainCount   int64   `json:"blockchain_count"`  //区块链存量
	PlatformCost      string  `json:"platformCost"`      //todo 平台成本
	UserCost          string  `json:"userCost"`          //todo 用户成本
	TurnOverRate      float64 `json:"turnOverRate"`      //藏品换手率
	Stat              int     `json:"stat"`              //1寄售中   2已退市
	ItemId            string  `json:"itemId"`
	LimitPrice        int     `json:"limitPrice"`
	Id                int64   `json:"id"`
	IsConsignmentSale int     `json:"isConsignmentSale"` //是否关闭寄售
	TurnWeight        int     `json:"turn_weight"`       //调整权重
	LimitLowestPrice  int     `json:"limitLowestPrice"`  //限价最低价
	Partitions        []int   `json:"partitions"`        //分区
}

type PlatformSaleUserModel struct {
	UserId                string                 `json:"userId"`             //uid
	MobileNum             string                 `json:"mobileNum"`          //手机号
	Nickname              string                 `json:"nickname"`           //昵称
	SaleCount             int64                  `json:"saleCount"`          //当前卖单量
	SaleOutTotalCount     int64                  `json:"saleOutTotalCount"`  //总成交量
	SaleOutDailyCount     int64                  `json:"saleOutDailyCount"`  //当日成交量
	SaleOutTotalAmount    int64                  `json:"saleOutTotalAmount"` //总成交额
	SaleOutDailyAmount    int64                  `json:"saleOutDailyAmount"` //当日成交额
	ItemNumCount          int64                  `json:"itemNumCount"`       //藏品总数
	CollectionSaleDetails []CollectionSaleDetail `json:"saleDetails"`        //藏品明细
}

type CollectionSaleDetail struct {
	ItemId         string `json:"itemId"`         //藏品id
	CollectionName string `json:"collectionName"` //藏品名称
	Total          int64  `json:"total"`          //总数
	SaleCount      int64  `json:"saleCount"`      //挂单量
}

type PlatformUserSaleRecordModel struct {
	Id                 int64  `json:"id"`
	UserId             string `json:"userId"`             //uid
	MobileNum          string `json:"mobileNum"`          //手机号
	CollectionName     string `json:"collectionName"`     //藏品名称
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

type SaleOrderListRequest struct {
	Page           int    `json:"page"`
	Size           int    `json:"size"`
	Start          int64  `json:"start"`
	End            int64  `json:"end"`
	OrderId        string `json:"orderId"`
	SortPaidTime   string `json:"sortPaidTime"`
	MobileNum      string `json:"mobileNum"`
	SaleMobile     string `json:"saleMobile"` //卖方手机号
	CollectionName string `json:"collectionName"`
	ItemNo         string `json:"itemNo"`
	PayStatus      string `json:"payStatus"`
	SourceType     string `json:"sourceType"`
	PayChannel     string `json:"payChannel"`
	IsTradeAccount string `json:"isTradeAccount"`
	TradeType      string `json:"tradeType"` // 1买 2卖
	OrderType      string `json:"-"`
}

type SaleOrderListModel struct {
	Id                 int    `json:"id"`
	OrderId            string `json:"orderId"`            //订单号
	CollectionName     string `json:"collectionName"`     //藏品名称
	ItemId             string `json:"itemId"`             //藏品id
	PayAmount          int64  `json:"payAmount"`          //支付金额
	SalerMobileNum     string `json:"salerMobileNum"`     //卖单手机号
	PayTime            int64  `json:"payTime"`            //支付时间
	BuyerMobileNum     string `json:"buyerMobileNum"`     //买家手机号
	PayChannelId       int    `json:"payChannelId"`       //渠道id
	Price              int64  `json:"price"`              //藏品实际价格
	PayStatus          int    `json:"payStatus"`          //0 待付款 1 已超时/已取消 2 已付款 3 苹果已上传票据 待校验    4：已退款'
	DivideStatus       int    `json:"divideStatus"`       //分账状态 0未开始分账 1结算成功 2发起分账 3分账处理中  4分账成功
	PlatformCommission int    `json:"platformCommission"` //二级市场交易佣金
	ItemNo             string `json:"item_no"`            //藏品唯一标识
	RecordType         int    `json:"record_type"`        // 0 手续费 1 官方出货
	Count              int    `json:"count"`
	IsBulkPurchase     int    `json:"is_bulk_purchase"` // 是否批量购 1是
	CreateAt           int    `json:"create_at"`
}

type SaleOrderListResponse struct {
	List      []SaleOrderListModel `json:"list"`
	Total     int64                `json:"total"`
	Amount    int64                `json:"amount"`
	UserTotal int64                `json:"user_total"`
}

type SaleCirculationListResponse struct {
	List        []SaleOrderListModel `json:"list"`
	TotalProfit int64                `json:"totalProfit"`
	Total       int64                `json:"total"`
}

type SaleRecordAddRequest struct {
	MobileNum string `json:"mobileNum"`
	ItemId    string `json:"itemId"`
	SalePrice int64  `json:"salePrice"`
	SaleCount int64  `json:"saleCount"`
}

type SaleRecordCancelRequest struct {
	Id int64 `json:"id"`
}

type PlatformUserCollectionListRequest struct {
	MobileNum string `json:"mobileNum"`
}

type PlatformUserCollectionListResponse struct {
	List  []PlatformUserCollectionListModel `json:"list"`
	Total int64                             `json:"total"`
}

type PlatformUserCollectionListModel struct {
	ItemId         string `json:"itemId"`
	CollectionName string `json:"collectionName"`
	Total          int64  `json:"total"`
}

type AnnouncementAddRequest struct {
	Typ     int    `json:"typ"`
	ItemId  string `json:"itemId"`
	IsPub   int    `json:"isPub"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type AnnouncementEditRequest struct {
	Id      int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	Typ     int    `json:"typ" xorm:"not null default 0 comment('1运营 2活动 3限价 4藏品') TINYINT(1)"`
	ItemId  string `json:"itemId" xorm:"not null comment('藏品id') VARCHAR(128)"`
	IsTop   int    `json:"isTop" xorm:"not null default 0 comment('是否置顶') TINYINT(1)"`
	IsPub   int    `json:"isPub" xorm:"not null default 0 comment('是否上架') TINYINT(1)"`
	Cover   string `json:"cover" xorm:"not null comment('封面地址') VARCHAR(128)"`
	Title   string `json:"title" xorm:"not null comment('标题 eg：<${{title}}>寄售限价修改为 ${{limit_price}}元') VARCHAR(128)"`
	Content string `json:"content" xorm:"not null comment('内容 内容和title同理') VARCHAR(128)"`
}

type AnnouncementTopRequest struct {
	ID  int64 `json:"id"`
	Top int   `json:"top"`
}

type AnnouncementListRequest struct {
	Page    int    `json:"page"`
	Size    int    `json:"size"`
	Title   string `json:"title"`
	SortTyp string `json:"sortTyp"`
	SortTop string `json:"sortTop"`
	ItemID  string `json:"itemId"`
}

type AnnouncementListResponse struct {
	List  []AnnouncementListModel
	Total int64 `json:"total"`
}

type AnnouncementListModel struct {
	Id             int64  `json:"id"`
	Title          string `json:"title"`
	Content        string `json:"content"`
	Typ            int    `json:"typ"`
	CollectionName string `json:"collectionName"`
	ItemID         string `json:"itemId"`
	IsPub          int    `json:"isPub"`
	IsTop          int    `json:"isTop"`
	CreatedAt      int64  `json:"createdAt"`
}

// AddLockOrderRequest
// @Description:
type AddLockOrderRequest struct {
	ItemID  string `json:"itemId"`
	LockNum int    `json:"lockNum"`
}
type LockOrderInfoResponse struct {
	Id        int    `json:"id"`
	ItemId    string `json:"itemId"`
	ItemName  string `json:"itemName"`
	LockNum   int    `json:"lockNum"`
	SaleNum   int64  `json:"saleNum"`
	FinishNum int64  `json:"finishNum"`
}
type CancelLockOrderRequest struct {
	Id int `json:"id"`
}

type ProductsForLockOrder struct {
	ItemID   string `json:"itemId" xorm:"item_id"`
	ItemName string `json:"itemName"`
	SaleNum  int    `json:"saleNum"`
}

// PartitionAddRequest 添加分区
type PartitionAddRequest struct {
	Name string `json:"name" binding:"required"`
}

// PartitionSortRequest 排序
type PartitionSortRequest struct {
	Id   int `json:"id" binding:"required"`
	Sort int `json:"sort" binding:"required"`
}

// PartitionEditRequest 编辑分区
type PartitionEditRequest struct {
	ItemID     string `json:"itemId" binding:"required"`
	Partitions []int  `json:"partitions" binding:"required"`
}
