package job

import (
	"cmart-service/server/app/config"
	"cmart-service/server/app/controller/corder"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mblindbox"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/msale"
	"cmart-service/server/tools/yop"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"time"
)

// 检测订单 支付是否超时
func CheckOrder() {
	ticker := time.NewTicker(time.Minute * 1)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			checkOrderTimeOut()
		}
	}
}

func checkOrderTimeOut() {
	count, err := GetCount()
	if err != nil {
		return
	}

	if count <= 0 {
		return
	}

	num := count / 2

	if num <= 1 {
		orderId, err := GetOrderId()
		if orderId == "" || err != nil {
			log.Log.Errorf("job_trace: get orderIds fail, err:%s", err)
			return
		}

		if err := OrderTimeOut(orderId); err != nil {
			log.Log.Errorf("job_trace: orderTimeOut fail, err:%s", err)
			return
		}

		return
	}

	for i := 0; i < num; i++ {
		orderId, err := GetOrderId()
		if orderId == "" || err != nil {
			log.Log.Errorf("job_trace: get orderIds fail, err:%s", err)
			continue
		}

		if err := OrderTimeOut(orderId); err != nil {
			log.Log.Errorf("job_trace: orderTimeOut fail, err:%s", err)
			continue
		}
	}
}

//func checkOrderTimeOut() {
//	orderIds, err := GetOrderIds()
//	if err != nil {
//		log.Log.Errorf("job_trace: get orderIds fail, err:%s", err)
//		return
//	}
//
//	log.Log.Errorf("len:%d", len(orderIds))
//
//	if len(orderIds) == 0 {
//		return
//	}
//
//	for _, orderId := range orderIds {
//		log.Log.Errorf("order_id:%s", orderId)
//		if err := OrderTimeOut(orderId); err != nil {
//			log.Log.Errorf("job_trace: orderTimeOut fail, err:%s", err)
//			continue
//		}
//	}
//}

// spop出需处理超时的订单号
func GetOrderId() (string, error) {
	rds := dao.NewRedisDao()
	return rds.SPOPStr(rdskey.NFT_ORDER_EXPIRE)
}

// 获取需处理超时的订单总数
func GetCount() (int, error) {
	rds := dao.NewRedisDao()
	return rds.SCARD(rdskey.NFT_ORDER_EXPIRE)
}

// 未处理 重新添加到集合
func SAddOrderId(orderId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.NFT_ORDER_EXPIRE, orderId)
}

// 获取需处理超时的订单号
func GetOrderIds() ([]string, error) {
	rds := dao.NewRedisDao()
	return rds.SMEMBERS(rdskey.NFT_ORDER_EXPIRE)
}

// 超时处理完毕 / 订单已成功 删除缓存中的订单号
func DelOrderId(orderId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SREM(rdskey.NFT_ORDER_EXPIRE, orderId)
}

