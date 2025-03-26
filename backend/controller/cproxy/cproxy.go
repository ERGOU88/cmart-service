package cproxy

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/mbank"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/mproxy"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/sms"
	"cmart-service/server/util"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strconv"
	"strings"
	"time"
)

type ProxyModule struct {
	context    *gin.Context
	proxy      *mproxy.ProxyModel
	promotion  *mpromotion.PromotionModel
	bank       *mbank.BankModel
	order      *morder.OrderModel
	user       *muser.UserModel
	sms        *sms.SmsModel
	Engine     *xorm.Session
}

func New(c *gin.Context) ProxyModule {
	socket := dao.AppEngine.NewSession()
	return ProxyModule{
		context: c,
		proxy:   mproxy.NewProxyModel(socket),
		promotion: mpromotion.NewPromotionModel(socket),
		bank:    mbank.NewBankModel(socket),
		order:   morder.NewOrderModel(socket),
		user:    muser.NewUserModel(socket),
		sms:     sms.NewSmsModel(),
		Engine:  socket,
	}
}

func (svc *ProxyModule) AddProxy(params *models.Proxy) int {
	if params.Level != 3 {
		if params.Rate <= 0 || params.Rate > 10000{
			log.Log.Errorf("proxy_trace: invalid rate, params:%+v", params)
			return errdef.INVALID_PARAMS
		}
	}

	// 校验手机合法性
	if b := svc.user.CheckCellPhoneNumber(params.MobileNum); !b {
		log.Log.Errorf("proxy_trace: invalid mobile num %v", params.MobileNum)
		return errdef.INVALID_PARAMS
	}
	
	condition := fmt.Sprintf("account='%s'", params.Account)
	proxyInfo, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy info fail, err:%s", err)
		return errdef.PROXY_INFO_FAIL
	}
	
	if proxyInfo != nil {
		log.Log.Errorf("proxy_trace: proxy already exists, account:%s", params.Account)
		return errdef.PROXY_ALREADY_EXISTS
	}

	//platformRate := 10000 - rate
	//rateInfo := []int{rate, platformRate}
	//rateStr, _ := util.JsonFast.MarshalToString(rateInfo)
	// 1为添加总代
	params.TopAccount = params.Account
	if params.Level != 1 {
		account := jwt.GetUserInfo(svc.context, consts.USER_NAME)
		if account == "" {
			log.Log.Error("proxy_trace: get proxy account fail")
			return errdef.ERROR
		}

		condition := fmt.Sprintf("account='%s'", account)
		proxy, err := svc.proxy.GetProxyInfo(condition)
		if err != nil {
			log.Log.Errorf("proxy_trace: get proxy info fail, err:%s", err)
			return errdef.PROXY_INFO_FAIL
		}

		if proxy == nil {
			log.Log.Errorf("proxy_trace: proxy not found, proxy:%+v", proxy)
			return errdef.PROXY_NOT_FOUND
		}

		if proxy.Status != 0 {
			log.Log.Errorf("proxy_trace: proxy has forbid, proxy:%+v, status:%d", proxy, proxy.Status)
			return errdef.PROXY_STATUS_FORBID
		}

		if params.Level != proxy.Level + 1 || proxy.Level == 3 {
			log.Log.Errorf("proxy_trace: invalid proxy level, params.level:%d, proxy.level:%d", params.Level, proxy.Level)
			return errdef.INVALID_PARAMS
		}

		params.ParentAccount = proxy.Account
		params.Level = proxy.Level+1
		if params.Level == 2 {
			params.TopAccount = proxy.Account
		}

		if params.Level == 3 {
			params.TopAccount = proxy.TopAccount
			if params.Rate > 0 {
				log.Log.Errorf("proxy_trace: invalid rate, account:%s, rate:%d", proxy.Account, params.Rate)
				return errdef.INVALID_PARAMS
			}
		}

		if proxy.Rate - params.Rate < 0 {
			log.Log.Errorf("proxy_trace: invalid proxy rate, proxy.Rate:%d, params.Rate:%d", proxy.Rate, params.Rate)
			return errdef.INVALID_PARAMS
		}
	}

	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("proxy_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	now := int(time.Now().Unix())
	params.CreateAt = now
	params.UpdateAt = now
	//params.ShareCode = util.GenProxyShareCode()
	params.ShareCode = svc.proxy.GetProxyShareCode()
	params.Password = util.Md5String(fmt.Sprintf("%s%s", params.Password, params.ShareCode))
	affected, err := svc.proxy.AddProxy(params)
	if affected != 1 || err != nil {
		log.Log.Errorf("proxy_trace: add proxy fail, params:%+v, err:%s", params, err)
		svc.Engine.Rollback()
		return errdef.PROXY_ADD_FAIL
	}

	affected, err = svc.proxy.AddProxyBalance(params.Account, 0, 0)
	if affected != 1 || err != nil {
		log.Log.Errorf("proxy_trace: add proxy balance fail, params:%+v, err:%s", params, err)
		svc.Engine.Rollback()
		return errdef.PROXY_ADD_BALANCE_FAIL
	}

	svc.Engine.Commit()
	return errdef.SUCCESS
}

