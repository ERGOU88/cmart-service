package mconfigure

import (
	"cmart-service/server/models"
)

func (m *ConfigModel) AddNftLevel(info *models.NftLevelConfig) (int64, error) {
	return m.Engine.InsertOne(info)
}

func (m *ConfigModel) UpdateNftLevel(info *models.NftLevelConfig) (int64, error) {
	return m.Engine.Where("id=?", info.Id).Update(info)
}

func(m *ConfigModel) GetNftLevel(condition string) (*models.NftLevelConfig, error) {
	info := &models.NftLevelConfig{}
	ok, err := m.Engine.Where(condition).Get(info)
	if !ok || err != nil {
		return nil, err
	}
	
	return info, nil
}

func (m *ConfigModel) GetNftLevelList() ([]*models.NftLevelConfig, error) {
	var list []*models.NftLevelConfig
	if err := m.Engine.Find(&list); err != nil {
		return nil, err
	}
	
	return list, nil
}
