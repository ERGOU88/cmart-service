package csale

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mannouncement"
	"cmart-service/server/models/mblindbox"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/msale"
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
	"github.com/shopspring/decimal"
	"github.com/yop-platform/yop-go-sdk/yop/client"
	"github.com/yop-platform/yop-go-sdk/yop/constants"
	"github.com/yop-platform/yop-go-sdk/yop/request"
	"sort"
	"strconv"
	"strings"
	"time"
)

type SaleModule struct {
	Engine     *xorm.Session
	Redis      *dao.RedisDao
	wallet     *mwallet.WalletModel
	collection *mcollection.CollectionModel
	order      *morder.OrderModel
	sale       *msale.SaleModel
	user       *muser.UserModel
	blindbox   *mblindbox.BlindBoxModel
	coupon     *mcoupon.CouponModel
}

func New(c *gin.Context) SaleModule {
	socket := dao.AppEngine.NewSession()
	return SaleModule{
		wallet:     mwallet.NewWalletModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		order:      morder.NewOrderModel(socket),
		sale:       msale.NewSaleModel(socket),
		user:       muser.NewUserModel(socket),
		blindbox:   mblindbox.NewBlindBoxModel(socket),
		coupon:     mcoupon.NewCouponModel(socket),
		Engine:     socket,
	}
}

func NewSaleModule() *SaleModule {
	//socket := dao.AppEngine.NewSession()
	redisClient := dao.NewRedisDao()
	return &SaleModule{
		//Engine: socket,
		Redis: redisClient,
	}
}

func (svc *SaleModule) RunSaleCollectionListTask() {
	for {
		time.Sleep(time.Second)
		now := time.Now()
		// 第0、20 40 秒  抢锁生成列表
		switch now.Second() {
		case 0, 20, 40:
			// 抢锁
			uniq := now.Unix()
			key := fmt.Sprintf(rdskey.JOB_SALE_LIST_LOCK, uniq)
			setSuccess, err := svc.Redis.SETNX(key)
			if err != nil {
				log.Log.Errorf("SETNX fail err:%v", err)
				return
			}
			svc.Redis.EXPIRE64(key, uniq+60*2) //2分账到期
			if setSuccess {
				// 生成列表
				go svc.genCollectionList()
			}
		}
	}
	return
}

func (svc *SaleModule) RunDivideOrderTask() error {
	orders := make([]models.NftOrders, 0)
	//查询10分账没有分账成功的订单 ==>1002 易宝单
	err := svc.Engine.Where("pay_status=2 and divide_status != 4 and pay_time<? and pay_channel_id = 1002 and product_type=1 and pay_amount != platform_commission and is_bulk_purchase=0", time.Now().Unix()-5*60).Desc("id").Limit(50, 0).Find(&orders)
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: RunDivideOrderTask db.Find fail err:%v", err)
		return err
	}

	if len(orders) == 0 {
		return nil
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
			svc.SendDivide(order, 0, "")
			log.Log.Infof("divide_trace: divide order success, orderId:%s", order.OrderId)

		case 3:
			//分账处理中
			//todo 线上暂时没有这种状态，后面查询订单 ，返回成功，由处理中==>分账成功

		}
	}

	return nil
}

// 手续费分给商户
func (svc *SaleModule) RunDivideOrderForMerchantTask() error {
	orders := make([]models.NftOrders, 0)
	err := svc.Engine.Where("pay_status=2 and  pay_amount != platform_commission and divide_status=4 and pay_channel_id = 1002 and product_type=1 and is_bulk_purchase=0 and merchant_divide_status=0").Desc("id").Limit(50, 0).Find(&orders)
	if err != nil {
		log.Log.Errorf("merchant_trace: db.Find fail err:%v", err)
		return err
	}

	if len(orders) == 0 {
		return nil
	}

	for _, order := range orders {
		//由结算状态调整成分账
		if err := svc.SendSettleDivideOrder(order); err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: err:%s", err)
			continue
		} else {
			log.Log.Infof("merchant_trace: divide order success, orderId:%s", order.OrderId)
		}
	}

	return nil
}

func (svc *SaleModule) RunDivideBulkPurchaseOrderTask() error {
	orders := make([]models.NftOrders, 0)
	//查询10分账没有分账成功的订单 ==>1002 易宝单
	err := svc.Engine.Where("pay_status=2 and divide_status != 4 and pay_time<? and pay_channel_id = 1002 and product_type=1 and pay_amount != platform_commission and is_bulk_purchase=1", time.Now().Unix()-2*60).Limit(10, 0).Find(&orders)
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: RunDivideOrderTask db.Find fail err:%v", err)
		return err
	}

	if len(orders) == 0 {
		return nil
	}

	for _, order := range orders {
		products, err := svc.order.GetOrderProducts(order.OrderId)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: get order products fail, orderId:%s, err:%s", order.OrderId, err)
			continue
		}

		if len(products) == 0 {
			log.Log.Errorf("yopCSNotifyJob_trace: order products is nil, orderId:%s, err:%s", order.OrderId, err)
			continue
		}
		for _, item := range products {
			if err := svc.BulkPurchaseDivideOrder(item, order); err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: bulk divide order fail, item:%+v, orderId:%s", item, order.OrderId)
			}
		}

		condition := fmt.Sprintf("order_id='%s' and divide_status=4", order.OrderId)
		total, err := svc.order.GetOrderProductsByCondition(condition)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: get order product by condition fail, condition:%s, err:%s", condition, err)
		} else {
			if int(total) == len(products) {
				_, err := svc.Engine.Table(new(models.NftOrders)).Where("order_id=?", order.OrderId).
					Update(map[string]interface{}{
						"divide_status": consts.DIVIDE_SUCCESS,
						//"merchant_divide_status": 1,
					})
				if err != nil {
					log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
					return err
				}
			}
		}

	}

	return nil
}