func (svc *ProxyModule) ProxyLogin(params *mproxy.ProxyLoginParam) (int, string, *models.Proxy) {
	condition := fmt.Sprintf("account='%s'", params.Account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy info fail, account:%s, err:%s", params.Account, err)
		return errdef.PROXY_INFO_FAIL, "", nil
	}

	if proxy == nil {
		log.Log.Errorf("proxy_trace: proxy not found, account:%s", params.Account)
		return errdef.PROXY_NOT_FOUND, "", nil
	}

	if b := util.VerifyCaptcha(params.Id, strings.ToLower(params.Code)); !b {
		log.Log.Errorf("admin_trace: verify captCha fail, bool:%v", b)
		return errdef.ADMIN_VERIFY_CODE_FAIL, "", nil
	}

	if util.Md5String(fmt.Sprintf("%s%s", params.Password, proxy.ShareCode)) != proxy.Password {
		return errdef.PROXY_LOGIN_FAIL, "", nil
	}

	code, token :=  svc.GenProxyJwt(proxy.Account, proxy.Id, proxy.Level)
	return code, token, proxy
}

func (svc *ProxyModule) GenProxyJwt(account string, id, level int) (int, string) {
	jwtInfo :=  make([]jwt.JwtInfo, 0)
	jwtInfo = append(jwtInfo, jwt.JwtInfo{Key: consts.USER_NAME, Val: account},
		jwt.JwtInfo{Key: consts.EXPIRE, Val: time.Now().Add(time.Hour * 2).Unix()},
		jwt.JwtInfo{Key: consts.IDENTIFY, Val: fmt.Sprint(id)},
		jwt.JwtInfo{Key: consts.PROXY_LEVEL, Val: fmt.Sprint(level)})

	token, err := jwt.GenerateJwt(svc.context, jwtInfo)
	if err != nil {
		return errdef.ERROR, ""
	}

	return errdef.SUCCESS, token
}

func (svc *ProxyModule) GetProxyProfitList(account, orderUid, orderId, minDate, maxDate, profitType string, page, size int) ([]*mproxy.PromotionProfitRecord, int64, int64, int) {
	offset := (page - 1) * size
	list, err := svc.proxy.GetProxyProfitListByCondition("", orderUid, orderId, minDate, maxDate, profitType, offset, size)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy profit list by condition fail, err:%s", err)
		return nil, 0, 0, errdef.PROXY_PROFIT_FAIL
	}

	if list == nil {
		return []*mproxy.PromotionProfitRecord{}, 0, 0, errdef.SUCCESS
	}

	for _, item := range list {
		condition := fmt.Sprintf("account='%s'", item.UserId)
		proxy, err := svc.proxy.GetProxyInfo(condition)
		if err != nil {
			log.Log.Errorf("proxy_trace: get proxy info fail, err:%s", err)
		}

		if proxy != nil {
			item.Name = proxy.Name
		}
	}

	stat, err := svc.proxy.GetTotalProfitByUser("", profitType, minDate, maxDate)
	if err != nil {
		log.Log.Errorf("proxy_trace: get total profit by user fail, err:%s", err)
	}

	var total int64
	var totalProfit int64
	if stat != nil {
		total = stat.Count
		totalProfit = stat.Profit
	}


	return list, total, totalProfit, errdef.SUCCESS
}

