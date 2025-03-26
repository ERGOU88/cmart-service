package cblindbox

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/mannouncement"
	"cmart-service/server/models/mblindbox"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mconfigure"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/mwallet"
	"cmart-service/server/tools/yop"
	"cmart-service/server/util"
	utils "cmart-service/server/util"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"github.com/yop-platform/yop-go-sdk/yop/client"
	"github.com/yop-platform/yop-go-sdk/yop/constants"
	"github.com/yop-platform/yop-go-sdk/yop/request"
	"sort"
	"strconv"
	"strings"
	"time"
)

type BlindBoxModule struct {
	Engine     *xorm.Session
	Redis      *dao.RedisDao
	wallet     *mwallet.WalletModel
	blind      *mblindbox.BlindBoxModel
	order      *morder.OrderModel
	user       *muser.UserModel
	context    *gin.Context
	conf       *mconfigure.ConfigModel
	collection *mcollection.CollectionModel
	notify     *mnotify.NotifyModel
}

func New(c *gin.Context) BlindBoxModule {
	socket := dao.AppEngine.NewSession()
	return BlindBoxModule{
		context:    c,
		wallet:     mwallet.NewWalletModel(socket),
		blind:      mblindbox.NewBlindBoxModel(socket),
		order:      morder.NewOrderModel(socket),
		user:       muser.NewUserModel(socket),
		conf:       mconfigure.NewConfigModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		notify:     mnotify.NewNotifyModel(socket),
		Engine:     socket,
	}
}

func NewBlindBoxModule() *BlindBoxModule {
	//socket := dao.AppEngine.NewSession()
	redisClient := dao.NewRedisDao()
	return &BlindBoxModule{
		//Engine: socket,
		Redis: redisClient,
	}
}

func (svc *BlindBoxModule) RunSaleBlindBoxListTask() {
	for {
		time.Sleep(time.Second)
		now := time.Now()
		// 第0、20 40 秒  抢锁生成列表
		switch now.Second() {
		case 0, 20, 40:
			// 抢锁
			uniq := now.Unix()
			key := fmt.Sprintf(rdskey.JOB_SALE_BOX_LIST_LOCK, uniq)
			setSuccess, err := svc.Redis.SETNX(key)
			if err != nil {
				log.Log.Errorf("SETNX fail err:%v", err)
				return
			}
			svc.Redis.EXPIRE64(key, uniq+60*2) //2分账到期
			if setSuccess {
				// 生成列表
				go svc.genBlindBoxList()
			}
		}
	}
	return
}

func (svc *BlindBoxModule) RunDivideOrderTask() error {
	orders := make([]models.NftOrders, 0)
	//查询10分账没有分账成功的订单 ==>1002 易宝单
	err := svc.Engine.Where("pay_status=2 and divide_status != 4 and pay_time<? and pay_channel_id = 1002 and product_type=1 and pay_amount != platform_commission", time.Now().Unix()-60).Limit(50, 0).Find(&orders)
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: RunDivideOrderTask db.Find fail err:%v", err)
		return err
	}
	for _, order := range orders {
		switch order.DivideStatus {
		case consts.DIVIDE_UKNOWN:
			//如果为发起分账，先改成结算状态
			if code := svc.OrderSettleSuccessProcess(&order, order.PayTime); code != errdef.SUCCESS {
				log.Log.Errorf("yopCSNotifyJob_trace: OrderSettleSuccessProcess fail code:%d,orderId:%s", code, order.OrderId)
				continue
			}
			//由结算状态调整成分账
			if err := svc.SendSettleDivideOrder(order); err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: err:%s", err)
				continue
			}

			log.Log.Infof("divide_trace: divide order success, orderId:%s", order.OrderId)
		case 1:
			//结算成功
			//由结算状态调整成分账
			if err := svc.SendSettleDivideOrder(order); err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: err:%s", err)
				continue
			}

			log.Log.Infof("divide_trace: divide order success, orderId:%s", order.OrderId)
		case consts.DIVIDE_INIT:
			//发起分账
			svc.SendDivide(order)
			log.Log.Infof("divide_trace: divide order success, orderId:%s", order.OrderId)

		case 3:
			//分账处理中
			//todo 线上暂时没有这种状态，后面查询订单 ，返回成功，由处理中==>分账成功

		}
	}

	return nil
}

func (svc *BlindBoxModule) SendSettleDivideOrder(order models.NftOrders) error {
	//未开始发起分账
	if order.ProductType == 1 {
		// 生成分账订单号
		divideOrderId := utils.NewOrderId()
		// 查询touser 的钱包id
		saleProduct, err := svc.blind.GetBaseNftBlindConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: get sale product fail, err:%s,orderId:%s", err, order.OrderId)
			return err
		}

		if saleProduct == nil {
			log.Log.Errorf("saleProduct is nil  orderId:%s", order.OrderId)
			return fmt.Errorf("saleProduct is nil")
		}
		toUser := svc.user.FindUserByUserid(saleProduct.OwnerId)
		if toUser == nil {
			log.Log.Infof("yopCSNotifyJob_trace: divide order11 ......................orderId:%s", order.OrderId)
			log.Log.Errorf("yopCSNotifyJob_trace: user not found, sale_userId:%s", saleProduct.OwnerId)
			return err
		}

		condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, saleProduct.OwnerId)
		binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", saleProduct.OwnerId, err)
			return err
		}
		log.Log.Infof("yopCSNotifyJob_trace: divide order13......................orderId:%s", order.OrderId)
		if binding == nil {
			return errors.New("yopCSNotifyJob_trace:  user not bind wallet, userId:" + saleProduct.OwnerId)
		}

		ledgerNo := binding.MasterAccount
		// 可分账的金额
		totalAmount := order.PayAmount - order.PlatformCommission
		// 拼接分账参数
		divideDetail := new(yop.DivideParam)
		divideDetail.AddDivideDetail(yop.DivideDetail{
			LedgerNo:   ledgerNo,
			LedgerType: "MERCHANT2MEMBER",
			Amount:     fmt.Sprintf("%.2f", float64(totalAmount)/100),
		})
		divideDetailJson := divideDetail.Encode()
		order.DivideOrderId = divideOrderId
		order.DivideDetail = divideDetailJson

		// 更新状态为分账发起状态
		rowEffectNum, err := svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_SETTLE_SUCCESS).
			Update(map[string]interface{}{
				"divide_status": consts.DIVIDE_INIT,
				"divide_detail": divideDetailJson,
			})
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
			//return errdef.ERROR
			return err
		}
		if rowEffectNum == 1 {
			svc.SendDivide(order)
		} else {
			log.Log.Error("yopCSNotifyJob_trace: order.DivideStatus:%d rowEffectNum ==0,orderId:%s", order.DivideStatus, order.Id)
			return err
		}

	}

	return nil
}

