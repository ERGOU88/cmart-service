package morder

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/go-xorm/xorm"
)

// 删除订单/取消订单 请求参数
type ChangeOrderReq struct {
	OrderId    string `binding:"required" json:"order_id"` // 订单id
	UserId     string `json:"user_id"`
	PayChannel int    `json:"pay_channel"` // 支付方式 1 支付宝 2 微信 3 苹果
}

type PlaceOrderReq struct {
	UserId      string `json:"user_id"`
	ClientIp    string `json:"client_ip"`
	ItemId      string `json:"item_id"` // 藏品id
	Channel     int    //  购买渠道，1001 android ; 1002 ios 1003 小程序
	ProductType int    `json:"productType"` //商品类型  0一级商品  1寄售
	SaleId      string `json:"saleId"`      //寄售方uid
	IsAutoLock  int    `json:"isAutoLock"`  //是否自动购买  0则必传saleId   1 则不用传寄售方uid
	Count       int    `json:"count"`       //批量购买数量
	WalletId    int    `json:"wallet_id"`
	MinPrice    int    `json:"min_price"`
	MaxPrice    int    `json:"max_price"`
}

// 盲盒下单
type PlaceBlindBoxReq struct {
	UserId      string `json:"user_id"`
	ClientIp    string `json:"client_ip"`
	BlindId     string `json:"blind_id"` // 盲盒id
	Channel     int    //  购买渠道，1001 android ; 1002 ios 1003 小程序
	ProductType int    `json:"productType"` //商品类型  0一级商品  1寄售
	SaleId      string `json:"saleId"`      //寄售方uid
	IsAutoLock  int    `json:"isAutoLock"`  //是否自动购买  0则必传saleId   1 则不用传寄售方uid
}

// 设置订单退款状态
type SetOrderRefundStatus struct {
	Status  int    `json:"status"` // 3 已退款
	OrderId string `json:"order_id"`
}