func (svc *ProxyModule) ProxyWithdrawal(account string, params *mproxy.ProxyWithdrawal) int {
	if config.Global.Mode == string(consts.ModeProd) {
		if params.Amount < 10000 {
			log.Log.Errorf("proxy_trace: invalid amount, params:%+v", params)
			return errdef.PROXY_INVALID_AMOUNT
		}
	}

	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if proxy == nil {
		log.Log.Errorf("proxy_trace: user not found, account:%s", account)
		return errdef.PROXY_NOT_FOUND
	}

	if proxy.Status != 0 {
		log.Log.Errorf("proxy_trace: proxy has forbid, account:%s", proxy.Account)
		return errdef.PROXY_HAS_FORBID
	}

	// 校验手机验证码
	if syscode := svc.sms.CheckSmsCode(consts.PROXY_WITHDRAWAL_TYPE, params.SmsCode, proxy.MobileNum); syscode != errdef.SUCCESS {
		log.Log.Errorf("proxy_trace: check sms code fail, account:%s, err:%s", account, err)
		return syscode
	}

	b, err := svc.bank.SetWithdrawalLock(account)
	if !b || err != nil {
		log.Log.Errorf("proxy_trace: set withdrawal lock fail, account:%s b:%v, err:%s", account, b, err)
		return errdef.ERROR
	}

	if _, err := svc.bank.SetWithdrawalLockExpire(account); err != nil {
		log.Log.Errorf("proxy_trace: set withdrawal lock expire fail, account:%s, b:%v, err:%s", account, b, err)
	}

	defer func() {
		if _, err = svc.bank.DelWithdrawalLock(account); err != nil {
			log.Log.Errorf("proxy_trace: del withdrawal lock fail,account:%s, err:%s", account, err)
		}
	}()

	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("proxy_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	affected, err := svc.proxy.UpdateProxyBalance(params.Amount * 10000 * -1,0, account)
	if err != nil {
		log.Log.Errorf("bank_trace: update user balance fail, account:%s, err:%s", account, err)
		svc.Engine.Rollback()
		return errdef.PROXY_WITHDRAWAL_FAIL
	}

	if affected != 1 {
		log.Log.Errorf("bank_trace: update user balance fail, account:%s, err:%s", account, err)
		svc.Engine.Rollback()
		return errdef.PROXY_BALANCE_NOT_ENOUGH
	}

	now := time.Now()
	tm := int(now.Unix())
	taskId := int(util.GetXID())
	info := &models.CashWithdrawalRecord{
		UserId:        account,
		Amount:        params.Amount,
		BankName:      params.BankName,
		CardNum:       params.CardNum,
		Open:          params.Open,
		MobileNum:     proxy.MobileNum,
		BankAccountId: 0,
		CreateAt:      tm,
		UpdateAt:      tm,
		DateInfo:      now.Format(consts.FORMAT_DATE),
		TaskId:        taskId,
		CashType:      1,
	}

	balance, err := svc.proxy.GetProxyBalance(account)
	if err != nil {
		log.Log.Errorf("bank_trace: get proxy balance fail, account:%s, err:%s", account, err)
	}

	if balance != nil {
		info.CurBalance = int(float64(balance.Balance)/1e4)
	}

	affected, err = svc.promotion.AddUserWithdrawalRecord(info)
	if err != nil {
		log.Log.Errorf("bank_trace: add user withdrawal record fail, info:%+v, err:%s", info, err)
		svc.Engine.Rollback()
		return errdef.PROXY_ADD_WITHDRAWAL_RECORD_FAIL
	}

	svc.Engine.Commit()

	return errdef.SUCCESS
}


func (svc *ProxyModule) ProxyChangePwd(account string, params *mproxy.ChangePwdParam) int {
	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		return errdef.PROXY_INFO_FAIL
	}

	if proxy == nil {
		return errdef.PROXY_NOT_FOUND
	}

	if proxy.Status != 0 {
		return errdef.PROXY_HAS_FORBID
	}

	if proxy.Password != util.Md5String(fmt.Sprintf("%s%s", params.OldPwd, proxy.ShareCode)) {
		return errdef.PROXY_OLD_PWD_NOT_MATCH
	}

	newPwd := util.Md5String(fmt.Sprintf("%s%s", params.NewPwd, proxy.ShareCode))
	if proxy.Password == newPwd {
		return errdef.PROXY_NEW_PWD_NOT_CHANGE
	}

	proxy.Password = newPwd
	proxy.UpdateAt = int(time.Now().Unix())
	affected, err := svc.proxy.UpdateProxyInfo(condition, "password, update_at", proxy)
	if affected != 1 || err != nil {
		log.Log.Errorf("proxy_trace: update proxy info fail, account:%s, err:%s", account, err)
		return errdef.PROXY_CHANGE_PWD_FAIL
	}

	return errdef.SUCCESS
}

func (svc *ProxyModule) ProxyProfitList(account, orderUid, orderId, minDate, maxDate string, page, size int) (int, int64, []*mproxy.PromotionProfitRecord) {
	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		return errdef.PROXY_INFO_FAIL, 0, nil
	}

	if proxy == nil {
		return errdef.PROXY_NOT_FOUND, 0, nil
	}

	if proxy.Status != 0 {
		return errdef.PROXY_HAS_FORBID, 0, nil
	}

	offset := (page - 1) * size
	list, err := svc.proxy.GetProxyProfitListByCondition(account, orderUid, orderId, minDate, maxDate, "1", offset, size)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy profit list fail, err:%s", err)
		return errdef.PROXY_PROFIT_FAIL, 0, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, 0, []*mproxy.PromotionProfitRecord{}
	}

	//for _, item := range list {
	//	condition := fmt.Sprintf("account='%s'", item.UserId)
	//	proxy, err := svc.proxy.GetProxyInfo(condition)
	//	if err != nil {
	//		log.Log.Errorf("proxy_trace: get proxy info fail, err:%s", err)
	//	}
	//
	//	if proxy != nil {
	//		item.Name = proxy.Name
	//	}
	//}

	total, err := svc.proxy.GetProxyProfitTotalByCondition(account, orderUid, orderId, minDate, maxDate, "1")
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy profit total by condition fail, account:%s, err:%s", account, err)
	}

	return errdef.SUCCESS, total, list
}