func (svc *BlindBoxModule) OrderSettleSuccessProcess(order *models.NftOrders, settleTm int) int {
	//extra:=new(morder.OrderResp)
	//json.Unmarshal([]byte(order.Extra),extra)
	condition := fmt.Sprintf("(`pay_status`=%d OR `pay_status`=%d) AND `order_id`='%s' and divide_status=%d ", consts.ORDER_TYPE_WAIT, consts.ORDER_TYPE_PAID, order.OrderId, consts.DIVIDE_UKNOWN)
	//if extra.SalerAccountType !=0{
	//	log.Log.Infof("orderid:%s saler is not normal user ,not allow divide order",order.OrderId)
	//	return  0
	//}
	cols := "divide_status, settle_time, update_at"
	order.DivideStatus = consts.DIVIDE_SETTLE_SUCCESS
	now := int(time.Now().Unix())
	order.UpdateAt = now
	order.SettleTime = settleTm
	// 更新订单状态
	_, err := svc.Engine.Where(condition).Cols(cols).Update(order)
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: update order info fail, orderId:%s, err:%v", order.OrderId, err)
		return errdef.ERROR
	}

	//if affected != 1 {
	//	log.Log.Errorf("order_trace: update order info fail, affected:%d", affected)
	//	return errdef.ERROR
	//}
	return errdef.SUCCESS
}

func (svc *BlindBoxModule) SendDivide(order models.NftOrders) {
	divideDetail := new(yop.DivideParam)
	err := divideDetail.Decode(order.DivideDetail)
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: divideDetail decode fail err:%v,data:%s,orderId:%s", err, order.DivideDetail, order.OrderId)
		return
	}

	for index, _ := range divideDetail.List {
		if divideDetail.List[index].LedgerNo == "" {
			extra := morder.OrderResp{}
			if err := util.JsonFast.Unmarshal([]byte(order.Extra), &extra); err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: unmarshal extra fail:%s,data:%s,orderId:%s", err, order.DivideDetail, order.OrderId)
				continue
			}

			condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, extra.SalerUserId)
			binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", extra.SalerUserId, err)
				continue
			}

			if binding == nil {
				log.Log.Infof("yopCSNotifyJob_trace:  user not bind wallet, userId:" + extra.SalerUserId)
				continue
			}

			divideDetail.List[index].LedgerNo = binding.MasterAccount
		}
	}
	divideDetailJson := divideDetail.Encode()

	// 生成分账订单号
	divideOrderId := util.NewOrderId()
	// 发起分账申请
	cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
	var priKey = request.IsvPriKey{Value: cli.PrivateKey, CertType: request.RSA2048}
	var yopRequest = &request.YopRequest{}
	yopRequest.AppId = cli.AppID
	yopRequest.ApiUri = "/rest/v1.0/divide/apply"
	yopRequest.HttpMethod = constants.POST_HTTP_METHOD
	yopRequest.IsvPriKey = priKey
	yopRequest.AddParam("parentMerchantNo", cli.Mid)
	yopRequest.AddParam("merchantNo", cli.Mid)
	yopRequest.AddParam("orderId", order.OrderId)
	yopRequest.AddParam("uniqueOrderNo", order.Transaction)
	yopRequest.AddParam("divideRequestId", divideOrderId)
	yopRequest.AddParam("divideDetail", divideDetailJson)
	yopResp, err := client.DefaultClient.Request(yopRequest)
	if nil != err {
		// request failed
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail,orderId:%s, err:%v]", order.OrderId, err)
		return
	}
	//yopResp.Result为请求结果
	res := &yop.DivideResp{}
	if err := json.Unmarshal(yopResp.Content, res); err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
		return
	}
	log.Log.Infof("divide resp=%s", yopResp.Content)
	if res.Result.Code != "OPR00000" {
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
		return
	}
	//更新分账状态  处理中通过后台补单处理，处理成功更新状态为分账成功
	switch res.Result.Status {
	case "SUCCESS":
		//分账成功
		_, err := svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
			Update(map[string]interface{}{
				"divide_status":   consts.DIVIDE_SUCCESS,
				"divide_order_id": res.Result.UniqueDivideNo,
			})
		if err != nil {
			log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
			return
		}
	case "PROCESSING":
		//分账处理中
		_, err = svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
			Update(map[string]interface{}{
				"divide_status":   consts.DIVIDE_PROCESS,
				"divide_order_id": res.Result.UniqueDivideNo,
			})
		if err != nil {
			log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
			return
		}
	default:

	}
}

func (svc *BlindBoxModule) genBlindBoxList() {
	saleConfigs := make([]models.NftBlindConsignmentSale, 0)
	err := dao.AppEngine.Find(&saleConfigs)
	if err != nil {
		log.Log.Errorf("blindBox_trace: db.Find fail err:%v", err)
		return
	}

	if len(saleConfigs) == 0 {
		return
	}

	// start----统计寄售config 、寄售表、盲盒表 ==>流通量、限量、是否已退市、icon、限价、系列id 等等信息
	blindIds := make([]string, 0)
	saleConfigMap := make(map[string]models.NftBlindConsignmentSale)
	for i, _ := range saleConfigs {
		o := saleConfigs[i]
		saleConfigMap[o.BlindId] = o
		if o.IsConsignmentSale == 0 {
			continue
		}
		//判断是否开启售卖
		if !(time.Now().Unix() >= o.ConsignmentSaleBegin && o.ConsignmentSaleEnd >= time.Now().Unix()) {
			log.Log.Errorf("blindBox_trace: time range is not start sale_config_id:%d,ConsignmentSaleBegin:%d,ConsignmentSaleEnd:%d,now:%d", o.Id, o.ConsignmentSaleBegin, o.ConsignmentSaleEnd, time.Now().Unix())
			continue
		}
		blindIds = append(blindIds, o.BlindId)
	}
	type SaleModel struct {
		BlindId   string `json:"blindId"`
		SaleCount int64  `json:"saleCount"`
		MinPrice  int64  `json:"minPrice"`
	}

	type castingModel struct {
		BlindId  string `json:"blindId"`
		ActCount int64  `json:"actCount"`
	}
	productList := make([]SaleModel, 0)
	err = dao.AppEngine.Table(new(models.NftBlindConsignmentSaleProduct)).In("blind_id", blindIds).
		Where("sale_out=0").
		Select("blind_id, count(1) as sale_count, min(sale_price) as min_price").
		GroupBy("blind_id").Find(&productList)
	if err != nil {
		log.Log.Errorf("blindBox_trace: db.Find fail err:%v", err)
		return
	}
	castings := make([]castingModel, 0)
	dao.AppEngine.Table(new(models.NftBlindCasting)).In("blind_id", blindIds).Where("is_delete=0").
		Select("blind_id, count(1) as act_count").
		GroupBy("blind_id").Find(&castings)

	castingReportMap := make(map[string]castingModel)
	if len(castings) > 0 {
		for i, _ := range castings {
			o := castings[i]
			castingReportMap[o.BlindId] = o
		}
	}

	productMap := make(map[string]SaleModel)
	if len(productList) > 0 {
		for i, _ := range productList {
			o := productList[i]
			productMap[o.BlindId] = o
		}
	}

	blindList := make([]models.NftBlind, 0)
	err = dao.AppEngine.In("blind_id", blindIds).Find(&blindList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return
	}

	res := make([]mblindbox.SaleProduct, 0)
	for _, box := range blindList {
		info := mblindbox.SaleProduct{
			BlindId:    box.BlindId,
			SeriesId:   box.SeriesId,
			BlindName:  box.BlindName,
			BlindImage: box.BlindImage,
			BlindType:  box.BlindType,
		}

		// 默认退市
		info.Stat = 2
		_, ok := productMap[box.BlindId]
		if ok {
			info.SaleCount = productMap[box.BlindId].SaleCount
			info.SalePrice = productMap[box.BlindId].MinPrice // 最低售价
		}

		_, has := saleConfigMap[box.BlindId]
		if has {
			info.LimitPrice = int64(saleConfigMap[box.BlindId].LimitPrice)
			info.SaleTime = saleConfigMap[box.BlindId].ConsignmentSaleBegin
		}

		_, b := castingReportMap[box.BlindId]
		if has && b {
			info.ActCount = castingReportMap[box.BlindId].ActCount + int64(saleConfigMap[box.BlindId].TurnWeight)
		}

		if ok && has {
			//二级市场寄售数量>0  且寄售配置表有配置 则为已上市
			if productMap[box.BlindId].SaleCount > 0 && saleConfigMap[box.BlindId].Id > 0 {
				info.Stat = 1
			}
		}

		stockInfo := &models.NftBlindBoxStock{}
		ok, err := dao.AppEngine.Where("blind_id=?", box.BlindId).Get(stockInfo)
		if !ok || err != nil {
			log.Log.Errorf("Blind_trace: get stock info fail, BlindId:%d, err:%s", box.BlindId, err)
		}

		if stockInfo != nil {
			info.Quantity = stockInfo.TotalStock
		}

		res = append(res, info)
	}
	// end----统计寄售config 、寄售表、盲盒表 ==>流通量、限量、是否已退市、icon、限价、系列id 等等信息

	// 默认排序  流通量 从高到底  价格从低到搞 时间最近到最老排序
	sort.Slice(res, func(i, j int) bool {
		if res[i].SaleCount > res[j].SaleCount {
			return true
		}
		if res[i].SalePrice < res[j].SalePrice {
			return true
		}
		if res[i].SaleTime < res[j].SaleTime {
			return true
		}
		return true
	})

	data, _ := json.Marshal(res)
	// 生成slot
	slot, err := svc.Redis.INCR(rdskey.SALE_BOX_LIST_SLOT)
	if err != nil {
		log.Log.Errorf("redis.incr fail err:%v", err)
		return
	}
	// store redis
	log.Log.Infof("gen slot:%d", slot)
	err = svc.Redis.SETEX(fmt.Sprintf(rdskey.SALE_BOX_LIST_SLOT_DATA, slot), 60*60, string(data))
	if err != nil {
		log.Log.Errorf("redis.SETEX fail err:%v,slot:%d", err, slot)
	}
	return
}

