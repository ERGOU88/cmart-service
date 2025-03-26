package cwallet

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mblindbox"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpay"
	"cmart-service/server/models/msale"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/mwallet"
	"cmart-service/server/tools/huifu"
	"cmart-service/server/tools/sande"
	"cmart-service/server/tools/yop"
	"cmart-service/server/util"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"github.com/yop-platform/yop-go-sdk/yop/client"
	"github.com/yop-platform/yop-go-sdk/yop/constants"
	"github.com/yop-platform/yop-go-sdk/yop/request"
	"strings"
	"time"
)

type WalletModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	wallet     *mwallet.WalletModel
	order      *morder.OrderModel
	collection *mcollection.CollectionModel
	sale       *msale.SaleModel
	box        *mblindbox.BlindBoxModel
}

func New(c *gin.Context) WalletModule {
	socket := dao.AppEngine.NewSession()
	return WalletModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		wallet:     mwallet.NewWalletModel(socket),
		order:      morder.NewOrderModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		sale:       msale.NewSaleModel(socket),
		box:        mblindbox.NewBlindBoxModel(socket),
		Engine:     socket,
	}
}

func (svc *WalletModule) GetWalletList(userId string) (int, []*mwallet.WalletInfo) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil
	}

	list, err := svc.wallet.GetWalletList()
	if err != nil {
		return errdef.WALLET_LIST_FAIL, nil
	}

	orderNo := util.NewOrderId()

	for _, item := range list {
		// todo: 判断用户是否开通了钱包
		condition := fmt.Sprintf("wallet_id=%d AND user_id=%s", item.Id, userId)
		binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
		if err != nil {
			log.Log.Errorf("wallet_trace: query user bind wallet fail, userId:%s, walletId:%d", userId, item.Id)
			return errdef.WALLET_QUERY_USER_BIND_FAIL, nil
		}

		if binding != nil {
			log.Log.Errorf("wallet_trace: user already bind sande wallet, userId:%s, walletId:%d", userId, item.Id)
			switch binding.Identifier {
			case consts.SANDE_WALLET:
				sande := sandepay.NewSandeAccountClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
					config.Global.SandePay.Mid, config.Global.SandePay.IsProd)
				// 已开通成功
				if binding.Status == 1 {
					item.BindStatus = 1
					item.FrozenBal = "0.00"
					item.AvailableBal = "0.00"
					err, accountList := sande.AccountBalanceQuery(orderNo, binding.BizUserNo, "01")
					if err != nil {
						log.Log.Errorf("wallet_trace: request cloud account balance by sande fail, orderNo:%s, bizUserNo:%s, "+
							"err:%s", orderNo, binding.BizUserNo, err)
						//return errdef.WALLET_QUERY_BALANCE_FAIL, nil
					}

					if len(accountList) > 0 {
						log.Log.Infof("wallet_trace: accountList:%+v", accountList)
						item.AccountStatus = accountList[0].AccountStatus
						item.FrozenBal = accountList[0].FrozenBal
						item.AvailableBal = accountList[0].AvailableBal
					}
				}

				// todo:
				//err, res := sande.QueryAccountStatus(orderNo, binding.BizUserNo)
				//if err != nil || res == nil {
				//	log.Log.Errorf("wallet_trace: query account status fail, bind:%+v, orderNo:%s, bizUserNo:%s, err:%s", binding, orderNo, binding.BizUserNo, err)
				//	//return errdef.WALLET_QUERY_ACCOUNT_FAIL, nil
				//}
				//
				//log.Log.Infof("wallet_trace: query sande account status, res:%+v", res)
				//
				//if res != nil {
				//	// 00 正常 01 冻结 02 未激活 09 销户 11 风控冻结
				//	if res.MemberStatus == "09" {
				//		item.BindStatus = 0
				//		// 修改钱包状态为已注销
				//		binding.UpdateAt = int(time.Now().Unix())
				//		binding.Status = 2
				//		cols := "update_at, status"
				//		affected, err := svc.wallet.UpdateUserBindWallet(cols, binding)
				//		if affected != 1 || err != nil {
				//			log.Log.Errorf("wallet_trace: update user bind wallet fail, affected:%d, bind:%s, err:%s", affected, binding, err)
				//		}
				//	}
				//}
			case consts.YOP_WALLET:
				if binding.Status == 1 {
					item.BindStatus = 1
					item.FrozenBal = "0.00"
					item.AvailableBal = "0.00"
					item.AccountStatus = "00"
				}
				// todo:不查询

				if binding.Status != 1 {
					yopCli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
					err, res := yopCli.QueryAccountStatus(binding.UserId)
					if err != nil || res == nil {
						log.Log.Errorf("wallet_trace: query account status fail, bind:%+v, orderNo:%s, bizUserNo:%s, err:%s", binding, orderNo, binding.BizUserNo, err)
					}
					log.Log.Infof("wallet_trace: query yop account status, res:%+v", res)
					if res != nil {
						cols := "update_at, biz_user_no,status,master_account"
						//if res.Result.WalletStatus == "CANCEL" {
						//	//item.BindStatus = 0
						//	//item.AccountStatus = "09"
						//	// 修改钱包状态为已注销
						//	binding.UpdateAt = int(time.Now().Unix())
						//	binding.Status = 2
						//
						//} else if res.Result.WalletStatus == "FREEZE" {
						//	//item.BindStatus = 0
						//	//item.AccountStatus = "01"
						//	// 修改钱包状态为已注销
						//	binding.UpdateAt = int(time.Now().Unix())
						//	binding.Status = 2
						//
						//} else if res.Result.WalletStatus == "UNACTIVED" {
						//	//item.BindStatus = 0
						//	// 修改钱包状态为已注销
						//	binding.UpdateAt = int(time.Now().Unix())
						//	binding.Status = 2
						//
						//} else
						if res.Result.Code == "000000" && res.Result.WalletStatus == "AVAILABLY" {
							item.AccountStatus = "00"
							// 修改钱包状态为正常
							binding.UpdateAt = int(time.Now().Unix())
							binding.Status = 1
							binding.MasterAccount = res.Result.MemberNo
							binding.BizUserNo = res.Result.MemberNo
							affected, err := svc.wallet.UpdateUserBindWallet(cols, binding)
							if affected != 1 || err != nil {
								log.Log.Errorf("wallet_trace: update user bind wallet fail, affected:%d, bind:%s, err:%s", affected, binding, err)
							} else {
								item.BindStatus = 1
							}
						}
					}
				}
			case consts.HUIFU_PAY:
				if binding.Status == 1 {
					item.BindStatus = 1
					item.FrozenBal = "0.00"
					item.AvailableBal = "0.00"
					item.AccountStatus = "00"
				}

			}
		}
	}

	return errdef.SUCCESS, list
}