func (svc *ProxyModule) ProxyUserList(account, uid, minDate, maxDate, inviteType string, page, size int) (int, int64, []*mproxy.ProxyUserInfo) {
	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		return errdef.PROXY_INFO_FAIL, 0, nil
	}

	if proxy == nil {
		return errdef.PROXY_NOT_FOUND, 0, nil
	}

	if proxy.Status != 0 {
		return errdef.PROXY_HAS_FORBID, 0, nil
	}

	switch proxy.Level {
	// 总代查看所有代理的用户数据
	case 1:
		condition = fmt.Sprintf("top_account='%s'", account)
	// 2级代查看3级代及自己所拉的用户数据
	case 2:
		condition = fmt.Sprintf("parent_account='%s'", account)
	// 3级代查看自己所拉用户的数据
	case 3:
		condition = fmt.Sprintf("account='%s'", account)

	default:
		return errdef.INVALID_PARAMS, 0, nil
	}

	accounts, err := svc.proxy.GetAllProxyAccountByCondition(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get all proxy account fail, topAccount:%s, err:%s", proxy.TopAccount, err)
	}

	if proxy.Level == 2 {
		accounts = append(accounts, proxy.Account)
	}

	if len(accounts) > 0 {
		accountIds := "'" + strings.Join(accounts, "','") + "'"
		offset := (page - 1) * size
		list, total, err := svc.proxy.GetProxyUserList(accountIds, uid, minDate, maxDate, inviteType, offset, size)
		if err != nil {
			log.Log.Errorf("proxy_trace: get proxy user list fail, err:%s", err)
			return errdef.PROXY_USER_LIST_FAIL, 0, []*mproxy.ProxyUserInfo{}
		}

		if len(list) == 0 {
			return errdef.SUCCESS, 0, []*mproxy.ProxyUserInfo{}
		}

		for _, item := range list {
			totalAmount, err := svc.order.GetSalesByUserIdV2(item.InviteeId)
			if err != nil {
				log.Log.Errorf("proxy_trace: get sales by userId fail, userId:%s, err:%s", item.InviteeId, err)
			}

			user := svc.user.FindUserByUserid(item.InviteeId)
			if user != nil {
				item.NickName = user.NickName
			}

			item.Sales = fmt.Sprintf("%.2f", float64(totalAmount)/100)
		}

		return errdef.SUCCESS, total, list
	}



	//offset := (page - 1) * size
	//list, total, err := svc.proxy.GetProxyUserList(account, uid, minDate, maxDate, inviteType, offset, size)
	//if err != nil {
	//	log.Log.Errorf("proxy_trace: get proxy user list fail, err:%s", err)
	//	return errdef.PROXY_USER_LIST_FAIL, 0, []*mproxy.ProxyUserInfo{}
	//}
	//
	//if len(list) == 0 {
	//	return errdef.SUCCESS, 0, []*mproxy.ProxyUserInfo{}
	//}
	//
	//for _, item := range list {
	//	totalAmount, err := svc.order.GetSalesByUserId(item.InviteeId)
	//	if err != nil {
	//		log.Log.Errorf("proxy_trace: get sales by userId fail, userId:%s, err:%s", item.InviteeId, err)
	//	}
	//
	//	user := svc.user.FindUserByUserid(item.InviteeId)
	//	if user != nil {
	//		item.NickName = user.NickName
	//	}
	//
	//	item.Sales = fmt.Sprintf("%.2f", float64(totalAmount)/100)
	//}

	return errdef.SUCCESS, 0, []*mproxy.ProxyUserInfo{}
}