//// 订单超时
//func OrderTimeOut(orderId string) error {
//	session := dao.AppEngine.NewSession()
//	defer session.Close()
//
//	loc, _ := time.LoadLocation("Asia/Shanghai")
//	now := int(time.Now().In(loc).Unix())
//	orderModel := morder.NewOrderModel(session)
//	resp, err := orderModel.GetOrderInfoByRds(orderId)
//	if resp != nil && err == nil {
//		if now < resp.CreateAt + consts.PAYMENT_DURATION {
//			log.Log.Errorf("job_trace: now < processTm, orderId:%s, now:%d, createAt:%d", orderId, now, resp.CreateAt)
//			return errors.New("fail")
//		}
//	}
//
//	receive, err := orderModel.GetReceiveReceiptStatus(orderId)
//	if err == nil && receive != "" {
//		log.Log.Errorf("job_trace: has receive callback or receipt, orderId:%s", orderId)
//		DelOrderId(orderId)
//		return nil
//	}
//
//	order, err := orderModel.GetOrder(orderId)
//	if order == nil || err != nil {
//		log.Log.Errorf("job_trace: get order info fail, err:%s, orderId:%s", err, orderId)
//		return errors.New("fail")
//	}
//
//	// 订单支付状态 != 0 (待支付) 表示 订单 已设为超时/已支付/已完成 等...
//	if order.PayStatus != consts.ORDER_TYPE_WAIT {
//		log.Log.Errorf("job_trace: don't need to change，orderId:%s, status:%d", orderId, order.PayStatus)
//		DelOrderId(orderId)
//		return errors.New("fail")
//	}
//
//	// 如果当前时间 < 超时处理时间 不处理
//	if now < order.CreateAt + consts.PAYMENT_DURATION {
//		log.Log.Errorf("job_trace: now < processTm, orderId:%s, now:%d, createAt:%d", orderId,
//			now, order.CreateAt)
//		return errors.New("fail")
//	}
//
//	detail, err := orderModel.GetOrderCollection(order.OrderId)
//	if err != nil {
//		log.Log.Errorf("job_trace: get order product list fail, orderId:%s, err:%s", order.OrderId, err)
//		return err
//	}
//
//	// 归还冻结库存
//	//if _, err := orderModel.UpdateCollectionStock(detail.BlindId, -1) ; err != nil {
//	//	log.Log.Errorf("job_trace: update collection tock info fail, skuId:%d, err:%s", detail.BlindId, err)
//	//	session.Rollback()
//	//	return err
//	//}
//
//	// 删除预购信息
//	if _, err := orderModel.DelOrderPreInfo(order.UserId); err != nil {
//		log.Log.Errorf("job_trace: del order pre info fail, userId:%s, orderId:%s, err:%s",
//			order.UserId, order.OrderId, err)
//		//session.Rollback()
//		//return err
//	}
//
//	collectionModel := mcollection.NewCollectionModel(session)
//	//info, err := collectionModel.GetCastingInfoById(fmt.Sprint(detail.CastingId))
//	//if err != nil {
//	//	log.Log.Errorf("order_trace: get casting info by id fail, id:%d, err:%s", detail.CastingId, err)
//	//	session.Rollback()
//	//	return err
//	//}
//	//
//	//if info == nil {
//	//	log.Log.Errorf("job_trace: casting info not exists, id:%d", detail.CastingId)
//	//	session.Rollback()
//	//	return errors.New("casting info not exists")
//	//}
//
//	//cols = "status"
//	//condition = fmt.Sprintf("id=%d", info.Id)
//	//info.Status = consts.NOT_USED
//	//// 将选中的铸造后的藏品 置为 未使用
//	//if _, err := collectionModel.UpdateCollectionCastingInfo(cols, condition, info); err != nil {
//	//	log.Log.Errorf("job_trace: update unsold collection status fail, itemId:%s, castingId:%d, err:%s",
//	//		detail.BlindId, info.Id, err)
//	//	session.Rollback()
//	//	return err
//	//}
//
//	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)
//	cols := "pay_status, close_time, update_at"
//	order.PayStatus = consts.ORDER_TYPE_UNPAID
//	order.UpdateAt = now
//	order.CloseTime = now
//
//	// 更新订单状态为 超时未支付
//	affected, err := orderModel.UpdateOrderInfo(condition, cols, order)
//	if affected != 1 || err != nil {
//		log.Log.Errorf("job_trace: update order status fail, orderId:%s, err:%s", orderId, err)
//		return errors.New("update order status fail")
//	}
//
//	num, err := DelOrderId(orderId)
//	if err != nil {
//		log.Log.Errorf("job_trace: del orderId fail, orderId:%s, err:%s", orderId, err)
//		return err
//	}
//
//	if num == 1 {
//		if _, err := collectionModel.SAddCastingOrderNum(detail.BlindId, int64(detail.OrderNum)); err != nil {
//			log.Log.Errorf("job_trace: sadd casting orderNum fail, orderId:%s, orderNum:%d, err:%s",
//				orderId, detail.OrderNum, err)
//			return err
//		}
//	}
//
//	orderModel.DelOrderInfoByRds(order.OrderId)
//
//	log.Log.Infof("job_trace: order time out success, orderId:%s, orderNum:%d", orderId, detail.OrderNum)
//	return nil
//}

