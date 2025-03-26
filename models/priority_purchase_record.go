package models

type PriorityPurchaseRecord struct {
	Id                 int    `json:"id" xorm:"not null pk autoincr INT(11)"`
	UserId             string `json:"user_id" xorm:"not null comment('优先购用户id') unique(item_id) VARCHAR(60)"`
	Mobile             string `json:"mobile" xorm:"not null comment('优先购手机号') VARCHAR(60)"`
	ItemId             string `json:"item_id" xorm:"not null comment('藏品id') unique(item_id) VARCHAR(128)"`
	Status             int    `json:"status" xorm:"not null default 1 comment('是否有效(1有效,2已使用)') TINYINT(1)"`
	PriorityPurchaseTm int64  `json:"priority_purchase_tm" xorm:"not null comment('优先购时间') BIGINT(20)"`
	CreateAt           int64  `json:"create_at" xorm:"not null comment('创建时间') BIGINT(20)"`
	UpdateAt           int64  `json:"update_at" xorm:"not null comment('更新时间') BIGINT(20)"`
}