// 获取代理列表
func (svc *ProxyModule) GetProxyList(account, level, searchType, keyword string, page, size int) (int, int64, []*mproxy.ProxyDetail) {
	log.Log.Infof("account:%s, level:%s", account, level)
	offset := (page - 1) * size
	condition := ""
	switch level {
	// 平台查看总代
	case "":
		condition = "level=1"
		if searchType != "" && keyword != "" {
			condition = fmt.Sprintf("level=1 AND %s='%s'", searchType, keyword)
		}
	// 总代查看2级代
	case "1":
		condition = fmt.Sprintf("parent_account='%s'", account)
		if searchType != "" && keyword != "" {
			condition = fmt.Sprintf("parent_account='%s' AND %s='%s'", account, searchType, keyword)
		}
	// 2级代查看3级代
	case "2":
		condition = fmt.Sprintf("parent_account='%s'", account)
		if searchType != "" && keyword != "" {
			condition = fmt.Sprintf("parent_account='%s' AND %s='%s'", account, searchType, keyword)
		}
	// 总代查看未设置收益点位的三级代理
	case "4":
		condition = fmt.Sprintf("top_account='%s' AND rate=0", account)
		if searchType != "" && keyword != "" {
			condition = fmt.Sprintf("top_account='%s' AND rate=0 AND %s='%s'", account, searchType, keyword)
		}

	case "3":
		return errdef.INVALID_PARAMS, 0, nil
	}

	list, err := svc.proxy.GetProxyList(condition, offset, size)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy list fail, err:%s", err)
		return errdef.PROXY_LIST_FAIL, 0, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, 0, []*mproxy.ProxyDetail{}
	}

	total, err := svc.proxy.GetProxyTotal(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy total fail, condition:%s, err:%s", condition, err)
	}

	res := make([]*mproxy.ProxyDetail, len(list))
	date := time.Now().Format(consts.FORMAT_DATE)
	for index, proxy := range list {
		info := &mproxy.ProxyDetail{
			Id:   proxy.Id,
			Account: proxy.Account,
			Name: proxy.Name,
			RealName: proxy.RealName,
			ParentAccount: proxy.ParentAccount,
			Status: proxy.Status,
			ShareCode: proxy.ShareCode,
			Level: proxy.Level,
			CreateAt: proxy.CreateAt,
			Rate: proxy.Rate,
			TopAccount: proxy.TopAccount,
			MobileNum: util.HideMobileNum(proxy.MobileNum),
		}

		switch level {
		case "":
			condition = fmt.Sprintf("top_account='%s'", proxy.TopAccount)
		// 总代查看2级代
		case "1":
			condition = fmt.Sprintf("parent_account='%s'", proxy.Account)
		// 2级代查看3级代
		case "2":
			condition = fmt.Sprintf("account='%s'", proxy.Account)
		}

		accounts, err := svc.proxy.GetAllProxyAccountByCondition(condition)
		if err != nil {
			log.Log.Errorf("proxy_trace: get all proxy account fail, topAccount:%s, err:%s", proxy.TopAccount, err)
		}

		if proxy.Level == 2 {
			accounts = append(accounts, proxy.Account)
		}

		log.Log.Infof("accounts:%s", accounts)
		if len(accounts) > 0 {
			accountIds := "'" + strings.Join(accounts, "','") + "'"
			infos, err := svc.proxy.GetSalesByProxy(accountIds, date, date)
			if err != nil {
				log.Log.Errorf("proxy_trace: get profit and sales by proxy fail, accounts:%+v, err:%s", accounts, err)
			}

			log.Log.Infof("infos:%+v", infos)

			if len(infos) == 1 {
				info.DailySales = infos[0].Sum
				info.DailyNetSales = infos[0].SumNetSales
			}

			profit, err := svc.proxy.GetProfitByProxy(proxy.Account, date, date)
			if err != nil {
				log.Log.Errorf("proxy_trace: get profit by proxy fail, account:%s", proxy.Account)
			}

			log.Log.Infof("profit:%+v", profit)

			if len(profit) == 1 {
				info.DailyProfit = profit[0].Profit
			}

			total, err := svc.proxy.GetNewUserByProxy(accountIds, date, date)
			if err != nil {
				log.Log.Errorf("proxy_trace: get new user by proxy fail, account:%+v, err:%s", accounts, err)
			}

			if total != nil {
				info.DailyNewUsers = total[0].Count
			}

			totalInfos, err := svc.proxy.GetSalesByProxy(accountIds, "", "")
			if err != nil {
				log.Log.Errorf("proxy_trace: get total profit and sales by proxy fail, accounts:%+v, err:%s", accounts, err)
			}

			if len(totalInfos) == 1 {
				info.TotalSales = totalInfos[0].Sum
				info.TotalNetSales = totalInfos[0].SumNetSales
			}

			totalProfit, err := svc.proxy.GetProfitByProxy(proxy.Account, "",  "")
			if err != nil {
				log.Log.Errorf("proxy_trace: get profit by proxy fail, account:%s", proxy.Account)
			}

			if len(totalProfit) == 1 {
				info.TotalProfit = totalProfit[0].Profit
			}

			totalUser, err := svc.proxy.GetNewUserByProxy(accountIds, "", "")
			if err != nil {
				log.Log.Errorf("proxy_trace: get new user by proxy fail, account:%+v, err:%s", accounts, err)
			}

			if len(totalUser) == 1 {
				info.TotalNewUsers = totalUser[0].Count
			}
		}

		res[index] = info
	}

	return errdef.SUCCESS, total, res
}