func (svc BlindBoxModule) SaleList(req *mblindbox.SaleListReq) (int, *mblindbox.SaleListResponse) {
	empty := &mblindbox.SaleListResponse{List: []mblindbox.SaleProduct{}}
	// 从redis 中获取最新的slot 缓存到内存中
	// 如果为空往前在获取两个slot
	// 从slot 中过滤数据，并记录游标
	// 聚合获取主播、用户状态信息
	// 返回
	if req.Size == 0 {
		req.Size = 20
	}

	cursor := new(mblindbox.Cursor)
	//解析Cursor
	if req.Cursor != "" {
		cursorBytes, err := base64.StdEncoding.DecodeString(req.Cursor)
		if err != nil {
			log.Log.Errorf("base64 DecodeString fail err:%v", err)
			return errdef.INVALID_PARAMS, empty
		}
		log.Log.Infof("cursor:%s", string(cursorBytes))
		err = json.Unmarshal(cursorBytes, cursor)
		if err != nil {
			log.Log.Errorf("json.Unmarshal fail err:%v,cursorBytes=%s", err, string(cursorBytes))
			return errdef.INVALID_PARAMS, empty
		}
	} else {
		inc, err := svc.Redis.Get(rdskey.SALE_BOX_LIST_SLOT)
		if err != nil && err != redis.ErrNil {
			log.Log.Error("redis.Get fail err:%v", err)
			return errdef.SALE_NOT_HAS_DATA, empty
		}
		cursor.Slot, _ = strconv.Atoi(inc)
	}
	slot := cursor.Slot
	data, err := svc.Redis.Get(fmt.Sprintf(rdskey.SALE_BOX_LIST_SLOT_DATA, slot))
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("GetSlotData fail err:%v", err)
		return errdef.ERROR, empty
	}
	if err == redis.ErrNil {
		slot--
		data, err = svc.Redis.Get(fmt.Sprintf(rdskey.SALE_BOX_LIST_SLOT_DATA, slot))
		if err != nil && err != redis.ErrNil {
			log.Log.Errorf("GetSlotData fail err:%v", err)
			return errdef.ERROR, empty
		}
		if err == redis.ErrNil {
			slot--
			data, err = svc.Redis.Get(fmt.Sprintf(rdskey.SALE_BOX_LIST_SLOT_DATA, slot))
			if err != nil && err != redis.ErrNil {
				log.Log.Errorf("GetSlotData fail err:%v", err)
				return errdef.ERROR, empty
			}
		}
	}
	if err == redis.ErrNil {
		log.Log.Errorf("get three sloat is empty last slot:%d", slot)
		return errdef.SUCCESS, empty
	}
	result := make([]mblindbox.SaleProduct, 0)
	datas := make([]mblindbox.SaleProduct, 0)
	err = json.Unmarshal([]byte(data), &datas)
	if err != nil {
		log.Log.Errorf("json.Unmarshal fail err:%v", err)
		return errdef.ERROR, empty
	}
	//b,_:=json.Marshal(datas)
	//log.Log.Infof("排序前 asc data:%s--------------",string(b))
	sort.Slice(datas, func(i, j int) bool {
		if req.SortActCount == "asc" {

			if datas[i].ActCount < datas[j].ActCount {
				return true
			}
		} else if req.SortActCount == "desc" {
			if datas[i].ActCount > datas[j].ActCount {
				return true
			}
		}

		if req.SortSalePrice == "asc" {
			if datas[i].SalePrice < datas[j].SalePrice {
				return true
			}
		} else if req.SortSalePrice == "desc" {
			if datas[i].SalePrice > datas[j].SalePrice {
				return true
			}
		}

		if req.SortSaleTime == "asc" {
			if datas[i].SaleTime < datas[j].SaleTime {
				return true
			}
		} else if req.SortSaleTime == "desc" {
			if datas[i].SaleTime > datas[j].SaleTime {
				return true
			}
		}
		return false
	})

	//b,_=json.Marshal(datas)
	//log.Log.Infof("排序后 asc data:%s--------------",string(b))
	var dataForBreak bool
	var dataFull bool
	//slaveDB,err:=l.svcCtx.GetSlaveDB(l.ctx,svc.VCDbName)
	//if err != nil {
	//	l.Logger.Errorf("GetSlaveDB fail err:%v",err)
	//	return nil,err
	//}
	curIdx := cursor.Idx
	for {
		res := make([]mblindbox.SaleProduct, 0)
		if curIdx >= len(datas) {
			dataForBreak = true
		}
		for i := cursor.Idx; i < len(datas); i++ {
			if i == len(datas)-1 {
				dataForBreak = true
			}
			data := datas[i]
			//筛选逻辑
			if req.SeriesId != 0 {
				if req.SeriesId != data.SeriesId {
					continue
				}
			}

			res = append(res, data)
			curIdx = i
			if len(res) == req.Size {
				break
			}
		}
		cursor.Idx = curIdx + 1
		cursor.Slot = slot

		if len(res) > 0 {
			for _, o := range res {
				stat := 1
				if o.SaleCount == 0 {
					stat = 2
				}
				o.Stat = stat
				result = append(result, o)
				if len(result) == req.Size {
					dataFull = true
				}
			}
		}
		//不论是数据循环殆尽  还是数据已经满足数量条件 则跳出循环
		if dataForBreak || dataFull {
			break
		}
	}

	cursorBytes, _ := json.Marshal(cursor)
	log.Log.Infof("behind cursor:%s", string(cursorBytes))
	cursorBase64 := base64.StdEncoding.EncodeToString(cursorBytes)
	return errdef.SUCCESS, &mblindbox.SaleListResponse{
		List:   result,
		Cursor: cursorBase64,
	}
}