// 下单返回数据
type OrderResp struct {
	ClientIp           string `json:"client_ip"` // ip地址
	UserId             string `json:"user_id"`
	OrderId            string `json:"order_id"`              // 订单id
	IsEnough           bool   `json:"is_enough" xorm:"-"`    // 库存标识 是否足够 false 库存不足
	Total              int    `json:"total" xorm:"-"`        // 购买的件数
	PayAmount          int    `json:"pay_amount" xorm:"-"`   // 应付金额
	Amount             string `json:"amount" xorm:"-"`       // 金额（元）
	CreateTm           string `json:"create_tm" xorm:"-"`    // 订单创建时间
	CreateAt           int    `json:"create_at"`             // 订单创建时间戳
	PayDuration        int64  `json:"pay_duration" xorm:"-"` // 支付时长
	PayStatus          int    `json:"pay_status" xorm:"-"`   // 0 待支付 1 已超时/已取消 2 已支付
	ChannelId          int    `json:"channel_id" xorm:"-"`   // 购买渠道，1001 android ; 1002 ios 1003 小程序
	PayType            int    `json:"pay_type" xorm:"-"`     // 支付方式
	PayChannelName     string `json:"pay_channel_name" xorm:"-"`
	TransferHash       string `json:"transfer_hash" xorm:"not null default '' comment('藏品交易hash') VARCHAR(512)"`
	OrderNum           int    `json:"order_num" xorm:"not null default 0 comment('藏品序号') INT(11)"`
	Stock              int    `json:"stock" xorm:"not null comment('销售总量') INT(11)"`
	ItemNo             string `json:"item_no" xorm:"not null default '' comment('藏品唯一编码') VARCHAR(256)"`
	CreatorName        string `json:"creator_name" xorm:"not null default '' comment('创作者名称') VARCHAR(60)"`
	CollectionName     string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	CollectionImage    string `json:"collection_image" xorm:"not null default '' comment('藏品主图路径') VARCHAR(512)"`
	ItemId             string `json:"item_id" xorm:"not null default '' comment('藏品id') VARCHAR(128)"`
	CreatorAvatar      string `json:"creator_avatar"`
	CreatorId          int    `json:"creator_id"`
	ItemHash           string `json:"item_hash"`
	CastingId          int64  `json:"casting_id"`             // 铸造表数据id
	HasPreOrder        bool   `json:"has_pre_order" xorm:"-"` // 是否已下单 true 已下单
	IapProductId       string `json:"iap_product_id"`         // 苹果订单id
	PayTime            int    `json:"pay_time" xorm:"-"`      // 支付时间
	Mobile             string `json:"mobile"`
	RegisterAt         int    `json:"register_at" xorm:"-"`
	RegIp              string `json:"reg_ip" xorm:"-"`
	IdCard             string `json:"id_card" xorm:"-"`
	BackgroundImage    string `json:"background_image" xorm:"not null default '' comment('背景图') VARCHAR(512)"`
	CollectionDetail   string `json:"collection_detail" xorm:"comment('藏品详情') TEXT"`
	TagName            string `json:"tag_name"`
	Keywords           string `json:"keywords" xorm:"not null default '' comment('关键词') VARCHAR(255)"`
	YMin               int    `json:"y_min" xorm:"not null default 0 comment('y轴旋转下限') INT(8)"`
	YMax               int    `json:"y_max" xorm:"not null default 0 comment('y轴旋转上限') INT(8)"`
	CurPrice           int    `json:"cur_price" xorm:"not null default 0 comment('商品价格（分）') INT(10)"`
	MarketPrice        int    `json:"market_price" xorm:"not null default 0 comment('划线价格（分）') INT(10)"`
	AfterService       string `json:"after_service" xorm:"default '' comment('售后服务') VARCHAR(1000)"`
	SaleTime           int    `json:"sale_time" xorm:"not null default 0 comment('发售时间') INT(11)"`
	Display3d          string `json:"display3d" xorm:"not null default '' comment('3D展示链接') VARCHAR(255)"`
	CollectionSort     int    `json:"collection_sort" xorm:"not null default 0 comment('排序权重 倒序') INT(11)"`
	CollectionCreateAt int    `json:"collection_create_at" xorm:"not null default 0 comment('藏品创建时间') INT(11)"`
	SeriesName         string `json:"series_name" xorm:"not null default '' comment('藏品系列名称') VARCHAR(60)"`
	MediaType          int    `json:"media_type" xorm:"not null default 0 comment('0 3d 1 图片 2 视频 3 音频') TINYINT(1)"`
	MediaUrl           string `json:"media_url" xorm:"not null default '' comment('3d模型/图片/视频/音频 地址') VARCHAR(512)"`
	GiftDurationLimit  int    `json:"gift_duration_limit,omitempty"`
	SeriesId           int    `json:"series_id,omitempty" xorm:"-"`
	TagId              int    `json:"tag_id,omitempty" xorm:"-"`
	Id                 int    `json:"id,omitempty" xorm:"-"`
	ProductType        int    `json:"productType,omitempty" xorm:"-"` //商品类型 0一级市场商品类型  1二级市场寄售商品'
	SaleId             int64  `json:"sale_id,omitempty" xorm:"-"`     //售卖id
	SalerUserId        string `json:"saler_userId,omitempty" xorm:"-"`
	SalerMobileNum     string `json:"saler_mobile_num,omitempty" xorm:"-"`
	WalletIds          []int  `json:"wallet_ids,omitempty" xorm:"-"`
	IsDiscountPrice    int    `json:"isDiscountPrice" xorm:"-"`
	SalerAccountType   int    `json:"salerAccountType" xorm:"-"` //'账号类型 0 普通用户 1 官方账号 2 发行商'
	OrderType          int    `json:"order_type" xorm:"-"`

	IsBulkPurchase int                       `json:"is_bulk_purchase" xorm:"-"` // 是否批量购买 0 否 1 是
	Products       []*models.NftOrderProduct `json:"products,omitempty" xorm:"-"`
	DivideStatus   int                       `json:"divide_status,omitempty" xorm:"-"`
	RealPayMethod  string                    `json:"real_pay_method" xorm:"-"` //支付渠道返回的支付方式
}

type OrderModel struct {
	Engine *xorm.Session
	Order  *models.NftOrders
}

func NewOrderModel(engine *xorm.Session) *OrderModel {
	return &OrderModel{
		Engine: engine,
		Order:  new(models.NftOrders),
	}
}

func (m *OrderModel) AddNftOrder(order *models.NftOrders) (int64, error) {
	return m.Engine.InsertOne(order)
}

func (m *OrderModel) AddNftOrderProduct(info *models.NftOrderProduct) (int64, error) {
	return m.Engine.Table("nft_order_product").InsertOne(info)
}

func (m *OrderModel) GetOrderProducts(orderId string) ([]*models.NftOrderProduct, error) {
	var list []*models.NftOrderProduct
	if err := m.Engine.Where("order_id=?", orderId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *OrderModel) GetOrderProductsByCondition(condition string) (int64, error) {
	return m.Engine.Where(condition).Count(&models.NftOrderProduct{})
}

func (m *OrderModel) GetOrder(orderId string) (*models.NftOrders, error) {
	order := &models.NftOrders{}
	ok, err := m.Engine.Where("order_id=?", orderId).Get(order)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, errors.New("order not found")
	}

	return order, nil
}

