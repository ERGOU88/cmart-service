package models

type NftUserCollection struct {
	Id                 int64  `json:"id" xorm:"pk autoincr comment('自增主键') BIGINT(11)"`
	CollectionName     string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	CollectionImage    string `json:"collection_image" xorm:"not null default '' comment('藏品主图路径') VARCHAR(512)"`
	BackgroundImage    string `json:"background_image" xorm:"not null default '' comment('背景图') VARCHAR(512)"`
	UserId             string `json:"user_id" xorm:"not null default '' comment('用户id') VARCHAR(60)"`
	CollectionDetail   string `json:"collection_detail" xorm:"comment('藏品详情') TEXT"`
	Status             int    `json:"status" xorm:"not null default 1 comment('藏品状态（0. 正常 1. 下架）') TINYINT(2)"`
	IsDelete           int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') index TINYINT(4)"`
	TagName            int    `json:"tag_name" xorm:"not null default 0 comment('标签名称') INT(11)"`
	ShowType           int    `json:"show_type" xorm:"not null default 0 comment('展示类型 默认 0 2D 1 3D 2 视频') TINYINT(1)"`
	OrderId            string `json:"order_id" xorm:"not null default '' comment('订单编号') VARCHAR(50)"`
	Instruction        string `json:"instruction" xorm:"not null default '' comment('购买须知') VARCHAR(500)"`
	Keywords           string `json:"keywords" xorm:"not null default '' comment('关键词') VARCHAR(255)"`
	YMin               int    `json:"y_min" xorm:"not null default 0 comment('y轴旋转下限') INT(8)"`
	YMax               int    `json:"y_max" xorm:"not null default 0 comment('y轴旋转上限') INT(8)"`
	CurPrice           int    `json:"cur_price" xorm:"not null default 0 comment('商品价格（分）') INT(10)"`
	MarketPrice        int    `json:"market_price" xorm:"not null default 0 comment('划线价格（分）') INT(10)"`
	ItemId             string `json:"item_id" xorm:"not null default '' comment('藏品id') unique VARCHAR(128)"`
	AfterService       string `json:"after_service" xorm:"default '' comment('售后服务') VARCHAR(1000)"`
	SaleTime           int    `json:"sale_time" xorm:"not null default 0 comment('发售时间') INT(11)"`
	CreatorId          int    `json:"creator_id" xorm:"not null default 0 comment('创作者id') INT(11)"`
	CreatorType        int    `json:"creator_type" xorm:"not null default 0 comment('创作者类型 0 平台 1 普通用户') TINYINT(1)"`
	Display3d          string `json:"display3d" xorm:"not null default '' comment('3D展示链接') VARCHAR(255)"`
	CollectionSort     int    `json:"collection_sort" xorm:"not null default 0 comment('排序权重 倒序') INT(11)"`
	CollectionCreateAt int    `json:"collection_create_at" xorm:"not null default 0 comment('藏品创建时间') INT(11)"`
	CreatorName        string `json:"creator_name" xorm:"not null default '' comment('创作者名称') VARCHAR(60)"`
	CreatorAvatar      string `json:"creator_avatar" xorm:"not null default '' comment('创作者头像') VARCHAR(512)"`
	SeriesName         string `json:"series_name" xorm:"not null default '' comment('藏品系列名称') VARCHAR(60)"`
	ItemHash           string `json:"item_hash" xorm:"not null default '' comment('藏品对应的区块链hash') VARCHAR(512)"`
	CreateAt           int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	VideoUrl           string `json:"video_url" xorm:"not null default '' comment('视频地址') VARCHAR(512)"`
}
