package cbank

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mbank"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/sms"
	"cmart-service/server/util"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"time"
	"fmt"
)

type BankModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	bank       *mbank.BankModel
	sms        *sms.SmsModel
	promotion  *mpromotion.PromotionModel
}

func New(c *gin.Context) BankModule {
	socket := dao.AppEngine.NewSession()
	return BankModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		bank:       mbank.NewBankModel(socket),
		sms:        sms.NewSmsModel(),
		promotion:  mpromotion.NewPromotionModel(socket),
		Engine:     socket,
	}
}

func (svc *BankModule) UserBindBankCard(userId, bankCard, mobileNum, smsCode string) int {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("bank_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS
	}
	
	realInfo, err := svc.user.GetRealAuthInfoByUserId(userId)
	if err != nil {
		log.Log.Errorf("bank_trace: get real auth info fail, userId:%s, err:%s", userId, err)
		return errdef.USER_GET_REAL_INFO_FAIL
	}
	
	if realInfo == nil {
		log.Log.Errorf("bank_trace: user not real auth, userId:%s", userId)
		return errdef.USER_NOT_REAL_AUTH
	}
	
	// 校验手机合法性
	if b := svc.user.CheckCellPhoneNumber(mobileNum); !b {
		log.Log.Errorf("bank_trace: invalid mobile num %v", mobileNum)
		return errdef.USER_INVALID_MOBILE_NUM
	}
	
	condition := fmt.Sprintf("card_num=%s", bankCard)
	bankAccount, err := svc.bank.GetUserBankAccountByCondition(condition)
	if err != nil {
		log.Log.Errorf("bank_trace: get user bank account by condition fail, err:%s", err)
		return errdef.BANK_CARD_BIND_ACCOUNT_FAIL
	}
	
	if bankAccount != nil {
		log.Log.Errorf("bank_trace: bank card already bind, curUid:%s, bindInfo:%+v", userId, bankAccount)
		return errdef.BANK_CARD_ALREADY_BIND
	}
	
	if code := svc.sms.CheckSmsCode(consts.BIND_BANK_ACCOUNT_TYPE, smsCode, mobileNum); code != errdef.SUCCESS {
		return code
	}
	
	resp, err := svc.bank.ValidateBankCard(bankCard, realInfo.IdCard, mobileNum, realInfo.RealName)
	if resp == nil || err != nil {
		log.Log.Errorf("bank_trace: validate bank card fail, userId:%s, bankCard:%s, mobileNum:%s, idCard:%s, realName:%s," +
			" err:%s, resp:%+v", userId, bankCard, mobileNum, realInfo.IdCard, realInfo.RealName, err, resp)
		return errdef.BANK_CARD_VALIDATE_FAIL
	}
	
	if resp.Data.Result != 0 {
		if resp.Data.Result == 1 {
			log.Log.Errorf("bank_trace: bankCard abnormal, userId:%s, bankCard:%s, mobileNum:%s, idCard:%s, realName:%s," +
				" err:%s, resp:%+v", userId, bankCard, mobileNum, realInfo.IdCard, realInfo.RealName, err, resp)
			return errdef.BANK_CARD_INFO_NOT_MATCH
		}
		
		if resp.Data.Result == 2 {
			log.Log.Errorf("bank_trace: bankCard abnormal, userId:%s, bankCard:%s, mobileNum:%s, idCard:%s, realName:%s," +
				" err:%s, resp:%+v", userId, bankCard, mobileNum, realInfo.IdCard, realInfo.RealName, err, resp)
			return errdef.BANK_CARD_STATUS_ABNORMAL
		}
		
		return errdef.BANK_CARD_VALIDATE_FAIL
	}
	
	account := &models.BankAccount{
		UserId: userId,
	}
	
	str, _ := util.JsonFast.MarshalToString(resp.Data.BankInfo)
	now := int(time.Now().Unix())
	account.BankName = resp.Data.BankInfo.Bank
	account.Abbreviation = resp.Data.BankInfo.Abbreviation
	account.BankLogo = resp.Data.BankInfo.Logo
	account.Province = resp.Data.BankInfo.Province
	account.City = resp.Data.BankInfo.City
	account.CardNum = bankCard
	account.Open = realInfo.RealName
	account.MobileNum = mobileNum
	account.Details = str
	account.CreateAt = now
	account.UpdateAt = now
	
	if err := svc.bank.AddUserBankAccount(account); err != nil {
		log.Log.Errorf("bank_trace: add bankCard account fail, userId:%s, bankCard:%s, mobileNum:%s, idCard:%s, realName:%s," +
			" err:%s, resp:%+v", userId, bankCard, mobileNum, realInfo.IdCard, realInfo.RealName, err, resp)
		return errdef.BANK_CARD_BIND_ACCOUNT_FAIL
	}
	
	return errdef.SUCCESS
}