func (svc *ProxyModule) GetProxyStat(account, level string) (int, *mproxy.ProxyStat) {
	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy info fail, account:%s, err:%s", account, err)
		return errdef.PROXY_INFO_FAIL, nil
	}

	if proxy == nil {
		log.Log.Errorf("proxy_trace: proxy not found, account:%s", account)
		return errdef.PROXY_NOT_FOUND, nil
	}

	switch level {
	// 总代查看
	case "1":
		condition = fmt.Sprintf("top_account='%s'", account)
	// 2级代查看
	case "2":
		condition = fmt.Sprintf("parent_account='%s'", account)
	// 3级代查看
	case "3":
		condition = fmt.Sprintf("account='%s'", account)
	default:
		return errdef.INVALID_PARAMS, nil
	}


	date := time.Now().Format(consts.FORMAT_DATE)

	info := &mproxy.ProxyStat{
		Id:   proxy.Id,
		Account: proxy.Account,
		Name: proxy.Name,
		RealName: proxy.RealName,
		ParentAccount: proxy.ParentAccount,
		Status: proxy.Status,
		ShareCode: proxy.ShareCode,
		Level: proxy.Level,
		CreateAt: proxy.CreateAt,
		Rate: proxy.Rate,
		TopAccount: proxy.TopAccount,
		Date: date,
	}

	balance, err := svc.proxy.GetProxyBalance(account)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy balance fail, account:%s, err:%s", account, err)
	}

	if balance != nil {
		info.Balance = int(balance.Balance)
		info.Total = int(balance.Total)
	}

	accounts, err := svc.proxy.GetAllProxyAccountByCondition(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get all proxy account fail, topAccount:%s, err:%s", proxy.TopAccount, err)
	}

	if level == "2" {
		accounts = append(accounts, account)
	}


	if len(accounts) > 0 {
		accountIds := "'" + strings.Join(accounts, "','") + "'"
		log.Log.Infof("accountIds:%s", accountIds)
		dailySales, err := svc.proxy.GetSalesByProxy(accountIds, date, date)
		if err != nil {
			log.Log.Errorf("proxy_trace: get profit and sales by proxy fail, accounts:%+v, err:%s", accounts, err)
		}

		profit, err := svc.proxy.GetProfitByProxy(account, date, date)
		if err != nil {
			log.Log.Errorf("proxy_trace: get profit by proxy fail, account:%s", account)
		}

		if len(profit) == 1 {
			info.DailyProfit = profit[0].Profit
		}

		log.Log.Infof("accountIds:%s", accountIds)

		if len(dailySales) == 1 {
			info.DailySales = dailySales[0].Sum
			info.DailyNetSales = dailySales[0].SumNetSales
		}

		totalInfos, err := svc.proxy.GetSalesByProxy(accountIds, "", "")
		if err != nil {
			log.Log.Errorf("proxy_trace: get total profit and sales by proxy fail, accounts:%+v, err:%s", accounts, err)
		}

		if len(totalInfos) == 1 {
			info.TotalSales = totalInfos[0].Sum
			info.TotalNetSales = totalInfos[0].SumNetSales
		}

		totalProfit, err := svc.proxy.GetProfitByProxy(accountIds, "",  "")
		if err != nil {
			log.Log.Errorf("proxy_trace: get profit by proxy fail, account:%s", accountIds)
		}

		if len(totalProfit) == 1 {
			info.TotalProfit = totalProfit[0].Profit
		}

		dailyTotal, err := svc.proxy.GetNewUserByProxy(accountIds, date, date)
		if err != nil {
			log.Log.Errorf("proxy_trace: get new user by proxy fail, account:%+v, err:%s", accounts, err)
		}

		if dailyTotal != nil {
			info.DailyNewUsers = dailyTotal[0].Count
		}

		total, err := svc.proxy.GetNewUserByProxy(accountIds, "", "")
		if err != nil {
			log.Log.Errorf("proxy_trace: get new user by proxy fail, account:%+v, err:%s", accounts, err)
		}

		if len(total) == 1 {
			info.TotalNewUsers = total[0].Count
		}
	}


	return errdef.SUCCESS, info
}

func (svc *ProxyModule) GetProxyStatCurve(account, level string, queryMinDate, queryMaxDate string) (int, mproxy.ProxyHomePageInfo) {
	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy info fail, account:%s, err:%s", account, err)
		return errdef.PROXY_INFO_FAIL, mproxy.ProxyHomePageInfo{}
	}

	if proxy == nil {
		log.Log.Errorf("proxy_trace: proxy not found, account:%s", account)
		return errdef.PROXY_NOT_FOUND, mproxy.ProxyHomePageInfo{}
	}

	switch level {
	// 总代查看
	case "1":
		condition = fmt.Sprintf("top_account='%s'", account)
	// 2级代查看
	case "2":
		condition = fmt.Sprintf("parent_account='%s'", account)
	// 3级代查看
	case "3":
		condition = fmt.Sprintf("account='%s'", account)
	default:
		return errdef.INVALID_PARAMS, mproxy.ProxyHomePageInfo{}
	}

	days := 7
	minDate := time.Now().AddDate(0, 0, -days).Format(consts.FORMAT_DATE)
	maxDate := time.Now().Format(consts.FORMAT_DATE)
	if queryMinDate != "" && queryMaxDate != "" {
		minDate = queryMinDate
		maxDate = queryMaxDate
		min, err := time.Parse(consts.FORMAT_DATE, queryMinDate)
		if err != nil {
			log.Log.Errorf("stat_trace: time.Parse fail, err:%s", err)
			return errdef.ERROR, mproxy.ProxyHomePageInfo{}
		}

		max, err := time.Parse(consts.FORMAT_DATE, queryMaxDate)
		if err != nil {
			log.Log.Errorf("stat_trace: time.Parse fail, err:%s", err)
			return errdef.ERROR, mproxy.ProxyHomePageInfo{}
		}

		days = util.GetDiffDays(max, min)
		log.Log.Infof("##########days:%d", days)
	}

	stat := mproxy.ProxyHomePageInfo{}

	accounts, err := svc.proxy.GetAllProxyAccountByCondition(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get all proxy account fail, topAccount:%s, err:%s", proxy.TopAccount, err)
	}

	if level == "2" {
		accounts = append(accounts, account)
	}

	if len(accounts) > 0 {

		accountIds := "'" + strings.Join(accounts, "','") + "'"
		salesCurve, err := svc.proxy.GetSalesByProxy(accountIds, minDate, maxDate)
		if err != nil {
			log.Log.Errorf("proxy_trace: get profit and sales by proxy fail, accounts:%+v, err:%s", accounts, err)
		}

		log.Log.Infof("saleCurve:%+v", salesCurve)

		profitCurve, err :=  svc.proxy.GetProfitByProxy(account, minDate, maxDate)
		if err != nil {
			log.Log.Errorf("proxy_trace: get profit by proxy fail, account:%s", account)
		}

		stat.ProfitList = svc.ResultInfoByDate(profitCurve, days, maxDate)
		stat.SalesList = svc.ResultInfoByDate(salesCurve, days, maxDate)

		userCurve, err := svc.proxy.GetNewUserByProxy(accountIds, minDate, maxDate)
		if err != nil {
			log.Log.Errorf("proxy_trace: get new user by proxy fail, account:%+v, err:%s", accounts, err)
		}

		stat.NewUserList = svc.ResultInfoByDate(userCurve, days, maxDate)
	}


	return errdef.SUCCESS, stat
}

