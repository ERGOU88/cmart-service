package models

type NftCreator struct {
	Id            int    `json:"id" xorm:"not null pk autoincr comment('创作者id') INT(11)"`
	CreatorName   string `json:"creator_name" xorm:"not null default '' comment('创作者名称') VARCHAR(60)"`
	CreatorAvatar string `json:"creator_avatar" xorm:"not null default '' comment('创作者头像') VARCHAR(512)"`
	CreatorCover  string `json:"creator_cover" xorm:"not null default '' comment('创作者封面图') VARCHAR(512)"`
	CreatorDetail string `json:"creator_detail" xorm:"comment('创作者详情') TEXT"`
	CreatorImages string `json:"creator_images" xorm:"not null default '' comment('创作者相册') VARCHAR(1000)"`
	Status        int    `json:"status" xorm:"not null default 1 comment('藏品状态（0. 正常 1. 隐藏）') TINYINT(2)"`
	IsDelete      int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除') index TINYINT(4)"`
	Introduction  string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(500)"`
	Keywords      string `json:"keywords" xorm:"not null default '' comment('关键词') VARCHAR(255)"`
	Sortorder     int    `json:"sortorder" xorm:"not null default 0 comment('排序') index INT(11)"`
	IsRecommend   int    `json:"is_recommend" xorm:"not null default 0 comment('推荐（0：不推荐；1：推荐）') TINYINT(1)"`
	IsTop         int    `json:"is_top" xorm:"not null default 0 comment('置顶（0：不置顶；1：置顶；）') TINYINT(1)"`
	CreatorSort   int    `json:"creator_sort" xorm:"not null default 0 comment('排序权重 倒序') INT(11)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	HashAddr      string `json:"hash_addr" xorm:"not null default '' comment('区块链hash地址') VARCHAR(255)"`
}