func (svc BlindBoxModule) SaleDetailInfo(req *mblindbox.SaleDetailInfoReq, userId string) (int, *mblindbox.SaleDetailInfoResponse) {
	product := new(models.NftBlindConsignmentSaleProduct)
	exist, err := svc.Engine.Where("blind_id=? and sale_out =0 ", req.BlindId).OrderBy("sale_price asc").Limit(1).Get(product)
	if err != nil {
		log.Log.Errorf("db.First fail err:%v", err)
		return errdef.ERROR, nil
	}
	if !exist {

	}

	saleConfig := new(models.NftBlindConsignmentSale)
	exist, err = svc.Engine.Where("blind_id=? ", req.BlindId).Get(saleConfig)
	if err != nil {
		log.Log.Errorf("db.First fail err:%v", err)
		return errdef.ERROR, nil
	}
	if !exist {
		log.Log.Errorf("resort not found fail blind_id:%s", req.BlindId)
		return errdef.INVALID_PARAMS, nil
	}

	saleCount, err := svc.Engine.Where("blind_id=? and sale_out=0", req.BlindId).Count(new(models.NftBlindConsignmentSaleProduct))
	if err != nil {
		log.Log.Errorf("db.count fail err:%v", err)
		return errdef.ERROR, nil
	}

	actCount, err := svc.Engine.Where("blind_id=? and is_delete=0", req.BlindId).Count(new(models.NftBlindCasting))
	if err != nil {
		log.Log.Errorf("db.count fail err:%v", err)
		return errdef.ERROR, nil
	}
	//Blind:=new(models.NftBlind)
	//exist,err = svc.Engine.Where("blind_id=?",req.BlindId).Get(Blind)
	//if err != nil {
	//	log.Log.Errorf("db.First fail err:%v",err)
	//	return errdef.ERROR,nil
	//}
	//if !exist{
	//	log.Log.Errorf("record not found fail blind_id:%s",req.BlindId)
	//	return errdef.INVALID_PARAMS,nil
	//}
	announcementList := make([]models.NftAnnouncement, 0)
	err = svc.Engine.Where("item_id=? and typ !=3", req.BlindId).OrderBy("id desc").Limit(100).Find(&announcementList)
	if err != nil {
		log.Log.Errorf("db.count fail err:%v", err)
		return errdef.ERROR, nil
	}

	blindIds := make([]string, 0)
	for i, _ := range announcementList {
		o := announcementList[i]
		blindIds = append(blindIds, o.ItemId)
	}
	blindMap := make(map[string]models.NftBlind)
	if len(blindIds) > 0 {
		Blinds := make([]models.NftBlind, 0)
		err = svc.Engine.In("blind_id", blindIds).Find(&Blinds)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
			return errdef.ERROR, nil
		}
		for i, _ := range Blinds {
			o := Blinds[i]
			blindMap[o.BlindId] = o
		}
	}
	resultLimitPriceAnnouncement := make([]mannouncement.AnnouncementList, 0)
	for i, _ := range announcementList {
		o := announcementList[i]
		resultLimitPriceAnnouncement = append(resultLimitPriceAnnouncement, mannouncement.AnnouncementList{
			Id:             o.Id,
			IsTop:          o.IsTop,
			CollectionName: blindMap[o.ItemId].BlindName,
			DetailUrl:      fmt.Sprintf(config.Global.InformationDetailUrl, o.Id) + "&type=2",
			Title:          o.Title,
			Creator:        "Animeta",
			CreateTime:     o.CreateAt,
			Icon:           o.Cover,
		})
	}
	stat := 1
	if saleCount == 0 {
		stat = 2
	}
	return errdef.SUCCESS, &mblindbox.SaleDetailInfoResponse{
		MinPrice:                   int64(product.SalePrice),
		SaleCount:                  saleCount,
		ActCount:                   actCount + int64(saleConfig.TurnWeight),
		LimitPrice:                 int64(saleConfig.LimitPrice),
		LimitPriceAnnouncementList: resultLimitPriceAnnouncement,
		Stat:                       stat,
	}
}

func (svc BlindBoxModule) SaleDetailList(req *mblindbox.SaleDetailListReq) (int, *mblindbox.SaleDetailListResponse) {
	Blind := new(models.NftBlind)
	exist, err := svc.Engine.Where("blind_id=?", req.BlindId).Get(Blind)
	if err != nil {
		log.Log.Errorf("db.First fail err:%v", err)
		return errdef.ERROR, nil
	}
	if !exist {
		log.Log.Errorf("record not found fail blind_id:%s", req.BlindId)
		return errdef.INVALID_PARAMS, nil
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size == 0 {
		req.Size = 50
	}
	productList := make([]models.NftBlindConsignmentSaleProduct, 0)
	db := svc.Engine.Where("blind_id=? AND sale_out=0", req.BlindId)
	if req.SortSalePrice == "asc" {
		db = db.OrderBy("sale_price asc")
	} else if req.SortSalePrice == "desc" {
		db = db.OrderBy("sale_price desc")
	}
	if req.SortOrderNum == "asc" {
		db = db.OrderBy("order_num asc")
	} else if req.SortOrderNum == "desc" {
		db = db.OrderBy("order_num desc")
	}
	db = db.OrderBy("is_lock desc")
	db1 := db.Clone()
	db = db.Limit(req.Size, (req.Page-1)*req.Size)
	err = db.Find(&productList)
	if err != nil {
		log.Log.Errorf("db.Find dail err:%v", err)
		return errdef.ERROR, nil
	}
	total, err := db1.Count(new(models.NftBlindConsignmentSaleProduct))
	if err != nil {
		log.Log.Errorf("db.Count dail err:%v", err)
		return errdef.ERROR, nil
	}

	sales := make([]mblindbox.SaleDetail, 0)
	for _, o := range productList {
		log.Log.Infof("box_trace: product:%+v", o)
		walletIds := make([]int, 0)
		json.Unmarshal([]byte(o.WalletIds), &walletIds)

		walletName := ""
		if len(walletIds) > 0 {
			wallets, err := svc.wallet.GetWalletByIds(walletIds)
			if err != nil {
				log.Log.Errorf("box_trace: get wallet by id fail, id:%v, err:%s", walletIds, err)
			}

			walletName = strings.Join(wallets, ",")
		}
		sales = append(sales, mblindbox.SaleDetail{
			SaleId:     o.Id,
			OrderNum:   o.OrderNum,
			BlindName:  Blind.BlindName,
			IsLock:     o.IsLock,
			SalePrice:  int64(o.SalePrice),
			Wallet:     walletIds, //todo
			WalletName: walletName,
		})
	}
	return errdef.SUCCESS, &mblindbox.SaleDetailListResponse{
		List:  sales,
		Total: total,
	}
}

// 设置发布锁
func (svc BlindBoxModule) SetPubLock(userId, castingId string) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.PUB_LOCK, userId, castingId)
	b, err := rds.SETNX(key)
	if err != nil {
		return false, err
	}

	if !b {
		return false, nil
	}

	return true, nil
}