func (svc *ProxyModule) ResultInfoByDate(data []*mproxy.Stat, days int, maxDate string) map[string]interface{} {
	mapList := make(map[string]interface{})
	max, err := time.Parse(consts.FORMAT_DATE, maxDate)
	if err != nil {
		return nil
	}

	for i := 0; i <= days; i++ {
		date := max.AddDate(0, 0, -i).Format("2006-01-02")
		for _, v := range data {
			if v.Dt == date {
				mapList[date] = v
			}
		}

		if _, ok := mapList[date]; !ok {
			mapList[date] = &mproxy.Stat{
				Sum: 0,
				SumNetSales: 0,
				Profit: 0,
				Count: 0,
				Avg: 0,
			}
		}
	}

	return mapList
}

// 代理获取提现验证码
func (svc *ProxyModule) ProxyWithdrawalSmsCode(account, sendType string) int {
	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		return errdef.INVALID_PARAMS
	}

	if proxy == nil {
		log.Log.Errorf("proxy_trace: get proxy fail, account:%s, err:%s", account, err)
		return errdef.PROXY_NOT_FOUND
	}

	if proxy.Status != 0 {
		log.Log.Errorf("proxy_trace: proxy has forbid, account:%s", account)
		return errdef.PROXY_HAS_FORBID
	}

	if proxy.MobileNum == "" {
		log.Log.Errorf("proxy_trace: get proxy mobile fail, account:%s, err:%s", account, err)
		return errdef.PROXY_INFO_FAIL
	}

	return svc.SendSmsCode(proxy.MobileNum, sendType)
}

// 发送短信验证码
func (svc *ProxyModule) SendSmsCode(mobileNum, sendType string) int {
	types, err := strconv.Atoi(sendType)
	if err != nil || types <=0 {
		return errdef.INVALID_PARAMS
	}
	// 校验手机合法性
	if b := svc.user.CheckCellPhoneNumber(mobileNum); !b {
		log.Log.Errorf("sms_trace: invalid mobile num %v", mobileNum)
		return errdef.INVALID_PARAMS
	}

	// 获取短信模版
	//mod := svc.sms.GetSendMod(params.SendType)
	//if mod == "" {
	//	log.Log.Error("sms_trace: invalid send type" )
	//	return errdef.SMS_CODE_INVALID_SEND_TYPE
	//}

	// 获取当前手机号发送的短信验证码次数
	limitNum, err := svc.sms.GetSendSmsLimitNum(mobileNum)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("sms_trace: get send sms limit num err:%s", err)
		return errdef.ERROR
	}

	var newDay bool
	// 限制短信次数的key不存在 则表示为新的一天
	if err != nil && err == redis.ErrNil {
		newDay = true
	}

	// 最多一天内十条 todo: 需改回限制10条
	if limitNum >= consts.SMS_INTERVAL_NUM {
		log.Log.Errorf("sms_trace: send sms code interval, mobileNum:%s", mobileNum)
		return errdef.SMS_CODE_INTERVAL_ERROR
	}

	// 是否已过重发验证码的间隔时间 sendType 1为 账号登录/注册
	ok, err := svc.sms.HasSmsIntervalPass(sendType, mobileNum)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("sms_trace: has sms interval pass err:%s", err)
		return errdef.SMS_CODE_SEND_FAIL
	}

	if ok {
		return errdef.SMS_CODE_INTERVAL_SHORT
	}

	// 获取reids存储的验证码
	code, err := svc.sms.GetSmsCodeByRds(sendType, mobileNum)
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("sms_trace: get sms code by redis err:%s", err)
		return errdef.SMS_CODE_SEND_FAIL
	}

	// 重新获取验证码 并存储到redis
	code = svc.sms.GetSmsCode()
	if err := svc.sms.SaveSmsCodeByRds(sendType, mobileNum, code); err != nil {
		log.Log.Errorf("sms_trace: save sms code by redis err:%s", err)
		return errdef.SMS_CODE_SEND_FAIL
	}

	// 发送短信验证码
	//err, sysCode := svc.sms.SendSms([]string{mobileNum}, []string{code}, sendType)
	//if err != nil {
	//	log.Log.Errorf("sms_trace: send sms code err:%s", err)
	//	return sysCode
	//}
	err, sysCode := svc.sms.Send(mobileNum, sendType, []string{code, "5"})
	if err != nil {
		log.Log.Errorf("sms_trace: send sms code err:%s", err)
		return sysCode
	}

	// 重发验证码的限制时间
	if err := svc.sms.SetSmsIntervalTm(sendType, mobileNum); err != nil {
		log.Log.Errorf("sms_trace: set sms interval tm err:%s", err)
		return errdef.ERROR
	}

	// 记录发送验证码的次数
	if err := svc.sms.IncrSendSmsNum(mobileNum); err != nil {
		log.Log.Errorf("sms_trace: incr send sms code num err:%s", err)
		return errdef.ERROR
	}

	// 新的一天 给记录每日短信数量的key过期时间
	if newDay {
		if _, err := svc.sms.SetSmsIntervalExpire(mobileNum); err != nil {
			log.Log.Errorf("sms_trace: set sms interval expire err:%s", err)
		}
	}

	return errdef.SUCCESS
}