func (svc *WalletModule) OpenWallet(userId, walletId, orderId string) (int, string) {
	//if orderId == "" {
	//	orderId = util.NewOrderId()
	//}

	b, err := svc.wallet.SetWalletLock(userId)
	if !b || err != nil {
		log.Log.Errorf("wallet_trace: set lock fail, userId:%s, b:%v, err:%s", userId, b, err)
		return errdef.WALLET_REPEAT_OP, ""
	}

	if _, err := svc.wallet.SetLockExpire(userId); err != nil {
		log.Log.Errorf("wallet_trace: set lock expire fail, userId:%s, b:%v, err:%s", userId, b, err)
	}

	defer func() {
		if _, err = svc.wallet.DelLock(userId); err != nil {
			log.Log.Errorf("wallet_trace: del lock fail,userId:%s, err:%s", userId, err)
		}
	}()

	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		return errdef.USER_NOT_EXISTS, ""
	}

	auth, err := svc.user.GetRealAuthInfoByUserId(userId)
	if err != nil {
		return errdef.USER_GET_REAL_INFO_FAIL, ""
	}

	if auth == nil {
		return errdef.USER_NOT_REAL_AUTH, ""
	}

	detail, err := svc.wallet.GetWalletById(walletId)
	if err != nil {
		log.Log.Errorf("wallet_trace: get wallet by id fail, walletId:%s, err:%s", walletId, err)
		return errdef.WALLET_INFO_FAIL, ""
	}

	if detail == nil {
		return errdef.WALLET_NOT_EXISTS, ""
	}

	if orderId == "" {
		orderId = util.GenWalletOrderNo(detail.Identifier)
	}

	bizUserNo := userId
	//bizUserNo, err := svc.wallet.GenSandBizUserNo(userId)
	//if err != nil {
	//	log.Log.Errorf("wallet_trace: gen sandBizUserNo fail, userId:%s, err:%s", userId, err)
	//}

	orderNo, err := svc.wallet.GenSandOrderNo(orderId)
	if err != nil {
		log.Log.Errorf("wallet_trace: gen sandOrderNo fail, orderId:%s, err:%s", orderId, err)
	}

	condition := fmt.Sprintf("wallet_id=%d AND user_id=%s", detail.Id, userId)
	bind, err := svc.wallet.GetUserBindWalletByCondition(condition)
	if err != nil {
		log.Log.Errorf("wallet_trace: query user bind wallet fail, userId:%s, walletId:%d", userId, detail.Id)
		return errdef.WALLET_QUERY_USER_BIND_FAIL, ""
	}

	bizType := consts.ACCOUNT_OPEN
	if bind != nil {
		bizUserNo = bind.BizUserNo
		//if bind.Status == 0 {
		//	orderNo = bind.OrderNo
		//}
		// 已开通成功
		if bind.Status == 1 {
			bizType = consts.ACCOUNT_PAGE
			//orderNo = bind.OrderNo
			//bizUserNo = bind.BizUserNo
		}
	}
	var openUrl string
	switch detail.Identifier {
	case consts.SANDE_WALLET:
		sande := sandepay.NewSandeAccountClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
			config.Global.SandePay.Mid, config.Global.SandePay.IsProd)

		now := int(time.Now().Unix())
		hasNewAccount := false
		if bind != nil {
			// 注销的状态下 去杉德查询账户状态
			if bind.Status == 2 {
				err, res := sande.QueryAccountStatus(orderNo, bizUserNo)
				if err != nil || res == nil {
					log.Log.Errorf("wallet_trace: query account status fail, bind:%+v, orderNo:%s, bizUserNo:%s, err:%s", bind, orderNo, bizUserNo, err)
					return errdef.WALLET_QUERY_ACCOUNT_FAIL, ""
				}

				log.Log.Infof("wallet_trace: query account status, res:%+v", res)

				// 00 正常 01 冻结 02 未激活 09 销户 11 风控冻结
				if res.MemberStatus == "09" {
					bizUserNo, err = svc.wallet.GenSandBizUserNo(userId)
					if err != nil {
						log.Log.Errorf("wallet_trace: gen sand biz userNo:%s", userId)
					}

					// 修改钱包状态为已注销
					//bind.UpdateAt = now
					//bind.Status = 2
					//cols := "update_at, status"
					//affected, err := svc.wallet.UpdateUserBindWallet(cols, bind)
					//if affected != 1 || err != nil {
					//	log.Log.Errorf("wallet_trace: update user bind wallet fail, affected:%d, bind:%s, err:%s", affected, bind, err)
					//}

					dt := time.Now().Format(consts.FORMAT_DATE)
					// 获取用户当日开通次数
					tms, err := svc.wallet.GetOpenWalletTimes(userId, dt)
					if err != nil {
						log.Log.Errorf("wallet_trace: get open wallet times fail, userId:%s, dt:%s", userId, dt)
					}

					if tms >= 2 {
						log.Log.Errorf("wallet_trace: open wallet times limit, userId:%s, dt:%s, times:%d", userId, dt, tms)
						return errdef.WALLET_DAILY_OPEN_TIMES_LIMIT, ""
					}
					// 重新开通
					bizType = consts.ACCOUNT_OPEN
					hasNewAccount = true
				}
			}

			if bind.Status == -1 {
				bizUserNo, err = svc.wallet.GenSandBizUserNo(userId)
				if err != nil {
					log.Log.Errorf("wallet_trace: gen sand biz userNo:%s", userId)
				}

				dt := time.Now().Format(consts.FORMAT_DATE)
				// 获取用户当日开通次数
				tms, err := svc.wallet.GetOpenWalletTimes(userId, dt)
				if err != nil {
					log.Log.Errorf("wallet_trace: get open wallet times fail, userId:%s, dt:%s", userId, dt)
				}

				if tms >= 2 {
					log.Log.Errorf("wallet_trace: open wallet times limit, userId:%s, dt:%s, times:%d", userId, dt, tms)
					return errdef.WALLET_DAILY_OPEN_TIMES_LIMIT, ""
				}
				// 重新开通
				bizType = consts.ACCOUNT_OPEN
				hasNewAccount = true
			}
		}

		err, openUrl = sande.CloudAccount(orderNo, bizUserNo, bizType, config.Global.SandePay.NotifyUrl, auth.RealName,
			auth.RealName, "01", strings.ToUpper(auth.IdCard), user.MobileNum)
		if err != nil {
			log.Log.Errorf("wallet_trace: cloud account by sande request fail, bind:%+v, err:%s", bind, err)
			return errdef.WALLET_GET_OPEN_URL_FAIL, ""
		}
		if bind == nil || hasNewAccount {
			bind := &models.UserBindWallet{
				UserId:     userId,
				BizUserNo:  bizUserNo,
				OrderId:    orderId,
				OrderNo:    orderNo,
				WalletId:   detail.Id,
				Identifier: consts.SANDE_WALLET,
				Status:     0,
				CreateAt:   now,
				UpdateAt:   now,
			}

			affected, err := svc.wallet.RecordUserBindWallet(bind)
			if affected != 1 || err != nil {
				log.Log.Errorf("sande_trace: record user bind wallet fail, affected:%d, bind:%+v, err:%s", affected, bind, err)
			}
		}
	case consts.YOP_WALLET:

		yop := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)

		now := int(time.Now().Unix())
		hasNewAccount := false
		if bind != nil {
			// 注销的状态下 去杉德查询账户状态
			if bind.Status == 2 {
				err, res := yop.QueryAccountStatus(userId)
				if err != nil || res == nil {
					log.Log.Errorf("wallet_trace: query account status fail, bind:%+v, orderNo:%s, bizUserNo:%s, err:%s", bind, orderNo, bizUserNo, err)
					return errdef.WALLET_QUERY_ACCOUNT_FAIL, ""
				}

				log.Log.Infof("wallet_trace: query account status, res:%+v", res)

				/*
					钱包账户状态
					可选项如下:
					UNACTIVED:未激活
					AVAILABLY:正常
					FREEZE:冻结
					CANCEL:已注销
				*/
				if res.Result.WalletStatus == "CANCEL" {
					// 修改钱包状态为已注销
					//bind.UpdateAt = now
					//bind.Status = 2
					//cols := "update_at, status"
					//affected, err := svc.wallet.UpdateUserBindWallet(cols, bind)
					//if affected != 1 || err != nil {
					//	log.Log.Errorf("wallet_trace: update user bind wallet fail, affected:%d, bind:%s, err:%s", affected, bind, err)
					//}

					dt := time.Now().Format(consts.FORMAT_DATE)
					// 获取用户当日开通次数
					tms, err := svc.wallet.GetOpenWalletTimes(userId, dt)
					if err != nil {
						log.Log.Errorf("wallet_trace: get open wallet times fail, userId:%s, dt:%s", userId, dt)
					}

					if tms >= 2 {
						log.Log.Errorf("wallet_trace: open wallet times limit, userId:%s, dt:%s, times:%d", userId, dt, tms)
						return errdef.WALLET_DAILY_OPEN_TIMES_LIMIT, ""
					}
					// 重新开通
					bizType = consts.ACCOUNT_OPEN
					hasNewAccount = true
				}
			}
		}

		err, openUrl = yop.CloudAccount(orderNo, userId, config.Global.YopPay.WalletNotifyUrl, config.Global.YopPay.WalletReturnUrl, strings.ToUpper(auth.IdCard), user.MobileNum)
		if err != nil {
			log.Log.Errorf("wallet_trace: cloud account by sande request fail, bind:%+v, err:%s", bind, err)
			return errdef.WALLET_GET_OPEN_URL_FAIL, ""
		}
		log.Log.Infof("openUrl:%s", openUrl)
		if bind == nil || hasNewAccount {
			bind := &models.UserBindWallet{
				UserId:     userId,
				BizUserNo:  bizUserNo,
				OrderId:    orderId,
				OrderNo:    orderNo,
				WalletId:   detail.Id,
				Identifier: detail.Identifier,
				Status:     0,
				CreateAt:   now,
				UpdateAt:   now,
			}

			affected, err := svc.wallet.RecordUserBindWallet(bind)
			if affected != 1 || err != nil {
				log.Log.Errorf("sande_trace: record user bind wallet fail, affected:%d, bind:%+v, err:%s", affected, bind, err)
			}
		}
	case consts.HUIFU_PAY:
		if orderId == "" {
			orderId = util.NewOrderId()
		}
		huiFuService := huifu.NewHuifuPay(config.Global.HuiFu.Host, config.Global.HuiFu.MerCustID, config.Global.HuiFu.PfxFileName, config.Global.HuiFu.PfxPass, config.Global.HuiFu.CertFile)
		//没有钱包记录
		if bind == nil {
			bind = &models.UserBindWallet{
				UserId:     userId,
				BizUserNo:  "",
				OrderId:    orderId,
				OrderNo:    orderNo,
				WalletId:   detail.Id,
				Identifier: detail.Identifier,
				Status:     0,
				CreateAt:   int(time.Now().Unix()),
				UpdateAt:   int(time.Now().Unix()),
			}

			affected, err := svc.wallet.RecordUserBindWallet(bind)
			if affected != 1 || err != nil {
				log.Log.Errorf("huifu_trace: record user bind wallet fail, affected:%d, bind:%+v, err:%s", affected, bind, err)
				return errdef.ERROR, ""
			}
			result, err := huiFuService.OpenWallet(&huifu.OpenAccountConfig{
				OrderData: bind.CreateAt,
				OrderNo:   orderId,
				ReturnURL: config.Global.HuiFu.OpenWalletReturn,
				NotifyURL: config.Global.HuiFu.OpenWalletNotify,
			}, auth)
			if err != nil {
				log.Log.Errorf("开通汇付钱包失败, err:%v", err)
				return errdef.WALLET_GET_OPEN_URL_FAIL, ""
			}
			if result.RespCode == "C00000" {
				return errdef.SUCCESS, result.RedirectUrl
			}
			log.Log.Errorf("汇付获取地址失败, msg: ", result.RespDesc)
			return errdef.ERROR, ""
		}

		if bind.Status != 1 { //未成功开户
			if bind != nil && bind.Status != 1 {
				//状态异常,查询开户状态
				//调钱包查询接口
				result, err := huiFuService.QueryWalletOpenStatus(bind)
				if err != nil {
					log.Log.Errorf("汇付钱包开户状态查询失败, err:%v", err)
					return errdef.WALLET_GET_OPEN_URL_FAIL, ""
				}
				status := 0
				if result.TransStat == "S" {
					status = 1
				}
				bind.UpdateAt = int(time.Now().Unix())
				bind.Status = status
				bind.BizUserNo = result.UserCustId
				bind.OrderId = orderId
				bind.OrderNo = orderNo
				bind.MasterAccount = result.AcctId
				cols := "update_at, status, biz_user_no, order_id, order_no, master_account"
				affected, err := svc.wallet.UpdateUserBindWallet(cols, bind)
				if affected != 1 || err != nil {
					log.Log.Errorf("huifu_trace: update user bind wallet fail, affected:%d, data:%s, err:%s", affected, bind, err)
				}
				//未成功开户，需要重新开户
				if result.TransStat != "S" {
					reOpenResult, err := huiFuService.OpenWallet(&huifu.OpenAccountConfig{
						OrderData: int(time.Now().Unix()),
						OrderNo:   orderId,
						ReturnURL: config.Global.HuiFu.OpenWalletReturn,
						NotifyURL: config.Global.HuiFu.OpenWalletNotify,
					}, auth)
					if err != nil {
						log.Log.Errorf("重新开通汇付钱包失败, err:%v", err)
						return errdef.WALLET_GET_OPEN_URL_FAIL, ""
					}
					if reOpenResult.RespCode == "C00000" {
						return errdef.SUCCESS, reOpenResult.RedirectUrl
					}
					log.Log.Errorf("汇付重新获取地址失败, msg: ", reOpenResult.RespDesc)
					return errdef.ERROR, ""
				}
			}
		}
		//跳转到钱包管理地址
		result, err := huiFuService.WalletManage(userId, "")
		if err != nil {
			log.Log.Errorf("获取汇付钱包管理地址失败, err:%v", err)
			return errdef.WALLET_GET_OPEN_URL_FAIL, ""
		}
		return errdef.SUCCESS, result.RedirectUrl
	}

	//if err := svc.wallet.RecordSetWalletToRds(orderId, openUrl); err != nil {
	//	log.Log.Errorf("wallet_trace: record set wallet to rds, err:%s", err)
	//}
	log.Log.Infof("openUrl:%s", openUrl)
	return errdef.SUCCESS, openUrl
}