// 设置锁过期时间
func (svc BlindBoxModule) SetPubLockExpire(userId, castingId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.PUB_LOCK, userId, castingId), 5)
}

// 执行成功 删除锁
func (svc BlindBoxModule) DelPubLock(userId, castingId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.PUB_LOCK, userId, castingId))
}

func (svc BlindBoxModule) UserSalePub(req *mblindbox.UserSalePubReq) (int, interface{}) {
	b, err := svc.SetPubLock(req.UserId, req.Oid)
	if !b || err != nil {
		log.Log.Errorf("box_trace: set pub lock fail, userId:%s, castingId:%d, b:%v, err:%s", req.UserId, req.Oid, b, err)
		return errdef.BLINDBOX_TRANS_REPEAT_OP, nil
	}

	if _, err := svc.SetPubLockExpire(req.UserId, req.Oid); err != nil {
		log.Log.Errorf("box_trace: set pub lock expire fail, userId:%s, castingId:%d, b:%v, err:%s", req.UserId, req.Oid, b, err)
	}

	defer func() {
		if _, err = svc.DelPubLock(req.UserId, req.Oid); err != nil {
			log.Log.Errorf("box_trace: del pub lock fail,userId:%s, castingId:%d, err:%s", req.UserId, req.Oid, err)
		}
	}()

	saleConfig := new(models.NftBlindConsignmentSale)
	exist, err := svc.Engine.Where("blind_id=?", req.BlindId).Get(saleConfig)
	if err != nil {
		log.Log.Errorf("box_trace: req:%+v, db.First fail err:%v", req, err)
		return errdef.ERROR, nil
	}
	if !exist {
		log.Log.Errorf("box_trace: record not found fail blind_id:%s, req:%+v,", req.BlindId, req)
		return errdef.INVALID_PARAMS, nil
	}

	//金额不能有小数
	if req.SalePrice%100 != 0 {
		return errdef.INVALID_SALE_PRICE, nil
	}
	casting := new(models.NftBlindCasting)
	exist, err = svc.Engine.Where("id=? and owner_id=? and is_delete=0", req.Oid, req.UserId).Get(casting)
	if err != nil {
		log.Log.Errorf("box_trace: db.Find dail err:%v, req:%+v", err, req)
		return errdef.ERROR, nil
	}

	if !exist {
		log.Log.Errorf("box_trace: record not found fail blind_id:%s, req:%+v", req.BlindId, req)
		return errdef.INVALID_PARAMS, nil
	}
	//检查交易密码
	passSha, err := utils.Sha256(req.DealPass)
	if err != nil {
		log.Log.Errorf("box_trace: hash deal pass, req:%+v, err:%v", req, err)
		return errdef.ERROR, nil
	}
	userInfo := new(models.User)
	has, err := svc.Engine.Where("user_id=?", req.UserId).Select("deal_pass").Get(userInfo)
	if !has || err != nil {
		log.Log.Errorf("box_trace: req:%+v, db.Find dail err:%v", req, err)
		return errdef.ERROR, nil
	}

	if userInfo.DealPass == "" {
		return errdef.USER_DEAL_PASS_NOT_SET, nil
	}
	if userInfo.DealPass != passSha {
		return errdef.USER_DEAL_PASS_AUTH_FAIL, nil
	}
	if !(time.Now().Unix() >= saleConfig.ConsignmentSaleBegin && saleConfig.ConsignmentSaleEnd >= time.Now().Unix()) {
		log.Log.Errorf("box_trace: Blind time range is not start sale_config_id:%d,ConsignmentSaleBegin:%d,ConsignmentSaleEnd:%d,now:%d, req:%+v", saleConfig.Id, saleConfig.ConsignmentSaleBegin, saleConfig.ConsignmentSaleEnd, time.Now().Unix(), req)
		return errdef.SALE_COLLECTION_TIME_RANGE_NOT_START, nil
	}

	if saleConfig.IsConsignmentSale == 0 {
		log.Log.Errorf("box_trace: Blind not sale, req:%+v, saleConfig:%+v", req, saleConfig)
		return errdef.SALE_COLLECTION_NOT_OPEN, nil
	}

	//校验绑定德钱包是否开通
	wallets := make([]models.WalletDetail, 0)
	err = svc.Engine.In("id", req.WalletIds).Find(&wallets)
	if err != nil {
		log.Log.Errorf("box_trace: req:%+v, db get wallet fail err:%v", req, err)
		return errdef.ERROR, nil
	}
	identifiers := make([]string, 0)
	for _, o := range wallets {
		identifiers = append(identifiers, o.Identifier)
	}
	binds := make([]models.UserBindWallet, 0)
	// todo 暂时只有单选
	err = svc.Engine.In("identifier", identifiers).Where("user_id=?", req.UserId).Desc("id").Limit(1, 0).Find(&binds)
	if err != nil {
		log.Log.Errorf("box_trace: req:%+v, db get UserBindWallet fail err:%v", req, err)
		return errdef.ERROR, nil
	}
	walletPass := true

	if len(binds) == 0 {
		log.Log.Errorf("box_trace: req:%+v, user not bind wallet, err:%v", req, err)
		return errdef.SALE_PUB_WALLECT_NOT_OPEN, nil
	}

	for _, o := range binds {
		if o.Status != 1 {
			walletPass = false
			break
		}
	}
	if !walletPass {
		log.Log.Errorf("box_trace: req:%+v, db get UserBindWallet fail err:%v", req, err)
		return errdef.SALE_PUB_WALLECT_NOT_OPEN, nil
	}

	record, err := svc.blind.GetUserConsignmentRecord(req.UserId, req.BlindId, casting.OrderNum)
	if err != nil {
		log.Log.Errorf("box_trace: get user consignment record fail, userId:%s, BlindId:%s, orderNum:%d, err:%s", req.UserId, req.BlindId, casting.OrderNum, err)
		return errdef.ERROR, nil
	}

	if record != nil {
		log.Log.Errorf("box_trace: Blind has consigned, userId:%s, BlindId:%s, orderNum:%d", req.UserId, req.BlindId, casting.OrderNum)
		return errdef.SALE_HAS_CONSIGNMENT, nil
	}

	//if record.IsLock == 1 {
	//	return errdef.SALE_HAS_LOCK, nil
	//}

	product := new(models.NftBlindConsignmentSaleProduct)
	if saleConfig.IsLimitPrice == 1 && int(req.SalePrice) > saleConfig.LimitPrice {
		return errdef.SALE_COLLECTION_Limit_PRICE, nil
	}
	walletIdsBytes, _ := json.Marshal(req.WalletIds)
	product.BlindId = casting.BlindId
	product.BlindNo = casting.BlindNo
	product.BlindHash = casting.BlindHash
	product.OwnerId = casting.OwnerId
	product.OwnerType = casting.OwnerType
	product.SaleOut = 0
	product.CreateAt = time.Now().Unix()
	product.OrderNum = casting.OrderNum
	product.SalePrice = int(req.SalePrice)
	product.IsLock = 0
	product.CastingId = casting.Id
	product.WalletIds = string(walletIdsBytes)
	product.CostPrice = casting.Price
	_, err = svc.Engine.InsertOne(product)
	if err != nil {
		log.Log.Errorf("box_trace: reql:%+v, db.Insert fail err:%v", req, err)
		return errdef.ERROR, nil
	}

	return errdef.SUCCESS, nil
}

