package models

type NftUserAppointmentRecord struct {
	Id       int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	UserId   string `json:"user_id" xorm:"not null comment('用户id') index VARCHAR(60)"`
	ItemId   string `json:"item_id" xorm:"not null comment('藏品id') index VARCHAR(60)"`
	CreateAt int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	Platform int    `json:"platform" xorm:"not null default 0 comment('1->H5 2->ANDROID 3->IOS') TINYINT(1)"`
}
