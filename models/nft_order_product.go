package models

type NftOrderProduct struct {
	Id                 int64  `json:"id" xorm:"pk autoincr comment('自增主键') BIGINT(11)"`
	CollectionName     string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	CollectionImage    string `json:"collection_image" xorm:"not null default '' comment('藏品主图路径') VARCHAR(512)"`
	BackgroundImage    string `json:"background_image" xorm:"not null default '' comment('背景图') VARCHAR(512)"`
	UserId             string `json:"user_id" xorm:"not null default '' comment('用户id') VARCHAR(60)"`
	CollectionDetail   string `json:"collection_detail" xorm:"comment('藏品详情') TEXT"`
	Status             int    `json:"status" xorm:"not null default 0 comment('状态（0. 正常 1 无效）') TINYINT(2)"`
	IsDelete           int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') index TINYINT(4)"`
	TagName            string `json:"tag_name" xorm:"not null default '' comment('标签名称') VARCHAR(60)"`
	OrderId            string `json:"order_id" xorm:"not null default '' comment('订单编号') index VARCHAR(50)"`
	Keywords           string `json:"keywords" xorm:"not null default '' comment('关键词') VARCHAR(255)"`
	YMin               int    `json:"y_min" xorm:"not null default 0 comment('y轴旋转下限') INT(8)"`
	YMax               int    `json:"y_max" xorm:"not null default 0 comment('y轴旋转上限') INT(8)"`
	CurPrice           int    `json:"cur_price" xorm:"not null default 0 comment('商品价格（分）') INT(10)"`
	MarketPrice        int    `json:"market_price" xorm:"not null default 0 comment('划线价格（分）') INT(10)"`
	ItemId             string `json:"item_id" xorm:"not null default '' comment('藏品id') VARCHAR(128)"`
	AfterService       string `json:"after_service" xorm:"default '' comment('售后服务') VARCHAR(1000)"`
	SaleTime           int    `json:"sale_time" xorm:"not null default 0 comment('发售时间') INT(11)"`
	CreatorId          int    `json:"creator_id" xorm:"not null default 0 comment('创作者id') INT(11)"`
	CreatorType        int    `json:"creator_type" xorm:"not null default 0 comment('创作者类型 0 平台 1 普通用户') TINYINT(1)"`
	Display3d          string `json:"display3d" xorm:"not null default '' comment('3D展示链接') VARCHAR(512)"`
	CollectionSort     int    `json:"collection_sort" xorm:"not null default 0 comment('排序权重 倒序') INT(11)"`
	CollectionCreateAt int    `json:"collection_create_at" xorm:"not null default 0 comment('藏品创建时间') INT(11)"`
	CreatorName        string `json:"creator_name" xorm:"not null default '' comment('创作者名称') VARCHAR(60)"`
	CreatorAvatar      string `json:"creator_avatar" xorm:"not null default '' comment('创作者头像') VARCHAR(512)"`
	SeriesName         string `json:"series_name" xorm:"not null default '' comment('藏品系列名称') VARCHAR(60)"`
	ItemHash           string `json:"item_hash" xorm:"not null default '' comment('藏品对应的区块链hash') VARCHAR(512)"`
	CreateAt           int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	MediaUrl           string `json:"media_url" xorm:"not null default '' comment('3d模型/图片/视频/音频 地址') VARCHAR(512)"`
	TransferHash       string `json:"transfer_hash" xorm:"not null default '' comment('藏品交易hash') VARCHAR(512)"`
	OrderNum           int    `json:"order_num" xorm:"not null default 0 comment('藏品序号') INT(11)"`
	Stock              int    `json:"stock" xorm:"not null comment('销售总量') INT(11)"`
	ItemNo             string `json:"item_no" xorm:"not null default '' comment('藏品唯一编码') VARCHAR(256)"`
	CastingId          int64  `json:"casting_id" xorm:"not null default 0 comment('对应铸造结果数据id') BIGINT(20)"`
	MediaType          int    `json:"media_type" xorm:"not null default 0 comment('0 3d 1 图片 2 视频 3 音频') TINYINT(1)"`
	IapProductId       string `json:"iap_product_id" xorm:"not null default '' comment('苹果商品id') VARCHAR(256)"`
	Mobile             string `json:"mobile" xorm:"not null default '' comment('下单手机号') VARCHAR(60)"`
	ClientIp           string `json:"client_ip" xorm:"not null default '' comment('下单ip') VARCHAR(60)"`
	GiftDurationLimit  int    `json:"gift_duration_limit" xorm:"not null default 0 comment('赠送时长限制') INT(11)"`
	ConsignmentSaleId  int64  `json:"consignment_sale_id" xorm:"not null default 0 comment('寄售id') BIGINT(20)"`
	SaleUserId         string `json:"sale_user_id" xorm:"not null default '' comment('卖家id') VARCHAR(60)"`
	PlatformCommission int    `json:"platform_commission" xorm:"not null default 0 comment('平台佣金') INT(11)"`
	AccountType        int    `json:"account_type" xorm:"not null default 0 comment('账号类型 0 普通用户 1 官方账号 2 发行商') TINYINT(4)"`
	DivideDetail       string `json:"divide_detail" xorm:"not null default '' comment('分账明细') VARCHAR(2048)"`
	DivideStatus       int    `json:"divide_status" xorm:"not null default 0 comment('分账状态 0未开始分账 1结算成功 2发起分账 3分账处理中  4分账成功') TINYINT(2)"`
	DivideOrderId      string `json:"divide_order_id" xorm:"not null default '' comment('分账订单号') VARCHAR(50)"`
}
