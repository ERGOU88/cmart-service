package corder

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/msale"
	"cmart-service/server/models/muser"
	"cmart-service/server/tools/yop"
	"cmart-service/server/util"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strings"
	"time"
)

type OrderLockModule struct {
	context *gin.Context
	Engine  *xorm.Session
	order   *morder.OrderModel
	user    *muser.UserModel
	//pay        *mpay.PayModel
	//sms        *sms.SmsModel
	collection *mcollection.CollectionModel
	//notify     *mnotify.NotifyModel
	//draw       *mdraw.DrawModel
	//promotion  *mpromotion.PromotionModel
	//proxy      *mproxy.ProxyModel
	//wallet     *mwallet.WalletModel
	sale *msale.SaleModel
	//Wallet     *mwallet.WalletModel
}

func NewOrderLockModule(c *gin.Context) OrderLockModule {
	socket := dao.AppEngine.NewSession()
	return OrderLockModule{
		context: c,
		order:   morder.NewOrderModel(socket),
		user:    muser.NewUserModel(socket),
		//pay:        mpay.NewPayModel(socket),
		//sms:        sms.NewSmsModel(),
		collection: mcollection.NewCollectionModel(socket),
		//notify:     mnotify.NewNotifyModel(socket),
		//draw:       mdraw.NewDrawModel(),
		//promotion:  mpromotion.NewPromotionModel(socket),
		//proxy:      mproxy.NewProxyModel(socket),
		//wallet:     mwallet.NewWalletModel(socket),
		sale: msale.NewSaleModel(socket),
		//Wallet:     mwallet.NewWalletModel(socket),
		Engine: socket,
	}
}
func (svc *OrderLockModule) SalePlaceOrder(param *morder.PlaceOrderReq) (int, *morder.OrderResp) {
	info, err := svc.order.GetOrderPreInfo(param.UserId)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("placeOrder_trace: get order pre info fail, userId:%s, itemId:%s, err:%s",
			param.UserId, param.ItemId, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if info != "" {
		infoArr := strings.Split(info, "_")
		if len(infoArr) == 2 {
			orderId := infoArr[0]
			orderResp := &morder.OrderResp{
				OrderId: orderId,
				UserId:  param.UserId,
			}

			orderResp.HasPreOrder = true
			return errdef.SUCCESS, orderResp
		}
	}

	//infoArr := strings.Split(info, "_")
	//if len(infoArr) == 2 {
	//	orderId := infoArr[0]
	//	tm, _ := strconv.Atoi(infoArr[1])
	//	// orderId不为空 且 未超时 表示已预购 订单还在付款时间内
	//	if orderId != "" && tm > int(time.Now().Unix()) {
	//		// 从redis获取订单信息
	//		orderCache, err := svc.order.GetOrderInfoByRds(orderId)
	//		// redis无 取数据库
	//		if orderCache == nil || err != nil {
	//			return svc.GetOrderInfo(orderId)
	//		}
	//
	//		orderCache.HasPreOrder = true
	//		return errdef.SUCCESS, orderCache
	//	}
	//}

	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("placeOrder_trace: user not found, userId:%s", param.UserId)
		return errdef.USER_NOT_EXISTS, nil
	}
	auth := new(models.UserRealAuth)
	svc.Engine.Where("user_id = ?", param.UserId).Get(auth)

	if user.HasRealAuth != 1 {
		log.Log.Errorf("placeOrder_trace: user not real auth, userId:%s", user.UserId)
		return errdef.ORDER_USER_NOT_REAL_AUTH, nil
	}
	saleConfig, err := svc.sale.GetNftCollectionConsignmentSale(param.ItemId)
	if saleConfig == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get collection by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.ItemId, err)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}

	//判断是否开启售卖
	if saleConfig.IsConsignmentSale == 0 {
		log.Log.Errorf("placeOrder_trace: saleConfig sale switch not open, userId:%s, sale_config_id:%s", param.UserId, saleConfig.Id)
		return errdef.SALE_COLLECTION_NOT_OPEN, nil
	}
	//判断是否开启售卖
	if !(time.Now().Unix() >= saleConfig.ConsignmentSaleBegin && saleConfig.ConsignmentSaleEnd >= time.Now().Unix()) {
		log.Log.Errorf("collection time range is not start sale_config_id:%d,ConsignmentSaleBegin:%d,ConsignmentSaleEnd:%d,now:%d", saleConfig.Id, saleConfig.ConsignmentSaleBegin, saleConfig.ConsignmentSaleEnd, time.Now().Unix())
		return errdef.SALE_COLLECTION_TIME_RANGE_NOT_START, nil
	}

	//dt := time.Now().Format(consts.FORMAT_DATE_HOUR)
	//times, err := svc.order.GetNotPayTimes(user.UserId, dt)
	//if err != nil && err != redis.ErrNil {
	//	log.Log.Errorf("placeOrder_trace: get not pay times fail, userId:%s, err:%s", user.UserId, err)
	//}

	//if times >= 3 {
	//	log.Log.Errorf("placeOrder_trace: not pay times 3, dt:%s, userId:%s", dt, user.UserId)
	//	return errdef.ORDER_NOT_PAY_THREE_TIMES, nil
	//}
	//
	//if times >= 5 {
	//	log.Log.Errorf("placeOrder_trace: not pay times 5, dt:%s, userId:%s", dt, user.UserId)
	//	return errdef.ORDER_NOT_PAY_THREE_TIMES, nil
	//}

	var saleProduct *models.NftCollectionConsignmentSaleProduct

	if param.SaleId != "" {
		saleProduct, err = svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(param.SaleId))
		if saleProduct == nil || err != nil {
			log.Log.Errorf("SalePlaceOrder_trace: get sale product fail, saleId:%s, err:%s", param.SaleId, err)
			return errdef.SALE_PRODUCT_NOT_EXISTS, nil
		}

		if saleProduct.OwnerId == param.UserId {
			log.Log.Debug("SalePlaceOrder_trace: not allow to buy owner product, owner: %s  userid: %s", saleProduct.OwnerId, param.UserId)
			return errdef.NOT_ALLOW_BUY_OWNER_PRODUCT, nil
		}
	}

	// 查询藏品寄售表，锁定藏品
	switch param.IsAutoLock {
	case 0:
		//通过售卖id 锁定
		saleProduct, err = svc.sale.GetNftCollectionConsignmentSaleProductByID(param.SaleId, user.UserId)
	case 1:
		//自动锁定商品
		saleProduct, err = svc.sale.AutoLockCollectionConsignmentSaleProduct(param.ItemId, user.UserId, 0)
	}

	if saleProduct == nil || err != nil {
		log.Log.Errorf("SalePlaceOrder_trace: collection not sold, userId:%s, itemId:%s,err:%v", param.UserId, param.ItemId, err)
		return errdef.SALE_COLLECTION_LOCK, nil
	}

	//不能购买自己寄售的藏品
	//log.Log.Debug("not allow to buy owner product, owner: %s  userid: %s", saleProduct.OwnerId, param.UserId)
	//if saleProduct.OwnerId == param.UserId {
	//	return errdef.NOT_ALLOW_BUY_OWNER_PRODUCT, nil
	//}

	orderNum := saleProduct.OrderNum
	collection, err := svc.collection.GetCollectionByItemId(param.ItemId)
	if collection == nil || err != nil {
		log.Log.Errorf("placeOrder_trace: get collection by itemId fail, userId:%s, itemId:%s, err:%s", param.UserId, param.ItemId, err)
		return errdef.COLLECTION_NOT_EXISTS, nil
	}
	resp := &morder.OrderResp{}
	resp.IsEnough = true

	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.OrderId = util.NewOrderId()
	resp.PayDuration = consts.PAYMENT_DURATION
	now := time.Now()
	tm := int(now.Unix())
	resp.CreateAt = tm
	resp.CreateTm = now.Format(consts.FORMAT_TM)
	resp.BackgroundImage = collection.BackgroundImage
	resp.Display3d = collection.Display3d
	resp.YMin = collection.YMin
	resp.YMax = collection.YMax
	resp.CurPrice = saleProduct.SalePrice
	resp.SaleTime = collection.SaleTime
	resp.CollectionDetail = collection.CollectionDetail
	resp.MarketPrice = collection.MarketPrice
	resp.MediaUrl = collection.MediaUrl
	resp.MediaType = collection.MediaType
	resp.IapProductId = collection.IapProductId
	resp.AfterService = collection.AfterService
	resp.CollectionCreateAt = collection.CreateAt
	resp.Keywords = collection.Keywords
	resp.CollectionSort = collection.CollectionSort
	resp.CollectionName = collection.CollectionName
	resp.CollectionImage = collection.CollectionImage
	resp.CreatorId = collection.CreatorId
	resp.UserId = param.UserId
	resp.ClientIp = param.ClientIp
	resp.ChannelId = param.Channel
	resp.ItemId = param.ItemId
	resp.Total = 1
	resp.Mobile = user.MobileNum
	resp.RegIp = user.RegIp
	resp.IdCard = auth.IdCard
	resp.RegisterAt = user.CreateAt
	resp.SeriesId = collection.SeriesId
	resp.TagId = collection.TagId
	resp.OrderNum = orderNum
	resp.Id = collection.Id
	resp.PayAmount = resp.CurPrice
	resp.ProductType = 1
	resp.Amount = fmt.Sprintf("%.2f", float64(resp.PayAmount)/100)
	resp.SaleId = saleProduct.Id
	resp.WalletIds = make([]int, 0)

	util.JsonFast.Unmarshal([]byte(saleProduct.WalletIds), &resp.WalletIds)
	if resp.PayAmount == 0 {
		resp.PayStatus = 2
	}

	creatorInfo, err := svc.collection.GetCreatorInfo(fmt.Sprint(collection.CreatorId))
	if creatorInfo != nil && err == nil {
		resp.CreatorName = creatorInfo.CreatorName
		resp.CreatorAvatar = creatorInfo.CreatorAvatar
	}

	tag, err := svc.collection.GetTagInfo(fmt.Sprint(collection.TagId))
	if tag != nil && err == nil {
		resp.TagName = tag.TagName
	}

	series, err := svc.collection.GetSeriesById(fmt.Sprint(collection.SeriesId))
	if series != nil && err == nil {
		resp.SeriesName = series.SeriesName
	}

	// 获取藏品铸造信息
	detail, err := svc.collection.GetCastingInfoByOrderNum(collection.ItemId, orderNum)
	if detail == nil || err != nil {
		log.Log.Errorf("collection_trace: get casting info by orderNum fail, itemId:%s, orderNum:%d, err:%s",
			collection.ItemId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}

	if detail.OwnerType == consts.OWNER_TYPE_DEV {
		log.Log.Errorf("collection_trace: invalid casting ownerType is 2 , itemId:%s, orderNum:%d, ownerId:%s", collection.ItemId, orderNum, err)
		return errdef.COLLECTION_PURCHASE_FAIL, nil
	}
	saleUser := svc.user.FindUserByUserid(detail.OwnerId)
	if saleUser == nil {
		log.Log.Errorf("placeOrder_trace: saleUSER not found, userId:%s", detail.OwnerId)
		return errdef.USER_NOT_EXISTS, nil
	}
	resp.CastingId = detail.Id
	resp.OrderNum = detail.OrderNum
	resp.ItemNo = detail.ItemNo
	resp.ItemHash = detail.ItemHash
	resp.SalerUserId = detail.OwnerId
	resp.SalerMobileNum = saleUser.MobileNum // 手机号
	resp.SalerAccountType = saleUser.AccountType
	resp.CreateAt = int(time.Now().Unix())
	log.Log.Infof("placeOrder_trace: 订单信息, resp:%+v", resp)
	if code := svc.OrderProcessV2(resp); code != errdef.SUCCESS {
		if code > 0 {
			// 将锁定的售卖订单放回去
			svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
		}

		return code, nil
	}

	//bts, _ := util.JsonFast.Marshal(resp)
	// 记录订单缓存信息
	//if err := svc.order.RecordOrderInfoByRds(resp.OrderId, string(bts)); err != nil {
	//	log.Log.Errorf("placeOrder_trace: record order info by rds fail, orderId:%s, userId:%s, info:%s, err:%s",
	//		resp.OrderId, resp.UserId, string(bts), err)
	//	// 将锁定的售卖订单放回去
	//	svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
	//	return errdef.COLLECTION_PURCHASE_FAIL, nil
	//}

	// 记录订单预购信息
	//if err := svc.order.RecordOrderPreInfo(resp.UserId, resp.OrderId, resp.PayDuration+int64(tm)); err != nil {
	//	log.Log.Errorf("placeOrder_trace: record order pre info fail, userId:%s, orderId:%s, err:%s", resp.UserId,
	//		resp.OrderId, err)
	//	// 将锁定的售卖订单放回去
	//	svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
	//	svc.order.DelOrderInfoByRds(resp.OrderId)
	//	return errdef.COLLECTION_PURCHASE_FAIL, nil
	//}

	// 记录需超时订单id
	//if _, err := svc.order.RecordOrderId(resp.OrderId); err != nil {
	//	// 将锁定的售卖订单放回去
	//	svc.sale.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(saleProduct.Id))
	//	svc.order.DelOrderPreInfo(resp.UserId)
	//	svc.order.DelOrderInfoByRds(resp.OrderId)
	//	return errdef.COLLECTION_PURCHASE_FAIL, nil
	//}

	return errdef.SUCCESS, resp
}

