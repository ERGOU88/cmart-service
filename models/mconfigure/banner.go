package mconfigure

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/util"
)

// 后台添加banner请求参数
type AddBannerParams struct {
	Cover       string `json:"cover"`
	EndTime     int    `json:"end_time"`
	Explain     string `json:"explain"`
	JumpUrl     string `json:"jump_url"`
	ShareUrl    string `json:"share_url"`
	Sortorder   int    `json:"sortorder"`
	StartTime   int    `json:"start_time"`
	Title       string `json:"title"`
	Type        int    `json:"type"`
	JumpType    int    `json:"jump_type"`
	VideoAddr   string `json:"video_addr"`
	PartitionId int    `json:"partition_id"`
}

// 后台更新banner请求参数
type UpdateBannerParams struct {
	Id          int64  `json:"id" binding:"required"`
	Cover       string `json:"cover" binding:"required"`
	EndTime     int    `json:"end_time" binding:"required"`
	Explain     string `json:"explain"`
	JumpUrl     string `json:"jump_url"`
	ShareUrl    string `json:"share_url"`
	Sortorder   int    `json:"sortorder"`
	StartTime   int    `json:"start_time" binding:"required"`
	Title       string `json:"title"`
	Type        int    `json:"type"`
	JumpType    int    `json:"jump_type"`
	Status      int    `json:"status"`
	PartitionId int    `json:"partition_id"`
}

// 后台删除banner请求参数
type DelBannerParam struct {
	Id string `json:"id"`
}

type Banner struct {
	Id          int    `json:"id" xorm:"not null pk autoincr comment('主键') INT(10)"`
	Title       string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(255)"`
	Cover       string `json:"cover" xorm:"not null default '' comment('banner封面') VARCHAR(512)"`
	Explain     string `json:"explain" xorm:"not null default '' comment('说明') VARCHAR(255)"`
	JumpUrl     string `json:"jump_url" xorm:"not null default '' comment('跳转地址') VARCHAR(512)"`
	ShareUrl    string `json:"share_url" xorm:"not null default '' comment('分享地址') VARCHAR(512)"`
	Type        int    `json:"type" xorm:"not null default 1 comment('1 首页 2 赛事 3 官网banner') INT(1)"`
	StartTime   int    `json:"start_time" xorm:"not null default 0 comment('上架时间') INT(11)"`
	EndTime     int    `json:"end_time" xorm:"not null default 0 comment('下架时间') INT(11)"`
	Sortorder   int    `json:"sortorder" xorm:"not null default 0 comment('排序权重') INT(11)"`
	Status      int    `json:"status" xorm:"not null default 0 comment('0待上架 1上架 2 已过期') TINYINT(1)"`
	CreateAt    int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt    int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	JumpType    int    `json:"jump_type" xorm:"not null comment('跳转类型 0 站内跳转 1 站外跳转') TINYINT(1)"`
	VideoAddr   string `json:"video_addr" xorm:"not null default '' comment('视频地址') VARCHAR(512)"`
	BannerType  int    `json:"banner_type" xorm:"not null default 0 comment('0图片 1视频') TINYINT(1)"`
	PartitionId int    `json:"partition_id" xorm:"'partition_id'"`
}

const (
	QUERY_BANNER_LIST = "SELECT * FROM `banner` WHERE `type`=? AND `start_time` < ? AND `end_time` > ? ORDER BY sortorder DESC, id DESC LIMIT ?, ?"
)

// 获取首页推荐banner 符合上架时间的 (types: 1 首页)
func (m *ConfigModel) GetRecommendBannerByDb(bannerType int32, tm int64, offset, size int) []*Banner {
	var info []*Banner
	if err := m.Engine.SQL(QUERY_BANNER_LIST, bannerType, tm, tm, offset, size).Find(&info); err != nil {
		log.Log.Errorf("banner_trace: get recommend banners err:%s", err)
		return []*Banner{}
	}

	return info
}

func (m *ConfigModel) GetRecommendBanners(bannerType int32, tm int64, offset, size int) []*Banner {
	list, err := m.GetBannerByRds(bannerType)
	if len(list) > 0 && err == nil {
		log.Log.Infof("load banner by redis")
		return list
	}

	dbList := m.GetRecommendBannerByDb(bannerType, tm, offset, size)
	if len(dbList) > 0 {
		m.SetBannerToRds(dbList, bannerType)
	}

	return dbList
}

func (m *ConfigModel) DelBannerByRds(bannerType int32) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BANNER_INFO, bannerType))
}

// 将banner设置到redis
func (m *ConfigModel) SetBannerToRds(banners []*Banner, bannerType int32) error {
	str, err := util.JsonFast.MarshalToString(banners)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BANNER_INFO, bannerType), rdskey.KEY_EXPIRE_MIN*10, str)
}

// 从redis获取banner
func (m *ConfigModel) GetBannerByRds(bannerType int32) ([]*Banner, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BANNER_INFO, bannerType))
	if info == "" || err != nil {
		return nil, err
	}

	log.Log.Infof("info:%s", info)
	var list []*Banner
	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// 添加banner
func (m *ConfigModel) AddBanner() error {
	if _, err := m.Engine.InsertOne(m.Banners); err != nil {
		log.Log.Errorf("banner_trace: add banner err:%s", err)
		return err
	}

	return nil
}

// 删除banner
func (m *ConfigModel) DelBanner(bannerId string) error {
	if _, err := m.Engine.Where("id=?", bannerId).Delete(&models.Banner{}); err != nil {
		log.Log.Errorf("banner_trace: del banner err:%s", err)
		return err
	}

	return nil
}

// 更新banner
// 状态 0.待上架 1.上架 2.已过期
func (m *ConfigModel) UpdateBanner(id int64, cols string) error {
	if _, err := m.Engine.Where("id = ?", id).Cols(cols).Update(m.Banners); err != nil {
		log.Log.Errorf("banner_trace: update banner err:%s", err)
		return err
	}

	return nil
}

const (
	GET_BANNER_LIST = "SELECT * FROM `banner` ORDER BY id DESC LIMIT ?, ?"
)

// 后台获取banner列表
func (m *ConfigModel) GetBannerList(offset, size int) []*Banner {
	var info []*Banner
	if err := m.Engine.SQL(GET_BANNER_LIST, offset, size).Find(&info); err != nil {
		log.Log.Errorf("banner_trace: get banner list err:%s", err)
		return []*Banner{}
	}

	return info
}

// 后台获取banner总数目
func (m *ConfigModel) GetBannerTotal() int64 {
	total, err := m.Engine.Count(&models.Banner{})
	if err != nil {
		return 0
	}

	return total
}
