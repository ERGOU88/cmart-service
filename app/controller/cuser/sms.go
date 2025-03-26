package cuser

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models/avata"
	"cmart-service/server/models/muser"
	redisMq "cmart-service/server/redismq/event"
	"cmart-service/server/tools/tencentCloud"
	"cmart-service/server/util"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

var (
	randSource = rand.New(rand.NewSource(time.Now().UnixNano()))
)

// 发送短信验证码
func (svc *UserModule) SendSmsCode(mobileNum, sendType string) int {
	types, err := strconv.Atoi(sendType)
	if err != nil || types <= 0 {
		return errdef.INVALID_PARAMS
	}
	// 校验手机合法性
	if b := svc.user.CheckCellPhoneNumber(mobileNum); !b {
		log.Log.Errorf("sms_trace: invalid mobile num %v", mobileNum)
		return errdef.USER_INVALID_MOBILE_NUM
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

// 短信验证码登陆
func (svc *UserModule) SmsCodeLogin(mobileNum, code, channelId, inviteCode string, platform int) (int, *muser.User) {
	//if config.Global.Mode == string(consts.ModeDev) {
	if len(mobileNum) == 11 && mobileNum[0:8] == "19999999" {
		code, info := svc.RegisterOfficialAccount(mobileNum, code, channelId, inviteCode, platform)
		return code, info
	}
	//}

	// todo: 后续剔除
	if mobileNum != "13372863526" && mobileNum != "13677110281" && mobileNum != "16639231231" && mobileNum != "13019138409" && mobileNum != "13086888484" || code != "123456" {
		// 校验手机号合法性
		if b := svc.user.CheckCellPhoneNumber(mobileNum); !b {
			log.Log.Errorf("sms_trace: invalid mobile num %v", mobileNum)
			return errdef.USER_INVALID_MOBILE_NUM, nil
		}

		// 校验手机验证码
		if syscode := svc.sms.CheckSmsCode(consts.ACCOUNT_LOGIN_OR_REG_TYPE, code, mobileNum); syscode != errdef.SUCCESS {
			return syscode, nil
		}
	}

	//if b := svc.user.CheckCellPhoneNumber(mobileNum); !b {
	//	log.Log.Errorf("sms_trace: invalid mobile num %v", mobileNum)
	//	return errdef.USER_INVALID_MOBILE_NUM, nil
	//}
	//
	//// 校验手机验证码
	//if syscode := svc.CheckSmsCode(consts.ACCOUNT_LOGIN_OR_REG_TYPE, code, mobileNum); syscode != errdef.SUCCESS {
	//	return syscode, nil
	//}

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
			redisMq.PushEventMsg(redisMq.NewEvent(svc.user.User.UserId, redisMq.UserRegisterEvent(consts.REG_METHOD_SMS,
				channelId), consts.EVENT_USER_REGISTER, svc.user.User.CreateAt), rdskey.MSG_PUSH_TO_ADVERT_SYS)
		}

		if inviteCode != "" {
			// 获取邀请人
			inviter := svc.user.FindUserByInviteCode(inviteCode)
			if inviter != nil {
				log.Log.Infof("reg_trace: inviter:%+v", inviter)
				// 用户拉新
				redisMq.PushEventMsg(redisMq.NewEvent(svc.user.User.UserId, redisMq.InviteUserEvent(inviter.UserId,
					svc.user.User.UserId, inviteCode, svc.user.User.CreateAt, time.Now()), consts.EVENT_INVITE_RANK,
					svc.user.User.CreateAt),
					rdskey.RANK_EVENT)
			}

			if inviter == nil {
				condition := fmt.Sprintf("share_code='%s'", inviteCode)
				proxy, err := svc.proxy.GetProxyInfo(condition)
				if err != nil {
					log.Log.Errorf("reg_trace: get proxy info fail, shareCode:%s, err:%s", inviteCode, err)
				}

				if proxy != nil {
					// 代理拉新
					redisMq.PushEventMsg(redisMq.NewEvent(svc.user.User.UserId, redisMq.InviteUserEvent(proxy.Account,
						svc.user.User.UserId, inviteCode, svc.user.User.CreateAt, time.Now()), consts.EVENT_PROXY_INVITE,
						svc.user.User.CreateAt),
						rdskey.RANK_EVENT)
				}
			}
		}

		return errdef.SUCCESS, svc.UserInfoResp(token, consts.OP_TYPE_REG)
	}

	// 登陆的时候 检查用户状态
	if !svc.CheckUserStatus(svc.user.User.Status) {
		log.Log.Errorf("user_trace: forbid status, userId:%s", svc.user.User.UserId)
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

// todo: 临时测试使用 后续剔除
func (svc *UserModule) RegisterOfficialAccount(mobileNum, code, channelId, inviteCode string, platform int) (int, *muser.User) {
	if code != fmt.Sprintf("1001%s", mobileNum[9:11]) {
		return errdef.SMS_CODE_NOT_MATCH, nil
	}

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

	// 注册
	reg := muser.NewMobileRegister()
	// 3 游客
	svc.user.User.AccountType = consts.OWNER_TYPE_OFFICIAL
	if err := reg.Register(svc.user, platform, mobileNum, "127.0.0.1", channelId); err != nil {
		log.Log.Errorf("user_trace: register err:%s", err)
		return errdef.USER_REGISTER_FAIL, nil
	}

	//if config.Global.Mode == string(consts.ModeDev) || config.Global.CanSend == true {
	rds := dao.NewRedisDao()
	idcard, _ := rds.INCRBY("test_idcard", 1)
	avataModel := avata.NewAvataModel()
	res, err := avataModel.CreateAccount(fmt.Sprint(idcard), fmt.Sprintf("%d%s", util.GetXID(), util.GenSecret(util.MIX_MODE, 8)))
	if err != nil {
		log.Log.Errorf("user_trace: blockchain get user token id fail, userId:%s, idcard:%s, realName:%s, mobileNum:%s, err:%s",
			svc.user.User.UserId, idcard, "张三", mobileNum, err)
		return errdef.USER_AUTH_STATUS_FAIL, nil
	}

	if res.StatusCode != 200 {
		log.Log.Errorf("user_trace: blockchain get user tokenId fail, userId:%s, msg:%s", svc.user.User.UserId, res.Status)
		return errdef.USER_AUTH_STATUS_FAIL, nil
	}

	svc.user.SetUserHash(res.Data.Account)
	svc.user.SetUserSecret(res.Data.Name)
	svc.user.User.HasRealAuth = 1
	//}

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

	if inviteCode != "" {
		// 获取邀请人
		inviter := svc.user.FindUserByInviteCode(inviteCode)
		if inviter != nil {
			log.Log.Infof("reg_trace: inviter:%+v", inviter)
			// 用户拉新
			redisMq.PushEventMsg(redisMq.NewEvent(svc.user.User.UserId, redisMq.InviteUserEvent(inviter.UserId,
				svc.user.User.UserId, inviteCode, svc.user.User.CreateAt, time.Now()), consts.EVENT_INVITE_RANK,
				svc.user.User.CreateAt),
				rdskey.RANK_EVENT)
		}

		if inviter == nil {
			condition := fmt.Sprintf("share_code='%s'", inviteCode)
			proxy, err := svc.proxy.GetProxyInfo(condition)
			if err != nil {
				log.Log.Errorf("reg_trace: get proxy info fail, shareCode:%s, err:%s", inviteCode, err)
			}

			if proxy != nil {
				// 代理拉新
				redisMq.PushEventMsg(redisMq.NewEvent(svc.user.User.UserId, redisMq.InviteUserEvent(proxy.Account,
					svc.user.User.UserId, inviteCode, svc.user.User.CreateAt, time.Now()), consts.EVENT_PROXY_INVITE,
					svc.user.User.CreateAt),
					rdskey.RANK_EVENT)
			}
		}
	}

	// 开发环境 通知广告系统
	if channelId != "" && config.Global.Mode == string(consts.ModeDev) {
		// 用户注册事件 通知广告系统
		redisMq.PushEventMsg(redisMq.NewEvent(svc.user.User.UserId, redisMq.UserRegisterEvent(consts.REG_METHOD_SMS,
			channelId), consts.EVENT_USER_REGISTER, svc.user.User.CreateAt), rdskey.MSG_PUSH_TO_ADVERT_SYS)
	}

	return errdef.SUCCESS, svc.UserInfoResp(token, consts.OP_TYPE_REG)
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

// 检查用户状态
func (svc *UserModule) CheckUserStatus(status int) bool {
	// 如果用户状态不正常
	if status != consts.USER_NORMAL {
		return false
	}

	return true
}

// 校验旧手机验证码 [手机更换绑定]
func (svc *UserModule) CheckSmsCodeByOldMobileNum(userId, mobileNum, code string) int {
	if b := svc.user.CheckCellPhoneNumber(mobileNum); !b {
		return errdef.USER_INVALID_MOBILE_NUM
	}

	user := svc.user.FindUserByDb(userId)
	if user == nil {
		return errdef.USER_NOT_EXISTS
	}

	if user.MobileNum != mobileNum {
		log.Log.Errorf("user_trace: mobileNum not match, dbMobileNum:%s, mobileNum:%s", user.MobileNum, mobileNum)
		return errdef.USER_MOBILE_NOT_MATCH
	}

	if code := svc.sms.CheckSmsCode(consts.ACCOUNT_VERIFY_OLD_MOBILE_NUM, code, mobileNum); code != errdef.SUCCESS {
		return code
	}

	// 记录用户更换手机号step1成功
	if err := svc.sms.RecordStep1Status(mobileNum); err != nil {
		log.Log.Errorf("user_trace: record step1 status fail, mobileNum:%s, err:%s", user.MobileNum, err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

// 校验短信验证码
func (svc *UserModule) CheckSmsCode(sendType, code, mobileNum string) int {
	if len(code) != 6 || code == "" {
		log.Log.Errorf("sms_trace: invalid sms code, code:%s, mobileNum:%s", code, mobileNum)
		return errdef.SMS_INVALID_CODE
	}

	types, err := strconv.Atoi(sendType)
	if err != nil || types <= 0 {
		return errdef.INVALID_PARAMS
	}

	// 从redis获取发送的验证码
	rCode, err := svc.sms.GetSmsCodeByRds(sendType, mobileNum)
	if err != nil && err == redis.ErrNil {
		log.Log.Errorf("sms_trace: get sms code by redis err:%s", err)
		return errdef.SMS_CODE_NOT_SEND
	}

	if strings.Compare(rCode, code) != 0 {
		log.Log.Errorf("sms_trace: sms code not match, redis code:%s, code:%s, mobileNum:%s", rCode, code, mobileNum)
		return errdef.SMS_CODE_NOT_MATCH
	}

	// 删除存储验证码的key
	if err := svc.sms.DelSmsCodeKey(sendType, mobileNum); err != nil {
		log.Log.Errorf("sms_trace: del sms code key err:%s", err)
		return errdef.ERROR
	}
	// 删除限制重发验证码间隔时间的key
	if err := svc.sms.DelSmsIntervalTmKey(sendType, mobileNum); err != nil {
		log.Log.Errorf("sms_trace: del sms interval time key err:%s", err)
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *UserModule) UserInfoResp(token string, opType int) *muser.User {
	return &muser.User{
		UID:        svc.user.User.UserId,
		Nickname:   svc.user.User.NickName,
		Token:      token,
		Avatar:     svc.user.User.Avatar,
		Verified:   svc.user.User.HasRealAuth,
		Address:    svc.user.User.UserHash,
		Mobile:     svc.user.User.MobileNum,
		OpType:     opType,
		InviteCode: svc.user.User.InviteCode,
	}
}

// 用户更换手机号码
func (svc *UserModule) ChangeMobileNum(userId, newMobileNum, oldMobileNum, smsCode string) int {
	if oldMobileNum == "" || newMobileNum == "" {
		log.Log.Errorf("user_trace: invalid params, userId:%s, old:%s, new:%s", userId, oldMobileNum, newMobileNum)
		return errdef.INVALID_PARAMS
	}

	if oldMobileNum == newMobileNum {
		log.Log.Errorf("user_trace: invalid mobile, userId:%s, old:%s, new:%s", userId, oldMobileNum, newMobileNum)
		return errdef.USER_INVALID_MOBILE_BIND
	}

	if b := svc.user.CheckCellPhoneNumber(newMobileNum); !b {
		return errdef.USER_INVALID_MOBILE_NUM
	}

	if b := svc.user.CheckCellPhoneNumber(oldMobileNum); !b {
		return errdef.USER_INVALID_MOBILE_NUM
	}

	uInfo, err := svc.user.FindUserByPhone(newMobileNum)
	if err != nil {
		log.Log.Errorf("user_trace: find user by phone fail, mobileNum:%s, err:%s", newMobileNum, err)
		return errdef.ERROR
	}

	if uInfo != nil {
		log.Log.Errorf("user_trace: mobile already register, oldMobileNum:%s, newMobileNum:%s", oldMobileNum, newMobileNum)
		return errdef.USER_MOBILE_ALREADY_REG
	}

	user := svc.user.FindUserByDb(userId)
	if user == nil {
		return errdef.USER_NOT_EXISTS
	}

	if user.MobileNum != oldMobileNum {
		log.Log.Errorf("user_trace: mobileNum not match, dbMobileNum:%s, mobileNum:%s", user.MobileNum, oldMobileNum)
		return errdef.USER_MOBILE_NOT_MATCH
	}

	if user.MobileNum == newMobileNum {
		log.Log.Errorf("user_trace: mobile num consistent, oldMobileNum:%s, mobileNum:%s", oldMobileNum, newMobileNum)
		return errdef.USER_MOBILE_CONSISTENT
	}

	status, err := svc.sms.GetStep1Status(oldMobileNum)
	if err != nil {
		log.Log.Errorf("user_trace: get step1 status fail, oldMobileNum:%s", oldMobileNum)
		return errdef.USER_CHANGE_MOBILE_FAIL
	}

	if status != 1 {
		log.Log.Errorf("user_trace: status not 1, oldMobileNum:%s", oldMobileNum)
		return errdef.USER_CHANGE_MOBILE_FAIL
	}

	if code := svc.sms.CheckSmsCode(consts.ACCOUNT_CHANGE_MOBILE_NUM_TYPE, smsCode, newMobileNum); code != errdef.SUCCESS {
		return code
	}

	cols := "mobile_num, update_at"
	condition := fmt.Sprintf("id=%d", user.Id)
	user.MobileNum = newMobileNum
	user.UpdateAt = int(time.Now().Unix())
	if _, err := svc.user.UpdateUserInfos(cols, condition); err != nil {
		log.Log.Errorf("user_trace: update user info fail, userId:%s, err:%s", user.UserId, err)
		return errdef.USER_CHANGE_MOBILE_FAIL
	}

	if _, err := svc.user.DelUserByRds(userId); err != nil {
		log.Log.Errorf("user_trace: del user by redis fail, userId:%s, err:%s", userId, err)
	}

	log.Log.Errorf("user_trace: user change bind, userId:%s, oldMobile:s, newMobile:%s", userId, oldMobileNum, newMobileNum)
	return errdef.SUCCESS
}

// 用户注销账号
func (svc *UserModule) UserCancelAccount(userId, code string) int {
	user := svc.user.FindUserByDb(userId)
	if user == nil {
		return errdef.USER_NOT_EXISTS
	}

	if user.CancelStatus > 0 {
		return errdef.USER_ALREADY_CANCEL
	}

	if code := svc.sms.CheckSmsCode(consts.ACCOUNT_CANCEL_TYPE, code, user.MobileNum); code != errdef.SUCCESS {
		return code
	}

	cols := "cancel_tm, cancel_status, update_at"
	condition := fmt.Sprintf("id=%d", user.Id)
	now := int(time.Now().Unix())
	user.UpdateAt = now
	user.CancelStatus = consts.LOGGING_OFF
	user.CancelTm = now + consts.LOGGED_OUT_TM
	if _, err := svc.user.UpdateUserInfos(cols, condition); err != nil {
		log.Log.Errorf("user_trace: update user info fail, userId:%s, err:%s", user.UserId, err)
		return errdef.USER_CANCEL_FAIL
	}

	return errdef.SUCCESS
}
