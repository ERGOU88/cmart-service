package models

type NftOrders struct {
	Id                   int    `json:"id" xorm:"not null pk autoincr INT(11)"`
	OrderId              string `json:"order_id" xorm:"not null default '' comment('订单编号') unique VARCHAR(50)"`
	Extra                string `json:"extra" xorm:"comment('记录订单相关扩展数据') TEXT"`
	OrderTypeName        string `json:"order_type_name" xorm:"not null default '' comment('订单类型名称') VARCHAR(50)"`
	Transaction          string `json:"transaction" xorm:"not null default '' comment('第三方订单号') VARCHAR(100)"`
	PayStatus            int    `json:"pay_status" xorm:"not null default 0 comment('支付状态 0 待付款 1 已超时/已取消 2 已付款 3 苹果已上传票据 待校验    4：已退款') index TINYINT(2)"`
	PayChannelId         int    `json:"pay_channel_id" xorm:"not null default 0 comment('关联支付渠道id 1 支付宝 2 微信  3 苹果支付') INT(10)"`
	UserId               string `json:"user_id" xorm:"not null default '' comment('买家uid') index VARCHAR(60)"`
	ProductAmount        int    `json:"product_amount" xorm:"not null default 0 comment('商品总金额 (分) ') INT(10)"`
	OrderAmount          int    `json:"order_amount" xorm:"not null default 0 comment('订单合计金额 (分)') INT(10)"`
	DiscountAmount       int    `json:"discount_amount" xorm:"not null default 0 comment('订单优惠金额 (分)') INT(10)"`
	PayAmount            int    `json:"pay_amount" xorm:"not null default 0 comment('应付金额') INT(10)"`
	PayTime              int    `json:"pay_time" xorm:"not null default 0 comment('订单支付时间') INT(11)"`
	FinishTime           int    `json:"finish_time" xorm:"not null default 0 comment('订单完成时间') INT(11)"`
	CloseTime            int    `json:"close_time" xorm:"not null default 0 comment('订单关闭时间') INT(11)"`
	IsDelete             int    `json:"is_delete" xorm:"not null default 0 comment('是否删除 0 未删 1 已删') INT(11)"`
	CreateAt             int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt             int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	ChannelId            int    `json:"channel_id" xorm:"not null default 0 comment('购买渠道，1001 android ; 1002 ios 1003 小程序 1004 h5') INT(10)"`
	Count                int    `json:"count" xorm:"not null comment('购买数量') INT(10)"`
	ProductType          int    `json:"product_type" xorm:"not null default 0 comment('商品类型 0一级市场商品类型  1二级市场寄售商品') INT(11)"`
	ConsignmentSaleId    int64  `json:"consignment_sale_id" xorm:"comment('寄售id') BIGINT(20)"`
	PlatformCommission   int    `json:"platform_commission" xorm:"not null default 0 comment('平台佣金') INT(11)"`
	DivideDetail         string `json:"divide_detail" xorm:"default '' comment('分账明细') VARCHAR(2048)"`
	DivideOrderId        string `json:"divide_order_id" xorm:"comment('分账订单号') unique VARCHAR(256)"`
	SettleTime           int    `json:"settle_time" xorm:"default 0 comment('结算时间') INT(11)"`
	DivideStatus         int    `json:"divide_status" xorm:"not null default 0 comment('分账状态 0未开始分账 1结算成功 2发起分账 3分账处理中  4分账成功') TINYINT(2)"`
	PlatformFee          int    `json:"platform_fee" xorm:"default 0 comment('平台处理的商户手续非') INT(11)"`
	ItemId               string `json:"item_id" xorm:"comment('item_id') VARCHAR(128)"`
	ItemNo               string `json:"item_no" xorm:"comment('藏品唯一标识') VARCHAR(128)"`
	IsDiscountPrice      int    `json:"is_discount_price" xorm:"comment('是否使用优惠购购买') TINYINT(1)"`
	OrderType            int    `json:"order_type" xorm:"default 0 comment('订单类型(0藏品订单，1盲盒订单)') TINYINT(1)"`
	IsBulkPurchase       int    `json:"is_bulk_purchase" xorm:"not null default 0 comment('是否批量购买') TINYINT(2)"`
	MerchantDivideStatus int    `json:"merchant_divide_status" xorm:"not null default 0 comment('手续费是否分账给商户 0 无 1 已分') INT(4)"`
}
