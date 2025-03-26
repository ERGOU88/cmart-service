package mconfigure

import (
	"github.com/go-xorm/xorm"
	"cmart-service/server/global/app/log"
	"cmart-service/server/models"
)

// 配置相关
type ConfigModel struct {
	Engine                *xorm.Session
	VersionControl        *models.AppVersionControl
	Banners               *models.Banner
}

// 实例
func NewConfigModel(engine *xorm.Session) *ConfigModel {
	return &ConfigModel{
		Engine: engine,
		Banners: new(models.Banner),
		VersionControl: new(models.AppVersionControl),
	}
}

// 添加新包请求参数
type AddPackageParams struct {
	VersionName     string     `json:"version_name"  binding:"required"`     // 版本名
	Version         string     `json:"version"  binding:"required"`          // 版本
	VersionCode     int        `json:"version_code"  binding:"required"`     // 版本code
	Size            string     `json:"size"  binding:"required"`             // 包大小
	ByteSize        int        `json:"byte_size"`                            // 字节大小
	IsForce         int32      `json:"is_force" `                            // 是否强更 0 不需要强更 1 需要强更
	Status          int32      `json:"status"`                               // 1 可用 -1 不可用
	Platform        int32      `json:"platform"`                             // 0 android 1 ios
	UpgradeUrl      string     `json:"upgrade_url"  binding:"required"`      // 新包地址
	Describe        string     `json:"describe"`                             // 版本说明
}

// 更新包数据请求参数
type UpdatePackageParams struct {
	Id              int64      `json:"id"  binding:"required"`               // 数据id
	VersionName     string     `json:"version_name"  binding:"required"`     // 版本名
	Version         string     `json:"version"  binding:"required"`          // 版本
	VersionCode     int        `json:"version_code"  binding:"required"`     // 版本code
	Size            string     `json:"size"  binding:"required"`             // 包大小
	ByteSize        int        `json:"byte_size"`                            // 字节大小
	IsForce         int32      `json:"is_force"`                             // 是否强更 0 不需要强更 1 需要强更
	Status          int32      `json:"status"`                               // 1 可用 -1 不可用
	Platform        int32      `json:"platform"`                             // 0 android 1 ios
	UpgradeUrl      string     `json:"upgrade_url"  binding:"required"`      // 新包地址
	Describe        string     `json:"describe"`                             // 版本说明
}

// 删除包请求参数
type DelPackageParam struct {
	Id              int64      `json:"id" binding:"required"`               // 数据id
}

type UpgradeInfo struct {
	Version          string   `json:"version"`
	VersionCode      int      `json:"version_code"`
	Size             string   `json:"size"`
	Describe         string   `json:"describe"`
	UpgradeURL       string   `json:"upgrade_url"`
	HasNewPkg        bool     `json:"has_new_pkg"`
	IsForce          bool     `json:"is_force"`
	Force            bool     `json:"force"`
}

// 添加新包
func (m *ConfigModel) AddNewPackage() (int64, error) {
	return m.Engine.InsertOne(m.VersionControl)
}

// 更新包信息
func (m *ConfigModel) UpdatePackageInfo(id int64) (int64, error) {
	return m.Engine.Where("id=?", id).Update(m.VersionControl)
}

// 删除包
func (m *ConfigModel) DelPackage(id int64) (int64, error) {
	return m.Engine.Where("id=?", id).Delete(&models.AppVersionControl{})
}

// 获取包版本信息列表
func (m *ConfigModel) GetPackageInfoList(offset, size int) ([]*models.AppVersionControl, int64) {
	var list []*models.AppVersionControl
	if err := m.Engine.Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, 0
	}

	total, err := m.Engine.Count(&models.AppVersionControl{})
	if err != nil {
		log.Log.Errorf("version_trace: get pkg total fail, err:%s", err)
	}

	return list, total
}

// 获取包详情
func (m *ConfigModel) GetPackageDetail(id string) *models.AppVersionControl {
	m.VersionControl = new(models.AppVersionControl)
	ok, err := m.Engine.Where("id=?", id).Get(m.VersionControl)
	if !ok || err != nil {
		return nil
	}

	return m.VersionControl
}

// 通过版本code及所属平台 获取包详情
func (m *ConfigModel) GetPackageDetailByVersion(plt int32, versionCode string) *models.AppVersionControl {
	m.VersionControl = new(models.AppVersionControl)
	ok, err := m.Engine.Where("platform=? AND version_code=?", plt, versionCode).Desc("id").Limit(1).Get(m.VersionControl)
	if !ok || err != nil {
		return nil
	}

	return m.VersionControl
}

// 获取最新包信息
func (m *ConfigModel) GetLatestPackageInfo(plt int32) *models.AppVersionControl {
	m.VersionControl = new(models.AppVersionControl)
	ok, err := m.Engine.Where("platform=? AND status=1", plt).Desc("version_code").Limit(1).Get(m.VersionControl)
	if !ok || err != nil {
		log.Log.Errorf("configure_trace: get latest package fail, plt:%d err:%s", plt, err)
		return nil
	}

	return m.VersionControl
}

// 通过版本号(例如：v1.0.1) 获取包信息
func (m *ConfigModel) GetPackageByVersion(version string, plt int32) *models.AppVersionControl {
	m.VersionControl = new(models.AppVersionControl)
	ok, err := m.Engine.Where("version=? and platform=?", version, plt).Desc("version_code").Limit(1).Get(m.VersionControl)
	if !ok || err != nil {
		return nil
	}

	return m.VersionControl
}


func (m *ConfigModel) GetPlatformName(platform int32) (platformName string) {
	if platform == 0 {
		platformName = "安卓"
		return
	}

	if platform == 1 {
		platformName = "iOS"
		return
	}

	return ""
}

func (m *ConfigModel) AddPromotionRate(info *models.PromotionProfitRate) (int64, error) {
	return m.Engine.InsertOne(info)
}