func (svc BlindBoxModule) UserSaleUnPub(userId string, id int64) int {

	product := new(models.NftBlindConsignmentSaleProduct)
	exist, err := svc.Engine.Where("id=?", id).Get(product)
	if err != nil {
		log.Log.Errorf("db.Get fail err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		log.Log.Errorf("record not found")
		return errdef.INVALID_PARAMS
	}
	if product.OwnerId != userId {
		log.Log.Errorf("userid is mot match product ownerId")
		return errdef.INVALID_PARAMS
	}

	if product.IsLock == 1 {
		return errdef.SALE_HAS_LOCK
	}

	if product.SaleOut == 1 {
		return errdef.SALE_HAS_SOLD_OUT
	}

	row, err := svc.Engine.Where("id=? and sale_out=0 and is_lock=0", id).Delete(product)
	if err != nil {
		log.Log.Errorf("db.Delete fail err:%v", err)
		return errdef.ERROR
	}
	if row == 0 {
		log.Log.Errorf("db.Delete  product delete row is zero")
		return errdef.INVALID_PARAMS
	}

	return errdef.SUCCESS
}

func (svc BlindBoxModule) SelfSaleOrderList(req *mblindbox.SaleSelfOrderListRequest) (int, *mblindbox.SaleSelfOrderListResponse) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 20
	}

	products := make([]models.NftBlindConsignmentSaleProduct, 0)
	db := svc.Engine.Where("owner_id=?", req.UserId)
	if req.SaleStat == 1 {
		db = db.Where("sale_out=0")
	} else if req.SaleStat == 2 {
		db = db.Where("sale_out=1")
	}
	err := db.Limit(req.Size, (req.Page-1)*req.Size).Desc("create_at").Find(&products)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}

	BlindList := make([]models.NftBlind, 0)
	BlindMap := make(map[string]models.NftBlind)
	BlindIds := make([]string, 0)
	for _, o := range products {
		BlindIds = append(BlindIds, o.BlindId)
	}
	err = svc.Engine.In("blind_id", BlindIds).Find(&BlindList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	for i, _ := range BlindList {
		o := BlindList[i]
		BlindMap[o.BlindId] = o
	}

	resultList := make([]mblindbox.SaleSelfOrderList, 0)
	for _, o := range products {
		info := mblindbox.SaleSelfOrderList{
			Id:         o.Id,
			BlindName:  BlindMap[o.BlindId].BlindName,
			BlindImage: BlindMap[o.BlindId].BlindImage,
			Stat:       1,
			CreateAt:   o.CreateAt,
			SalePrice:  o.SalePrice,
			CostPrice:  o.CostPrice,
			WalletIds:  o.WalletIds,
		}

		if o.IsLock == 1 {
			info.Stat = 2
		}

		if o.SaleOut == 1 {
			info.Stat = 3
			order, err := svc.order.GetOrderBySaleId(fmt.Sprint(o.Id), "1")
			if err != nil {
				log.Log.Errorf("box_trace: get order by sale if fail, id:%d, err:%s", o.Id, err)
			}

			if order != nil {
				info.SalePrice = order.PayAmount
			}

		}

		resultList = append(resultList, info)
	}

	return errdef.SUCCESS, &mblindbox.SaleSelfOrderListResponse{
		List: resultList,
	}
}

func (svc *BlindBoxModule) UserBlindBoxList(uid string, page, limit int) (int, []*mblindbox.UserBlindBoxV2Info, int64) {
	offset := (page - 1) * limit
	// 默认普通账号
	ownerType := consts.OWNER_TYPE_USER

	ok, err := jwt.Auth(svc.context)
	if !ok || err != nil {
		return errdef.UNAUTHORIZED, nil, 0
	}

	uid = jwt.GetUserInfo(svc.context, consts.USER_ID)

	user := svc.user.FindUserByUserid(uid)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil, 0
	}

	ownerType = user.AccountType
	total := svc.GetUserBlindBoxTotal(uid, ownerType)
	//clist, err := svc.collection.GetUserCollectionListByRds(uid, ownerType, offset, limit)
	//if clist != nil && err == nil {
	//	log.Log.Infof("load in rds cache")
	//	return errdef.SUCCESS, clist, total
	//}

	list, err := svc.blind.GetUserBlindBoxListV2(uid, time.Now().Unix(), ownerType, offset, limit)
	if err != nil {
		log.Log.Errorf("box_trace: get user collection info fail, uid:%s, err:%s", uid, err)
		return errdef.BLINDBOX_INFO_BY_USER_FAIL, nil, total
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mblindbox.UserBlindBoxV2Info{}, total
	}

	for _, item := range list {
		item.ShareUrl = fmt.Sprintf("%s%s", config.Global.CollectionShareUrl, item.BlindId)
		creator, err := svc.blind.GetCreatorInfo(fmt.Sprint(item.CreatorId))
		if err != nil {
			log.Log.Errorf("box_trace: get creator info fail, creatorId:%d, err:%s", item.CreatorId, err)
		}

		item.CreatorId = 0
		if creator != nil {
			item.Developer = creator.CreatorName
			item.Devurl = creator.CreatorAvatar
		}

		stockInfo, err := svc.blind.GetBlindBoxStockInfo(fmt.Sprint(item.BlindId))
		if err != nil {
			log.Log.Errorf("box_trace: get stock info fail, itemId:%d, err:%s", item.BlindId, err)
		}

		if stockInfo != nil {
			item.Quantity = stockInfo.TotalStock
		}
	}

	//svc.collection.SetUserCollectionListToRds(uid, ownerType, offset, limit, list)

	return errdef.SUCCESS, list, total

}

// 获取用户 盲盒总数
func (svc *BlindBoxModule) GetUserBlindBoxTotal(userId string, ownerType int) int64 {
	total, err := svc.blind.GetUserBlindBoxTotal(userId, ownerType)
	if err != nil {
		log.Log.Errorf("box_trace: get user box total fail, userId:%s, err:%s", userId, err)
		return 0
	}

	return total
}

