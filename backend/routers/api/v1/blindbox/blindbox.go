package blindbox

import (
	"cmart-service/server/backend/controller/cblindbox"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models/common"
	cmodel "cmart-service/server/models/mblind"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetBlindSeries(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetBlindSeries()
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func GetBlindOpenMedia(c *gin.Context) {
	reply := errdef.New(c)
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, list := svc.GetOpenMedia()
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}
func ListBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.ListBlindBox{}
	if err := c.BindQuery(params); err != nil {
		log.Log.Errorf("blind_box_trace:info blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	params.InitDefault()
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, list := svc.ListBlindBox(params)
	reply.Data["paginator"] = list.Paginator
	reply.Data["list"] = list.List
	reply.Response(http.StatusOK, code)
}

// AddBlindBox 添加盲盒
func AddBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.AddRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_trace: add blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	administrator := jwt.GetUserInfo(c, consts.USER_NAME)
	code := svc.AddBlindBox(params, administrator)
	reply.Response(http.StatusOK, code)
}

// CastingBlindBox 盲盒铸造
func CastingBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.CommonIdRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_trace: add blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	administrator := jwt.GetUserInfo(c, consts.USER_NAME)
	code := svc.CastingBlindBox(params, administrator)
	reply.Response(http.StatusOK, code)
}

// CancelCast 取消铸造
func CancelCast(c *gin.Context) {
	reply := errdef.New(c)
	param := &cmodel.CommonBlindID{}
	if err := c.BindJSON(param); err != nil {
		log.Log.Errorf("blind_box_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code := svc.CancelCast(param)
	reply.Response(http.StatusOK, code)
}

// CastingResult 铸造结果查询
func CastingResult(c *gin.Context) {
	reply := errdef.New(c)
	param := &cmodel.CommonBlindID{}
	if err := c.BindQuery(param); err != nil {
		log.Log.Errorf("blind_box_trace: invalid param, param:%+v, err:%s", param, err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, isOk := svc.GetCastingResult(param)

	reply.Data["is_ok"] = isOk
	reply.Response(http.StatusOK, code)
}

// InfoBlindBox 盲盒详情
func InfoBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.CommonIdRequest{}
	if err := c.BindQuery(params); err != nil {
		log.Log.Errorf("blind_box_trace:info blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, data := svc.InfoBlindBox(params.ID)
	reply.Data["data"] = data
	reply.Response(http.StatusOK, code)
}

// EditBlindBox 编辑盲盒
func EditBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.EditRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_trace: edit blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	administrator := jwt.GetUserInfo(c, consts.USER_NAME)
	code := svc.EditBlindBox(params, administrator)
	reply.Response(http.StatusOK, code)
}

// EditBlindBoxStatus 上下架
func EditBlindBoxStatus(c *gin.Context) {
	//
	reply := errdef.New(c)
	params := &cmodel.OnAndOffShelvesRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_trace: edit blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	administrator := jwt.GetUserInfo(c, consts.USER_NAME)
	code := svc.ChangeShelvesBlindBox(params, administrator)
	reply.Response(http.StatusOK, code)
}

// EditBlindBoxSaleOut 设置售罄
func EditBlindBoxSaleOut(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.SetSoldOut{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_trace: edit blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code := svc.SetSoldOut(params)
	reply.Response(http.StatusOK, code)
}

// AirDropBlindBox 盲盒空投
func AirDropBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.AirDropRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_trace: airdrop blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	params.OpType = consts.OP_TYPE_PARADROP //默认值
	code, res := svc.AirDropBlindBox(params)
	reply.Data["list"] = res
	reply.Response(http.StatusOK, code)
}

func SortBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.SortRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("blind_box_trace: airdrop blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code := svc.SortBlindBox(params)
	reply.Response(http.StatusOK, code)
}

// ShipListBlindBox 发货记录
func ShipListBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &common.PageListRequest{}
	if err := c.BindQuery(params); err != nil {
		log.Log.Errorf("blind_box_trace:ShipListBlindBox fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	params.InitDefault()
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, list := svc.ShipListBlindBox(params)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

// OpenedListBlindBox 开启记录
func OpenedListBlindBox(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.OpenRecordRequest{}
	if err := c.BindQuery(params); err != nil {
		log.Log.Errorf("blind_box_trace:OpenedListBlindBox fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	params.InitDefault()
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, list := svc.OpenedListBlindBox(params)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

// AirdropCombined
// 组合空投
func AirdropCombined(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.CombinedAirDropRequest{}
	if err := c.BindJSON(params); err != nil {
		log.Log.Errorf("collection_trace: invalid param, param:%+v", params)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	reply.Response(http.StatusOK, svc.AirdropCombined(params))
}

func SoldOutList(c *gin.Context) {
	reply := errdef.New(c)
	params := &cmodel.ListBlindBoxSoldOutRequest{}
	if err := c.BindQuery(params); err != nil {
		log.Log.Errorf("blind_box_trace:info blind box fail, err:%s", err)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	params.InitDefault()
	svc := cblindbox.New(c)
	defer svc.Engine.Close()
	code, list := svc.ListBlindBoxSoldOut(params)
	reply.Data["paginator"] = list.Paginator
	reply.Data["list"] = list.List
	reply.Response(http.StatusOK, code)
}
