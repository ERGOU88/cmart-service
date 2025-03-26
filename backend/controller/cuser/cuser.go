package cuser

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mfinance"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/mproxy"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/sms"
	redisMq "cmart-service/server/redismq/event"
	"cmart-service/server/tools/sande"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"strings"
	"time"
)

type UserModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	order      *morder.OrderModel
	collection *mcollection.CollectionModel
	proxy      *mproxy.ProxyModel
	promotion  *mpromotion.PromotionModel
	finance    *mfinance.FinanceModel
}

func New(c *gin.Context) UserModule {
	socket := dao.AppEngine.NewSession()
	return UserModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		order:      morder.NewOrderModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		proxy:      mproxy.NewProxyModel(socket),
		promotion:  mpromotion.NewPromotionModel(socket),
		finance:    mfinance.NewFinanceModel(socket),
		Engine:     socket,
	}
}

func (svc *UserModule) GetUserListByKeyWord(searchType, keyword, status, cancelStatus, orderType, orderName, itemId,
	channelId string, minTm, maxTm, page, size, num int, userIds []string) ([]*muser.UserInfo, int64) {
	var (
		total int64
	)
	offset := (page - 1) * size

	itemIdStr := ""
	if itemId != "" {
		itemIdStr = "'" + strings.Join(strings.Split(itemId, ","), "','") + "'"
	}

	if channelId != "" {
		channelId = "'" + strings.Join(strings.Split(channelId, ","), "','") + "'"
	}

	list, err := svc.user.GetUserListByKeyWord(searchType, keyword, status, cancelStatus, orderType, orderName, itemIdStr, channelId, minTm, maxTm, offset, size, num, userIds)
	if err != nil {
		log.Log.Errorf("user_trace: get user list by backend fail, err:%s", err)
		return []*muser.UserInfo{}, 0
	}

	if len(list) == 0 {
		return []*muser.UserInfo{}, total
	}

	for _, item := range list {
		item.MobileNum = util.HideMobileNum(item.MobileNum)
		channelInfo, err := svc.user.GetChannelInfo(item.ChannelId)
		if channelInfo != nil && err == nil {
			item.ChannelName = channelInfo.Name
		}

		userRealInfo, _ := svc.user.GetRealAuthInfoByUserId(item.UserId)

		if userRealInfo != nil {
			item.IdCard = util.HideIdCard(userRealInfo.IdCard)
			item.RealName = util.HideRealName(userRealInfo.RealName)
		}

		balance, err := svc.promotion.GetUserBalance(item.UserId)
		if err != nil {
			log.Log.Errorf("user_trace: get user balance fail, userId:%s, err:%s", item.UserId, err)
		}

		if balance != nil {
			item.TotalProfit = int(balance.Total)
			item.Balance = int(balance.Balance)
		}

		sales, err := svc.proxy.GetSalesByUser(item.UserId)
		if err != nil {
			log.Log.Errorf("user_trace: get sales by user fail, userId:%s, err:%s", item.UserId, err)
		}

		if sales != nil {
			item.TotalSales = int(sales.Sum)
		}

		invites, err := svc.proxy.GetNewUserListByUser(item.UserId)
		if err != nil {
			log.Log.Errorf("user_trace: get new user by user fail, userId:%s, err:%s", item.UserId, err)
		}

		if invites != nil {
			item.TotalInvite = len(invites)
			item.Invites = invites
		}
	}

	return list, total
}

