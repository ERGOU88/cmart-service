package models

type NftCollectionTag struct {
	Id       int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	TagName  string `json:"tag_name" xorm:"not null default '' comment('标签名称') VARCHAR(60)"`
	CreateAt int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
}