func (svc *SaleModule) SendSettleDivideOrder(order models.NftOrders) error {
	//未开始发起分账
	if order.ProductType == 1 {
		// 生成分账订单号
		divideOrderId := utils.NewOrderId()
		divideDetail := new(yop.DivideParam)
		switch order.OrderType {
		case 0:
			switch order.IsBulkPurchase {
			case 0:
				// 查询touser 的钱包id
				saleProduct, err := svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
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

				ledgerNo := ""
				ledgerType := ""
				// 可分账的金额
				totalAmount := ""
				if order.DivideStatus != 4 {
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

					// 可分账的金额
					amount := order.PayAmount - order.PlatformCommission
					totalAmount = fmt.Sprintf("%.2f", float64(amount)/100)
					ledgerNo = binding.MasterAccount
					ledgerType = "MERCHANT2MEMBER"
				} else {
					// 给用户分账之后 手续费分给商户
					ledgerNo = config.Global.YopPay.Mid
					ledgerType = "MERCHANT2MERCHANT"

					// 支付渠道手续费 千6.5
					tmpfee := float64(order.PayAmount) * 0.0065
					fee := util.NewRoundWithPrecision(tmpfee/100, 2)
					// 支付渠道手续费 千6.5
					//fee := util.RoundWithPrecision(float64(order.PayAmount)/100*0.0065, 2)
					// 可分账金额 = 平台手续费 - 支付渠道手续费
					amount, _ := decimal.NewFromFloat(float64(order.PayAmount)/100*0.05 - fee).RoundFloor(2).Float64()
					//amount := float64(order.PayAmount)/100*0.05 - fee
					order.PlatformFee = int(util.NewRoundWithPrecision(amount*100, 2))
					totalAmount = fmt.Sprintf("%.2f", util.NewRoundWithPrecision(amount, 2))
					log.Log.Infof("yopCSNotifyJob_trace: orderId:%s, amount:%d, totalAmount:%s, payAmount:%d", order.OrderId, amount, totalAmount, order.PayAmount)
				}

				if ledgerNo == "" {
					log.Log.Errorf("yopCSNotifyJob_trace: ledgerNo is null")
					return errors.New("ledgerNo is nil")
				}

				if ledgerType == "" {
					log.Log.Errorf("yopCSNotifyJob_trace: ledgerType is null")
					return errors.New("ledgerType is nil")
				}

				if totalAmount == "" {
					log.Log.Errorf("yopCSNotifyJob_trace: total amount is empty")
					return errors.New("total amount is empty")
				}

				// 可分账的金额
				//totalAmount := order.PayAmount - order.PlatformCommission
				// 拼接分账参数
				//divideDetail := new(yop.DivideParam)
				divideDetail.AddDivideDetail(yop.DivideDetail{
					LedgerNo:   ledgerNo,
					LedgerType: ledgerType,
					//Amount:     fmt.Sprintf("%.2f", float64(totalAmount)/100),
					Amount: totalAmount,
				})
				divideDetailJson := divideDetail.Encode()
				order.DivideOrderId = divideOrderId
				if order.DivideStatus != 4 {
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
						svc.SendDivide(order, 0, "")
					} else {
						log.Log.Error("yopCSNotifyJob_trace: order.DivideStatus:%d rowEffectNum ==0,orderId:%s", order.DivideStatus, order.Id)
						return err
					}
				} else {
					log.Log.Infof("yopCSNotifyJob_trace: orderId:%s, divideDetail:%s", order.OrderId, divideDetailJson)
					svc.SendDivideByMerchant(order, divideDetailJson)
				}

			}

		case 1:
			// 查询touser 的钱包id
			saleProduct, err := svc.blindbox.GetBaseNftBlindConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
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

			ledgerNo := ""
			ledgerType := ""
			// 可分账的金额
			totalAmount := ""
			if order.DivideStatus != 4 {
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

				// 可分账的金额
				amount := order.PayAmount - order.PlatformCommission
				totalAmount = fmt.Sprintf("%.2f", float64(amount)/100)
				ledgerNo = binding.MasterAccount
				ledgerType = "MERCHANT2MEMBER"
			} else {
				// 给用户分账之后 手续费分给商户
				ledgerNo = config.Global.YopPay.Mid
				ledgerType = "MERCHANT2MERCHANT"
				tmpfee := float64(order.PayAmount) * 0.0065
				fee := util.NewRoundWithPrecision(tmpfee/100, 2)
				// 支付渠道手续费 千6.5
				//fee := util.RoundWithPrecision(float64(order.PayAmount)/100*0.0065, 2)
				// 可分账金额 = 平台手续费 - 支付渠道手续费
				amount, _ := decimal.NewFromFloat(float64(order.PayAmount)/100*0.05 - fee).RoundFloor(2).Float64()
				//amount := float64(order.PayAmount)/100*0.05 - fee
				order.PlatformFee = int(util.NewRoundWithPrecision(amount*100, 2))
				totalAmount = fmt.Sprintf("%.2f", util.NewRoundWithPrecision(amount, 2))
				log.Log.Infof("yopCSNotifyJob_trace: orderId:%s, amount:%d, totalAmount:%s, payAmount:%d", order.OrderId, amount, totalAmount, order.PayAmount)
			}

			if ledgerNo == "" {
				log.Log.Errorf("yopCSNotifyJob_trace: ledgerNo is null")
				return errors.New("ledgerNo is nil")
			}

			if ledgerType == "" {
				log.Log.Errorf("yopCSNotifyJob_trace: ledgerType is null")
				return errors.New("ledgerType is nil")
			}

			if totalAmount == "" {
				log.Log.Errorf("yopCSNotifyJob_trace: total amount is empty")
				return errors.New("total amount is empty")
			}

			//condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, saleProduct.OwnerId)
			//binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
			//if err != nil {
			//	log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", saleProduct.OwnerId, err)
			//	return err
			//}
			//log.Log.Infof("yopCSNotifyJob_trace: divide order13......................orderId:%s", order.OrderId)
			//if binding == nil {
			//	return errors.New("yopCSNotifyJob_trace:  user not bind wallet, userId:" + saleProduct.OwnerId)
			//}
			//
			//ledgerNo := binding.MasterAccount
			//// 可分账的金额
			//totalAmount := order.PayAmount - order.PlatformCommission
			// 拼接分账参数
			divideDetail := new(yop.DivideParam)
			divideDetail.AddDivideDetail(yop.DivideDetail{
				LedgerNo:   ledgerNo,
				LedgerType: ledgerType,
				//Amount:     fmt.Sprintf("%.2f", float64(totalAmount)/100),
				Amount: totalAmount,
			})
			divideDetailJson := divideDetail.Encode()
			order.DivideOrderId = divideOrderId

			if order.DivideStatus != 4 {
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
					svc.SendDivide(order, 0, "")
				} else {
					log.Log.Error("yopCSNotifyJob_trace: order.DivideStatus:%d rowEffectNum ==0,orderId:%s", order.DivideStatus, order.Id)
					return err
				}
			} else {
				log.Log.Infof("yopCSNotifyJob_trace: orderId:%s, divideDetail:%s", order.OrderId, divideDetailJson)
				svc.SendDivideByMerchant(order, divideDetailJson)

			}
		}

	}

	return nil
}

