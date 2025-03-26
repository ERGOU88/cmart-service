package cuser

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mconfigure"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/mproxy"
	"cmart-service/server/models/muser"
	"cmart-service/server/models/sms"
	redisMq "cmart-service/server/redismq/event"
	"cmart-service/server/tools/tencentCloud"
	"cmart-service/server/tools/thirdLogin"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"regexp"
	"strings"
	"time"
	"unicode"
)

type UserModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	sms        *sms.SmsModel
	collection *mcollection.CollectionModel
	config     *mconfigure.ConfigModel
	promotion  *mpromotion.PromotionModel
	proxy      *mproxy.ProxyModel
}

func New(c *gin.Context) UserModule {
	socket := dao.AppEngine.NewSession()

	return UserModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		sms:        sms.NewSmsModel(),
		collection: mcollection.NewCollectionModel(socket),
		config:     mconfigure.NewConfigModel(socket),
		promotion:  mpromotion.NewPromotionModel(socket),
		proxy:      mproxy.NewProxyModel(socket),
		Engine:     socket,
	}
}

// 通过userId获取用户信息
func (svc *UserModule) GetUserInfoByUserid(userId string) (int, *muser.UserInfoResp) {
	info := svc.user.FindUserByDb(userId)
	if info == nil {
		log.Log.Errorf("user_trace: user not found, uid:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	realInfo, err := svc.user.GetRealAuthInfoByUserId(userId)
	if err != nil {
		log.Log.Errorf("user_trace: get real auth info fail, userId:%s, err:%s", userId, err)
	}
	isSetDealPass := false
	if info.DealPass != "" {
		isSetDealPass = true
	}
	// 重新组装返回数据
	resp := &muser.UserInfoResp{
		UID:           info.UserId,
		Avatar:        info.Avatar,
		Mobile:        info.MobileNum,
		Nickname:      info.NickName,
		Address:       info.UserHash,
		Verified:      info.HasRealAuth,
		IsSetDealPass: isSetDealPass,
	}

	if realInfo != nil {
		resp.RealName = realInfo.RealName
	}

	return errdef.SUCCESS, resp
}

// 修改用户信息
func (svc *UserModule) EditUserInfo(userId, nickName, itemId string) int {
	info := svc.user.FindUserByDb(userId)
	if info == nil {
		log.Log.Errorf("user_trace: user not found, uid:%s", userId)
		return errdef.USER_NOT_EXISTS
	}

	if nickName == "" {
		return errdef.USER_INVALID_NICKNAME
	}

	nameLen := util.GetStrLen([]rune(nickName))
	if nameLen > 7 {
		return errdef.USER_INVALID_NICKNAME_LEN
	}

	if nickName != "" {
		// 去掉空格 换行
		nickName = strings.Trim(nickName, " ")
		nickName = strings.Replace(nickName, "\n", "", -1)
		nameLen := util.GetStrLen([]rune(nickName))
		if nameLen < consts.MIN_NAME_LEN || nameLen > consts.MAX_NAME_LEN {
			log.Log.Errorf("user_trace: invalid nickname len, length:%d", nameLen)
			return errdef.USER_INVALID_NAME_LEN
		}

		client := tencentCloud.New(consts.TX_CLOUD_SECRET_ID, consts.TX_CLOUD_SECRET_KEY, consts.TX_API_DOMAIN)
		// 检测昵称
		isPass, _, err := client.TextModeration(nickName)
		if !isPass {
			log.Log.Errorf("user_trace: validate nick name err: %s，pass: %v", err, isPass)
			return errdef.USER_INVALID_NAME
		}

		// 昵称是否重复
		if isRepeat := svc.user.IsRepeatOfNickName(nickName, userId); isRepeat {
			log.Log.Errorf("user_trace: nick name has exists, nickname:%s", nickName)
			return errdef.USER_NICK_NAME_EXISTS
		}

		info.NickName = nickName
	}

	//if info.AccountType != consts.OWNER_TYPE_USER {
	//	return errdef.USER_NOT_EXISTS
	//}

	if itemId != "" {
		if itemId == "0" {
			info.Avatar = consts.DEFAULT_AVATAR
		} else {
			list, err := svc.collection.GetUserCollection(userId, itemId, consts.OWNER_TYPE_USER, 0, 1)
			if err != nil || list == nil {
				log.Log.Errorf("user_trace: get user avatar list fail, userId:%s, err:%s", userId, err)
				return errdef.USER_AVATAR_INFO_FAIL
			}

			info.Avatar = list[0].CollectionImage
		}
	}

	info.UpdateAt = int(time.Now().Unix())
	if err := svc.user.UpdateUserInfo(); err != nil {
		log.Log.Errorf("user_trace: update user info err:%s", err)
		return errdef.USER_UPDATE_INFO_FAIL
	}

	if _, err := svc.user.DelUserByRds(userId); err != nil {
		log.Log.Errorf("user_trace: del user by redis fail, userId:%s, err:%s", userId, err)
	}

	return errdef.SUCCESS
}

// 绑定设备token
func (svc *UserModule) BindDeviceToken(userId, deviceToken string, platform int) int {
	user := svc.user.FindUserByDb(userId)
	if user == nil {
		log.Log.Errorf("user_trace: user not found, userId:%s", userId)
		return errdef.USER_NOT_EXISTS
	}

	// 一致 则不做操作
	if strings.Compare(user.DeviceToken, deviceToken) == 0 {
		return errdef.SUCCESS
	}

	svc.user.SetDeviceToken(deviceToken)
	svc.user.SetDeviceType(platform)
	// 条件
	condition := fmt.Sprintf("id=%d", user.Id)
	// 字段
	cols := "device_token, device_type"
	if _, err := svc.user.UpdateUserInfos(cols, condition); err != nil {
		log.Log.Errorf("user_trace: bind device token fail, userId:%s", userId)
		return errdef.USER_BIND_DEVICE_TOKEN
	}

	if _, err := svc.user.DelUserByRds(userId); err != nil {
		log.Log.Errorf("user_trace: del user by redis fail, userId:%s, err:%s", userId, err)
	}

	return errdef.SUCCESS
}

// 获取昵称/签名 长度（产品需求：1个汉字=2个字符 昵称最多15个汉字（30个字符）最少1个字符 签名最多70个汉字（140个字符））
func (svc *UserModule) GetStrLen(r []rune) int {
	if len(r) == 0 {
		return 0
	}

	var letterlen, wordlen int
	for _, v := range r {
		// 是否为汉字
		if unicode.Is(unicode.Han, v) {
			wordlen++
			continue
		}

		letterlen++
	}

	length := letterlen + wordlen*2
	return length
}

// 手机一键登陆/注册
func (svc *UserModule) MobileLoginOrReg(platform int, opToken, operator, channelId string) (int, *muser.User) {
	// 为腾讯一键登录
	client := tencentCloud.New(consts.TX_CLOUD_FREE_LOGIN_SECRET_ID, consts.TX_CLOUD_FREE_LOIGN_SECRET_KEY, "")
	mobileNum, err := client.FreeLogin(opToken, operator, "86")
	if err != nil {
		log.Log.Errorf("user_trace: tencent free login err:%s", err)
		return errdef.USER_FREE_LOGIN_FAIL, nil
	}

	//log.Log.Infof("user_trace: mobileNum:%s", mobileNum)

	// 校验手机号合法性
	if b := svc.user.CheckCellPhoneNumber(mobileNum); !b {
		log.Log.Errorf("user_trace: invalid mobile num %v", mobileNum)
		return errdef.USER_INVALID_MOBILE_NUM, nil
	}

	// 根据手机号查询用户 不存在 注册用户 用户存在 为登陆
	user, err := svc.user.FindUserByPhone(mobileNum)
	if err != nil {
		log.Log.Errorf("user_trace: find user by phone fail, mobileNum:%s, err:%s", mobileNum, err)
		return errdef.ERROR, nil
	}

	if user == nil {
		// 注册
		reg := muser.NewMobileRegister()
		if err := reg.Register(svc.user, platform, mobileNum, svc.context.ClientIP(), channelId); err != nil {
			log.Log.Errorf("user_trace: register err:%s", err)
			return errdef.USER_REGISTER_FAIL, nil
		}

		// init balance
		affected, err := svc.promotion.AddUserBalance(svc.user.User.UserId, 0, 0)
		if affected != 1 || err != nil {
			log.Log.Errorf("user_trace: add user balance fail, mobileNum:%s, err:%s", mobileNum, err)
			return errdef.USER_REGISTER_FAIL, nil
		}

		// 添加用户
		if err := svc.user.AddUser(); err != nil {
			log.Log.Errorf("reg_trace: add user info err:%s", err)
			return errdef.USER_ADD_INFO_FAIL, nil
		}

		sysCode, token := svc.GenerateJwt()
		if sysCode != errdef.SUCCESS {
			return sysCode, nil
		}

		if channelId != "" {
			// 用户注册事件 通知广告系统
			redisMq.PushEventMsg(redisMq.NewEvent(svc.user.User.UserId, redisMq.UserRegisterEvent(consts.REG_METHOD_FREE,
				channelId), consts.EVENT_USER_REGISTER, svc.user.User.CreateAt), rdskey.MSG_PUSH_TO_ADVERT_SYS)
		}

		return errdef.SUCCESS, svc.UserInfoResp(token, consts.OP_TYPE_REG)
	}

	// 登陆的时候 检查用户状态
	if !svc.CheckUserStatus(user.Status) {
		log.Log.Errorf("user_trace: forbid status, userId:%s", user.Status)
		return errdef.USER_FORBID_STATUS, nil
	}

	avatar := tencentCloud.BucketURI(svc.user.User.Avatar)
	svc.user.User.Avatar = string(avatar)
	sysCode, token := svc.GenerateJwt()
	if sysCode != errdef.SUCCESS {
		return sysCode, nil
	}

	now := int(time.Now().Unix())
	// 账号注销中 且 未到最终注销时间 重新登录 默认取消账号注销
	if user.CancelTm > now && user.CancelStatus == 1 {
		cols := "cancel_tm, cancel_status, update_at"
		condition := fmt.Sprintf("id=%d", user.Id)
		user.UpdateAt = now
		user.CancelStatus = consts.NOT_LOGGED_OUT
		user.CancelTm = 0
		if _, err := svc.user.UpdateUserInfos(cols, condition); err != nil {
			log.Log.Errorf("user_trace: update user info fail, userId:%s, err:%s", user.UserId, err)
			return errdef.USER_UPDATE_INFO_FAIL, nil
		}
	}

	return errdef.SUCCESS, svc.UserInfoResp(token, consts.OP_TYPE_LOGIN)
}

// 用户实名认证
func (svc *UserModule) UserRealAuth(userId, cardNo, realName string) int {
	if b := svc.CheckIdCard(cardNo); !b {
		return errdef.USER_INVALID_ID_CARD
	}

	if b := svc.CheckRealName([]rune(realName)); !b {
		return errdef.USER_INVALID_REAL_NAME
	}

	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("user_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	user := svc.user.FindUserByDb(userId)
	if user == nil {
		log.Log.Errorf("user_trace: find user by db fail, user:%v", user)
		svc.Engine.Rollback()
		return errdef.USER_NOT_EXISTS
	}

	if user.HasRealAuth == 1 {
		svc.Engine.Rollback()
		return errdef.USER_ALREADY_REAL_AUTH
	}

	dbInfo, err := svc.user.GetRealAuthInfoByIdCard(cardNo)
	if err != nil {
		svc.Engine.Rollback()
		log.Log.Errorf("user_trace: get real auth info by idCard fail, userId:%s, err:%s", userId, err)
		return errdef.USER_REAL_AUTH_FAIL
	}

	if dbInfo != nil {
		svc.Engine.Rollback()
		log.Log.Errorf("user_trace: idCard already exists, idCard:%s, name:%s, userId:%s", dbInfo.IdCard, dbInfo.RealName, dbInfo.UserId)
		return errdef.USER_REAL_INFO_EXISTS
	}

	resp, err := svc.user.UserRealAuth(cardNo, realName)
	if err != nil {
		svc.Engine.Rollback()
		log.Log.Errorf("user_trace: real auth fail, err:%s", err)
		return errdef.USER_REAL_AUTH_FAIL
	}

	if resp == nil {
		svc.Engine.Rollback()
		log.Log.Errorf("user_trace: user real auth fail, resp:%+v", resp)
		return errdef.USER_REAL_AUTH_FAIL
	}

	if resp.Result.Isok == false {
		svc.Engine.Rollback()
		log.Log.Errorf("user_trace: cardNo realName not match, resp:%+v", resp)
		return errdef.USER_INFO_NOT_MATCH
	}

	if age := util.GetAge(util.GetTimeFromStrDate(resp.Result.IDCardInfor.Birthday)); age < 14 {
		svc.Engine.Rollback()
		log.Log.Errorf("user_trace: user age younger than 14, userId:%s, birthday:%s, age:%d", userId, resp.Result.IDCardInfor.Birthday, age)
		return errdef.USER_YOUNGER_THAN_14
	}

	now := int(time.Now().Unix())
	info := &models.UserRealAuth{
		RealName: realName,
		IdCard:   cardNo,
		UserId:   userId,
		Province: resp.Result.IDCardInfor.Province,
		City:     resp.Result.IDCardInfor.City,
		District: resp.Result.IDCardInfor.District,
		Area:     resp.Result.IDCardInfor.Area,
		Sex:      resp.Result.IDCardInfor.Sex,
		Birthday: resp.Result.IDCardInfor.Birthday,
		CreateAt: now,
		UpdateAt: now,
	}

	if config.Global.CanReqBlockChain {
		avataModel := avata.NewAvataModel()
		res, err := avataModel.CreateAccount(info.RealName, fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8)))
		if err != nil {
			log.Log.Errorf("user_trace: blockchain get user token id fail, userId:%s,  realName:%s, err:%s",
				svc.user.User.UserId, info.RealName, err)
			svc.Engine.Rollback()
			return errdef.USER_AUTH_STATUS_FAIL
		}

		if res.StatusCode != 200 {
			svc.Engine.Rollback()
			log.Log.Errorf("user_trace: blockchain get user tokenId fail, userId:%s, msg:%s", svc.user.User.UserId, res.Status)
			return errdef.USER_AUTH_STATUS_FAIL
		}

		svc.user.SetRealAuthStatus(1)
		svc.user.SetUserHash(res.Data.Account)
		svc.user.SetUserSecret(res.Data.Name)

		condition := fmt.Sprintf("user_id=%s", userId)
		cols := "has_real_auth, user_hash, user_secret"
		if _, err := svc.user.UpdateUserInfos(cols, condition); err != nil {
			svc.Engine.Rollback()
			log.Log.Errorf("user_trace: update user real auth status fail, userId:%s, err:%s", userId, err)
			return errdef.USER_AUTH_STATUS_FAIL
		}
	} else {
		svc.user.SetRealAuthStatus(1)
		condition := fmt.Sprintf("user_id=%s", userId)
		cols := "has_real_auth"
		if _, err := svc.user.UpdateUserInfos(cols, condition); err != nil {
			svc.Engine.Rollback()
			log.Log.Errorf("user_trace: update user real auth status fail, userId:%s, err:%s", userId, err)
			return errdef.USER_AUTH_STATUS_FAIL
		}
	}

	if _, err := svc.user.AddRealAuthInfo(info); err != nil {
		svc.Engine.Rollback()
		log.Log.Errorf("user_trace: add real auth info fail, err:%s", err)
		return errdef.USER_ADD_REAL_AUTH_FAIL
	}

	if _, err := svc.user.DelUserByRds(userId); err != nil {

		log.Log.Errorf("user_trace: del user by redis fail, userId:%s, err:%s", userId, err)
	}

	svc.Engine.Commit()

	// 用户实名认证 通知广告系统
	redisMq.PushEventMsg(redisMq.NewEvent(userId, nil, consts.EVENT_USER_REAL_AUTH, now), rdskey.MSG_PUSH_TO_ADVERT_SYS)

	return errdef.SUCCESS
}

// 姓名是否都为汉字
func (svc *UserModule) CheckRealName(r []rune) bool {
	if len(r) == 0 {
		return false
	}

	for _, v := range r {
		if string(v) == "·" {
			continue
		}

		// 是否为汉字
		if !unicode.Is(unicode.Han, v) {
			return false
		}
	}

	return true
}

func (svc *UserModule) CheckUserRealName(name string) bool {
	if name == "" {
		return false
	}
	// todo:
	regRuler := "/^[\\u4e00-\\u9fa5\\s]{2})+([·])+([\\u4e00-\\u9fa5\\s]{0,18}|[. ]{0,36}|[? ]{0,36})?$/"
	reg := regexp.MustCompile(regRuler)
	// 返回 MatchString 是否匹配
	return reg.MatchString(name)
}

// 18位身份证 ^(\d{17})([0-9]|X)$
// 匹配规则
// (^\d{15}$) 15位身份证
// (^\d{18}$) 18位身份证
// (^\d{17}(\d|X|x)$) 18位身份证 最后一位为X的用户
func (svc *UserModule) CheckIdCard(card string) bool {
	regRuler := "(^\\d{15}$)|(^\\d{18}$)|(^\\d{17}(\\d|X|x)$)"

	// 正则调用规则
	reg := regexp.MustCompile(regRuler)

	// 返回 MatchString 是否匹配
	return reg.MatchString(card)
}

// 用户头像列表
func (svc *UserModule) UserAvatarList(userId, page, size string) (int, []*mcollection.UserCollectionInfo) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		return errdef.USER_NOT_EXISTS, nil
	}

	//if user.AccountType != consts.OWNER_TYPE_USER {
	//	return errdef.USER_NOT_EXISTS, nil
	//}

	pageInt, _ := util.StringToInt(page)
	sizeInt, _ := util.StringToInt(size)
	if pageInt < 0 || sizeInt < 0 {
		pageInt = 0
		sizeInt = 0
	}

	var offset int
	if pageInt >= 1 && sizeInt > 0 {
		offset = (pageInt - 1) * sizeInt
	}

	list, err := svc.collection.GetUserCollection(userId, "", user.AccountType, offset, sizeInt)
	if err != nil {
		log.Log.Errorf("user_trace: get user avatar list fail, userId:%s, err:%s", userId, err)
		return errdef.USER_AVATAR_LIST_FAIL, nil
	}

	if list == nil {
		return errdef.SUCCESS, []*mcollection.UserCollectionInfo{}
	}

	if offset == 0 {
		list = append(list, &mcollection.UserCollectionInfo{Id: 0, ItemId: "0", CollectionImage: consts.DEFAULT_AVATAR})
	}

	return errdef.SUCCESS, list
}

