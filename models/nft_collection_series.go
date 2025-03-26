package models

type NftCollectionSeries struct {
	Id              int    `json:"id" xorm:"not null pk autoincr comment('藏品系列id') INT(11)"`
	SeriesName      string `json:"series_name" xorm:"not null default '' comment('藏品系列名称') VARCHAR(60)"`
	BackgroundImage string `json:"background_image" xorm:"not null default '' comment('背景图') VARCHAR(512)"`
	SeriesCover     string `json:"series_cover" xorm:"not null default '' comment('藏品系列封面图') VARCHAR(512)"`
	SeriesDetail    string `json:"series_detail" xorm:"comment('藏品系列详情') TEXT"`
	SeriesImages    string `json:"series_images" xorm:"not null default '' comment('藏品系列相册') VARCHAR(1000)"`
	Status          int    `json:"status" xorm:"not null default 1 comment('藏品系列状态（0. 正常 1. 隐藏）') index TINYINT(2)"`
	IsDelete        int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除') index TINYINT(4)"`
	Introduction    string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(500)"`
	Keywords        string `json:"keywords" xorm:"not null default '' comment('关键词') VARCHAR(255)"`
	Sortorder       int    `json:"sortorder" xorm:"not null default 0 comment('排序') index INT(11)"`
	IsRecommend     int    `json:"is_recommend" xorm:"not null default 0 comment('推荐（0：不推荐；1：推荐）') TINYINT(1)"`
	IsTop           int    `json:"is_top" xorm:"not null default 0 comment('置顶（0：不置顶；1：置顶；）') TINYINT(1)"`
	CreatorId       int    `json:"creator_id" xorm:"not null default 0 comment('创作者id') INT(11)"`
	CreatorType     int    `json:"creator_type" xorm:"not null default 0 comment('创作者类型 0 平台 1 普通用户') TINYINT(1)"`
	SeriesSort      int    `json:"series_sort" xorm:"not null default 0 comment('排序权重 倒序') INT(11)"`
	CreateAt        int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt        int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	DynamicImg      string `json:"dynamic_img" xorm:"not null default '' comment('动态图片') VARCHAR(512)"`
	DisplayStatus   int    `json:"display_status" xorm:"not null default 0 comment('后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄') TINYINT(2)"`
	IsReview        int    `json:"is_review" xorm:"not null default 0 comment('是否苹果审核 0 不是 1是') TINYINT(2)"`
}
