package mannouncement

type AnnouncementListRequest struct {
	Size          int    `json:"size"` //每页数量
	Page          int    `json:"page"`
	SearchContent string `json:"searchContent"`
	Typ           string `json:"typ"` //不传全部  1运营2活动3限价4藏品

}

type AnnouncementListResponse struct {
	List []AnnouncementList `json:"list"`
}

type AnnouncementList struct {
	Id             int64  `json:"id"`
	IsTop          int    `json:"isTop"`
	Title          string `json:"title"`
	CreateTime     int64  `json:"createTime"`
	Creator        string `json:"creator"` //写死 Animeta
	CollectionName string `json:"collectionName"`
	Icon           string `json:"icon"`
	DetailUrl      string `json:"detail_url"`
}

// AnnouncementDetail 公告详情
type AnnouncementDetail struct {
	Typ      int    `json:"typ" xorm:"not null default 0 comment('1运营 2活动 3限价 4藏品 5限价公告生成出的公告') TINYINT(1)"`
	ItemId   string `json:"item_id" xorm:"not null comment('藏品id') VARCHAR(128)"`
	IsTop    int    `json:"is_top" xorm:"not null default 0 comment('是否置顶') TINYINT(1)"`
	IsPub    int    `json:"is_pub" xorm:"not null default 0 comment('是否上架') TINYINT(1)"`
	Cover    string `json:"cover" xorm:"not null comment('封面地址') VARCHAR(128)"`
	Title    string `json:"title" xorm:"not null comment('标题 eg：<${{title}}>寄售限价修改为 ${{limit_price}}元') VARCHAR(128)"`
	Content  string `json:"content" xorm:"not null comment('内容 内容和title同理') VARCHAR(128)"`
	CreateAt int64  `json:"create_at" xorm:"not null default 0 comment('创建时间') BIGINT(20)"`
	UpdateAt int64  `json:"update_at" xorm:"not null default 0 comment('更新时间') BIGINT(20)"`
}

const (
	// LimitPriceAnnouncementTemplateTitle 限价公告标题
	LimitPriceAnnouncementTemplateTitle = `《${{collectionName}}》寄售限价修改为${{price}}元`
	// LimitPriceAnnouncementTemplateContent 限价公告内容
	LimitPriceAnnouncementTemplateContent = `《${{collectionName}}》寄售限价修改为${{price}}元`
	//OpenConsignmentAnnouncementTemplateTitle 开放寄售公告标题
	OpenConsignmentAnnouncementTemplateTitle = `《${{collectionName}}》于${{time}}开放寄售，限价${{price}}元`
	//OpenConsignmentAnnouncementTemplateContent 开放寄售公告内容
	OpenConsignmentAnnouncementTemplateContent = `《${{collectionName}}》于${{time}}开放寄售，限价${{price}}元`
)

func GetAnnouncementTemplate(typ int) (string, string) {
	switch typ {
	case 4: //藏品寄售
		return OpenConsignmentAnnouncementTemplateTitle, OpenConsignmentAnnouncementTemplateContent
	case 5: //限价
		return LimitPriceAnnouncementTemplateTitle, LimitPriceAnnouncementTemplateContent
	case 6: //盲盒寄售
		return OpenConsignmentAnnouncementTemplateTitle, OpenConsignmentAnnouncementTemplateContent
	default:
		return "", ""
	}
}