func (svc *BankModule) GetUserBindBankCardList(userId string, page, size int) (int, []*mbank.BankCardInfo) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("bank_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}
	
	offset := (page - 1) * size
	list, err := svc.bank.GetUserBankAccountList(userId, offset, size)
	if err != nil {
		log.Log.Errorf("bank_trace: get user bank account list fail, userId:%s, err:%s", userId, err)
		return errdef.BANK_CARD_BIND_LIST_FAIL, nil
	}
	
	if list == nil {
		return errdef.SUCCESS, []*mbank.BankCardInfo{}
	}
	
	res := make([]*mbank.BankCardInfo, len(list))
	for index, item := range list {
		res[index] = svc.bank.BuildBankCardResp(item)
	}
	
	return errdef.SUCCESS, res
}

func (svc *BankModule) UserWithdrawal(userId, id string, amount int) int {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("bank_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS
	}
	
	condition := fmt.Sprintf("id='%s' and user_id='%s'", id, userId)
	bankAccount, err := svc.bank.GetUserBankAccountByCondition(condition)
	if err != nil || bankAccount == nil {
		log.Log.Errorf("bank_trace: get bank account fail, id:%s, userId:%s, err:%s", id, userId, err)
		return errdef.BANK_CARD_INFO_FAIL
	}
	
	b, err := svc.bank.SetWithdrawalLock(userId)
	if !b || err != nil {
		log.Log.Errorf("bank_trace: set withdrawal lock fail, userId:%s b:%v, err:%s", userId, b, err)
		return errdef.COLLECTION_TRANS_REPEAT_OP
	}
	
	if _, err := svc.bank.SetWithdrawalLockExpire(userId); err != nil {
		log.Log.Errorf("bank_trace: set withdrawal lock expire fail, userId:%s, b:%v, err:%s", userId, b, err)
	}
	
	defer func() {
		if _, err = svc.bank.DelWithdrawalLock(userId); err != nil {
			log.Log.Errorf("bank_trace: del withdrawal lock fail,userId:%s, err:%s", userId, err)
		}
	}()
	
	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("bank_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}
	
	affected, err := svc.promotion.UpdateUserBalance(amount * 10000 * -1,0, userId)
	if err != nil {
		log.Log.Errorf("bank_trace: update user balance fail, userId:%s, err:%s", userId, err)
		svc.Engine.Rollback()
		return errdef.BANK_WITHDRAWAL_FAIL
	}
	
	if affected != 1 {
		log.Log.Errorf("bank_trace: update user balance fail, userId:%s, err:%s", userId, err)
		svc.Engine.Rollback()
		return errdef.BANK_BALANCE_NOT_ENOUGH
	}
	
	now := time.Now()
	tm := int(now.Unix())
	taskId := int(util.GetXID())
	info := &models.CashWithdrawalRecord{
		UserId: userId,
		Amount: amount,
		BankName: bankAccount.BankName,
		CardNum: bankAccount.CardNum,
		Open: bankAccount.Open,
		MobileNum: bankAccount.MobileNum,
		BankAccountId: bankAccount.Id,
		CreateAt: tm,
		UpdateAt: tm,
		DateInfo: now.Format(consts.FORMAT_DATE),
		TaskId: taskId,
	}
	
	balance, err := svc.promotion.GetUserBalance(userId)
	if err != nil {
		log.Log.Errorf("bank_trace: get user balance fail, userId:%s, err:%s", userId, err)
	}
	
	if balance != nil {
		info.CurBalance = int(float64(balance.Balance)/1e4)
	}
	
	affected, err = svc.promotion.AddUserWithdrawalRecord(info)
	if err != nil {
		log.Log.Errorf("bank_trace: add user withdrawal record fail, info:%+v, err:%s", info, err)
		svc.Engine.Rollback()
		return errdef.BANK_ADD_WITHDRAWAL_RECORD_FAIL
	}
	
	svc.Engine.Commit()
	
	return errdef.SUCCESS
}