// 用户登出
func (svc *UserModule) UserLoginOut(userId string) int {
	user := svc.user.FindUserByDb(userId)
	if user == nil {
		return errdef.USER_NOT_EXISTS
	}

	cols := "device_token"
	condition := fmt.Sprintf("id=%d", user.Id)
	user.DeviceToken = ""
	if _, err := svc.user.UpdateUserInfos(cols, condition); err != nil {
		log.Log.Errorf("user_trace: update user deviceToken fail, userId:%s, err:%s", userId, err)
	}

	if _, err := svc.user.DelUserToken(user.UserId); err != nil {
		log.Log.Errorf("user_trace: del user token fail, userId:%s, err:%s", userId, err)
	}

	if _, err := svc.user.DelUserByRds(userId); err != nil {
		log.Log.Errorf("user_trace: del user by redis fail, userId:%s, err:%s", userId, err)
	}

	return errdef.SUCCESS
}

// todo: 苹果审核 注册游客
func (svc *UserModule) RegisterVisitorAccount(mobileNum, channelId string, platform int) (int, *muser.User) {
	// 根据手机号查询用户 不存在 注册用户 用户存在 为登陆
	user, err := svc.user.FindUserByPhone(mobileNum)
	if err != nil {
		log.Log.Errorf("user_trace: find user by phone fail, mobileNum:%s, err:%s", mobileNum, err)
		return errdef.ERROR, nil
	}

	if user != nil {
		// 用户已注册过, 则直接从redis中获取token并返回
		sysCode, token := svc.GenerateJwt()
		if sysCode != errdef.SUCCESS {
			return sysCode, nil
		}

		return errdef.SUCCESS, svc.UserInfoResp(token, consts.OP_TYPE_LOGIN)
	}

	// 开启事务
	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("user_trace: session begin err:%s", err)
		return errdef.ERROR, nil
	}
	// 注册
	reg := muser.NewMobileRegister()
	svc.user.User.AccountType = 0
	if err := reg.Register(svc.user, platform, mobileNum, svc.context.ClientIP(), channelId); err != nil {
		log.Log.Errorf("user_trace: register err:%s", err)
		svc.Engine.Rollback()
		return errdef.USER_REGISTER_FAIL, nil
	}

	// 添加用户
	if err := svc.user.AddUser(); err != nil {
		log.Log.Errorf("reg_trace: add user info err:%s", err)
		svc.Engine.Rollback()
		return errdef.USER_ADD_INFO_FAIL, nil
	}

	svc.Engine.Commit()
	sysCode, token := svc.GenerateJwt()
	if sysCode != errdef.SUCCESS {
		return sysCode, nil
	}

	return errdef.SUCCESS, svc.UserInfoResp(token, consts.OP_TYPE_REG)
}