// 用户/馆藏 盲盒信息
func (svc *BlindBoxModule) GetBlindBoxListByBlindId(itemId string, page, limit int) (int, []*mblindbox.UserBlindBoxV2Info, string) {
	offset := (page - 1) * limit
	ok, err := jwt.Auth(svc.context)
	if !ok || err != nil {
		return errdef.UNAUTHORIZED, nil, ""
	}

	uid := jwt.GetUserInfo(svc.context, consts.USER_ID)
	user := svc.user.FindUserByUserid(uid)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil, ""
	}

	ownerType := user.AccountType
	//total := svc.GetUserBlindBoxTotal(uid, ownerType)
	//clist, err := svc.collection.GetUserCollectionListByRds(uid, ownerType, offset, limit)
	//if clist != nil && err == nil {
	//	log.Log.Infof("load in rds cache")
	//	return errdef.SUCCESS, clist, total
	//}

	list, err := svc.blind.GetUserBlindBoxListByBlindId(uid, itemId, ownerType, offset, limit)
	if err != nil {
		log.Log.Errorf("box_trace: get user collection info fail, uid:%s, err:%s", uid, err)
		return errdef.BLINDBOX_INFO_BY_USER_FAIL, nil, ""
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*mblindbox.UserBlindBoxV2Info{}, ""
	}

	for _, item := range list {
		item.ShareUrl = fmt.Sprintf("%s%s", config.Global.CollectionShareUrl, item.BlindId)
		creator, err := svc.blind.GetCreatorInfo(fmt.Sprint(item.CreatorId))
		if err != nil {
			log.Log.Errorf("box_trace: get creator info fail, creatorId:%d, err:%s", item.CreatorId, err)
		}

		item.CreatorId = 0
		if creator != nil {
			item.Developer = creator.CreatorName
			item.Devurl = creator.CreatorAvatar
		}

		stockInfo, err := svc.blind.GetBlindBoxStockInfo(fmt.Sprint(item.BlindId))
		if err != nil {
			log.Log.Errorf("box_trace: get stock info fail, itemId:%d, err:%s", item.BlindId, err)
		}

		if stockInfo != nil {
			item.Quantity = stockInfo.TotalStock
		}

		record, err := svc.blind.GetUserConsignmentRecord(user.UserId, item.BlindId, item.OrderNum)
		if err != nil {
			log.Log.Errorf("box_trace: get user consignment fail, userId:%s, itemId:%s, orderNum:%s, err:%s", user.UserId, itemId, item.OrderNum)
		}

		if record != nil {
			item.HasConsigned = 1
		}
	}

	//svc.collection.SetUserCollectionListToRds(uid, ownerType, offset, limit, list)
	costPrice, err := svc.blind.GetCostPriceByUser(itemId, user.UserId)
	if err != nil {
		log.Log.Errorf("box_trace: get cost price by user fail, userId:%s, itemId:%s, err:%s", user.UserId, itemId, err)
	}

	return errdef.SUCCESS, list, fmt.Sprintf("%.2f", costPrice/100)

}

func (svc *BlindBoxModule) CanOpenBlindBox(openTm int) bool {
	now := int(time.Now().Unix())
	if now < openTm {
		return false
	}

	return true
}

// 用户盲盒详情
func (svc *BlindBoxModule) UserBlindBoxDetail(id, userId, viewType string) (int, *mblindbox.UserBlindBoxInfo) {
	info, err := svc.blind.GetCastingInfoById(id)
	if err != nil {
		log.Log.Errorf("box_trace: get casting info by id fail, err:%s", err)
		return errdef.BLINDBOX_DETAIL_BY_USER_FAIL, nil
	}

	if info == nil {
		return errdef.SUCCESS, nil
	}

	var uid string
	switch viewType {
	// 查看用户自己的盲盒详情
	case "0":
		uid = consts.SHANGBO_UID
		if info.OwnerId != consts.SHANGBO_UID {

			ok, err := jwt.Auth(svc.context)
			if !ok || err != nil {
				return errdef.UNAUTHORIZED, nil
			}

			uid = jwt.GetUserInfo(svc.context, consts.USER_ID)
		}
	// 查看其他用户盲盒详情
	case "1":
		if userId == "" || userId == blockchain.DEVELOP_USER_ID {
			log.Log.Errorf("box_trace: invalid userId, userId:%s", userId)
			return errdef.INVALID_PARAMS, nil
		}

		uid = userId
	default:
		log.Log.Errorf("box_trace: unsupported viewType:%d", viewType)
		return errdef.INVALID_PARAMS, nil
	}

	user := svc.user.FindUserByUserid(uid)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil
	}

	uCollection, err := svc.blind.GetUserBlindBoxDetailByRds(id, uid)
	if uCollection != nil && err == nil {
		uCollection.Consignment = &mblindbox.Consignment{}
		uCollection.Consignment = svc.GetConsignmentInfo(uid, info.BlindId, info.OrderNum, int(info.Price))
		log.Log.Infof("load in rds cache")
		uCollection.CanOpen = svc.CanOpenBlindBox(uCollection.OpenTime)
		return errdef.SUCCESS, uCollection
	}

	detail, err := svc.blind.GetUserBlindBoxDetail(id, uid)
	if err != nil {
		log.Log.Errorf("box_trace: get user blindbox detail fail, id:%s, uid:%s, err:%s", id, uid, err)
		return errdef.BLINDBOX_DETAIL_BY_USER_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("box_trace: detail is nil, id:%s, uid:%s", id, uid)
		return errdef.BLINDBOX_DETAIL_BY_USER_FAIL, nil
	}

	blindbox, err := svc.blind.GetBlindBoxByItemId(detail.BlindId)
	if err != nil {
		log.Log.Errorf("box_trace: get blindbox by itemId fail, itemId:%s, err:%s", detail.BlindId, err)
		return errdef.BLINDBOX_INFO_FAIL, nil
	}

	if blindbox == nil {
		return errdef.BLINDBOX_INFO_FAIL, nil
	}
	//查询开盒动画盒背景
	medias, err := svc.blind.GetBlindOpeningMediaUrl([]int{blindbox.OpeningMedia, blindbox.OpenBackground})
	if err != nil {
		log.Log.Errorf("box_trace: query blind box opening media fail, err:%v", err)
		return errdef.ERROR, nil
	}
	detail.CreateAt = blindbox.SaleTime
	detail.BlindName = blindbox.BlindName
	detail.Roty1 = blindbox.YMin
	detail.Roty2 = blindbox.YMax
	detail.Realitem = blindbox.HasEntity
	detail.MediaUrl = blindbox.MediaUrl
	detail.Prvimg = blindbox.BlindImage
	detail.PrvModel = blindbox.Display3d
	detail.Details = blindbox.BlindDetail
	detail.ShareUrl = fmt.Sprintf(config.Global.MuseumDetailUrl, id, uid)
	detail.ShareContent = blindbox.ShareContent
	detail.OpenTime = blindbox.OpenTime
	detail.CanOpen = svc.CanOpenBlindBox(blindbox.OpenTime)

	if medias != nil {
		detail.OpeningMedia = medias[blindbox.OpeningMedia]
		detail.OpeningBackground = medias[blindbox.OpenBackground]
	}
	//detail.ContractAddr = consts.CONTRACT_ADDR

	//if uid == consts.SHANGBO_UID {
	//	// 分享地址 跳h5馆藏详情
	//	detail.ShareUrl = fmt.Sprintf("%s%s", conf.Global.MuseumDetailUrl, id)
	//} else {
	//	// 分享地址 跳h5首页
	//	detail.ShareUrl = conf.Global.HomePageUrl
	//}

	if blindbox.Params3d != "" {
		if err := util.JsonFast.UnmarshalFromString(blindbox.Params3d, &detail.Params3d); err != nil {
			log.Log.Errorf("box_trace: unmarshal params3d fail, err:%s", err)
		}
	}

	switch blindbox.MediaType {
	case 0:
		// 纯3D
		detail.Type = "3D"
	case 1:
		// 3D + 图片
		detail.Type = "2D"
	case 2:
		// 3D + 视频
		detail.Type = "VIDEO"
	case 3:
		// 3D + 音频
		detail.Type = "AUDIO"
	}

	creator, err := svc.blind.GetCreatorInfo(fmt.Sprint(blindbox.CreatorId))
	if err != nil {
		log.Log.Errorf("box_trace: get creator info fail, creatorId:%d, err:%s", blindbox.CreatorId, err)
	}

	if creator != nil {
		detail.Developer = creator.CreatorName
		detail.Devurl = creator.CreatorAvatar
	}

	stockInfo, err := svc.blind.GetBlindBoxStockInfo(detail.BlindId)
	if err != nil {
		log.Log.Errorf("box_trace: get stock info fail, itemId:%d, err:%s", detail.BlindId, err)
	}

	if stockInfo != nil {
		log.Log.Errorf("box_trace: err:%s", err)
		detail.Quantity = stockInfo.TotalStock
	}

	condition := fmt.Sprintf("level_num=%d AND level_type=0", blindbox.LevelNum)
	level, err := svc.conf.GetNftLevel(condition)
	if err != nil {
		log.Log.Errorf("box_trace: get nft level fail, itemId:%s, err:%s", blindbox.BlindId, err)
	}

	if level != nil {
		detail.LevelInfo = &mblindbox.LevelInfo{
			LevelNum:  level.LevelNum,
			LevelName: level.LevelName,
			IconUrl:   level.IconUrl,
		}
	}

	detail.OwnerId = uid
	detail.Owner = user.NickName
	detail.Consignment = svc.GetConsignmentInfo(uid, info.BlindId, info.OrderNum, int(info.Price))
	svc.blind.SetUserBlindBoxDetailToRds(id, uid, detail)
	return errdef.SUCCESS, detail
}

