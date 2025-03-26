package madmin

import (
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models"
)

// 后台用户注册/登陆请求参数 （todo: 注册为测试使用）
type AdminRegOrLoginParams struct {
	UserName     string       `json:"username" binding:"required"`
	Password     string       `json:"password" binding:"required"`
	Code         string       `json:"code"`
	Id           string       `json:"id"`
}

// 禁用/解禁 管理员
type ForbidAdmin struct {
	UserName     string       `json:"username" binding:"required"`
	Status       int          `json:"status" binding:"required"`
}

// 添加后台用户
func (m *AdminModel) AddAdminUser(admin *models.SystemUser) error {
	if _, err := m.Engine.InsertOne(admin); err != nil {
		return err
	}

	return nil
}

func (m *AdminModel) UpdateAdminUser(admin *models.SystemUser) (int64, error) {
	return m.Engine.Where("user_id=?", admin.UserId).Update(admin)
}

func (m *AdminModel) UpdateAdminStatus(userId, status int) (int64, error) {
	return m.Engine.Where("user_id=?", userId).Cols("status").Update(&models.SystemUser{Status: status})
}

// 通过用户名 查询 管理员
func (m *AdminModel) FindAdminUserByName(userName string) *models.SystemUser {
	ok, err := m.Engine.Where("username=?", userName).Get(m.User)
	if !ok || err != nil {
		return nil
	}

	return m.User
}

func (m *AdminModel) GetAdminUserList(offset, size int) ([]*models.SystemUser, int64, error) {
	var list []*models.SystemUser
	if err := m.Engine.Limit(size, offset).Find(&list); err != nil {
		return nil, 0, err
	}

	count, err := m.Engine.Count(&models.SystemUser{})
	if err != nil {
		log.Log.Errorf("admin_trace: get admin total fail, err:%s", err)
	}

	return list, count, nil
}

func (m *AdminModel) GetAdminByUserName(username string) (bool, error) {
	return m.Engine.Where("username=?", username).Get(m.User)
}
