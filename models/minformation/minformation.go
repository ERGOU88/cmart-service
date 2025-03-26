package minformation

import (
	"github.com/go-xorm/xorm"
	"cmart-service/server/models"
)

type InfoModel struct {
	Engine    *xorm.Session
}

type BenefitInfo struct {
	Id        int64       `json:"id"`
	Cover     string      `json:"cover"`
	ItemId    string      `json:"item_id"`
	Title     string      `json:"title"`
	Content   string      `json:"content"`
	InfoType  int         `json:"info_type"`  // 资讯类型 0 无 1 空投藏品资讯'
	JumpType  int         `json:"jump_type"`  // 0 无需跳转 1 app内跳转主题详情 2 app内跳转商品详情 3 app内跳转发售日历 4 h5
	JumpParam string      `json:"jump_param"` // app内部跳转参数/h5地址
	CreateAt  int         `json:"create_at"`
	Detail    interface{} `json:"detail"`
	IsTop     int         `json:"is_top"`
	Sortorder int         `json:"sortorder"`
	Status    int         `json:"status"`
	Extra     string      `json:"extra,omitempty"`  // 扩展字段 暂用于资讯详情 h5图片配置
	Abstract  string      `json:"abstract"`         // 摘要
}

type CollectionSimpleInfo struct {
	CollectionName     string `json:"collection_name"`
	CollectionImage    string `json:"collection_img"`
	Tag                string `json:"tag"`
	Stock              int    `json:"quantity"`
	DynamicImg         string `json:"dynamic_img"`
	SellingPoint       string `json:"selling_point"`
	CollectionType     int    `json:"collection_type"`
}

// 实例
func NewInfoModel(engine *xorm.Session) *InfoModel {
	return &InfoModel{
		Engine: engine,
	}
}

// 添加福利资讯
func (m *InfoModel) AddInformation(info *models.BenefitInformation) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 更新福利资讯
func (m *InfoModel) UpdateInformation(id string, mp map[string]interface{}) (int64, error) {
	return m.Engine.Table(&models.BenefitInformation{}).Where("id=?", id).Update(mp)
}

// 获取福利资讯列表
func (m *InfoModel) GetInformationList(condition string, offset, size int) ([]*models.BenefitInformation, error) {
	var list []*models.BenefitInformation
	if condition != "" {
		m.Engine.Where(condition)
	}

	if err := m.Engine.Desc("is_top", "sortorder").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 后台获取总数
func (m *InfoModel) GetInformationTotal(condition string) (int64, error) {
	if condition != "" {
		m.Engine.Where(condition)
	}

	total, err := m.Engine.Count(&models.BenefitInformation{})
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (m *InfoModel) GetInfoDetailById(id string) *models.BenefitInformation {
	info := &models.BenefitInformation{}
	ok, err := m.Engine.Where("id=?", id).Get(info)
	if !ok || err != nil {
		return nil
	}

	return info
}
