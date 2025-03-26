package models

type NftCommonMedia struct {
	Id              int    `json:"id" xorm:"not null pk autoincr INT(11)"`
	MediaName       string `json:"media_name" xorm:"comment('资源名称') VARCHAR(100)"`
	MediaUrl        string `json:"media_url" xorm:"not null comment('资源地址') unique VARCHAR(255)"`
	MediaType       int    `json:"media_type" xorm:"not null default 0 comment('0图片，1动图，2视频文件，3音频文件') TINYINT(1)"`
	ApplicableScene int    `json:"applicable_scene" xorm:"not null default 0 comment('适用场景(0盲盒开启动画)') TINYINT(1)"`
	CreateAt        int64  `json:"create_at" xorm:"not null BIGINT(11)"`
	UpdateAt        int64  `json:"update_at" xorm:"not null BIGINT(11)"`
}