func (svc *UserModule) GetWxAccessTokenInfo(code string) (int, *thirdLogin.AccessToken) {
	wx := thirdLogin.NewWechat()
	info := wx.GetWechatAccessToken(code)
	if info == nil {
		log.Log.Errorf("")
		return errdef.ERROR, nil
	}

	return errdef.SUCCESS, info
}

func (svc *UserModule) GetInviteNum(userId string) int {
	total, err := svc.user.GetInviteNum(userId)
	if err != nil {
		log.Log.Errorf("rank_trace: get invite num fail, userId:%s, err:%s", userId, err)
		return 0
	}

	return total
}

func (svc *UserModule) InviteRankByRds() (int, []*muser.InviteRankInfo) {
	list, err := svc.user.GetInviteRankByRds(0, 9)
	if err != nil {
		log.Log.Errorf("rank_trace: get invite rank fail, err:%s", err)
		return errdef.RANK_INVITE_LIST_FAIL, nil
	}

	log.Log.Infof("list:+%v", list)

	if len(list) == 0 {
		return errdef.SUCCESS, []*muser.InviteRankInfo{}
	}

	res := make([]*muser.InviteRankInfo, len(list))
	for index, item := range list {
		info := &muser.InviteRankInfo{
			InviterId: item.Key,
			Count:     int(item.Score),
		}

		user := svc.user.FindUserByUserid(item.Key)
		if user != nil {
			info.NickName = user.NickName
			info.Avatar = user.Avatar
		}

		res[index] = info
	}

	return errdef.SUCCESS, res
}