func (svc *SaleModule) OrderSettleSuccessProcess(order *models.NftOrders, settleTm int) int {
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

func (svc *SaleModule) BulkPurchaseDivideOrder(item *models.NftOrderProduct, order models.NftOrders) error {
	if item.DivideStatus == 3 || item.DivideStatus == 4 {
		return nil
	}

	if item.DivideOrderId != "" {
		return nil
	}
	// 查询touser 的钱包id
	saleProduct, err := svc.sale.GetBaseNftCollectionConsignmentSaleProductByID(fmt.Sprint(item.ConsignmentSaleId))
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: get sale product fail, err:%s,orderId:%s", err, item.OrderId)
		return err
	}

	if saleProduct == nil {
		log.Log.Errorf("saleProduct is nil  orderId:%s", item.OrderId)
		return fmt.Errorf("saleProduct is nil")
	}
	toUser := svc.user.FindUserByUserid(saleProduct.OwnerId)
	if toUser == nil {
		log.Log.Infof("yopCSNotifyJob_trace: divide order11 ......................orderId:%s", item.OrderId)
		log.Log.Errorf("yopCSNotifyJob_trace: user not found, sale_userId:%s", saleProduct.OwnerId)
		return err
	}

	divideOrderId := utils.NewOrderId()
	divideDetail := new(yop.DivideParam)

	//ledgerNo := binding.MasterAccount
	// 可分账的金额
	//totalAmount := item.CurPrice - item.PlatformCommission

	switch toUser.AccountType {
	case 0:
		condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, saleProduct.OwnerId)
		binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", saleProduct.OwnerId, err)
			return err
		}
		log.Log.Infof("yopCSNotifyJob_trace: divide order13......................orderId:%s", item.OrderId)
		if binding == nil {
			return errors.New("yopCSNotifyJob_trace:  user not bind wallet, userId:" + saleProduct.OwnerId)
		}

		// 可分账的金额
		amount := item.CurPrice - item.PlatformCommission
		totalAmount := fmt.Sprintf("%.2f", float64(amount)/100)
		ledgerType := "MERCHANT2MEMBER"
		ledgerNo := binding.MasterAccount
		if ledgerNo == "" {
			log.Log.Errorf("yopCSNotifyJob_trace: ledgerNo is null")
			return errors.New("ledgerNo is nil")
		}

		if ledgerType == "" {
			log.Log.Errorf("yopCSNotifyJob_trace: ledgerType is null")
			return errors.New("ledgerType is nil")
		}

		if totalAmount == "" {
			log.Log.Errorf("yopCSNotifyJob_trace: total amount is empty")
			return errors.New("total amount is empty")
		}

		// 拼接分账参数
		divideDetail.AddDivideDetail(yop.DivideDetail{
			LedgerNo:   ledgerNo,
			LedgerType: ledgerType,
			//Amount:     fmt.Sprintf("%.2f", float64(totalAmount)/100),
			Amount: totalAmount,
		})

		// 扣除千6.5支付渠道手续费 todo: 平台手续费单独分账 每笔单独计算会有误差
		//ledgerNo = config.Global.YopPay.Mid
		//ledgerType = "MERCHANT2MERCHANT"
		//
		//tmpfee := float64(item.CurPrice) * 0.0065
		//// 支付渠道手续费 千6.5
		//payfee := util.NewRoundWithPrecision(tmpfee/100, 2)
		//// 可分账金额 = 平台手续费 - 支付渠道手续费
		//fee, _ := decimal.NewFromFloat(float64(item.CurPrice)/100*0.05 - payfee).RoundFloor(2).Float64()
		////fee := float64(item.CurPrice)/100*0.05 - payfee
		////fee := float64(item.CurPrice) / 100 * 0.0435
		//totalAmount = fmt.Sprintf("%.2f", util.NewRoundWithPrecision(fee, 2))
		//divideDetail.AddDivideDetail(yop.DivideDetail{
		//	LedgerNo:   config.Global.YopPay.Mid,
		//	LedgerType: "MERCHANT2MERCHANT",
		//	Amount:     totalAmount,
		//})

	case 1:

		tmpfee := float64(item.CurPrice) * 0.0065
		// 支付渠道手续费 千6.5
		payfee := util.NewRoundWithPrecision(tmpfee/100, 2)
		// 可分账金额 = 订单商品金额 - 支付渠道手续费

		amount, _ := decimal.NewFromFloat(float64(item.CurPrice)/100 - payfee).RoundFloor(2).Float64()
		//amount := float64(item.CurPrice)/100 - payfee
		// 官方账户出的货 手续费及出货95%分给商户 扣除千6.5手续费
		//amount := float64(item.CurPrice) / 100 * 0.9935
		totalAmount := fmt.Sprintf("%.2f", util.NewRoundWithPrecision(amount, 2))
		divideDetail.AddDivideDetail(yop.DivideDetail{
			LedgerNo:   config.Global.YopPay.Mid,
			LedgerType: "MERCHANT2MERCHANT",
			Amount:     totalAmount,
		})

	}

	//if toUser.AccountType == 1 {
	//	return nil
	//}

	//condition := fmt.Sprintf("identifier='%s' AND user_id=%s", consts.YOP_WALLET, saleProduct.OwnerId)
	//binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
	//if err != nil {
	//	log.Log.Errorf("yopCSNotifyJob_trace: query user bind wallet fail, userId:%s, err:%+v", saleProduct.OwnerId, err)
	//	return err
	//}
	//log.Log.Infof("yopCSNotifyJob_trace: divide order13......................orderId:%s", item.OrderId)
	//if binding == nil {
	//	return errors.New("yopCSNotifyJob_trace:  user not bind wallet, userId:" + saleProduct.OwnerId)
	//}

	divideDetailJson := divideDetail.Encode()
	item.DivideOrderId = divideOrderId
	item.DivideDetail = divideDetailJson
	// 更新状态为分账发起状态
	rowEffectNum, err := svc.Engine.Table(new(models.NftOrderProduct)).Where("id=?", item.Id).
		Update(map[string]interface{}{
			"divide_status": consts.DIVIDE_INIT,
			"divide_detail": item.DivideDetail,
		})
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, item.OrderId)
		return err
	}
	if rowEffectNum == 1 {
		if err := svc.SendDivide(order, item.Id, item.DivideDetail); err != nil {
			return err
		}
	} else {
		log.Log.Error("yopCSNotifyJob_trace: order.DivideStatus:%d rowEffectNum ==0,orderId:%s", item.DivideStatus, item.OrderId)
		return err
	}

	return nil
}

