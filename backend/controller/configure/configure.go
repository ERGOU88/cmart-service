package configure

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mconfigure"
	"cmart-service/server/models/mpay"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/muser"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"time"
)

type ConfigModule struct {
	context   *gin.Context
	Engine    *xorm.Session
	user      *muser.UserModel
	configure *mconfigure.ConfigModel
	promotion *mpromotion.PromotionModel
	pay       *mpay.PayModel
}

func New(c *gin.Context) ConfigModule {
	socket := dao.AppEngine.NewSession()
	return ConfigModule{
		context:   c,
		user:      muser.NewUserModel(socket),
		configure: mconfigure.NewConfigModel(socket),
		promotion: mpromotion.NewPromotionModel(socket),
		pay:       mpay.NewPayModel(socket),
		Engine:    socket,
	}
}

// 后台添加banner
func (svc *ConfigModule) AddBanner(params *mconfigure.AddBannerParams) int {
	now := int(time.Now().Unix())
	if params.EndTime-params.StartTime < 1800 ||
		params.EndTime <= params.StartTime ||
		params.EndTime <= now {
		return errdef.CONFIG_INVALID_END_TIME
	}

	svc.configure.Banners.UpdateAt = now
	svc.configure.Banners.CreateAt = now
	svc.configure.Banners.Cover = params.Cover
	svc.configure.Banners.Status = consts.WAIT_LAUNCHE
	svc.configure.Banners.Title = params.Title
	svc.configure.Banners.Explain = params.Explain
	svc.configure.Banners.JumpUrl = params.JumpUrl
	svc.configure.Banners.ShareUrl = params.ShareUrl
	svc.configure.Banners.StartTime = params.StartTime
	svc.configure.Banners.EndTime = params.EndTime
	svc.configure.Banners.Sortorder = params.Sortorder
	svc.configure.Banners.Type = params.Type
	svc.configure.Banners.VideoAddr = params.VideoAddr
	// todo: 后台可选跳转形式
	svc.configure.Banners.JumpType = params.JumpType
	//关联分区
	svc.configure.Banners.PartitionId = params.PartitionId
	if err := svc.configure.AddBanner(); err != nil {
		return errdef.CONFIG_ADD_BANNER_FAIL
	}

	svc.configure.DelBannerByRds(int32(params.Type))
	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增banner【ID:%d】", svc.configure.Banners.Id))
	return errdef.SUCCESS
}

// 后台更新banner
func (svc *ConfigModule) UpdateBanner(params *mconfigure.UpdateBannerParams) int {
	now := int(time.Now().Unix())
	if params.EndTime-params.StartTime < 1800 ||
		params.EndTime <= params.StartTime ||
		params.EndTime <= now {
		return errdef.CONFIG_INVALID_END_TIME
	}

	svc.configure.Banners.UpdateAt = now
	svc.configure.Banners.Cover = params.Cover
	svc.configure.Banners.Status = params.Status
	svc.configure.Banners.Title = params.Title
	svc.configure.Banners.Explain = params.Explain
	svc.configure.Banners.JumpUrl = params.JumpUrl
	svc.configure.Banners.ShareUrl = params.ShareUrl
	svc.configure.Banners.StartTime = params.StartTime
	svc.configure.Banners.EndTime = params.EndTime
	svc.configure.Banners.Sortorder = params.Sortorder
	svc.configure.Banners.Type = params.Type
	svc.configure.Banners.JumpType = params.JumpType
	svc.configure.Banners.PartitionId = params.PartitionId
	cols := "update_at,cover,status,title,explain,jump_url,share_url,start_time,end_time,sortorder,type,jump_type,partition_id"
	if err := svc.configure.UpdateBanner(params.Id, cols); err != nil {
		return errdef.CONFIG_UPDATE_BANNER_FAIL
	}

	svc.configure.DelBannerByRds(int32(params.Type))
	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("修改banner【ID:%d】", params.Id))
	return errdef.SUCCESS
}

