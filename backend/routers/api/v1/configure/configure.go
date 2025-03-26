package configure

import (
	"cmart-service/server/models"
	"cmart-service/server/models/mpay"
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/backend/controller/configure"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/consts"
	"cmart-service/server/models/mconfigure"
	"cmart-service/server/tools/tencentCloud"
	"cmart-service/server/util"
	"cmart-service/server/global/backend/log"
)

// 添加banner
func AddBanner(c *gin.Context) {
	reply := errdef.New(c)
	params := new(mconfigure.AddBannerParams)
	if err := c.BindJSON(params); err != nil {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()

	syscode := svc.AddBanner(params)
	reply.Response(http.StatusOK, syscode)
}

// 更新banner
func UpdateBanner(c *gin.Context) {
	reply := errdef.New(c)
	params := new(mconfigure.UpdateBannerParams)
	if err := c.BindJSON(params); err != nil {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()
	syscode := svc.UpdateBanner(params)
	reply.Response(http.StatusOK, syscode)
}

// 删除banner
func DelBanner(c *gin.Context) {
	reply := errdef.New(c)
	param := new(mconfigure.DelBannerParam)
	if err := c.BindJSON(param); err != nil {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()
	syscode := svc.DelBanner(param)
	reply.Response(http.StatusOK, syscode)
}

// 获取banner列表
func GetBanners(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))

	svc := configure.New(c)
	defer svc.Engine.Close()
	list := svc.GetBannerList(page, size)

	reply.Data["list"] = list
	reply.Data["total"] = svc.GetBannerTotal()
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 获取腾讯cos临时通行证
func CosTempAccess(c *gin.Context) {
	reply := errdef.New(c)
	// private 私读私写 / public 公读私写
	uploadType := c.DefaultQuery("upload_type", "private")
	client := tencentCloud.New(consts.TX_CLOUD_SECRET_ID, consts.TX_CLOUD_SECRET_KEY, consts.TX_API_DOMAIN)
	info, err := client.GetCosTempAccess("ap-beijing", uploadType)
	if err != nil {
		log.Log.Errorf("config_trace: get cos temp access fail, err:%s", err)
		reply.Response(http.StatusOK, errdef.CONFIG_COS_ACCESS_FAIL)
		return
	}

	reply.Data["access_info"] = info
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 添加新包
func AddPackage(c *gin.Context) {
	reply := errdef.New(c)
	param := &mconfigure.AddPackageParams{}
	if err := c.BindJSON(param); err != nil {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()
	syscode := svc.AddNewPackage(param)
	reply.Response(http.StatusOK, syscode)
}

// 更新包数据
func UpdatePackage(c *gin.Context) {
	reply := errdef.New(c)
	param := &mconfigure.UpdatePackageParams{}
	if err := c.BindJSON(param); err != nil {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()
	syscode := svc.UpdatePackageInfo(param)
	reply.Response(http.StatusOK, syscode)
}

// 删除更新包
func DelPackage(c *gin.Context) {
	reply := errdef.New(c)
	param := &mconfigure.DelPackageParam{}
	if err := c.BindJSON(param); err != nil {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()
	syscode := svc.DelPackage(param.Id)
	reply.Response(http.StatusOK, syscode)
}

// 包列表
func PackageList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.Query("page"), c.Query("size"))
	svc := configure.New(c)
	defer svc.Engine.Close()
	list, total := svc.GetPackageList(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 包详情
func PackageDetail(c *gin.Context) {
	reply := errdef.New(c)
	id := c.Query("id")

	svc := configure.New(c)
	defer svc.Engine.Close()

	detail := svc.GetPackageDetail(id)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

func SetPromotionRate(c *gin.Context) {
	reply := errdef.New(c)
	param := &models.PromotionProfitRate{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("configure_trace: invalid param, err:%s", err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()

	reply.Response(http.StatusOK, svc.SetPromotionRate(param))
}

func GetPromotionRate(c *gin.Context) {
	reply := errdef.New(c)
	svc := configure.New(c)
	defer svc.Engine.Close()
	code, rate := svc.GetPromotionRate()
	reply.Data["rate"] = rate
	reply.Response(http.StatusOK, code)
}

func AddNftLevel(c *gin.Context) {
	reply := errdef.New(c)
	info := &models.NftLevelConfig{}
	if err := c.BindJSON(info); err != nil {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddNftLevelConfig(info))
}

func UpdateNftLevel(c *gin.Context) {
	reply := errdef.New(c)
	info := &models.NftLevelConfig{}
	if err := c.BindJSON(info); err != nil {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := configure.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.UpdateNftLevelConfig(info))
}

func LevelList(c *gin.Context) {
	reply := errdef.New(c)
	svc := configure.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetNftLevelConfigList()
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func SetPayFeeRate(c *gin.Context) {
	reply := errdef.New(c)
	svc := configure.New(c)
	defer svc.Engine.Close()

	param := &mpay.SetPayFeeRateParam{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("config_trace: invalid param, param:%+v", param)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	reply.Response(http.StatusOK, svc.SetPayFeeRate(param))
}

func GetPayFeeRate(c *gin.Context) {
	reply := errdef.New(c)
	svc := configure.New(c)
	defer svc.Engine.Close()

	code, rate := svc.GetPayFeeRate()
	reply.Data["rate"] = rate
	reply.Response(http.StatusOK, code)
}

func PayChannel(c *gin.Context) {
	reply := errdef.New(c)
	svc := configure.New(c)
	defer svc.Engine.Close()
	
	code, list := svc.GetPayChannelList()
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func AddPayChannel(c *gin.Context) {
	reply := errdef.New(c)
	
	param := &models.NftPaymentChannel{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("pay_trace: invalid payment channel params:%+v, err:%s", param, err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	
	svc := configure.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AddPayChannel(param))
}

func UpdatePayChannel(c *gin.Context) {
	reply := errdef.New(c)
	param := &models.NftPaymentChannel{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("pay_trace: invalid payment channel params:%+v, err:%s", param, err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}
	
	svc := configure.New(c)
	defer svc.Engine.Close()
	
	reply.Response(http.StatusOK, svc.UpdatePayChannel(param))
}
