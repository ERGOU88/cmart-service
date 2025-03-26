package models

type NftAnnouncement struct {
	Id         int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	Typ        int    `json:"typ" xorm:"not null default 0 comment('1运营 2活动 3限价 4藏品 5限价公告生成出的公告') TINYINT(1)"`
	ItemId     string `json:"item_id" xorm:"not null comment('藏品id') VARCHAR(128)"`
	IsTop      int    `json:"is_top" xorm:"not null default 0 comment('是否置顶') TINYINT(1)"`
	IsPub      int    `json:"is_pub" xorm:"not null default 0 comment('是否上架') TINYINT(1)"`
	Cover      string `json:"cover" xorm:"not null comment('封面地址') VARCHAR(128)"`
	Title      string `json:"title" xorm:"not null comment('标题 eg：<${{title}}>寄售限价修改为 ${{limit_price}}元') VARCHAR(128)"`
	Content    string `json:"content" xorm:"not null comment('内容 内容和title同理') VARCHAR(2000)"`
	CreateAt   int64  `json:"create_at" xorm:"not null default 0 comment('创建时间') BIGINT(20)"`
	UpdateAt   int64  `json:"update_at" xorm:"not null default 0 comment('更新时间') BIGINT(20)"`
	TemplateId int64  `json:"template_id" xorm:"comment('关联主键id，用于生成洗的公告记录的关联id') BIGINT(20)"`
}