func (svc *WalletModule) VerifySandeSign(data, sign string) bool {
	sande := sandepay.NewSandeAccountClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
		config.Global.SandePay.Mid, config.Global.SandePay.IsProd)
	if err := sande.VerifySign(data, sign); err != nil {
		log.Log.Errorf("wallet_trace: verify sign fail, err:%s", err)
		return false
	}

	return true
}

func (svc *WalletModule) RecordSandeCloudAccountInfo(data, msg string) error {
	info := &sandepay.ResultNotify{}
	if err := util.JsonFast.Unmarshal([]byte(data), info); err != nil {
		log.Log.Errorf("wallet_trace: unmarshal fail, data:%s, err:%s", data, err)
		return err
	}

	if info.Mid != config.Global.SandePay.Mid {
		return errors.New("mid not match")
	}

	if info.RespCode != "00000" {
		return errors.New("resp code not 00000")
	}

	walletInfo, err := svc.wallet.GetWalletByIdentify(consts.SANDE_WALLET)
	if err != nil {
		log.Log.Errorf("wallet_trace: get wallet by identify fail, err:%s", err)
	}

	if walletInfo == nil {
		log.Log.Errorf("wallet_trace: get wallet info fail, err:%s", err)
	}

	walletId := 0
	if walletInfo != nil {
		walletId = walletInfo.Id
	}

	userId := ""
	bizUserNo := info.BizUserNo
	uArr := strings.Split(info.BizUserNo, "_")
	if len(uArr) == 2 || len(uArr) == 1 {
		userId = uArr[0]
	}

	orderId := ""
	orderNo := info.OrderNo
	// 是否注销过 并开通新的账户
	hasNewAccount := false
	oArr := strings.Split(info.OrderNo, "_")
	if len(uArr) == 2 || len(uArr) == 1 {
		orderId = oArr[0]
		if len(uArr) == 2 {
			hasNewAccount = true
		}
	}

	now := int(time.Now().Unix())
	if info.BizType == consts.SANDE_SIGN_PROTOCOL || info.BizType == consts.SANDE_REGISTER_ACCOUNT {
		condition := fmt.Sprintf("wallet_id=%d AND user_id=%s", walletId, userId)
		binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
		if err != nil {
			log.Log.Errorf("wallet_trace: query user bind wallet fail, userId:%s, walletId:%d", userId, walletId)
			return err
		}

		has := true
		if binding == nil {
			log.Log.Errorf("wallet_trace: user not bind sande wallet, userId:%s, walletId:%d", userId, walletId)
			has = false
		}

		if !has {
			bind := &models.UserBindWallet{
				UserId:        userId,
				BizUserNo:     bizUserNo,
				OrderId:       orderId,
				OrderNo:       orderNo,
				WalletId:      walletId,
				MasterAccount: info.MasterAccount,
				Identifier:    consts.SANDE_WALLET,
				CreateAt:      now,
				UpdateAt:      now,
				Status:        1,
			}

			affected, err := svc.wallet.RecordUserBindWallet(bind)
			if affected != 1 || err != nil {
				log.Log.Errorf("sande_trace: record user bind wallet fail, affected:%d, data:%s, err:%s", affected, data, err)
				return errors.New("record user bind wallet fail")
			}
		} else {
			binding.UpdateAt = now
			binding.Status = 1
			binding.BizUserNo = bizUserNo
			binding.OrderId = orderId
			binding.OrderNo = orderNo
			binding.WalletId = walletId
			binding.MasterAccount = info.MasterAccount
			binding.Identifier = consts.SANDE_WALLET
			cols := "update_at, status, biz_user_no, order_id, order_no, master_account"
			affected, err := svc.wallet.UpdateUserBindWallet(cols, binding)
			if affected != 1 || err != nil {
				log.Log.Errorf("sande_trace: update user bind wallet fail, affected:%d, data:%s, err:%s", affected, data, err)
				return errors.New("record user bind wallet fail")
			}
		}

		// 如果是开通新账户 记录每日的开通次数 逻辑限制 每日销户后最多开通两次
		if hasNewAccount {
			dt := time.Now().Format(consts.FORMAT_DATE)
			if _, err := svc.wallet.RecordOpenWalletTimes(userId, dt); err != nil {
				log.Log.Errorf("sande_trace: record user open wallet times fail, userId:%s, dt:%s, err:%s", userId, dt, err)
			}
		}
	}

	detail := &models.SandeAccountEvents{
		UserId:    userId,
		EventType: info.BizType,
		Event:     msg,
		CreateAt:  now,
	}

	affected, err := svc.wallet.AddSandeAccountEvent(detail)
	if affected != 1 || err != nil {
		log.Log.Errorf("sande_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, data, err)
		return errors.New("add sande account event fail")
	}

	return nil
}

func (svc *WalletModule) RecordYopCloudAccountInfo(data string) error {
	info := &yop.WalletNotify{}
	if err := util.JsonFast.Unmarshal([]byte(data), info); err != nil {
		log.Log.Errorf("wallet_trace: unmarshal fail, data:%s, err:%s", data, err)
		return err
	}

	if info.MerchantNo != config.Global.YopPay.Mid {
		return errors.New("mid not match")
	}

	walletInfo, err := svc.wallet.GetWalletByIdentify(consts.YOP_WALLET)
	if err != nil {
		log.Log.Errorf("wallet_trace: get wallet by identify fail, err:%s", err)
	}

	if walletInfo == nil {
		log.Log.Errorf("wallet_trace: get wallet info fail, err:%s", err)
	}

	walletId := 0
	if walletInfo != nil {
		walletId = walletInfo.Id
	}

	userId := info.MerchantUserNo
	bizUserNo := info.WalletUserNo

	orderId := info.BusinessNo
	orderNo := info.BusinessNo

	now := int(time.Now().Unix())
	condition := fmt.Sprintf("wallet_id=%d AND user_id=%s", walletId, userId)
	binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
	if err != nil {
		log.Log.Errorf("wallet_trace: query user bind wallet fail, userId:%s, walletId:%d", userId, walletId)
		return err
	}

	has := true
	if binding == nil {
		log.Log.Errorf("wallet_trace: user not bind sande wallet, userId:%s, walletId:%d", userId, walletId)
		has = false
	}

	if !has {
		bind := &models.UserBindWallet{
			UserId:        userId,
			BizUserNo:     bizUserNo,
			OrderId:       orderId,
			OrderNo:       orderNo,
			WalletId:      walletId,
			MasterAccount: info.WalletUserNo,
			Identifier:    consts.YOP_WALLET,
			CreateAt:      now,
			UpdateAt:      now,
			Status:        1,
		}

		affected, err := svc.wallet.RecordUserBindWallet(bind)
		if affected != 1 || err != nil {
			log.Log.Errorf("sande_trace: record user bind wallet fail, affected:%d, data:%s, err:%s", affected, data, err)
			return errors.New("record user bind wallet fail")
		}
	} else {
		binding.UpdateAt = now
		binding.Status = 1
		binding.BizUserNo = bizUserNo
		binding.OrderId = orderId
		binding.OrderNo = orderNo
		binding.WalletId = walletId
		binding.MasterAccount = info.WalletUserNo
		binding.Identifier = consts.YOP_WALLET
		cols := "update_at, status, biz_user_no, order_id, order_no, master_account"
		affected, err := svc.wallet.UpdateUserBindWallet(cols, binding)
		if affected != 1 || err != nil {
			log.Log.Errorf("sande_trace: update user bind wallet fail, affected:%d, data:%s, err:%s", affected, data, err)
			return errors.New("record user bind wallet fail")
		}
	}

	// 如果是开通新账户 记录每日的开通次数 逻辑限制 每日销户后最多开通两次
	dt := time.Now().Format(consts.FORMAT_DATE)
	if _, err := svc.wallet.RecordOpenWalletTimes(userId, dt); err != nil {
		log.Log.Errorf("sande_trace: record user open wallet times fail, userId:%s, dt:%s, err:%s", userId, dt, err)
	}

	detail := &models.YopAccountEvents{
		UserId:    userId,
		EventType: "EGISTER_ACCOUNT",
		Event:     data,
		CreateAt:  now,
	}

	affected, err := svc.wallet.AddYopAccountEvent(detail)
	if affected != 1 || err != nil {
		log.Log.Errorf("sande_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, data, err)
		return errors.New("add sande account event fail")
	}

	return nil
}

func (svc *WalletModule) RecordYopCloudReOpenAccountInfo(data string) error {
	info := &yop.WalletReOpenNotify{}
	if err := util.JsonFast.Unmarshal([]byte(data), info); err != nil {
		log.Log.Errorf("wallet_trace: unmarshal fail, data:%s, err:%s", data, err)
		return err
	}

	if info.MerchantNo != config.Global.YopPay.Mid {
		return errors.New("mid not match")
	}
	for _, u := range info.UserList {
		userId := u.MerchantUserNo
		walletInfo, err := svc.wallet.GetWalletByIdentify(consts.YOP_WALLET)
		if err != nil {
			log.Log.Errorf("wallet_trace: get wallet by identify fail, err:%s", err)
		}

		if walletInfo == nil {
			log.Log.Errorf("wallet_trace: get wallet info fail, err:%s", err)
			continue
		}

		walletId := 0
		if walletInfo != nil {
			walletId = walletInfo.Id
		}

		now := int(time.Now().Unix())
		condition := fmt.Sprintf("wallet_id=%d AND user_id=%s", walletId, userId)
		binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
		if err != nil {
			log.Log.Errorf("wallet_trace: query user bind wallet fail, userId:%s, walletId:%d", userId, walletId)
			continue
		}

		if binding == nil {
			log.Log.Errorf("wallet_trace: user not bind yop wallet, userId:%s, walletId:%d", userId, walletId)
			continue
		}

		binding.UpdateAt = now
		if info.Type == "ENABLE" {
			binding.Status = 1
		} else if info.Type == "DISABLE" {
			binding.Status = 2
		}

		binding.WalletId = walletId
		binding.MasterAccount = u.MerchantUserNo
		binding.Identifier = consts.YOP_WALLET
		cols := "update_at, status, biz_user_no, order_id, order_no, master_account"
		affected, err := svc.wallet.UpdateUserBindWallet(cols, binding)
		if affected != 1 || err != nil {
			log.Log.Errorf("sande_trace: update user bind wallet fail, affected:%d, data:%s, err:%s", affected, data, err)
			continue
		}

		if info.Type == "ENABLE" {
			// 如果是开通新账户 记录每日的开通次数 逻辑限制 每日销户后最多开通两次
			dt := time.Now().Format(consts.FORMAT_DATE)
			if _, err := svc.wallet.RecordOpenWalletTimes(userId, dt); err != nil {
				log.Log.Errorf("sande_trace: record user open wallet times fail, userId:%s, dt:%s, err:%s", userId, dt, err)

			}
		}

		detail := &models.YopAccountEvents{
			UserId:    userId,
			EventType: "EGISTER_ACCOUNT",
			Event:     data,
			CreateAt:  now,
		}

		affected, err = svc.wallet.AddYopAccountEvent(detail)
		if affected != 1 || err != nil {
			log.Log.Errorf("sande_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, data, err)
			continue
		}
	}

	return nil
}

// 更新订单支付类型
func (svc *WalletModule) UpdateOrderPayType(walletType int, order *models.NftOrders) (int64, error) {
	condition := fmt.Sprintf("`pay_status`=%d AND `order_id`='%s'", consts.ORDER_TYPE_WAIT, order.OrderId)
	cols := "pay_channel_id, update_at"
	now := int(time.Now().Unix())
	order.UpdateAt = now
	order.PayChannelId = walletType
	// 更新订单状态
	return svc.order.UpdateOrderInfo(condition, cols, order)
}

func (svc *WalletModule) WalletPay(userId, orderId, walletId string) (int, string) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("wallet_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, ""
	}
	nftOrder := new(models.NftOrders)
	exist, err := svc.Engine.Where("order_id=?", orderId).Get(nftOrder)
	if err != nil {
		log.Log.Errorf("db.Get fail err:%+v", err)
		return errdef.ERROR, ""
	}
	if !exist {
		log.Log.Errorf("order is nil , orderId:%s", orderId)
		return errdef.ORDER_NOT_EXISTS, ""
	}
	if nftOrder.ProductType == 1 {
		switch nftOrder.OrderType {
		case 0:
			switch nftOrder.IsBulkPurchase {
			case 0:
				saleId := nftOrder.ConsignmentSaleId
				saleProduct := new(models.NftCollectionConsignmentSaleProduct)
				exist, err := svc.Engine.Where("id = ?", saleId).Get(saleProduct)
				if err != nil {
					log.Log.Errorf("db.Get fail err:%+v", err)
					return errdef.ERROR, ""
				}
				if !exist {
					log.Log.Errorf("sale product is nil , saleId:%s", saleId)
					return errdef.SALE_PRODUCT_NOT_EXISTS, ""
				}
				walletIds := make([]int, 0)
				json.Unmarshal([]byte(saleProduct.WalletIds), &walletIds)
				if len(walletIds) == 0 {
					log.Log.Errorf("wallet id  nil , saleId:%s", saleId)
					return errdef.SALE_PRODUCT_NOT_EXISTS, ""
				}
				walletId = fmt.Sprint(walletIds[0])
			// 批量
			case 1:

				products, err := svc.order.GetOrderProducts(nftOrder.OrderId)
				if err != nil {
					log.Log.Errorf("walletPay_trace: get order products fail, orderId:%s, err:%s", nftOrder.OrderId, err)
					return errdef.SALE_PRODUCT_NOT_EXISTS, ""
				}

				if products == nil {
					log.Log.Errorf("walletPay_trace: products is null, orderId:%s", nftOrder.OrderId)
					return errdef.SALE_PRODUCT_NOT_EXISTS, ""
				}

				for _, item := range products {
					saleId := item.ConsignmentSaleId
					saleProduct := new(models.NftCollectionConsignmentSaleProduct)
					exist, err := svc.Engine.Where("id = ?", saleId).Get(saleProduct)
					if err != nil {
						log.Log.Errorf("db.Get fail err:%+v", err)
						return errdef.ERROR, ""
					}
					if !exist {
						log.Log.Errorf("sale product is nil , saleId:%s", saleId)
						return errdef.SALE_PRODUCT_NOT_EXISTS, ""
					}

					walletIds := make([]int, 0)
					if len(walletIds) == 0 {
						json.Unmarshal([]byte(saleProduct.WalletIds), &walletIds)
						if len(walletIds) == 0 {
							log.Log.Errorf("wallet id  nil , saleId:%s", saleId)
							return errdef.SALE_PRODUCT_NOT_EXISTS, ""
						}
						walletId = fmt.Sprint(walletIds[0])
					}
				}

			}
		case 1:
			saleId := nftOrder.ConsignmentSaleId
			saleProduct := new(models.NftBlindConsignmentSaleProduct)
			exist, err := svc.Engine.Where("id = ?", saleId).Get(saleProduct)
			if err != nil {
				log.Log.Errorf("db.Get fail err:%+v", err)
				return errdef.ERROR, ""
			}
			if !exist {
				log.Log.Errorf("sale product is nil , saleId:%s", saleId)
				return errdef.BLINDBOX_PRODUCT_NOT_EXISTS, ""
			}
			walletIds := make([]int, 0)
			json.Unmarshal([]byte(saleProduct.WalletIds), &walletIds)
			if len(walletIds) == 0 {
				log.Log.Errorf("wallet id  nil , saleId:%s", saleId)
				return errdef.BLINDBOX_PRODUCT_NOT_EXISTS, ""
			}
			walletId = fmt.Sprint(walletIds[0])
		}

	}

	condition := fmt.Sprintf("wallet_id=%s AND user_id=%s", walletId, userId)
	bind, err := svc.wallet.GetUserBindWalletByCondition(condition)
	if err != nil {
		log.Log.Errorf("wallet_trace: query user bind wallet fail, userId:%s, walletId:%d", userId, walletId)
		return errdef.WALLET_QUERY_USER_BIND_FAIL, ""
	}

	if bind == nil {
		log.Log.Errorf("wallet_trace: user not bind sande wallet, userId:%s, walletId:%d", userId, walletId)
		return errdef.WALLET_USER_NOT_BIND, ""
	}

	//if bind.Status != 1 {
	//	return errdef.WALLET_SAND_STATUS_FAIL, ""
	//}
	var salerAccountType int
	var subject string
	var totalAmount, createAt, saleId int
	extra := new(morder.OrderResp)
	orderInfo := &models.NftOrders{}
	res, err := svc.order.GetOrderInfoByRds(orderId)
	if res != nil {
		extra = res
	}
	if res == nil || err != nil {
		orderInfo, err = svc.order.GetOrder(orderId)
		if orderInfo == nil || err != nil {
			log.Log.Errorf("wallet_trace: order not found, orderId:%s", orderId)
			return errdef.ORDER_NOT_EXISTS, ""
		}
		json.Unmarshal([]byte(orderInfo.Extra), extra)
		if orderInfo.PayStatus != consts.ORDER_TYPE_WAIT {
			if orderInfo.PayStatus == consts.ORDER_TYPE_UNPAID {
				log.Log.Errorf("wallet_trace: order status fail, orderId:%s, status:%d", orderId, orderInfo.PayStatus)
				return errdef.ORDER_ALREADY_TIME_OUT, ""
			}

			if orderInfo.PayStatus == consts.ORDER_TYPE_PAID {
				log.Log.Errorf("wallet_trace: order status fail, orderId:%s, status:%d", orderId, orderInfo.PayStatus)
				return errdef.ORDER_ALREADY_PAY, ""
			}
			return errdef.ERROR, ""
		}

		//if _, err := svc.UpdateOrderPayType(orderInfo); err != nil {
		//	log.Log.Errorf("pay_trace: update order payType fail, orderId:%s", orderInfo.OrderId)
		//	return errdef.ORDER_UPDATE_FAIL, nil
		//}
		saleId = int(orderInfo.ConsignmentSaleId)
		subject = "购买藏品"
		if nftOrder.OrderType == 1 {
			subject = "购买盲盒"
		}
		totalAmount = orderInfo.PayAmount
		createAt = orderInfo.CreateAt
		//extra = &morder.OrderResp{}
		//json.Unmarshal([]byte(orderInfo.Extra), &extra)
		salerAccountType = extra.SalerAccountType
	}

	if res != nil {
		subject = "购买藏品"
		if nftOrder.OrderType == 1 {
			subject = "购买盲盒"
		}

		totalAmount = res.PayAmount
		createAt = res.CreateAt
		orderInfo.OrderId = res.OrderId
		saleId = int(res.SaleId)
		orderInfo.ProductType = res.ProductType
		salerAccountType = res.SalerAccountType
	}

	var passwordUrl string
	switch bind.Identifier {
	case consts.SANDE_WALLET:
		if _, err := svc.UpdateOrderPayType(consts.WALLET_SANDE, orderInfo); err != nil {
			log.Log.Errorf("wallet_trace: update order payType fail, orderId:%s", orderInfo.OrderId)
			//return errdef.ORDER_UPDATE_FAIL, ""
		}

		switch orderInfo.ProductType {
		case 0:
			payUrl, err := svc.wallet.GetSandePayUrl(orderId)
			if err != nil {
				log.Log.Errorf("wallet_trace: get sande pay url fail, orderId:%s, err:%s", orderId, err)
			}

			if payUrl != "" {
				return errdef.SUCCESS, payUrl
			}

			sande := sandepay.NewSandePayClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
				config.Global.SandePay.Mid, config.Global.SandePay.IsProd)

			timeOut := time.Unix(int64(createAt+consts.PAYMENT_DURATION), 0).Format(consts.FORMAT_WX_TM)
			log.Log.Infof("wallet_trace: timeOut:%s", timeOut)

			err, passwordUrl = sande.CreateOrder(totalAmount, orderId, bind.MasterAccount, subject, subject, timeOut,
				config.Global.SandePay.PayNotifyUrl, fmt.Sprintf(config.Global.SandePay.PayFrontUrl, orderId))
			if err != nil {
				log.Log.Errorf("wallet_trace: create order fail, masterAccount:%s, orderId:%s, err:%s", bind.MasterAccount, orderId, err)
				return errdef.WALLET_SAND_ORDER_FAIL, ""
			}

			if err := svc.wallet.SaveSandePayUrl(orderId, passwordUrl); err != nil {
				log.Log.Errorf("wallet_trace: save sande pay url fail, err:%s", err)
			}

		case 1:
			payUrl, err := svc.wallet.GetSandeTransUrl(orderId)
			if err != nil {
				log.Log.Errorf("wallet_trace: get sande trans url fail, orderId:%s, err:%s", orderId, err)
			}

			if payUrl != "" {
				return errdef.SUCCESS, payUrl
			}

			sande := sandepay.NewSandeTransClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
				config.Global.SandePay.Mid, config.Global.SandePay.IsProd)

			timeOut := time.Unix(int64(createAt+consts.PAYMENT_DURATION), 0).Format(consts.FORMAT_WX_TM)
			log.Log.Infof("wallet_trace: timeOut:%s", timeOut)

			ownerId := ""
			switch nftOrder.OrderType {
			case 0:
				saleInfo, err := svc.sale.GetConsignmentRecordById(fmt.Sprint(saleId))
				if err != nil || saleInfo == nil {
					log.Log.Errorf("wallet_trace: create order fail, saleInfo not found, saleId:%d, orderId:%s, err:%s", saleId, orderId, err)
					return errdef.WALLET_SAND_ORDER_FAIL, ""
				}

				ownerId = saleInfo.OwnerId

			case 1:
				saleInfo, err := svc.box.GetConsignmentRecordById(fmt.Sprint(saleId))
				if err != nil || saleInfo == nil {
					log.Log.Errorf("wallet_trace: create order fail, saleInfo not found, saleId:%d, orderId:%s, err:%s", saleId, orderId, err)
					return errdef.WALLET_SAND_ORDER_FAIL, ""
				}

				ownerId = saleInfo.OwnerId
			}

			var payerName, payeeName string
			payerUid := bind.BizUserNo
			realInfo, err := svc.user.GetRealAuthInfoByUserId(userId)
			if realInfo != nil && err == nil {
				payerName = realInfo.RealName
			}

			condition := fmt.Sprintf("wallet_id=%s AND user_id=%s", walletId, ownerId)
			saleBind, err := svc.wallet.GetUserBindWalletByCondition(condition)
			if err != nil {
				log.Log.Errorf("wallet_trace: query user bind wallet fail, userId:%s, walletId:%d", userId, walletId)
				return errdef.WALLET_QUERY_USER_BIND_FAIL, ""
			}

			if saleBind == nil {
				log.Log.Errorf("wallet_trace: user not bind sande wallet, userId:%s, walletId:%d", ownerId, walletId)
				return errdef.WALLET_USER_NOT_BIND, ""
			}

			payeeUid := saleBind.BizUserNo
			realInfo, err = svc.user.GetRealAuthInfoByUserId(ownerId)
			if realInfo != nil && err == nil {
				payeeName = realInfo.RealName
			}

			err, resp := sande.TransferApply(orderId, payerUid, payerName, payeeUid, payeeName, config.Global.SandePay.PayConsignmentNotifyUrl,
				fmt.Sprintf(config.Global.SandePay.PayFrontUrl, orderId), fmt.Sprintf("%.2f", float64(totalAmount)/100), fmt.Sprintf("%.2f", float64(totalAmount)/100*0.05), timeOut)
			if err != nil {
				log.Log.Errorf("wallet_trace: create order fail, masterAccount:%s, orderId:%s, err:%s", bind.MasterAccount, orderId, err)
				return errdef.WALLET_SAND_ORDER_FAIL, ""
			}

			log.Log.Infof("wallet_trace: orderId:%s, transferInfo:%+v", orderId, resp)
			passwordUrl = resp.PasswordURL
			if err := svc.wallet.SaveSandeTransUrl(orderId, passwordUrl); err != nil {
				log.Log.Errorf("wallet_trace: save sande trans url fail, err:%s", err)
			}
		}

	case consts.YOP_WALLET:
		if _, err := svc.UpdateOrderPayType(consts.WALLET_YOP, orderInfo); err != nil {
			log.Log.Errorf("wallet_trace: update order payType fail, orderId:%s", orderInfo.OrderId)
			//return errdef.ORDER_UPDATE_FAIL, ""
		}

		payUrl, err := svc.wallet.GetYopPayUrl(orderId)
		if err != nil {
			log.Log.Errorf("wallet_trace: get sande pay url fail, orderId:%s, err:%s", orderId, err)
		}

		if payUrl != "" {
			return errdef.SUCCESS, payUrl
		}

		cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
		var priKey = request.IsvPriKey{Value: cli.PrivateKey, CertType: request.RSA2048}
		var yopRequest = &request.YopRequest{}
		yopRequest.AppId = cli.AppID
		yopRequest.ApiUri = "/rest/v1.0/cashier/unified/order"
		yopRequest.HttpMethod = constants.POST_HTTP_METHOD
		yopRequest.IsvPriKey = priKey
		yopRequest.AddParam("parentMerchantNo", cli.Mid)
		yopRequest.AddParam("merchantNo", cli.Mid)

		yopRequest.AddParam("orderId", orderId)
		yopRequest.AddParam("orderAmount", fmt.Sprintf("%.2f", float64(totalAmount)/100))
		yopRequest.AddParam("goodsName", "购买商品")
		/*
			分账标识可选项如下:
			REAL_TIME:不需要分账
			DELAY_SETTLE:分账
		*/
		marketType := "首发"
		fundProcessType := "REAL_TIME"
		if orderInfo.ProductType == 1 && salerAccountType == 0 {
			fundProcessType = "DELAY_SETTLE"
			yopRequest.AddParam("csNotifyUrl", config.Global.YopPay.CSNotifyUrl)
			marketType = "转卖"
		}
		timeOut := time.Unix(int64(createAt+consts.PAYMENT_DURATION), 0).Format(consts.FORMAT_TM)
		yopRequest.AddParam("fundProcessType", fundProcessType)
		yopRequest.AddParam("notifyUrl", config.Global.YopPay.PayNotifyUrl)
		yopRequest.AddParam("returnUrl", fmt.Sprintf(config.Global.YopPay.PayFrontUrl, orderId))
		yopRequest.AddParam("expiredTime", timeOut)

		/*
			交易下单的businessInfo参数，我们风控要求咱们增加一些参数，以提高准确性降低误伤的概率，
			请在businessInfo参数里，上传一个json字符串

			藏品系列：collectionSeries（String）
			藏品名称：collectionName（String）
			******特别说明*******
			藏品编号（藏品在平台的唯一标识）：collectionId（String）
			此参数为必填项，且必须藏品维度唯一且稳定，与藏品永久绑定，用于跟踪藏品流转情况
			*******特别说明******
			交易市场类型：marketType（String）  枚举：首发（一级市场）、转卖（二级市场）、转赠
			注册手机号：userRegisterMobile（String）
			注册时间：registTime（date）
			注册ip：registIp（String）
			注册证件号：userRegisterIdNo（String）
			注册用户id（商户端唯一标识）：registId（String）
		*/

		payerInfo := yop.PayerInfo{
			UserID: bind.MasterAccount,
		}
		payerInfobytes, _ := json.Marshal(payerInfo)
		yopRequest.AddParam("payerInfo", string(payerInfobytes))
		yopRequest.AddParam("limitPayType", "WALLET_PAY")

		businessInfo := yop.BusinessInfo{
			CollectionSeries:   fmt.Sprint(extra.SeriesId),
			CollectionName:     extra.CollectionName,
			CollectionId:       extra.ItemId,
			MarketType:         marketType,
			UserRegisterMobile: extra.Mobile,
			RegistTime:         time.Unix(int64(extra.RegisterAt), 0).Format(consts.FORMAT_TM),
			RegistIp:           extra.RegIp,
			UserRegisterIdNo:   extra.IdCard,
			RegistId:           extra.UserId,
		}
		businessInfoBytes, _ := json.Marshal(businessInfo)
		yopRequest.AddParam("businessInfo", string(businessInfoBytes))
		reqBytes, _ := json.Marshal(yopRequest.Params)
		log.Log.Infof("yopRequest:%s，yopRequest.ApiUri：%s", string(reqBytes), yopRequest.ApiUri)
		yopResp, err := client.DefaultClient.Request(yopRequest)
		if nil != err {
			// request failed
			log.Log.Errorf("pay_trace: get yop pay Request fail,orderId:%s, err:%v]", orderInfo.OrderId, err)
			return errdef.PAY_Yop_PARAM_FAIL, ""
		}
		//yopResp.Result为请求结果
		res := &yop.PayResp{}
		if err := json.Unmarshal(yopResp.Content, res); err != nil {
			log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", orderInfo.OrderId, res.Result.Message, string(yopResp.Content))
			return errdef.PAY_Yop_PARAM_FAIL, ""
		}
		if res.Result.Code != "00000" {
			log.Log.Errorf("pay_trace: get yop pay params fail, orderId:%s, err:%s,content:%s", orderInfo.OrderId, res.Result.Message, string(yopResp.Content))
			return errdef.PAY_Yop_PARAM_FAIL, ""
		}
		fmt.Printf("unmarshal info:%+v", res)

		passwordUrl = res.Result.CashierUrl
		if err := svc.wallet.SaveYopPayUrl(orderId, passwordUrl); err != nil {
			log.Log.Errorf("wallet_trace: save sande pay url fail, err:%s", err)
		}
	case consts.HUIFU_WALLET: //汇付支付
		cli := huifu.NewHuifuPay(config.Global.HuiFu.Host, config.Global.HuiFu.MerCustID, config.Global.HuiFu.PfxFileName, config.Global.HuiFu.PfxPass, config.Global.HuiFu.CertFile)

		payUrl, err := cli.WalletPay(&mpay.PayReqParam{
			ProductType: nftOrder.ProductType,
			CreateAt:    nftOrder.CreateAt,
			OrderId:     orderId,
			Amount:      totalAmount,
			Extra:       extra,
		}, bind, config.Global.HuiFu.PayFrontUrl, config.Global.HuiFu.PayNotify)
		if err != nil {
			log.Log.Errorf("获取汇付支付链接失败", err)
			return errdef.ERROR, ""
		}
		return errdef.SUCCESS, payUrl
	}
	return errdef.SUCCESS, passwordUrl
}

