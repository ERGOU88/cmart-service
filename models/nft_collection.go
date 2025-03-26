package models

type NftCollection struct {
	Id                  int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	CollectionName      string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	CollectionImage     string `json:"collection_image" xorm:"not null default '' comment('藏品主图路径') VARCHAR(512)"`
	BackgroundImage     string `json:"background_image" xorm:"not null default '' comment('背景图') VARCHAR(512)"`
	CollectionDetail    string `json:"collection_detail" xorm:"comment('藏品详情') TEXT"`
	Status              int    `json:"status" xorm:"not null default 1 comment('藏品状态（0. 正常 1. 下架）') index TINYINT(2)"`
	IsDelete            int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') index TINYINT(4)"`
	TagId               int    `json:"tag_id" xorm:"not null default 0 comment('标签id') INT(11)"`
	Keywords            string `json:"keywords" xorm:"not null default '' comment('关键词') VARCHAR(255)"`
	Sortorder           int    `json:"sortorder" xorm:"not null default 0 comment('排序') index INT(11)"`
	YMin                int    `json:"y_min" xorm:"not null default -180 comment('y轴旋转下限') INT(8)"`
	YMax                int    `json:"y_max" xorm:"not null default 180 comment('y轴旋转上限') INT(8)"`
	SaleNum             int    `json:"sale_num" xorm:"not null default 0 comment('销量') INT(11)"`
	CurPrice            int    `json:"cur_price" xorm:"not null default 0 comment('商品价格（分）') INT(10)"`
	MarketPrice         int    `json:"market_price" xorm:"not null default 0 comment('划线价格（分）') INT(10)"`
	IsRecommend         int    `json:"is_recommend" xorm:"not null default 0 comment('推荐（0：不推荐；1：推荐）') TINYINT(1)"`
	HasCast             int    `json:"has_cast" xorm:"not null default 0 comment('是否已铸造 0 未铸造 1 铸造中 2 app已完成 3 已取消铸造 4 区块链已完成') TINYINT(1)"`
	ItemId              string `json:"item_id" xorm:"not null default '' comment('藏品id') unique VARCHAR(128)"`
	IsTop               int    `json:"is_top" xorm:"not null default 0 comment('置顶（0：不置顶；1：置顶；）') TINYINT(1)"`
	AfterService        string `json:"after_service" xorm:"default '' comment('售后服务') VARCHAR(1000)"`
	SaleTime            int    `json:"sale_time" xorm:"not null default 0 comment('发售时间') INT(11)"`
	CreatorId           int    `json:"creator_id" xorm:"not null default 0 comment('创作者id') index INT(11)"`
	CreatorType         int    `json:"creator_type" xorm:"not null default 0 comment('创作者类型 0 平台 1 普通用户') TINYINT(1)"`
	SeriesId            int    `json:"series_id" xorm:"not null default 0 comment('藏品系列id') index INT(11)"`
	Display3d           string `json:"display3d" xorm:"not null default '' comment('3D展示链接') VARCHAR(512)"`
	CollectionSort      int    `json:"collection_sort" xorm:"not null default 0 comment('排序权重 倒序') INT(11)"`
	CreateAt            int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt            int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	MediaUrl            string `json:"media_url" xorm:"not null default '' comment('3d模型/图片/视频/音频 地址') VARCHAR(512)"`
	HasEntity           int    `json:"has_entity" xorm:"not null default 0 comment('是否有实物定制 1 有 0 没有') TINYINT(1)"`
	MediaType           int    `json:"media_type" xorm:"not null default 0 comment('0 3d 1 图片 2 视频 3 音频') TINYINT(1)"`
	IapProductId        string `json:"iap_product_id" xorm:"not null default '' comment('对应苹果的商品id') VARCHAR(256)"`
	Params3d            string `json:"params3d" xorm:"not null default '' comment('3D模型参数') VARCHAR(1000)"`
	BuyType             int    `json:"buy_type" xorm:"not null default 0 comment('0 需要预约购买 1 无需预约') TINYINT(1)"`
	Introduction        string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(512)"`
	DynamicImg          string `json:"dynamic_img" xorm:"not null default '' comment('动态图片') VARCHAR(512)"`
	SellingPoint        string `json:"selling_point" xorm:"not null default '' comment('卖点') VARCHAR(60)"`
	BeginAppointmentTm  int    `json:"begin_appointment_tm" xorm:"not null default 0 comment('开始预约时间') INT(11)"`
	EndAppointmentTm    int    `json:"end_appointment_tm" xorm:"not null default 0 comment('结束预约时间') INT(11)"`
	IsSpecial           int    `json:"is_special" xorm:"not null default 0 comment('是否开启特殊售卖    0：关闭 ') TINYINT(1)"`
	DisplayStatus       int    `json:"display_status" xorm:"not null default 0 comment('后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄') TINYINT(1)"`
	AdvancePurchaseTm   int    `json:"advance_purchase_tm" xorm:"not null default 0 comment('可提前购买的时间戳') INT(11)"`
	HasActivity         int    `json:"has_activity" xorm:"not null default 0 comment('是否参与活动 0 未参与 1 参与') TINYINT(2)"`
	ActivityId          int    `json:"activity_id" xorm:"not null default 0 comment('活动id') INT(11)"`
	CollectionType      int    `json:"collection_type" xorm:"not null default 0 comment('藏品类型 0 售卖藏品 1 空投藏品 2 合成藏品') TINYINT(2)"`
	ShareContent        string `json:"share_content" xorm:"not null default '' comment('藏品分享内容') VARCHAR(512)"`
	LevelNum            int    `json:"level_num" xorm:"not null default 0 comment('藏品等级') INT(4)"`
	IsReview            int    `json:"is_review" xorm:"not null default 0 comment('是否苹果审核 0 不是 1是') TINYINT(2)"`
	IsLimitPurchase     int    `json:"is_limit_purchase" xorm:"not null default 0 comment('是否限购') TINYINT(1)"`
	LimitPurchaseNum    int    `json:"limit_purchase_num" xorm:"not null default 0 comment('单账号购买限制的数量') INT(11)"`
	IsFirstDiscount     int    `json:"is_first_discount" xorm:"not null default 0 comment('是否限制新人优惠购') TINYINT(1)"`
	FirstDiscountPrice  int    `json:"first_discount_price" xorm:"not null default 0 comment('第一次优惠的价格') INT(10)"`
	NewUseLimitPurchase int    `json:"new_use_limit_purchase" xorm:"not null default 0 comment('限制新人购买') TINYINT(1)"`
}