// 手续费分给商户
func (svc *SaleModule) SendDivideByMerchant(order models.NftOrders, divideInfo string) error {
	divideDetail := new(yop.DivideParam)

	err := divideDetail.Decode(divideInfo)
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: divideDetail decode fail err:%v,data:%s,orderId:%s", err, order.DivideDetail, order.OrderId)
		return err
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
		return err
	}
	//yopResp.Result为请求结果
	res := &yop.DivideResp{}
	if err := json.Unmarshal(yopResp.Content, res); err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
		return err
	}
	log.Log.Infof("divide resp=%s", yopResp.Content)
	if res.Result.Code != "OPR00000" {
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
		return err
	}

	_, err = svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, 4).
		Update(map[string]interface{}{
			"divide_order_id":        order.DivideOrderId + "," + res.Result.UniqueDivideNo,
			"merchant_divide_status": 1,
			"platform_fee":           order.PlatformFee,
		})
	if err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
		return err
	}

	return nil
}

func (svc *SaleModule) SendDivide(order models.NftOrders, productId int64, divideInfo string) error {
	divideDetail := new(yop.DivideParam)
	if productId == 0 && order.IsBulkPurchase == 0 {
		err := divideDetail.Decode(order.DivideDetail)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: divideDetail decode fail err:%v,data:%s,orderId:%s", err, order.DivideDetail, order.OrderId)
			return err
		}
	}

	if order.IsBulkPurchase == 1 {
		err := divideDetail.Decode(divideInfo)
		if err != nil {
			log.Log.Errorf("yopCSNotifyJob_trace: divideDetail decode fail err:%v,data:%s,orderId:%s", err, order.DivideDetail, order.OrderId)
			return err
		}
	}

	for index, _ := range divideDetail.List {
		if divideDetail.List[index].LedgerNo == "" && order.IsBulkPurchase == 0 {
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
		return err
	}
	//yopResp.Result为请求结果
	res := &yop.DivideResp{}
	if err := json.Unmarshal(yopResp.Content, res); err != nil {
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
		return err
	}
	log.Log.Infof("divide resp=%s", yopResp.Content)
	if res.Result.Code != "OPR00000" {
		log.Log.Errorf("yopCSNotifyJob_trace: get yop divide order Request fail, orderId:%s, err:%s,content:%s", order.OrderId, res.Result.Message, string(yopResp.Content))
		return err
	}
	//更新分账状态  处理中通过后台补单处理，处理成功更新状态为分账成功
	switch res.Result.Status {
	case "SUCCESS":
		//分账成功
		switch order.IsBulkPurchase {
		case 0:
			_, err := svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_SUCCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return err
			}
		case 1:
			_, err := svc.Engine.Table(new(models.NftOrderProduct)).Where("id=?", productId).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_SUCCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: db.Update product fail err:%v, sale_userId:%s", err, order.OrderId)
				return err
			}
		}
	case "PROCESSING":
		//分账处理中
		/*_, err = svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
			Update(map[string]interface{}{
				"divide_status":   consts.DIVIDE_PROCESS,
				"divide_order_id": res.Result.UniqueDivideNo,
			})
		if err != nil {
			log.Log.Errorf("yopCSNotify_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
			return err
		}*/

		//分账成功
		switch order.IsBulkPurchase {
		case 0:
			//分账处理中
			_, err = svc.Engine.Table(new(models.NftOrders)).Where("order_id=? and divide_status=?", order.OrderId, consts.DIVIDE_INIT).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_PROCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return err
			}

		case 1:
			//分账处理中
			_, err = svc.Engine.Table(new(models.NftOrderProduct)).Where("id=?", productId).
				Update(map[string]interface{}{
					"divide_status":   consts.DIVIDE_PROCESS,
					"divide_order_id": res.Result.UniqueDivideNo,
				})
			if err != nil {
				log.Log.Errorf("yopCSNotifyJob_trace: db.Update fail err:%v, sale_userId:%s", err, order.OrderId)
				return err
			}
		}
	default:

	}

	return nil
}