// 订单超时
func OrderTimeOut(orderId string) error {
	session := dao.AppEngine.NewSession()
	defer session.Close()

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := int(time.Now().In(loc).Unix())
	orderModel := morder.NewOrderModel(session)
	resp, err := orderModel.GetOrderInfoByRds(orderId)
	if resp != nil && err == nil {
		if now < resp.CreateAt+consts.PAYMENT_DURATION {
			log.Log.Errorf("job_trace: now < processTm, orderId:%s, now:%d, createAt:%d", orderId, now, resp.CreateAt)
			SAddOrderId(orderId)
			return errors.New("fail")
		}
	}

	order, err := orderModel.GetOrder(orderId)
	if order == nil || err != nil {
		log.Log.Errorf("job_trace: get order info fail, err:%s, orderId:%s", err, orderId)
		//SAddOrderId(orderId)
		return errors.New("fail")
	}

	// 订单支付状态 != 0 (待支付) 表示 订单 已设为超时/已支付/已完成 等...
	if order.PayStatus != consts.ORDER_TYPE_WAIT {
		log.Log.Errorf("job_trace: don't need to change，orderId:%s, status:%d", orderId, order.PayStatus)
		DelOrderId(orderId)
		return errors.New("fail")
	}

	// 如果当前时间 < 超时处理时间 不处理
	if now < order.CreateAt+consts.PAYMENT_DURATION {
		log.Log.Errorf("job_trace: now < processTm, orderId:%s, now:%d, createAt:%d", orderId,
			now, order.CreateAt)
		// 重新放回集合
		SAddOrderId(orderId)
		return errors.New("fail")
	}

	detail, err := orderModel.GetOrderCollection(order.OrderId)
	if err != nil {
		log.Log.Errorf("job_trace: get order product list fail, orderId:%s, err:%s", order.OrderId, err)
		// 放回集合
		SAddOrderId(orderId)
		return err
	}

	// 归还冻结库存
	//if _, err := orderModel.UpdateCollectionStock(detail.BlindId, -1) ; err != nil {
	//	log.Log.Errorf("job_trace: update collection tock info fail, skuId:%d, err:%s", detail.BlindId, err)
	//	session.Rollback()
	//	return err
	//}

	collectionModel := mcollection.NewCollectionModel(session)
	saleModel := msale.NewSaleModel(session)

	boxModel := mblindbox.NewBlindBoxModel(session)
	//info, err := collectionModel.GetCastingInfoById(fmt.Sprint(detail.CastingId))
	//if err != nil {
	//	log.Log.Errorf("order_trace: get casting info by id fail, id:%d, err:%s", detail.CastingId, err)
	//	session.Rollback()
	//	return err
	//}
	//
	//if info == nil {
	//	log.Log.Errorf("job_trace: casting info not exists, id:%d", detail.CastingId)
	//	session.Rollback()
	//	return errors.New("casting info not exists")
	//}

	//cols = "status"
	//condition = fmt.Sprintf("id=%d", info.Id)
	//info.Status = consts.NOT_USED
	//// 将选中的铸造后的藏品 置为 未使用
	//if _, err := collectionModel.UpdateCollectionCastingInfo(cols, condition, info); err != nil {
	//	log.Log.Errorf("job_trace: update unsold collection status fail, itemId:%s, castingId:%d, err:%s",
	//		detail.BlindId, info.Id, err)
	//	session.Rollback()
	//	return err
	//}

	switch order.PayChannelId {
	case consts.WALLET_YOP:
		//todo 查询订单是否支付成功，支付成功则处理成功的逻辑
		cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
		res, err := cli.QueryOrder(order.OrderId)
		if nil != err {
			log.Log.Errorf("job_trace: get yop pay Request fail,orderId:%s, err:%v]", order.OrderId, err)
			SAddOrderId(orderId)
			return err
		}
		if res.Result.Code != "OPR00000" {
			log.Log.Errorf("job_trace: get yop pay params fail, orderId:%s, err:%s", order.OrderId, res.Result.Message)
			if res.Result.Code != "OPR12002" {
				SAddOrderId(orderId)
				return fmt.Errorf("job_trace: get yop pay params fail, orderId:%s, err:%s", order.OrderId, res.Result.Message)
			}
		}
		switch res.Result.Status {
		case "SUCCESS":
			tradeNo := res.Result.UniqueOrderNo
			payTime, _ := time.ParseInLocation(consts.FORMAT_TM, res.Result.PaySuccessDate, time.Local)
			order.PayTime = int(payTime.Unix())
			tm := int(payTime.Unix())
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			svc := corder.New(c)
			defer svc.Engine.Close()
			if err := svc.Engine.Begin(); err != nil {
				log.Log.Errorf("job_trace: svc.Engine.Begin() fail err:%v", err)
				SAddOrderId(orderId)
				return err
			}

			// 1002 易宝钱包
			order.PayChannelId = consts.WALLET_YOP

			switch order.IsBulkPurchase {
			case 0:
				if code := svc.OrderSuccessProcess(order, tradeNo, tm); code != 200 {
					log.Log.Errorf("job_trace: OrderSuccessProcess fail err:%v,code:%d", err, code)
					SAddOrderId(orderId)
					svc.Engine.Rollback()
					return fmt.Errorf("OrderSuccessProcess fail err:%v,code:%d", err, code)
				}

			// 批量购买
			case 1:
				if code := svc.BulkOrderSuccessProcess(order, tradeNo, tm); code != 200 {
					log.Log.Errorf("job_trace: BulkOrderSuccessProcess fail err:%v,code:%d", err, code)
					SAddOrderId(orderId)
					svc.Engine.Rollback()
					return fmt.Errorf("BulkOrderSuccessProcess fail err:%v,code:%d", err, code)
				}
			}

			// 分润
			if err := svc.OrderProfit(order); err != nil {
				log.Log.Errorf("job_trace: order profit fail, order:%+v, err:%s", order, err)
			}
			//detail := &models.YopAccountEvents{
			//	UserId:    order.UserId,
			//	EventType: "WALLET_PAY_NOTIFY",
			//	CreateAt:  tm,
			//}
			//
			//affected, err := svc.Wallet.AddYopAccountEvent(detail)
			//if affected != 1 || err != nil {
			//	log.Log.Errorf("yopNotify_trace: add sande account event fail, affected:%d, err:%s", affected, err)
			//	return err
			//}

			svc.Engine.Commit()

			return nil
		}

	case consts.WALLET_SANDE:
	}

	switch order.ProductType {
	case 0:
		switch order.OrderType {
		case 0:
			if _, err := collectionModel.SAddCastingOrderNum(detail.ItemId, int64(detail.OrderNum)); err != nil {
				log.Log.Errorf("job_trace: sadd casting orderNum fail, orderId:%s, orderNum:%d, err:%s",
					orderId, detail.OrderNum, err)
				SAddOrderId(orderId)
				return err
			}

		case 1:
			if _, err := boxModel.SAddCastingOrderNum(detail.ItemId, int64(detail.OrderNum)); err != nil {
				log.Log.Errorf("job_trace: sadd casting orderNum fail, orderId:%s, orderNum:%d, err:%s",
					orderId, detail.OrderNum, err)
				SAddOrderId(orderId)
				return err
			}
		}
	case 1:
		switch order.OrderType {
		case 0:
			switch order.IsBulkPurchase {
			case 0:
				saleProduct := new(models.NftCollectionConsignmentSaleProduct)
				ok, err := saleModel.Engine.Where("id=?", order.ConsignmentSaleId).Get(saleProduct)
				if !ok || err != nil {
					SAddOrderId(orderId)
					log.Log.Errorf("job_trace: get consignment fail, id:%d, err:%s", order.ConsignmentSaleId, err)
					return errors.New("get consignment fail")
				}

				if saleProduct == nil {
					log.Log.Errorf("job_trace: id:%d", order.ConsignmentSaleId)
					SAddOrderId(orderId)
					return errors.New("sale product not found, id:" + fmt.Sprint(order.ConsignmentSaleId))
				}

				if saleProduct.SaleRecordId > 0 {
					//查询后台是否有撤单
					platformSaleRecord := new(models.NftPlatformSaleRecord)
					saleModel.Engine.Where("id=?", saleProduct.SaleRecordId).Get(platformSaleRecord)
					if platformSaleRecord.Id > 0 && platformSaleRecord.IsCancel == 1 {
						//售卖关闭
						_, err := saleModel.Engine.Where("id = ? and is_lock =1", order.ConsignmentSaleId).Delete(new(models.NftCollectionConsignmentSaleProduct))
						if err != nil {
							SAddOrderId(orderId)
							log.Log.Errorf("job_trace: db.Delete fail err:%v", err)
							return err
						}
					}
				}
				//查询寄卖配置表是否关闭售卖开关，关闭开关则下架删除 售卖商品
				saleCollection := new(models.NftCollectionConsignmentSale)
				_, err = saleModel.Engine.Where("item_id = ?", order.ItemId).Get(saleCollection)
				if err != nil {
					SAddOrderId(orderId)
					log.Log.Errorf("job_trace: db.get fail err:%v", err)
					return err
				}

				if saleCollection.IsConsignmentSale == 0 {
					//售卖关闭
					_, err := saleModel.Engine.Where("id = ? and is_lock =1", order.ConsignmentSaleId).Delete(new(models.NftCollectionConsignmentSaleProduct))
					if err != nil {
						SAddOrderId(orderId)
						log.Log.Errorf("job_trace: db.Delete fail err:%v", err)
						return err
					}
				} else {
					//其他情况将售卖商品解锁
					err := saleModel.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
					if err != nil {
						log.Log.Errorf("job_trace: unlock collection consignment sale product fail, orderId:%s, id:%d", orderId, order.ConsignmentSaleId)
						SAddOrderId(orderId)
						return err
					}
				}

			case 1:
				// 批量购买 则需要批量解锁商品
				products, err := orderModel.GetOrderProducts(orderId)
				if err != nil {
					log.Log.Errorf("job_trace: get order products fail, err:%s", err)
					return err
				}

				if products == nil {
					log.Log.Errorf("job_trace: orderId:%s, product is null", orderId)
					return errors.New("product is null")
				}

				if err := saleModel.Engine.Begin(); err != nil {
					log.Log.Errorf("job_trace: sale model begin fail, err:%s", err)
					return err
				}

				for _, item := range products {
					saleProduct := new(models.NftCollectionConsignmentSaleProduct)
					ok, err := saleModel.Engine.Where("id=?", item.ConsignmentSaleId).Get(saleProduct)
					if !ok || err != nil {
						SAddOrderId(orderId)
						saleModel.Engine.Rollback()
						log.Log.Errorf("job_trace: get consignment fail, id:%d, err:%s", item.ConsignmentSaleId, err)
						return errors.New("get consignment fail")
					}

					if saleProduct == nil {
						log.Log.Errorf("job_trace: id:%d", item.ConsignmentSaleId)
						SAddOrderId(orderId)
						saleModel.Engine.Rollback()
						return errors.New("sale product not found, id:" + fmt.Sprint(item.ConsignmentSaleId))
					}

					if saleProduct.SaleRecordId > 0 {
						//查询后台是否有撤单
						platformSaleRecord := new(models.NftPlatformSaleRecord)
						saleModel.Engine.Where("id=?", saleProduct.SaleRecordId).Get(platformSaleRecord)
						if platformSaleRecord.Id > 0 && platformSaleRecord.IsCancel == 1 {
							//售卖关闭
							_, err := saleModel.Engine.Where("id = ? and is_lock =1", item.ConsignmentSaleId).Delete(new(models.NftCollectionConsignmentSaleProduct))
							if err != nil {
								SAddOrderId(orderId)
								saleModel.Engine.Rollback()
								log.Log.Errorf("job_trace: db.Delete fail err:%v", err)
								return err
							}
						}
					}
					//查询寄卖配置表是否关闭售卖开关，关闭开关则下架删除 售卖商品
					saleCollection := new(models.NftCollectionConsignmentSale)
					_, err = saleModel.Engine.Where("item_id = ?", item.ItemId).Get(saleCollection)
					if err != nil {
						SAddOrderId(orderId)
						saleModel.Engine.Rollback()
						log.Log.Errorf("job_trace: db.get fail err:%v", err)
						return err
					}

					if saleCollection.IsConsignmentSale == 0 {
						//售卖关闭
						_, err := saleModel.Engine.Where("id = ? and is_lock =1", item.ConsignmentSaleId).Delete(new(models.NftCollectionConsignmentSaleProduct))
						if err != nil {
							SAddOrderId(orderId)
							saleModel.Engine.Rollback()
							log.Log.Errorf("job_trace: db.Delete fail err:%v", err)
							return err
						}
					} else {
						//其他情况将售卖商品解锁
						err := saleModel.UnLockCollectionConsignmentSaleProductByID(fmt.Sprint(item.ConsignmentSaleId))
						if err != nil {
							saleModel.Engine.Rollback()
							SAddOrderId(orderId)
							return err
						}
					}
				}

				saleModel.Engine.Commit()
			}

		case 1:
			saleProduct := new(models.NftBlindConsignmentSaleProduct)
			ok, err := boxModel.Engine.Where("id=?", order.ConsignmentSaleId).Get(saleProduct)
			if !ok || err != nil {
				SAddOrderId(orderId)
				log.Log.Errorf("job_trace: get consignment fail, id:%d, err:%s", order.ConsignmentSaleId, err)
				return errors.New("get consignment fail")
			}

			if saleProduct == nil {
				log.Log.Errorf("job_trace: id:%d", order.ConsignmentSaleId)
				SAddOrderId(orderId)
				return errors.New("sale product not found, id:" + fmt.Sprint(order.ConsignmentSaleId))
			}

			// todo: 后台卖盲盒
			//if saleProduct.SaleRecordId > 0 {
			//	//查询后台是否有撤单
			//	platformSaleRecord := new(models.NftPlatformSaleRecord)
			//	saleModel.Engine.Where("id=?", saleProduct.SaleRecordId).Get(platformSaleRecord)
			//	if platformSaleRecord.Id > 0 && platformSaleRecord.IsCancel == 1 {
			//		//售卖关闭
			//		_, err := saleModel.Engine.Where("id = ? and is_lock =1", order.ConsignmentSaleId).Delete(new(models.NftCollectionConsignmentSaleProduct))
			//		if err != nil {
			//			SAddOrderId(orderId)
			//			log.Log.Errorf("job_trace: db.Delete fail err:%v", err)
			//			return err
			//		}
			//	}
			//}
			//查询寄卖配置表是否关闭售卖开关，关闭开关则下架删除 售卖商品
			saleBox := new(models.NftBlindConsignmentSale)
			_, err = boxModel.Engine.Where("blind_id = ?", order.ItemId).Get(saleBox)
			if err != nil {
				SAddOrderId(orderId)
				log.Log.Errorf("job_trace: db.get fail err:%v", err)
				return err
			}

			if saleBox.IsConsignmentSale == 0 {
				//售卖关闭
				_, err := boxModel.Engine.Where("id = ? and is_lock =1", order.ConsignmentSaleId).Delete(new(models.NftBlindConsignmentSaleProduct))
				if err != nil {
					SAddOrderId(orderId)
					log.Log.Errorf("job_trace: db.Delete fail err:%v", err)
					return err
				}
			} else {
				//其他情况将售卖商品解锁
				err := boxModel.UnLockBlindBoxConsignmentSaleProductByID(fmt.Sprint(order.ConsignmentSaleId))
				if err != nil {
					SAddOrderId(orderId)
					return err
				}
			}
		}

	}

	//switch order.PayChannelId {
	//case consts.WALLET_YOP:
	//	//todo 查询订单是否支付成功，支付成功则处理成功的逻辑
	//	cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
	//	res, err := cli.QueryOrder(order.OrderId)
	//	if nil != err {
	//		log.Log.Errorf("job_trace: get yop pay Request fail,orderId:%s, err:%v]", order.OrderId, err)
	//		SAddOrderId(orderId)
	//		return err
	//	}
	//	if res.Result.Code != "OPR00000" {
	//		log.Log.Errorf("job_trace: get yop pay params fail, orderId:%s, err:%s", order.OrderId, res.Result.Message)
	//		SAddOrderId(orderId)
	//		return fmt.Errorf("job_trace: get yop pay params fail, orderId:%s, err:%s", order.OrderId, res.Result.Message)
	//	}
	//	switch res.Result.Status {
	//	case "SUCCESS":
	//		tradeNo := res.Result.UniqueOrderNo
	//		payTime, _ := time.ParseInLocation(consts.FORMAT_TM, res.Result.PaySuccessDate, time.Local)
	//		order.PayTime = int(payTime.Unix())
	//		tm := int(payTime.Unix())
	//		c, _ := gin.CreateTestContext(httptest.NewRecorder())
	//		svc := corder.New(c)
	//		defer svc.Engine.Close()
	//		if err := svc.Engine.Begin(); err != nil {
	//			log.Log.Errorf("job_trace: svc.Engine.Begin() fail err:%v", err)
	//			SAddOrderId(orderId)
	//			return err
	//		}
	//		// 分润
	//		if err := svc.OrderProfit(order); err != nil {
	//			log.Log.Errorf("job_trace: order profit fail, order:%+v, err:%s", order, err)
	//		}
	//		// 1002 易宝钱包
	//		order.PayChannelId = consts.WALLET_YOP
	//		if code := svc.OrderSuccessProcess(order, tradeNo, tm); code != 200 {
	//			log.Log.Errorf("job_trace: OrderSuccessProcess fail err:%v,code:%d", err, code)
	//			SAddOrderId(orderId)
	//			svc.Engine.Rollback()
	//			return fmt.Errorf("OrderSuccessProcess fail err:%v,code:%d", err, code)
	//		}
	//
	//		//detail := &models.YopAccountEvents{
	//		//	UserId:    order.UserId,
	//		//	EventType: "WALLET_PAY_NOTIFY",
	//		//	CreateAt:  tm,
	//		//}
	//		//
	//		//affected, err := svc.Wallet.AddYopAccountEvent(detail)
	//		//if affected != 1 || err != nil {
	//		//	log.Log.Errorf("yopNotify_trace: add sande account event fail, affected:%d, err:%s", affected, err)
	//		//	return err
	//		//}
	//
	//		svc.Engine.Commit()
	//
	//		return nil
	//	}
	//
	//case consts.WALLET_SANDE:
	//}

	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)
	cols := "pay_status, close_time, update_at"
	order.PayStatus = consts.ORDER_TYPE_UNPAID
	order.UpdateAt = now
	order.CloseTime = now

	// 更新订单状态为 超时未支付
	affected, err := orderModel.UpdateOrderInfo(condition, cols, order)
	if affected != 1 || err != nil {
		log.Log.Errorf("job_trace: update order status fail, orderId:%s, err:%s", orderId, err)
		//todo ：状态更新失败 不影响批量释放寄售藏品
		//SAddOrderId(orderId)
		//return errors.New("update order status fail")
	}

	// 删除预购信息
	//if _, err := orderModel.DelOrderPreInfo(order.UserId); err != nil {
	//	log.Log.Errorf("job_trace: del order pre info fail, userId:%s, orderId:%s, err:%s",
	//		order.UserId, order.OrderId, err)
	//	//session.Rollback()
	//	//return err
	//}
	orderModel.DelOrderInfoByRds(order.OrderId)

	//userModel := muser.NewUserModel(session)
	//user := userModel.FindUserByUserid(order.UserId)
	//if user != nil {
	//	if order.ProductType == 1 && user.AccountType == consts.OWNER_TYPE_USER {
	//		if err := orderModel.ForbidPlaceOrder(order.UserId); err != nil {
	//			log.Log.Errorf("job_trace: forbid place order fail, userId:%s, err:%s", order.UserId, err)
	//		}
	//	}
	//}

	log.Log.Infof("job_trace: order time out success, orderId:%s, orderNum:%d", orderId, detail.OrderNum)
	return nil
}
