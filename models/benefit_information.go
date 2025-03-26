package models

type BenefitInformation struct {
	Id        int64  `json:"id" xorm:"pk autoincr comment('福利资讯id') BIGINT(20)"`
	ItemId    string `json:"item_id" xorm:"not null default '' comment('关联藏品id 等') VARCHAR(128)"`
	Cover     string `json:"cover" xorm:"not null default '' comment('封面') VARCHAR(256)"`
	Title     string `json:"title" xorm:"comment('标题') MEDIUMTEXT"`
	Content   string `json:"content" xorm:"comment('内容') MEDIUMTEXT"`
	Sortorder int    `json:"sortorder" xorm:"not null default 0 comment('排序权重') index INT(11)"`
	Status    int    `json:"status" xorm:"not null default 0 comment('0 正常 1 下架') index TINYINT(1)"`
	InfoType  int    `json:"info_type" xorm:"not null default 0 comment('资讯类型 0 普通资讯 1 空投藏品资讯 2 精选图片资讯') TINYINT(2)"`
	JumpType  int    `json:"jump_type" xorm:"not null default 0 comment('0 无需跳转 1 app内跳转主题详情 2 app内跳转商品详情 3 app内跳转发售日历 4 h5完整链接 5 精选详情[h5图片]') TINYINT(2)"`
	JumpParam string `json:"jump_param" xorm:"not null default '' comment('app内部跳转参数/h5地址') VARCHAR(512)"`
	IsTop     int    `json:"is_top" xorm:"not null default 0 comment('0 不置顶 1 置顶') index TINYINT(1)"`
	CreateAt  int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt  int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	Extra     string `json:"extra" xorm:"not null default '' comment('扩展字段 暂用于h5图片配置') VARCHAR(1024)"`
	Abstract  string `json:"abstract" xorm:"not null default '' comment('摘要') VARCHAR(512)"`
}