// 更新订单信息
func (m *OrderModel) UpdateOrderInfo(condition, cols string, order *models.NftOrders) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(order)
}

// 获取订单商品
func (m *OrderModel) GetOrderCollection(orderId string) (*models.NftOrderProduct, error) {
	info := &models.NftOrderProduct{}
	ok, err := m.Engine.Where("order_id=?", orderId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 更新订单商品
func (m *OrderModel) UpdateOrderCollection(cols string, info *models.NftOrderProduct) (int64, error) {
	return m.Engine.Where("id=?", info.Id).Cols(cols).Update(info)
}

// 获取订单列表
func (m *OrderModel) GetOrderList(condition string, offset, size int) ([]*models.NftOrders, error) {
	var list []*models.NftOrders
	if err := m.Engine.Where(condition).Limit(size, offset).Desc("create_at").Find(&list); err != nil {
		return list, err
	}

	return list, nil
}

/*// 获取订单总数
func (m *OrderModel) GetOrderTotal(condition string) (int64, error) {
	return m.Engine.Where(condition).Count(&models.NftOrders{})
}*/

type OrderTotal struct {
	Count       int `json:"count"`
	TotalAmount int `json:"total_amount"`
	TotalUser   int `json:"total_user"`
}

func (m *OrderModel) GetOrderTotal(searchType string, keyword string, payChannelId string, payStatus string, startUnixTime string, endUnixTime string) (OrderTotal, error) {
	sql := "SELECT count(*) as count, sum(pay_amount) as total_amount, count(distinct(no.user_id)) as total_user " +
		"FROM nft_orders AS no LEFT JOIN " +
		"nft_circulation_record AS ncr ON no.order_id = ncr.order_id left join nft_order_product as `op` on no.order_id = `op`.order_id where 1=1 AND no.product_type=0 "

	//关键字查询
	if keyword != "" {
		sql += fmt.Sprintf(" and `op`.%s='%s'", searchType, keyword)
	}

	//支付方式查询
	if payChannelId != "" {
		sql += fmt.Sprintf(" and `no`.`pay_channel_id` in (%s)", payChannelId)
	}

	//支付状态查询
	if payStatus != "" {
		sql += fmt.Sprintf(" and `no`.`pay_status` in (%s)", payStatus)
	}

	//时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `no`.`create_at` >= %s", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `no`.`create_at` between %s and %s ", startUnixTime, endUnixTime)
		}
	}

	info := OrderTotal{}
	ok, err := m.Engine.SQL(sql).Get(&info)
	if !ok || err != nil {
		return info, err
	}

	return info, nil
}

func (m *OrderModel) GetWaterOrderTotal(searchType string, keyword string, startUnixTime string, endUnixTime string) (int64, error) {
	sql := "SELECT count(*) " +
		"FROM nft_orders AS no LEFT JOIN " +
		"nft_circulation_record AS ncr ON no.order_id = ncr.order_id left join nft_order_product as `op` on no.order_id = `op`.order_id where `no`.`pay_status`=2"

	//关键字查询
	if keyword != "" {
		sql += fmt.Sprintf(" and `op`.%s='%s'", searchType, keyword)
	}

	//时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `no`.`create_at` >= %s", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `no`.`create_at` between %s and %s ", startUnixTime, endUnixTime)
		}
	}

	return m.Engine.SQL(sql).Count()
}

// 更新藏品销售库存
const (
	UPDATE_COLLECTION_STOCK = "UPDATE `nft_collection_stock` SET `purchased_num`= `purchased_num`+ ? WHERE item_id=? AND " +
		"`stock` >= `purchased_num`+ ? AND `purchased_num` + ? >= 0 LIMIT 1"
)

func (m *OrderModel) UpdateCollectionStock(itemId string, count int) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_COLLECTION_STOCK, count, itemId, count, count)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

// 添加订单
func (m *OrderModel) AddOrder(info *models.NftOrders) (int64, error) {
	return m.Engine.Omit().Omit("divide_order_id").InsertOne(info)
}

// 添加订单藏品信息
func (m *OrderModel) AddOrderCollection(info *OrderResp) (int64, error) {
	return m.Engine.Table(&models.NftOrderProduct{}).InsertOne(info)
}

// 批量购 添加订单商品
func (m *OrderModel) AddOrderProducts(products []*models.NftOrderProduct) (int64, error) {
	return m.Engine.InsertMulti(products)
}