// 后台删除banner
func (svc *ConfigModule) DelBanner(param *mconfigure.DelBannerParam) int {
	if err := svc.configure.DelBanner(param.Id); err != nil {
		return errdef.CONFIG_DEL_BANNER_FAIL
	}

	svc.configure.DelBannerByRds(int32(consts.HOMEPAGE_BANNERS))
	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_DELETE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("删除banner【ID:%s】", param.Id))
	return errdef.SUCCESS
}

// 后台获取banner列表 同时判断时间 更新状态
func (svc *ConfigModule) GetBannerList(page, size int) []*mconfigure.Banner {
	offset := (page - 1) * size
	return svc.configure.GetBannerList(offset, size)
}

// 后台获取banner总数
func (svc *ConfigModule) GetBannerTotal() int64 {
	return svc.configure.GetBannerTotal()
}

// 添加新包
func (svc *ConfigModule) AddNewPackage(param *mconfigure.AddPackageParams) int {
	now := int(time.Now().Unix())
	svc.configure.VersionControl.CreateAt = now
	svc.configure.VersionControl.UpdateAt = now
	svc.configure.VersionControl.Platform = int(param.Platform)
	svc.configure.VersionControl.Status = int(param.Status)
	svc.configure.VersionControl.Size = param.Size
	svc.configure.VersionControl.IsForce = int(param.IsForce)
	svc.configure.VersionControl.UpgradeUrl = param.UpgradeUrl
	svc.configure.VersionControl.Version = param.Version
	svc.configure.VersionControl.VersionCode = param.VersionCode
	svc.configure.VersionControl.VersionName = param.VersionName
	svc.configure.VersionControl.Describe = param.Describe
	svc.configure.VersionControl.ByteSize = param.ByteSize

	// 添加新包
	affected, err := svc.configure.AddNewPackage()
	if affected != 1 || err != nil {
		return errdef.CONFIG_ADD_PACKAGE_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("添加App版本【%s%s】", svc.configure.GetPlatformName(param.Platform),
		param.Version))
	return errdef.SUCCESS
}

// 更新包信息
func (svc *ConfigModule) UpdatePackageInfo(param *mconfigure.UpdatePackageParams) int {
	now := int(time.Now().Unix())
	svc.configure.VersionControl.UpdateAt = now
	svc.configure.VersionControl.Platform = int(param.Platform)
	svc.configure.VersionControl.Status = int(param.Status)
	svc.configure.VersionControl.Size = param.Size
	svc.configure.VersionControl.IsForce = int(param.IsForce)
	svc.configure.VersionControl.UpgradeUrl = param.UpgradeUrl
	svc.configure.VersionControl.Version = param.Version
	svc.configure.VersionControl.VersionCode = param.VersionCode
	svc.configure.VersionControl.VersionName = param.VersionName
	svc.configure.VersionControl.Describe = param.Describe
	svc.configure.VersionControl.ByteSize = param.ByteSize

	affected, err := svc.configure.UpdatePackageInfo(param.Id)
	if affected != 1 || err != nil {
		return errdef.CONFIG_UPDATE_PACKAGE_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("修改App版本【%s%s】", svc.configure.GetPlatformName(param.Platform),
		param.Version))
	return errdef.SUCCESS
}

// 删除包
func (svc *ConfigModule) DelPackage(id int64) int {
	pkgInfo := svc.configure.GetPackageDetail(fmt.Sprint(id))
	if pkgInfo == nil {
		log.Log.Errorf("config_trace: package not found, id:%d", id)
		return errdef.ERROR
	}

	affected, err := svc.configure.DelPackage(id)
	if affected != 1 || err != nil {
		return errdef.CONFIG_DEL_PACKAGE_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_DELETE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("删除App版本【%s%s】", svc.configure.GetPlatformName(int32(pkgInfo.Platform)),
		pkgInfo.Version))

	return errdef.SUCCESS
}

// 获取包列表
func (svc *ConfigModule) GetPackageList(page, size int) ([]*models.AppVersionControl, int64) {
	offset := (page - 1) * size
	list, total := svc.configure.GetPackageInfoList(offset, size)
	if list == nil {
		return []*models.AppVersionControl{}, 0
	}

	return list, total
}