func (svc *ProxyModule) SetProxyRate(account string, params *mproxy.SetProxyRateParam) (int, int) {
	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		return errdef.INVALID_PARAMS, 0
	}

	if proxy == nil {
		log.Log.Errorf("proxy_trace: get proxy fail, account:%s, err:%s", account, err)
		return errdef.PROXY_NOT_FOUND, 0
	}

	if proxy.Status != 0 {
		log.Log.Errorf("proxy_trace: proxy has forbid, account:%s", account)
		return errdef.PROXY_HAS_FORBID, 0
	}

	if proxy.Level != 1 {
		log.Log.Errorf("proxy_trace: proxy no permission, proxy:%+v", proxy)
		return errdef.PROXY_NO_PERMISSION, 0
	}

	condition = fmt.Sprintf("account='%s' AND top_account='%s' AND level=3", params.Account, proxy.Account)
	subProxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy info fail, err:%s", err)
		return errdef.INVALID_PARAMS, 0
	}

	if subProxy == nil {
		log.Log.Errorf("proxy_trace: sub proxy not found, account:%s", params.Account)
		return errdef.PROXY_NOT_FOUND, 0
	}

	if subProxy.Rate > 0 {
		log.Log.Errorf("proxy_trace: proxy rate already set, account:%s", params.Account)
		return errdef.PROXY_RATE_ALREADY_SET, 0
	}

	cond := fmt.Sprintf("account='%s' AND level=2", subProxy.ParentAccount)
	secProxy, err := svc.proxy.GetProxyInfo(cond)
	if err != nil {
		log.Log.Errorf("proxy_trace: get proxy info fail, err:%s", err)
		return errdef.INVALID_PARAMS, 0
	}

	if secProxy == nil {
		log.Log.Errorf("proxy_trace: sec proxy not found, proxy account:%s", subProxy.ParentAccount)
		return errdef.PROXY_NOT_FOUND, 0
	}

	rate := proxy.Rate - secProxy.Rate
	if rate < params.Rate {
		log.Log.Errorf("proxy_trace: invalid rate, param.Rate:%d, proxy.Rate:%d", params.Rate, proxy.Rate)
		return errdef.PROXY_RATE_NOT_ENOUGH, rate
	}

	cols := "rate, update_at"
	subProxy.Rate = params.Rate
	subProxy.UpdateAt = int(time.Now().Unix())
	affected, err := svc.proxy.UpdateProxyInfo(condition, cols, subProxy)
	if affected != 1 || err != nil {
		log.Log.Errorf("proxy_trace: update proxy rate fail, subProxy:%+v, err:%s", subProxy, err)
		return errdef.PROXY_SET_RATE_FAIL, rate
	}

	return errdef.SUCCESS, 0
}

func (svc *ProxyModule) WithoutRateList(account, searchType, keyword string, page, size int) (int, int64, []*mproxy.ProxyDetail) {
	condition := fmt.Sprintf("account='%s'", account)
	proxy, err := svc.proxy.GetProxyInfo(condition)
	if err != nil {
		return errdef.INVALID_PARAMS, 0, nil
	}

	if proxy == nil {
		log.Log.Errorf("proxy_trace: get proxy fail, account:%s, err:%s", account, err)
		return errdef.PROXY_NOT_FOUND, 0, nil
	}

	if proxy.Status != 0 {
		log.Log.Errorf("proxy_trace: proxy has forbid, account:%s", account)
		return errdef.PROXY_HAS_FORBID, 0, nil
	}

	if proxy.Level != 1 {
		log.Log.Errorf("proxy_trace: proxy no permission, proxy:%+v", proxy)
		return errdef.PROXY_NO_PERMISSION, 0, nil
	}

	//list, err := svc.proxy.GetWithoutRateProxyList(account, offset, size)
	//if err != nil {
	//	log.Log.Errorf("proxy_trace: get without rate proxy list fail, account:%s, err:%s", account, err)
	//}
	//
	//total, err := svc.proxy.GetTotalWithoutRateProxy(account)
	//if err != nil {
	//	log.Log.Errorf("proxy_trace: get total without rate proxy fail, err:%s", err)
	//}

	return svc.GetProxyList(account, "4", searchType, keyword, page, size)
}