func (svc *OrderLockModule) OrderProcessV2(resp *morder.OrderResp) int {
	//stockInfo, err := svc.collection.GetCollectionStockInfo(resp.BlindId)
	//if err != nil {
	//	log.Log.Errorf("order_trace: get collection stock info fail, itemId:%s, err:%s", resp.BlindId, err)
	//}
	//
	//if stockInfo != nil {
	//	resp.Stock = stockInfo.Stock
	//}

	if _, err := svc.AddOrder(resp); err != nil {
		log.Log.Errorf("placeOrder_trace: add order fail, err:%s", err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	resp.GiftDurationLimit = config.Global.GiftDurationLimit
	affected, err := svc.AddOrderProduct(resp)
	if int(affected) != 1 || err != nil {
		log.Log.Errorf("placeOrder_trace: add order product fail, affected:%d, err:%s", affected, err)
		return errdef.COLLECTION_PURCHASE_FAIL
	}

	return errdef.SUCCESS
}
func (svc *OrderLockModule) AddOrder(resp *morder.OrderResp) (int64, error) {
	str, _ := util.JsonFast.MarshalToString(resp)

	order := &models.NftOrders{
		OrderId:           resp.OrderId,
		Extra:             str,
		UserId:            resp.UserId,
		PayAmount:         resp.PayAmount,
		OrderTypeName:     fmt.Sprintf("购买《%s》", resp.CollectionName),
		ChannelId:         resp.ChannelId,
		CreateAt:          resp.CreateAt,
		UpdateAt:          resp.CreateAt,
		Count:             1,
		PayStatus:         resp.PayStatus,
		ProductType:       resp.ProductType,
		ConsignmentSaleId: resp.SaleId,
		ItemId:            resp.ItemId,
		ItemNo:            resp.ItemNo,
		IsDiscountPrice:   resp.IsDiscountPrice,
	}

	if resp.ChannelId == consts.PLT_TYPE_IOS {
		order.ChannelId = consts.APPLE_ID
	}

	return svc.order.AddOrder(order)
}

// 添加订单藏品信息
func (svc *OrderLockModule) AddOrderProduct(resp *morder.OrderResp) (int64, error) {
	return svc.order.AddOrderCollection(resp)
}

func (svc *OrderLockModule) OrderCancel(param *morder.ChangeOrderReq) int {

	log.Log.Infof("order_trace: order cancel, param:%+v", param)
	order, err := svc.order.GetOrder(param.OrderId)
	if err != nil {
		log.Log.Errorf("order_trace: order not exists, orderId:%s", param.OrderId)
		return errdef.ORDER_NOT_EXISTS
	}

	switch order.PayChannelId {
	case consts.WALLET_YOP:
		cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
		res, err := cli.QueryOrder(param.OrderId)
		if nil != err {
			log.Log.Errorf("order_trace: get yop pay Request fail,orderId:%s, err:%v]", param.OrderId, err)
		}

		if res != nil {
			if res.Result.Code != "OPR00000" {
				log.Log.Errorf("order_trace: get yop pay params fail, orderId:%s, err:%s", param.OrderId, res.Result.Message)
			}

			if res.Result.Status == "SUCCESS" {
				return errdef.ORDER_ALREADY_SUCCESS
			}
		}
	case consts.WALLET_Lock:

	}

	if err := svc.Engine.Begin(); err != nil {
		return errdef.ERROR
	}

	user := svc.user.FindUserByUserid(param.UserId)
	if user == nil {
		log.Log.Errorf("order_trace: user not exists, userId:%s", param.UserId)
		svc.Engine.Rollback()
		return errdef.USER_NOT_EXISTS
	}

	//order, err := svc.order.GetOrder(param.OrderId)
	//if err != nil {
	//	log.Log.Errorf("order_trace: order not exists, orderId:%s", param.OrderId)
	//	svc.Engine.Rollback()
	//	return errdef.ORDER_NOT_EXISTS
	//}

	if order.UserId != user.UserId {
		log.Log.Errorf("order_trace: user not match, userId:%s, curUser:%s", order.UserId, user.UserId)
		svc.Engine.Rollback()
		return errdef.ORDER_CANCEL_FAIL
	}
	if order.PayStatus == consts.ORDER_TYPE_UNPAID {
		return errdef.SUCCESS
	}
	// 只有待支付状态订单可以取消
	if order.PayStatus != consts.ORDER_TYPE_WAIT {
		log.Log.Errorf("order_trace: order not allow cancel, orderId:%s, status:%d", order.OrderId, order.PayStatus)
		svc.Engine.Rollback()
		return errdef.ORDER_NOT_ALLOW_CANCEL
	}

	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)
	cols := "pay_status, close_time, update_at"
	order.PayStatus = consts.ORDER_TYPE_UNPAID
	now := int(time.Now().Unix())
	order.UpdateAt = now
	order.CloseTime = now
	// 更新订单状态
	if _, err := svc.order.UpdateOrderInfo(condition, cols, order); err != nil {
		log.Log.Errorf("shop_trace: update order info fail, orderId:%s, err:%v", order.OrderId, err)
		svc.Engine.Rollback()
		return errdef.ORDER_UPDATE_FAIL
	}

	if err := svc.CancelOrderProcess(order); err != nil {
		log.Log.Errorf("shop_trace: cancel order fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ORDER_CANCEL_FAIL
	}

	svc.Engine.Commit()
	log.Log.Infof("order_trace: order cancel success, orderId:%s", order.OrderId)

	if order.ProductType == 1 {
		if err := svc.order.ForbidPlaceOrder(order.UserId); err != nil {
			log.Log.Errorf("order_trace: forbid place order fail, userId:%s, err:%s", order.UserId, err)
		}
	}
	return errdef.SUCCESS
}
func (svc *OrderLockModule) CancelOrderProcess(order *models.NftOrders) error {
	// 删除预购信息
	if _, err := svc.order.DelOrderPreInfo(order.UserId); err != nil {
		return err
	}

	// 删除需要处理超时的订单
	if _, err := svc.order.RemoveOrderId(order.OrderId); err != nil {
		return err
	}

	// 删除缓存的订单信息
	if _, err := svc.order.DelOrderInfoByRds(order.OrderId); err != nil {
		return err
	}

	switch order.ProductType {
	case 0:
		//一级市场
		// 获取订单对应的藏品
		item, err := svc.order.GetOrderCollection(order.OrderId)
		if err != nil {
			log.Log.Errorf("order_trace: get order products by orderId fail, orderId:%s, err:%s", order.OrderId, err)
			return err
		}
		if item != nil {
			if _, err := svc.collection.SAddCastingOrderNum(item.ItemId, int64(item.OrderNum)); err != nil {
				log.Log.Errorf("order_trace: sadd casting orderNum fail, itemId:%s, orderNum:%d, err:%s",
					item.ItemId, item.OrderNum, err)
				return err
			}
		}

	case 1:
		//二级市场
		_, err := svc.Engine.Table(new(models.NftCollectionConsignmentSaleProduct)).Where("id=? and is_lock=1", order.ConsignmentSaleId).Update(map[string]interface{}{
			"is_lock": 0,
		})
		if err != nil {
			log.Log.Errorf("update sale product fail err:%v", err)
			return err
		}
	}
	return nil
}