func (svc *SaleModule) genCollectionList() {
	saleConfigs := make([]models.NftCollectionConsignmentSale, 0)
	err := dao.AppEngine.Find(&saleConfigs)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return
	}

	if len(saleConfigs) == 0 {
		return
	}

	// start----统计寄售config 、寄售表、藏品表 ==>流通量、限量、是否已退市、icon、限价、系列id 等等信息
	itemIds := make([]string, 0)
	saleConfigMap := make(map[string]models.NftCollectionConsignmentSale)
	for i, _ := range saleConfigs {
		o := saleConfigs[i]
		saleConfigMap[o.ItemId] = o
		if o.IsConsignmentSale == 0 {
			continue
		}
		//判断是否开启售卖
		if !(time.Now().Unix() >= o.ConsignmentSaleBegin && o.ConsignmentSaleEnd >= time.Now().Unix()) {
			log.Log.Errorf("collection time range is not start sale_config_id:%d,ConsignmentSaleBegin:%d,ConsignmentSaleEnd:%d,now:%d", o.Id, o.ConsignmentSaleBegin, o.ConsignmentSaleEnd, time.Now().Unix())
			continue
		}
		itemIds = append(itemIds, o.ItemId)
	}
	type SaleModel struct {
		ItemId    string `json:"itemId"`
		SaleCount int64  `json:"saleCount"`
		MinPrice  int64  `json:"minPrice"`
	}

	type castingModel struct {
		ItemId   string `json:"itemId"`
		ActCount int64  `json:"actCount"`
	}
	productList := make([]SaleModel, 0)
	err = dao.AppEngine.Table(new(models.NftCollectionConsignmentSaleProduct)).In("item_id", itemIds).
		Where("sale_out=0").
		Select("item_id, count(1) as sale_count, min(sale_price) as min_price").
		GroupBy("item_id").Find(&productList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return
	}
	castings := make([]castingModel, 0)
	dao.AppEngine.Table(new(models.NftCollectionCasting)).In("item_id", itemIds).Where("is_delete=0").
		Select("item_id, count(1) as act_count").
		GroupBy("item_id").Find(&castings)

	castingReportMap := make(map[string]castingModel)
	if len(castings) > 0 {
		for i, _ := range castings {
			o := castings[i]
			castingReportMap[o.ItemId] = o
		}
	}

	productMap := make(map[string]SaleModel)
	if len(productList) > 0 {
		for i, _ := range productList {
			o := productList[i]
			productMap[o.ItemId] = o
		}
	}

	collectionList := make([]models.NftCollection, 0)
	err = dao.AppEngine.In("item_id", itemIds).Find(&collectionList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return
	}

	res := make([]msale.SaleProduct, 0)
	for _, collection := range collectionList {
		info := msale.SaleProduct{
			ItemId:          collection.ItemId,
			SeriesId:        collection.SeriesId,
			CollectionName:  collection.CollectionName,
			CollectionImage: collection.CollectionImage,
			CollectionType:  collection.CollectionType,
		}

		// 默认退市
		info.Stat = 2
		_, ok := productMap[collection.ItemId]
		if ok {
			info.SaleCount = productMap[collection.ItemId].SaleCount
			info.SalePrice = productMap[collection.ItemId].MinPrice // 最低售价
		}

		_, has := saleConfigMap[collection.ItemId]
		if has {
			info.LimitPrice = int64(saleConfigMap[collection.ItemId].LimitPrice)
			info.LimitLowestPrice = int64(saleConfigMap[collection.ItemId].LimitLowestPrice)
			info.SaleTime = saleConfigMap[collection.ItemId].ConsignmentSaleBegin
		}

		_, b := castingReportMap[collection.ItemId]
		if has && b {
			info.ActCount = castingReportMap[collection.ItemId].ActCount + int64(saleConfigMap[collection.ItemId].TurnWeight)
		}

		// 盲盒藏品 todo : test
		if collection.CollectionType == 3 {
			cast := castingModel{}
			ok, err := dao.AppEngine.Table(new(models.NftCollectionCasting)).Where("is_delete=0 AND item_id=? AND owner_type != 2", collection.ItemId).
				Select("count(1) as act_count").Get(&cast)
			if !ok || err != nil {
				log.Log.Errorf("collection_trace: get blindbox collection cast fail, itemId:%s, err:%s", collection.ItemId, err)
			}

			if ok && err == nil {
				info.ActCount = cast.ActCount + int64(saleConfigMap[collection.ItemId].TurnWeight)
				obj := castingReportMap[collection.ItemId]
				obj.ActCount = info.ActCount
				castingReportMap[collection.ItemId] = obj
			}
		}

		if ok && has {
			//二级市场寄售数量>0  且寄售配置表有配置 则为已上市
			if productMap[collection.ItemId].SaleCount > 0 && saleConfigMap[collection.ItemId].Id > 0 {
				info.Stat = 1
			}
		}

		stockInfo := &models.NftCollectionStock{}
		ok, err := dao.AppEngine.Where("item_id=?", collection.ItemId).Get(stockInfo)
		if !ok || err != nil {
			log.Log.Errorf("collection_trace: get stock info fail, itemId:%d, err:%s", collection.ItemId, err)
		}

		if stockInfo != nil {
			log.Log.Errorf("collection_trace: err:%s", err)
			info.Quantity = stockInfo.TotalStock
		}
		//查询分区数据
		var partitions []int
		err = dao.AppEngine.Table(new(models.NftConsignmentSalePartition)).Where("item_id = ?", collection.ItemId).Cols("partition_id").Find(&partitions)
		if err != nil {
			log.Log.Errorf("collection_trace: get partitions  fail, itemId:%d, err:%s", collection.ItemId, err)
		}
		info.Partitions = partitions
		res = append(res, info)
	}
	// end----统计寄售config 、寄售表、藏品表 ==>流通量、限量、是否已退市、icon、限价、系列id 等等信息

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
	slot, err := svc.Redis.INCR(rdskey.SALE_LIST_SLOT)
	if err != nil {
		log.Log.Errorf("redis.incr fail err:%v", err)
		return
	}
	// store redis
	log.Log.Infof("gen slot:%d", slot)
	err = svc.Redis.SETEX(fmt.Sprintf(rdskey.SALE_LIST_SLOT_DATA, slot), 60*60, string(data))
	if err != nil {
		log.Log.Errorf("redis.SETEX fail err:%v,slot:%d", err, slot)
	}
	return
}

// 获取用户批量购买券信息
func (svc *SaleModule) GetBulkPurchaseCoupon(userId string) map[string]interface{} {
	mp := make(map[string]interface{}, 0)
	b, err := svc.coupon.HasPermanentUseBulkCoupon(4, userId)
	if err != nil {
		log.Log.Errorf("sale_trace: get user permanent use bulk coupon fail, userId:%s, err:%s", userId, err)
	}

	mp["has_permanent_use"] = b
	if !b {
		total, err := svc.coupon.GetTotalCoupon(userId, "0", 4)
		if err != nil {
			log.Log.Errorf("sale_trace: get total coupon fail, userId:%s, err:%s", userId, err)
		}

		mp["total"] = total
	}

	return mp
}