func (svc *UserModule) InviteRank() (int, []*muser.InviteRankInfo) {
	list, err := svc.user.GetInviteRank()
	if err != nil {
		log.Log.Errorf("rank_trace: get invite rank fail, err:%s", err)
		return errdef.RANK_INVITE_LIST_FAIL, nil
	}

	if list == nil {
		return errdef.SUCCESS, []*muser.InviteRankInfo{}
	}

	for _, item := range list {
		user := svc.user.FindUserByUserid(item.InviterId)
		if user != nil {
			item.NickName = user.NickName
			item.Avatar = user.Avatar
		}
	}

	return errdef.SUCCESS, list
}

// SetDealPass 设置交易密码
func (svc *UserModule) SetDealPass(userId string, req *muser.SetUserDealPassRequest) int {
	user := svc.user.FindUserByDb(userId)
	if user == nil {
		log.Log.Errorf("user_trace: find user by db fail, user:%v", user)
		return errdef.USER_NOT_EXISTS
	}
	//已设置密码则修改密码
	if user.DealPass != "" {
		//不能重复设置交易密码
		if req.OldPass == "" {
			return errdef.INVALID_PARAMS
		}
		oldPass, err := util.Sha256(req.OldPass)
		if err != nil {
			return errdef.ERROR
		}
		if oldPass != user.DealPass {
			return errdef.USER_DEAL_PASS_AUTH_FAIL
		}

	}
	condition := fmt.Sprintf("user_id=%s", userId)
	cols := "deal_pass"

	pass, err := util.Sha256(req.DealPass)
	if err != nil {
		return errdef.ERROR
	}
	user.DealPass = pass
	if _, err := svc.user.UpdateUserInfos(cols, condition); err != nil {
		log.Log.Errorf("user_trace: update user deal pass fail, userId:%s, err:%s", userId, err)
		return errdef.USER_DEAL_PASS_SET_FAIL
	}
	return errdef.SUCCESS

}

// CheckDealPass 校验交易密码
func (svc *UserModule) CheckDealPass(dealPass, userID string) int {
	user := svc.user.FindUserByDb(userID)
	if user == nil {
		log.Log.Errorf("user_trace: find user by db fail, user:%v", user)
		return errdef.USER_NOT_EXISTS
	}
	pass, err := util.Sha256(dealPass)
	if err != nil {
		return errdef.ERROR
	}
	if pass != user.DealPass {
		return errdef.USER_DEAL_PASS_AUTH_FAIL
	}
	return errdef.SUCCESS
}