// 后台获取用户列表
func (svc *UserModule) GetUserListByBackend(query string, page, size int) ([]*muser.UserInfo, int64) {
	var (
		total                       int64
		userHash, userId, mobileNum string
	)
	if query != "" {
		//if _, err := strconv.Atoi(query); err != nil {
		//	return []*muser.UserInfo{}, total
		//}

		// 通过hash查询用户是否存在
		user, err := svc.user.FindUserByHashAddr(query)
		if user != nil && err == nil {
			log.Log.Infof("user:%+v", user)
			userHash = user.UserHash
			total = 1
		}

		// 通过手机号查询用户是否存在
		user, err = svc.user.FindUserByPhone(query)
		if err != nil {
			log.Log.Errorf("user_trace: find user by phone fail, mobileNum:%s, err:%s", mobileNum, err)
		}

		if user != nil {
			mobileNum = fmt.Sprint(user.MobileNum)
			total = 1
		}

		// 都不存在
		if userHash == "" && mobileNum == "" {
			return []*muser.UserInfo{}, total
		}

	} else {
		total = svc.GetUserTotalCount()
	}

	offset := (page - 1) * size
	list, err := svc.user.GetUserListByBackend(userId, userHash, mobileNum, offset, size)
	if err != nil {
		log.Log.Errorf("user_trace: get user list by backend fail, err:%s", err)
		return []*muser.UserInfo{}, 0
	}

	if len(list) == 0 {
		return []*muser.UserInfo{}, total
	}

	for _, item := range list {
		item.MobileNum = util.HideMobileNum(item.MobileNum)
		item.RealName = util.HideRealName(item.RealName)
		item.IdCard = util.HideIdCard(item.IdCard)
	}

	return list, total
}

// 获取用户总数
func (svc *UserModule) GetUserTotalCount() int64 {
	return svc.user.GetUserTotalCount()
}

// 获取用户总数
func (svc *UserModule) GetUserTotalCountByKeyWord(searchType, keyword, status, cancelStatus, orderType, orderName,
	itemId, channelId string, minTm, maxTm, total int, userIds []string) int64 {

	if channelId != "" {
		channelId = "'" + strings.Join(strings.Split(channelId, ","), "','") + "'"
	}

	return svc.user.GetUserTotalCountByKeyWord(searchType, keyword, status, cancelStatus, orderType, orderName, itemId, channelId, minTm, maxTm, total, userIds)
}

// 封禁用户
func (svc *UserModule) ForbidUser(id string) int {
	user := svc.user.GetUserById(id)
	if user == nil {
		log.Log.Errorf("user_trace: get user by id fail, id:%s", id)
		return errdef.USER_INFO_FAIL
	}

	svc.user.User.UpdateAt = int(time.Now().Unix())
	svc.user.User.Status = consts.USER_FORBID
	if err := svc.user.UpdateUserStatus(id); err != nil {
		log.Log.Errorf("user_trace: forbid user err:%s", err)
		return errdef.USER_FORBID_FAIL
	}

	svc.user.DelUserToken(user.UserId)

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("封禁用户【uid:%s, 手机号:%s】", user.UserId, user.MobileNum))
	return errdef.SUCCESS
}
func (svc *UserModule) ResetDealPass(req *muser.ResetUserDealPassRequest) int {
	var user = new(models.User)
	exist, err := svc.Engine.ID(req.Id).Get(user)
	if err != nil {
		log.Log.Errorf("[user_trace] ResetDealPass query user fail, err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		return errdef.USER_NOT_EXIST
	}

	pass, err := util.Sha256(req.Pass)
	if err != nil {
		return errdef.ERROR
	}
	user.DealPass = pass
	if _, err = svc.Engine.ID(user.Id).Cols("deal_pass").Update(user); err != nil {
		log.Log.Errorf("user_trace: update user deal pass fail, userId:%s, err:%s", user.UserId, err)
		return errdef.USER_RESET_DEAL_PASS_FAIL
	}
	return errdef.SUCCESS
}
func (svc *UserModule) ResetSMSLimit(req *muser.CommonUserIDRequest) int {
	var user = new(models.User)
	exist, err := svc.Engine.ID(req.Id).Get(user)
	if err != nil {
		log.Log.Errorf("[user_trace] ResetSMSLimit query user fail, err:%v", err)
		return errdef.ERROR
	}
	if !exist {
		return errdef.USER_NOT_EXIST
	}
	mSms := sms.NewSmsModel()
	err = mSms.ResetSendSmsLimitNum(user.MobileNum)
	if err != nil {
		return errdef.USER_RESET_DEAL_SMS_LIMIT
	}
	return errdef.SUCCESS
}

// 解封用户
func (svc *UserModule) UnForbidUser(id string) int {
	user := svc.user.GetUserById(id)
	if user == nil {
		log.Log.Errorf("user_trace: get user by id fail, id:%s", id)
		return errdef.USER_INFO_FAIL
	}

	svc.user.User.UpdateAt = int(time.Now().Unix())
	svc.user.User.Status = consts.USER_NORMAL
	if err := svc.user.UpdateUserStatus(id); err != nil {
		log.Log.Errorf("user_trace: un forbid user err:%s", err)
		return errdef.USER_UNFORBID_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_UPDATE)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("解封用户【uid:%s, 手机号:%s】", user.UserId, user.MobileNum))
	return errdef.SUCCESS
}