func (svc *WalletModule) RecordHuiFuCloudAccountInfo(data *huifu.OpenWalletNotify) error {
	if data.AcctId == "" || data.UserCustId == "" {
		log.Log.Errorf("开户失败,参数不全 %#V", "", data)
		return errors.New("参数错误")
	}
	walletInfo, err := svc.wallet.GetWalletByIdentify(consts.HUIFU_WALLET)
	if err != nil {
		log.Log.Errorf("huifu_trace wallet_trace: get wallet by identify fail, err:%s", err)
	}

	if walletInfo == nil {
		log.Log.Errorf("huifu_trace wallet_trace: get wallet info fail, err:%s", err)
	}

	walletId := 0
	if walletInfo != nil {
		walletId = walletInfo.Id
	}

	userId := data.UserId
	bizUserNo := data.UserCustId

	orderId := data.OrderId
	orderNo := data.OrderId

	now := int(time.Now().Unix())
	condition := fmt.Sprintf("wallet_id=%d AND user_id=%s", walletId, userId)
	binding, err := svc.wallet.GetUserBindWalletByCondition(condition)
	if err != nil {
		log.Log.Errorf("huifu_trace wallet_trace: query user bind wallet fail, userId:%s, walletId:%d", userId, walletId)
		return err
	}

	has := true
	if binding == nil {
		log.Log.Errorf("huifu_trace wallet_trace: user not bind sande wallet, userId:%s, walletId:%d", userId, walletId)
		has = false
	}

	if !has {
		bind := &models.UserBindWallet{
			UserId:        userId,
			BizUserNo:     bizUserNo,
			OrderId:       orderId,
			OrderNo:       orderNo,
			WalletId:      walletId,
			MasterAccount: data.AcctId,
			Identifier:    consts.HUIFU_WALLET,
			CreateAt:      now,
			UpdateAt:      now,
			Status:        1,
		}

		affected, err := svc.wallet.RecordUserBindWallet(bind)
		if affected != 1 || err != nil {
			log.Log.Errorf("huifu_trace: record user bind wallet fail, affected:%d, data:%s, err:%s", affected, data, err)
			return errors.New("record user bind wallet fail")
		}
	} else {
		binding.UpdateAt = now
		binding.Status = 1
		binding.BizUserNo = bizUserNo
		binding.OrderId = orderId
		binding.OrderNo = orderNo
		binding.WalletId = walletId
		binding.MasterAccount = data.AcctId
		binding.Identifier = consts.HUIFU_WALLET
		cols := "update_at, status, biz_user_no, order_id, order_no, master_account"
		affected, err := svc.wallet.UpdateUserBindWallet(cols, binding)
		if affected != 1 || err != nil {
			log.Log.Errorf("huifu_trace: update user bind wallet fail, affected:%d, data:%s, err:%s", affected, data, err)
			return errors.New("record user bind wallet fail")
		}
	}

	// 如果是开通新账户 记录每日的开通次数 逻辑限制 每日销户后最多开通两次
	dt := time.Now().Format(consts.FORMAT_DATE)
	if _, err := svc.wallet.RecordOpenWalletTimes(userId, dt); err != nil {
		log.Log.Errorf("huifu_trace: record user open wallet times fail, userId:%s, dt:%s, err:%s", userId, dt, err)
	}
	rawData, _ := json.Marshal(&data)
	detail := &models.HuifuAccountEvents{
		UserId:    userId,
		EventType: "EGISTER_ACCOUNT",
		Event:     string(rawData),
		CreateAt:  now,
	}

	affected, err := svc.wallet.AddHuiFuAccountEvent(detail)
	if affected != 1 || err != nil {
		log.Log.Errorf("huifu_trace: add sande account event fail, affected:%d, data:%s, err:%s", affected, data, err)
		return errors.New("add huifu_trace account event fail")
	}

	return nil
}