func (svc SaleModule) SaleList(req *msale.SaleListReq) (int, *msale.SaleListResponse) {
	empty := &msale.SaleListResponse{List: []msale.SaleProduct{}}
	// 从redis 中获取最新的slot 缓存到内存中
	// 如果为空往前在获取两个slot
	// 从slot 中过滤数据，并记录游标
	// 聚合获取主播、用户状态信息
	// 返回
	if req.Size == 0 {
		req.Size = 20
	}

	cursor := new(msale.Cursor)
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
		inc, err := svc.Redis.Get(rdskey.SALE_LIST_SLOT)
		if err != nil && err != redis.ErrNil {
			log.Log.Error("redis.Get fail err:%v", err)
			return errdef.SALE_NOT_HAS_DATA, empty
		}
		cursor.Slot, _ = strconv.Atoi(inc)
	}
	slot := cursor.Slot
	data, err := svc.Redis.Get(fmt.Sprintf(rdskey.SALE_LIST_SLOT_DATA, slot))
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("GetSlotData fail err:%v", err)
		return errdef.ERROR, empty
	}
	if err == redis.ErrNil {
		slot--
		data, err = svc.Redis.Get(fmt.Sprintf(rdskey.SALE_LIST_SLOT_DATA, slot))
		if err != nil && err != redis.ErrNil {
			log.Log.Errorf("GetSlotData fail err:%v", err)
			return errdef.ERROR, empty
		}
		if err == redis.ErrNil {
			slot--
			data, err = svc.Redis.Get(fmt.Sprintf(rdskey.SALE_LIST_SLOT_DATA, slot))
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
	result := make([]msale.SaleProduct, 0)
	datas := make([]msale.SaleProduct, 0)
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
		res := make([]msale.SaleProduct, 0)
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
			//按分区id查找
			if req.Partition != 0 {
				isFind := false
				for _, partition := range data.Partitions {
					if req.Partition == partition {
						isFind = true
					}
				}
				if !isFind {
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
	return errdef.SUCCESS, &msale.SaleListResponse{
		List:   result,
		Cursor: cursorBase64,
	}
}

func (svc SaleModule) SaleDetailInfo(req *msale.SaleDetailInfoReq, userId string, collectionType int) (int, *msale.SaleDetailInfoResponse) {
	product := new(models.NftCollectionConsignmentSaleProduct)
	exist, err := svc.Engine.Where("item_id=? and sale_out =0 ", req.ItemId).OrderBy("sale_price asc").Limit(1).Get(product)
	if err != nil {
		log.Log.Errorf("db.First fail err:%v", err)
		return errdef.ERROR, nil
	}
	if !exist {

	}

	saleConfig := new(models.NftCollectionConsignmentSale)
	exist, err = svc.Engine.Where("item_id=? ", req.ItemId).Get(saleConfig)
	if err != nil {
		log.Log.Errorf("db.First fail err:%v", err)
		return errdef.ERROR, nil
	}
	if !exist {
		log.Log.Errorf("resort not found fail item_id:%s", req.ItemId)
		return errdef.INVALID_PARAMS, nil
	}

	saleCount, err := svc.Engine.Where("item_id=? and sale_out=0", req.ItemId).Count(new(models.NftCollectionConsignmentSaleProduct))
	if err != nil {
		log.Log.Errorf("db.count fail err:%v", err)
		return errdef.ERROR, nil
	}

	actCount, err := svc.Engine.Where("item_id=? and is_delete=0", req.ItemId).Count(new(models.NftCollectionCasting))
	if err != nil {
		log.Log.Errorf("db.count fail err:%v", err)
		return errdef.ERROR, nil
	}

	// 盲盒藏品
	if collectionType == 3 {
		type castingModel struct {
			ItemId   string `json:"itemId"`
			ActCount int64  `json:"actCount"`
		}

		cast := castingModel{}
		ok, err := dao.AppEngine.Table(new(models.NftCollectionCasting)).Where("is_delete=0 AND item_id=? AND owner_type != 2", req.ItemId).
			Select("count(1) as act_count").Get(&cast)
		if !ok || err != nil {
			log.Log.Errorf("collection_trace: get blindbox collection cast fail, itemId:%s, err:%s", req.ItemId, err)
		}

		if ok && err == nil {
			actCount = cast.ActCount
		}
	}
	//collection:=new(models.NftCollection)
	//exist,err = svc.Engine.Where("item_id=?",req.BlindId).Get(collection)
	//if err != nil {
	//	log.Log.Errorf("db.First fail err:%v",err)
	//	return errdef.ERROR,nil
	//}
	//if !exist{
	//	log.Log.Errorf("record not found fail item_id:%s",req.BlindId)
	//	return errdef.INVALID_PARAMS,nil
	//}
	announcementList := make([]models.NftAnnouncement, 0)
	err = svc.Engine.Where("item_id=? and typ !=3", req.ItemId).OrderBy("id desc").Limit(100).Find(&announcementList)
	if err != nil {
		log.Log.Errorf("db.count fail err:%v", err)
		return errdef.ERROR, nil
	}

	itemIds := make([]string, 0)
	for i, _ := range announcementList {
		o := announcementList[i]
		itemIds = append(itemIds, o.ItemId)
	}
	collectionMap := make(map[string]models.NftCollection)
	if len(itemIds) > 0 {
		collections := make([]models.NftCollection, 0)
		err = svc.Engine.In("item_id", itemIds).Find(&collections)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
			return errdef.ERROR, nil
		}
		for i, _ := range collections {
			o := collections[i]
			collectionMap[o.ItemId] = o
		}
	}
	resultLimitPriceAnnouncement := make([]mannouncement.AnnouncementList, 0)
	for i, _ := range announcementList {
		o := announcementList[i]
		resultLimitPriceAnnouncement = append(resultLimitPriceAnnouncement, mannouncement.AnnouncementList{
			Id:             o.Id,
			IsTop:          o.IsTop,
			CollectionName: collectionMap[o.ItemId].CollectionName,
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
	return errdef.SUCCESS, &msale.SaleDetailInfoResponse{
		MinPrice:                   int64(product.SalePrice),
		SaleCount:                  saleCount,
		ActCount:                   actCount + int64(saleConfig.TurnWeight),
		LimitPrice:                 int64(saleConfig.LimitPrice),
		LimitPriceAnnouncementList: resultLimitPriceAnnouncement,
		Stat:                       stat,
	}
}

func (svc SaleModule) SaleDetailList(req *msale.SaleDetailListReq) (int, *msale.SaleDetailListResponse) {
	collection := new(models.NftCollection)
	exist, err := svc.Engine.Where("item_id=?", req.ItemId).Get(collection)
	if err != nil {
		log.Log.Errorf("db.First fail err:%v", err)
		return errdef.ERROR, nil
	}
	if !exist {
		log.Log.Errorf("record not found fail item_id:%s", req.ItemId)
		return errdef.INVALID_PARAMS, nil
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size == 0 {
		req.Size = 50
	}
	productList := make([]models.NftCollectionConsignmentSaleProduct, 0)
	db := svc.Engine.Where("item_id=? AND sale_out=0", req.ItemId)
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
	total, err := db1.Count(new(models.NftCollectionConsignmentSaleProduct))
	if err != nil {
		log.Log.Errorf("db.Count dail err:%v", err)
		return errdef.ERROR, nil
	}

	sales := make([]msale.SaleDetail, 0)
	for _, o := range productList {
		log.Log.Infof("sale_trace: product:%+v", o)
		walletIds := make([]int, 0)
		json.Unmarshal([]byte(o.WalletIds), &walletIds)

		walletName := ""
		if len(walletIds) > 0 {
			wallets, err := svc.wallet.GetWalletByIds(walletIds)
			if err != nil {
				log.Log.Errorf("sale_trace: get wallet by id fail, id:%v, err:%s", walletIds, err)
			}

			walletName = strings.Join(wallets, ",")
		}
		sales = append(sales, msale.SaleDetail{
			SaleId:         o.Id,
			OrderNum:       o.OrderNum,
			CollectionName: collection.CollectionName,
			IsLock:         o.IsLock,
			SalePrice:      int64(o.SalePrice),
			Wallet:         walletIds, //todo
			WalletName:     walletName,
		})
	}
	return errdef.SUCCESS, &msale.SaleDetailListResponse{
		List:  sales,
		Total: total,
	}
}

// 设置发布锁
func (svc SaleModule) SetPubLock(userId, castingId string) (bool, error) {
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
func (svc SaleModule) SetPubLockExpire(userId, castingId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.PUB_LOCK, userId, castingId), 5)
}

// 执行成功 删除锁
func (svc SaleModule) DelPubLock(userId, castingId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.PUB_LOCK, userId, castingId))
}

func (svc SaleModule) UserSalePub(req *msale.UserSalePubReq) (int, interface{}) {
	b, err := svc.SetPubLock(req.UserId, req.Oid)
	if !b || err != nil {
		log.Log.Errorf("sale_trace: set pub lock fail, userId:%s, castingId:%d, b:%v, err:%s", req.UserId, req.Oid, b, err)
		return errdef.COLLECTION_TRANS_REPEAT_OP, nil
	}

	if _, err := svc.SetPubLockExpire(req.UserId, req.Oid); err != nil {
		log.Log.Errorf("sale_trace: set pub lock expire fail, userId:%s, castingId:%d, b:%v, err:%s", req.UserId, req.Oid, b, err)
	}

	defer func() {
		if _, err = svc.DelPubLock(req.UserId, req.Oid); err != nil {
			log.Log.Errorf("sale_trace: del pub lock fail,userId:%s, castingId:%d, err:%s", req.UserId, req.Oid, err)
		}
	}()

	saleConfig := new(models.NftCollectionConsignmentSale)
	exist, err := svc.Engine.Where("item_id=?", req.ItemId).Get(saleConfig)
	if err != nil {
		log.Log.Errorf("sale_trace: req:%+v, db.First fail err:%v", req, err)
		return errdef.ERROR, nil
	}
	if !exist {
		log.Log.Errorf("sale_trace: record not found fail item_id:%s, req:%+v,", req.ItemId, req)
		return errdef.INVALID_PARAMS, nil
	}

	//金额不能有小数
	if req.SalePrice%100 != 0 || req.SalePrice <= 0 {
		return errdef.INVALID_SALE_PRICE, nil
	}

	if req.SalePrice < 100 {
		return errdef.SALE_INVALID_PRICE, nil
	}

	if saleConfig.IsLimitPrice == 1 {
		if int(req.SalePrice) > saleConfig.LimitPrice {
			return errdef.SALE_COLLECTION_Limit_PRICE, nil
		}
		if int(req.SalePrice) < saleConfig.LimitLowestPrice {
			return errdef.SALE_COLLECTION_Limit_LOWEST_PRICE, nil
		}
	}

	/*	if req.SalePrice < 800 {
		return errdef.INVALID_SALE_PRICE_5, nil
	}*/
	casting := new(models.NftCollectionCasting)
	exist, err = svc.Engine.Where("id=? and owner_id=? and is_delete=0", req.Oid, req.UserId).Get(casting)
	if err != nil {
		log.Log.Errorf("sale_trace: db.Find dail err:%v, req:%+v", err, req)
		return errdef.ERROR, nil
	}

	if !exist {
		log.Log.Errorf("sale_trace: record not found fail item_id:%s, req:%+v", req.ItemId, req)
		return errdef.INVALID_PARAMS, nil
	}
	//检查交易密码
	passSha, err := utils.Sha256(req.DealPass)
	if err != nil {
		log.Log.Errorf("sale_trace: hash deal pass, req:%+v, err:%v", req, err)
		return errdef.ERROR, nil
	}
	userInfo := new(models.User)
	has, err := svc.Engine.Where("user_id=?", req.UserId).Select("deal_pass").Get(userInfo)
	if !has || err != nil {
		log.Log.Errorf("sale_trace: req:%+v, db.Find dail err:%v", req, err)
		return errdef.ERROR, nil
	}

	if userInfo.DealPass == "" {
		return errdef.USER_DEAL_PASS_NOT_SET, nil
	}
	if userInfo.DealPass != passSha {
		return errdef.USER_DEAL_PASS_AUTH_FAIL, nil
	}
	if !(time.Now().Unix() >= saleConfig.ConsignmentSaleBegin && saleConfig.ConsignmentSaleEnd >= time.Now().Unix()) {
		log.Log.Errorf("sale_trace: collection time range is not start sale_config_id:%d,ConsignmentSaleBegin:%d,ConsignmentSaleEnd:%d,now:%d, req:%+v", saleConfig.Id, saleConfig.ConsignmentSaleBegin, saleConfig.ConsignmentSaleEnd, time.Now().Unix(), req)
		return errdef.SALE_COLLECTION_TIME_RANGE_NOT_START, nil
	}

	if saleConfig.IsConsignmentSale == 0 {
		log.Log.Errorf("sale_trace: collection not sale, req:%+v, saleConfig:%+v", req, saleConfig)
		return errdef.SALE_COLLECTION_NOT_OPEN, nil
	}

	//校验绑定德钱包是否开通
	wallets := make([]models.WalletDetail, 0)
	err = svc.Engine.In("id", req.WalletIds).Find(&wallets)
	if err != nil {
		log.Log.Errorf("sale_trace: req:%+v, db get wallet fail err:%v", req, err)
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
		log.Log.Errorf("sale_trace: req:%+v, db get UserBindWallet fail err:%v", req, err)
		return errdef.ERROR, nil
	}
	walletPass := true

	if len(binds) == 0 {
		log.Log.Errorf("sale_trace: req:%+v, user not bind wallet, err:%v", req, err)
		return errdef.SALE_PUB_WALLECT_NOT_OPEN, nil
	}

	for _, o := range binds {
		if o.Status != 1 {
			walletPass = false
			break
		}
	}
	if !walletPass {
		log.Log.Errorf("sale_trace: req:%+v, db get UserBindWallet fail err:%v", req, err)
		return errdef.SALE_PUB_WALLECT_NOT_OPEN, nil
	}

	record, err := svc.sale.GetUserConsignmentRecord(req.UserId, req.ItemId, casting.OrderNum)
	if err != nil {
		log.Log.Errorf("sale_trace: get user consignment record fail, userId:%s, itemId:%s, orderNum:%d, err:%s", req.UserId, req.ItemId, casting.OrderNum, err)
		return errdef.ERROR, nil
	}

	if record != nil {
		log.Log.Errorf("sale_trace: collection has consigned, userId:%s, itemId:%s, orderNum:%d", req.UserId, req.ItemId, casting.OrderNum)
		return errdef.SALE_HAS_CONSIGNMENT, nil
	}

	//if record.IsLock == 1 {
	//	return errdef.SALE_HAS_LOCK, nil
	//}

	product := new(models.NftCollectionConsignmentSaleProduct)

	walletIdsBytes, _ := json.Marshal(req.WalletIds)
	product.ItemId = casting.ItemId
	product.ItemNo = casting.ItemNo
	product.ItemHash = casting.ItemHash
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
		log.Log.Errorf("sale_trace: reql:%+v, db.Insert fail err:%v", req, err)
		return errdef.ERROR, nil
	}

	return errdef.SUCCESS, nil
}

func (svc SaleModule) UserSaleUnPub(userId string, id int64) int {

	product := new(models.NftCollectionConsignmentSaleProduct)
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

func (svc SaleModule) SelfSaleOrderList(req *msale.SaleSelfOrderListRequest) (int, *msale.SaleSelfOrderListResponse) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 20
	}

	products := make([]models.NftCollectionConsignmentSaleProduct, 0)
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

	collectionList := make([]models.NftCollection, 0)
	collectionMap := make(map[string]models.NftCollection)
	itemIds := make([]string, 0)
	for _, o := range products {
		itemIds = append(itemIds, o.ItemId)
	}
	err = svc.Engine.In("item_id", itemIds).Find(&collectionList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	for i, _ := range collectionList {
		o := collectionList[i]
		collectionMap[o.ItemId] = o
	}

	resultList := make([]msale.SaleSelfOrderList, 0)
	for _, o := range products {
		info := msale.SaleSelfOrderList{
			Id:              o.Id,
			CollectionName:  collectionMap[o.ItemId].CollectionName,
			CollectionImage: collectionMap[o.ItemId].CollectionImage,
			Stat:            1,
			CreateAt:        o.CreateAt,
			SalePrice:       o.SalePrice,
			CostPrice:       o.CostPrice,
			WalletIds:       o.WalletIds,
		}

		if o.IsLock == 1 {
			info.Stat = 2
		}

		if o.SaleOut == 1 {
			info.Stat = 3
			order, err := svc.order.GetOrderBySaleId(fmt.Sprint(o.Id), "0")
			if err != nil {
				log.Log.Errorf("sale_trace: get order by sale if fail, id:%d, err:%s", o.Id, err)
			}

			if order != nil {
				info.SalePrice = order.PayAmount
			}

		}

		resultList = append(resultList, info)
	}

	return errdef.SUCCESS, &msale.SaleSelfOrderListResponse{
		List: resultList,
	}
}

// PartitionList 分区列表
func (svc SaleModule) PartitionList() ([]msale.PartitionListResponse, int) {
	var partitions []models.NftConsignmentPartition
	err := svc.Engine.Table(new(models.NftConsignmentPartition)).Where("status = 0").OrderBy("sort desc,id desc").Select("id,partition_name").Find(&partitions)
	if err != nil {
		return nil, errdef.ERROR
	}
	var banners []models.Banner
	err = svc.Engine.Table(new(models.Banner)).Where("type = 2").OrderBy("partition_id asc,sortorder desc").Find(&banners)
	if err != nil {
		return nil, errdef.ERROR
	}
	var bannerMap = make(map[int][]models.Banner)
	for i := range partitions {
		var tmpBanner []models.Banner
		for j := range banners {
			if partitions[i].Id == banners[j].PartitionId {
				tmpBanner = append(tmpBanner, banners[j])
			}
		}
		bannerMap[partitions[i].Id] = tmpBanner
	}
	//取出【全部】这个分区的banner
	var partitionAllBanner []models.Banner
	for j := range banners {
		if 0 == banners[j].PartitionId {
			partitionAllBanner = append(partitionAllBanner, banners[j])
		}
	}

	var result []msale.PartitionListResponse
	result = append(result, msale.PartitionListResponse{
		Id:      0,
		Name:    "全部",
		Banners: partitionAllBanner,
	})
	for _, partition := range partitions {
		result = append(result, msale.PartitionListResponse{
			Id:      partition.Id,
			Name:    partition.PartitionName,
			Banners: bannerMap[partition.Id],
		})
	}
	return result, errdef.SUCCESS
}