// 记录订单预购信息 订单+超时时间 针对所有藏品 在付款时间内 只可下单一次
// 7分过期
func (m *OrderModel) RecordOrderPreInfo(userId, orderId string, tm int64) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.ORDER_PRE_INFO, userId), consts.PAYMENT_DURATION,
		fmt.Sprintf("%s_%d", orderId, tm))
}

// 订单成功/订单超时/订单取消 删除订单预购信息
func (m *OrderModel) DelOrderPreInfo(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.ORDER_PRE_INFO, userId))
}

// 获取订单预购信息 (针对所有藏品 只可同时存在一笔待支付订单)
func (m *OrderModel) GetOrderPreInfo(userId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.ORDER_PRE_INFO, userId))
}

// 订单信息记录到redis 7分30秒过期  todo： 如果订单成功/订单过期删除缓存
func (m *OrderModel) RecordOrderInfoByRds(orderId, info string) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.ORDER_INFO, orderId), consts.PAYMENT_DURATION+30, info)
}

// 从redis获取订单缓存
func (m *OrderModel) GetOrderInfoByRds(orderId string) (*OrderResp, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.ORDER_INFO, orderId))
	if info == "" || err != nil {
		return nil, err
	}

	res := &OrderResp{}
	if err := util.JsonFast.Unmarshal([]byte(info), res); err != nil {
		return nil, err
	}

	return res, nil
}

// 删除redis里的缓存
func (m *OrderModel) DelOrderInfoByRds(orderId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.ORDER_INFO, orderId))
}

func (m *OrderModel) GetReceiveReceiptStatus(orderId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.ORDER_RECEIPT_STATUS, orderId))
}

// 设置接收到苹果票据/支付宝回调/微信回调的状态 和 时间
func (m *OrderModel) SetReceiveReceiptStatus(orderId string, tm int64) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.ORDER_RECEIPT_STATUS, orderId), rdskey.KEY_EXPIRE_DAY*60, fmt.Sprintf("%d_%d", 1, tm))
}

// 记录需处理支付超时的订单号
func (m *OrderModel) RecordOrderId(orderId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.NFT_ORDER_EXPIRE, orderId)
}

// 删除需要处理超时的订单
func (m *OrderModel) RemoveOrderId(orderId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SREM(rdskey.NFT_ORDER_EXPIRE, orderId)
}

// 通过用户id获取某用户总购买金额(净销售额 扣除支付通道费用后的金额)
func (m *OrderModel) GetSalesByUserId(userId string) (int64, error) {
	totalAmount, err := m.Engine.Where("user_id=? AND pay_status=2", userId).
		SumInt(models.NftOrders{}, "pay_amount")
	if err != nil {
		return 0, err
	}

	return totalAmount, nil
}

// 通过用户id获取某用户总购买金额(净销售额 扣除支付通道费用后的金额)
func (m *OrderModel) GetSalesByUserIdV2(userId string) (int64, error) {
	totalAmount, err := m.Engine.Where("order_user_id=? AND divide_type=0", userId).
		SumInt(models.PromotionProfitRecord{}, "divisible_amount")
	if err != nil {
		return 0, err
	}

	return totalAmount, nil
}

// 存储易联支付url
func (m *OrderModel) SaveEPayUrl(orderId, payUrl string) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.EPAY_URL, orderId), consts.PAYMENT_DURATION, payUrl)
}

// 获取易联支付url
func (m *OrderModel) GetEPayUrl(orderId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.EPAY_URL, orderId))
}

const (
	GET_USER_SUCCESS_ORDER_BY_ITEM_ID = "SELECT count(1) as count FROM `nft_orders` AS `no` LEFT JOIN nft_order_product AS nop ON no.user_id=nop.user_id WHERE no.pay_status=2 AND no.item_id=? AND no.user_id=?"
)

type SuccessOrderNum struct {
	Count int `json:"count"`
}

// todo : 区分盲盒和藏品
func (m *OrderModel) GetUserSuccessOrderByItemId(userId, itemId string) (int, error) {
	info := SuccessOrderNum{}
	ok, err := m.Engine.SQL(GET_USER_SUCCESS_ORDER_BY_ITEM_ID, itemId, userId).Get(&info)
	if !ok || err != nil {
		return 0, err
	}

	return info.Count, nil
}

// todo: 区分盲盒或者藏品
func (m *OrderModel) GetOrderBySaleId(saleId, orderType string) (*models.NftOrders, error) {
	order := &models.NftOrders{}
	ok, err := m.Engine.Where("consignment_sale_id=? AND product_type=1 AND pay_status=2 AND order_type=?", saleId, orderType).Get(order)
	if !ok || err != nil {
		return nil, err
	}

	return order, nil
}