// 获取用户盲盒寄售相关信息
func (svc *BlindBoxModule) GetConsignmentInfo(userId, blindId string, orderNum, price int) *mblindbox.Consignment {
	info := &mblindbox.Consignment{}

	saleConfig, err := svc.blind.GetNftBlindConsignmentSale(blindId)
	if saleConfig == nil || err != nil {
		info.HasConsigned = 0
		info.IsConsignmentSale = 0
		info.BuyingRate = price
		info.FeeRatio = 500
		info.LimitPrice = 0
		log.Log.Errorf("box_trace: get collection consignment by blindId fail, blindId:%s, err:%s", blindId, err)
		return info
	}

	// 是否开启售卖
	info.IsConsignmentSale = saleConfig.IsConsignmentSale
	info.LimitPrice = saleConfig.LimitPrice
	//now := time.Now().Unix()
	//if now >= saleConfig.ConsignmentSaleBegin && now < saleConfig.ConsignmentSaleEnd {
	//	info.IsConsignmentSale = 1
	//}

	info.BuyingRate = price
	info.HasConsigned = 0
	info.FeeRatio = 500
	record, err := svc.blind.GetUserConsignmentRecord(userId, blindId, orderNum)
	if err != nil {
		info.IsConsignmentSale = 0
		log.Log.Errorf("box_trace: get user consignment fail, userId:%s, blindId:%s, orderNum:%s, err:%s", userId, blindId, orderNum)
		return info
	}

	if record != nil {
		info.HasConsigned = 1
	}

	return info

}

func (svc *BlindBoxModule) GetBlindBoxSimpleInfoByBlindId(blindId string) (int, *mblindbox.BlindBoxSimple) {
	detail, err := svc.blind.GetBlindBoxByBlindId(blindId)
	if err != nil {
		log.Log.Errorf("box_trace: get blindbox by blindId fail, blindId:%s, err:%s", blindId, err)
		return errdef.BLINDBOX_DETAIL_FAIL, nil
	}

	if detail == nil {
		log.Log.Errorf("box_trace: detail is nil, blindId:%s", blindId)
		return errdef.BLINDBOX_NOT_EXISTS, nil
	}

	blindbox := &mblindbox.BlindBoxSimple{
		Name:         detail.BlindName,
		BlindId:      detail.BlindId,
		Details:      detail.BlindDetail,
		Roty1:        detail.YMin,
		Roty2:        detail.YMax,
		PrvModel:     detail.Display3d,
		MediaUrl:     detail.MediaUrl,
		Prvurl:       detail.BlindImage,
		DynamicImg:   detail.DynamicImg,
		SellingPoint: detail.SellingPoint,
		CreateAt:     detail.CreateAt,
		BlindBoxType: detail.BlindType,
		//ShareContent: detail.ShareContent,
		//ContractAddr: consts.CONTRACT_ADDR,
	}

	if detail.Params3d != "" {
		if err := util.JsonFast.UnmarshalFromString(detail.Params3d, &blindbox.Params3d); err != nil {
			log.Log.Errorf("box_trace: unmarshal params3d fail, err:%s", err)
		}
	}

	switch detail.MediaType {
	case 0:
		// 纯3D
		blindbox.Type = "3D"
	case 1:
		// 图片
		blindbox.Type = "2D"
	case 2:
		// 视频
		blindbox.Type = "VIDEO"
	case 3:
		// 音频
		blindbox.Type = "AUDIO"
	}

	creator, err := svc.blind.GetCreatorInfo(fmt.Sprint(detail.CreatorId))
	if err != nil {
		log.Log.Errorf("box_trace: get creator info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if creator != nil {
		blindbox.Developer = creator.CreatorName
	}

	tag, err := svc.blind.GetTagInfo(fmt.Sprint(detail.TagId))
	if err != nil {
		log.Log.Errorf("box_trace: get tag info fail, tagId:%d, err:%s", detail.TagId, err)
	}

	if tag != nil {
		blindbox.Tag = tag.TagName
	}

	stockInfo, err := svc.blind.GetBlindBoxStockInfo(detail.BlindId)
	if err != nil {
		log.Log.Errorf("box_trace: get stock info fail, blindId:%d, err:%s", detail.BlindId, err)
	}

	condition := fmt.Sprintf("level_num=%d AND level_type=0", detail.LevelNum)
	level, err := svc.conf.GetNftLevel(condition)
	if err != nil {
		log.Log.Errorf("box_trace: get nft level fail, blindId:%s, err:%s", detail.BlindId, err)
	}

	if level != nil {
		blindbox.LevelInfo = &mblindbox.LevelInfo{
			LevelNum:  level.LevelNum,
			LevelName: level.LevelName,
			IconUrl:   level.IconUrl,
		}
	}

	if stockInfo != nil {
		blindbox.Quantity = stockInfo.Stock
	}

	return errdef.SUCCESS, blindbox
}
