package muser

import "cmart-service/server/models"

// 添加渠道信息
func (m *UserModel) AddChannelInfo(info *models.ChannelInfo) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 更新渠道信息
func (m *UserModel) UpdateChannelInfo(id int, cols string, mp map[string]interface{}) (int64, error) {
	if cols != "" {
		m.Engine.Cols(cols)
	}

	return m.Engine.Table(&models.ChannelInfo{}).Where("id=?", id).Update(mp)
}

// 获取渠道列表
func (m *UserModel) GetChannelList(offset, size int) ([]*models.ChannelInfo, error) {
	var list []*models.ChannelInfo
	if err := m.Engine.Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 通过渠道id 获取渠道名称
func (m *UserModel) GetChannelInfo(channelId string) (*models.ChannelInfo, error) {
	info := &models.ChannelInfo{}
	ok, err := m.Engine.Where("channel_id=?", channelId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}