// 获取渠道列表
func (svc *UserModule) GetChannelList(page, size int) (int, []*models.ChannelInfo) {
	offset := (page - 1) * size
	list, err := svc.user.GetChannelList(offset, size)
	if err != nil {
		log.Log.Errorf("user_trace: get channel list fail, err:%s", err)
		return errdef.USER_CHANNEL_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*models.ChannelInfo{}
	}

	return errdef.SUCCESS, list
}

// 添加渠道
func (svc *UserModule) AddChannel(info *models.ChannelInfo) int {
	now := int(time.Now().Unix())
	info.CreateAt = now
	info.UpdateAt = now
	if _, err := svc.user.AddChannelInfo(info); err != nil {
		log.Log.Errorf("user_trace: add channel fail, err:%s", err)
		return errdef.USER_CHANNEL_ADD_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("添加渠道【渠道id:%s, 渠道名称:%s】", info.ChannelId, info.Name))
	return errdef.SUCCESS
}

func (svc *UserModule) ModifyUserWalletStatus(userId string) (int, string) {
	cli := sandepay.NewSandeAccountClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
		config.Global.SandePay.Mid, false)
	err, pUrl := cli.ModifyAccountStatus(fmt.Sprint(time.Now().Unix()), userId, "CLOSE", "https://www.baidu.com")
	log.Log.Errorf("user_trace: modify account status, userId:%s", userId)
	if err != nil {
		log.Log.Errorf("user_trace: modify account status fail, userId:%s, err:%s", userId, err)
		return errdef.ERROR, ""
	}

	return errdef.SUCCESS, pUrl
}