// 获取包详情
func (svc *ConfigModule) GetPackageDetail(id string) *models.AppVersionControl {
	return svc.configure.GetPackageDetail(id)
}

// 设置推广分润比例
func (svc *ConfigModule) SetPromotionRate(param *models.PromotionProfitRate) int {
	if param.Rate <= 0 {
		log.Log.Errorf("config_trace: invalid param, param:%+v", param)
		return errdef.INVALID_PARAMS
	}

	now := int(time.Now().Unix())
	param.CreateAt = now
	param.UpdateAt = now
	affected, err := svc.configure.AddPromotionRate(param)
	if affected != 1 || err != nil {
		log.Log.Errorf("config_trace: add promotion rate fail, err:%s", err)
		return errdef.CONFIG_SET_RATE_FAIL
	}

	return errdef.SUCCESS
}

func (svc *ConfigModule) GetPromotionRate() (int, int) {
	profitRate, err := svc.promotion.GetProfitRate()
	if err != nil {
		log.Log.Errorf("promotion_trace: get profit rate fail, err:%s", err)
	}

	if profitRate != nil {
		return errdef.SUCCESS, profitRate.Rate
	}

	return errdef.SUCCESS, 0
}

func (svc *ConfigModule) AddNftLevelConfig(info *models.NftLevelConfig) int {
	now := int(time.Now().Unix())
	info.CreateAt = now
	info.UpdateAt = now
	affected, err := svc.configure.AddNftLevel(info)
	if affected != 1 || err != nil {
		log.Log.Errorf("config_trace: add level config, err:%s", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *ConfigModule) UpdateNftLevelConfig(info *models.NftLevelConfig) int {
	now := int(time.Now().Unix())
	info.UpdateAt = now
	affected, err := svc.configure.UpdateNftLevel(info)
	if affected != 1 || err != nil {
		log.Log.Errorf("config_trace: update level config, err:%s", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *ConfigModule) GetNftLevelConfigList() (int, []*models.NftLevelConfig) {
	list, err := svc.configure.GetNftLevelList()
	if err != nil {
		return errdef.ERROR, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*models.NftLevelConfig{}
	}

	return errdef.SUCCESS, list
}

func (svc *ConfigModule) SetPayFeeRate(param *mpay.SetPayFeeRateParam) int {
	if param.Rate <= 0 || param.Rate >= 10000 {
		log.Log.Errorf("config_trace: invalid fee rate, param:%+v", param)
		return errdef.INVALID_PARAMS
	}

	affected, err := svc.pay.SetAllPayChannelRate(param.Rate)
	if affected == 0 || err != nil {
		log.Log.Errorf("config_trace: set pay channel rate fail, affected:%d, err:%s", affected, err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *ConfigModule) GetPayFeeRate() (int, int) {
	rate, err := svc.pay.GetMaxPayFeeRateByChannel()
	if err != nil {
		log.Log.Errorf("config_trace: get pay fee rate fail, err:%s", err)
		return errdef.ERROR, 0
	}

	return errdef.SUCCESS, rate
}

func (svc *ConfigModule) GetPayChannelList() (int, []*mpay.PayChannelDetail) {
	list, err := svc.pay.GetPayChannelDetailList()
	if err != nil {
		log.Log.Errorf("pay_trace: get pay channels fail, err:%s", err)
		return errdef.ERROR, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mpay.PayChannelDetail{}
	}

	return errdef.SUCCESS, list
}

func (svc *ConfigModule) AddPayChannel(info *models.NftPaymentChannel) int {
	now := int(time.Now().Unix())
	info.CreateAt = now
	info.UpdateAt = now
	affected, err := svc.pay.AddPayChannel(info)
	if affected != 1 || err != nil {
		log.Log.Errorf("pay_trace: update pay channel fail, err:%s", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *ConfigModule) UpdatePayChannel(info *models.NftPaymentChannel) int {
	info.UpdateAt = int(time.Now().Unix())
	affected, err := svc.pay.UpdatePayChannel(info)
	if affected != 1 || err != nil {
		log.Log.Errorf("pay_trace: update pay channel fail, err:%s", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}