// 二次确认
func (svc *UserModule) ModifyUserWalletConfirm(userId, orderId, code string) int {
	cli := sandepay.NewSandeAccountClient(config.Global.SandePay.PublicKey, config.Global.SandePay.PrivateKey,
		config.Global.SandePay.Mid, false)
	err, _ := cli.ModifyAccountConfirm(fmt.Sprint(time.Now().Unix()), userId, orderId, code)
	log.Log.Errorf("user_trace: modify account status, userId:%s", userId)
	if err != nil {
		log.Log.Errorf("user_trace: modify account status fail, userId:%s, err:%s", userId, err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

// 拉新榜
func (svc *UserModule) SetInviteRank(inviteMobile string, count int) int {
	user, err := svc.user.FindUserByPhone(inviteMobile)
	if user == nil || err != nil {
		log.Log.Errorf("user_trace: user not found, mobileNum:%s", inviteMobile)
		return errdef.ERROR
	}

	//if user.InviteCode == "" {
	//	log.Log.Errorf("user_trace: user inviteCode is empty, inviteCode:%s", user.InviteCode)
	//	return errdef.ERROR
	//}

	if _, err := svc.user.UpdateInviteRankByRds(int64(count), user.UserId); err != nil {
		log.Log.Errorf("user_trace: update invite rank by rds fail, userId:%s, err:%s", user.UserId, err)
		return errdef.ERROR
	}

	//inviteCode := user.InviteCode
	//inviteUserId := user.UserId
	//for i := 0; i < count; i++ {
	//	random := util.GenerateRandnum(1, 999999999)
	//	mobileNum := fmt.Sprintf("11%09d", random)
	//	code := svc.RegisterOfficialAccount(mobileNum, "-1", inviteCode, inviteUserId, -1)
	//	if code != errdef.SUCCESS {
	//		log.Log.Errorf("user_trace: register official account fail, mobileNum:%s", mobileNum)
	//		continue
	//	}
	//}

	return errdef.SUCCESS
}

func (svc *UserModule) RegisterOfficialAccount(mobileNum, channelId, inviteCode, inviteUserId string, platform int) int {
	//if code != fmt.Sprintf("0110%s", mobileNum[9:11]) {
	//	return errdef.ERROR
	//}

	// 根据手机号查询用户 不存在 注册用户 用户存在 为登陆
	user, err := svc.user.FindUserByPhone(mobileNum)
	if user != nil || err != nil {
		return errdef.ERROR
	}

	// 注册
	reg := muser.NewMobileRegister()
	svc.user.User.AccountType = -1
	if err := reg.Register(svc.user, platform, mobileNum, "127.0.0.1", channelId); err != nil {
		log.Log.Errorf("user_trace: register err:%s", err)
		return errdef.ERROR
	}

	//if config.Global.Mode == string(consts.ModeDev) {
	//rds := dao.NewRedisDao()
	//idcard, _ := rds.INCRBY("test_idcard", 1)
	//avataModel := avata.NewAvataModel()
	//res, err := avataModel.CreateAccount(fmt.Sprint(idcard), fmt.Sprint(util.GetXID()))
	//if err != nil {
	//	log.Log.Errorf("user_trace: blockchain get user token id fail, userId:%s, idcard:%s, realName:%s, mobileNum:%s, err:%s",
	//		svc.user.User.UserId, idcard, "张三", mobileNum, err)
	//	return errdef.ERROR
	//}
	//
	//if res.StatusCode != 200 {
	//	log.Log.Errorf("user_trace: blockchain get user tokenId fail, userId:%s, msg:%s", svc.user.User.UserId, res.Status)
	//	return errdef.ERROR
	//}
	//
	//svc.user.SetUserHash(res.Data.Account)
	//svc.user.SetUserSecret(res.Data.Name)
	//svc.user.User.HasRealAuth = 1
	//}

	// 添加用户
	if err := svc.user.AddUser(); err != nil {
		log.Log.Errorf("reg_trace: add user info err:%s", err)
		return errdef.ERROR
	}

	sysCode, _ := svc.GenerateJwt()
	if sysCode != errdef.SUCCESS {
		return sysCode
	}

	if inviteCode != "" && inviteUserId != "" {
		data := redisMq.InviteUserEvent(inviteUserId,
			svc.user.User.UserId, inviteCode, svc.user.User.CreateAt, time.Now())
		event := redisMq.NewEvent(svc.user.User.UserId, data, consts.EVENT_INVITE_RANK, svc.user.User.CreateAt)
		// 用户拉新
		if err := redisMq.PushEventMsg(event, rdskey.RANK_EVENT); err != nil {
			log.Log.Errorf("user_trace: push invite event fail, event:%s, err:%s", string(data), err)
		}

	}

	return errdef.SUCCESS
}

// 生成jwt
func (svc *UserModule) GenerateJwt() (int, string) {
	jwtInfo := make([]jwt.JwtInfo, 0)
	jwtInfo = append(jwtInfo, jwt.JwtInfo{Key: consts.USER_ID, Val: svc.user.User.UserId},
		jwt.JwtInfo{Key: consts.EXPIRE_TM, Val: time.Now().Add(time.Hour * 24 * 90).Unix()})
	token, err := jwt.GenerateJwt(svc.context, jwtInfo)
	if err != nil {
		log.Log.Errorf("user_trace: generate jwt err:%s", err)
		return errdef.ERROR, ""
	}

	// 保存到redis
	if err := svc.user.SaveUserToken(svc.user.User.UserId, token); err != nil {
		log.Log.Errorf("user_trace: save user token err:%s", err)
		return errdef.ERROR, ""
	}

	return errdef.SUCCESS, token
}
