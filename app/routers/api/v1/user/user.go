package user

import (
	"cmart-service/server/app/controller/cuser"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

// 获取短信验证码
func SmsCode(c *gin.Context) {
	reply := errdef.New(c)
	mobile := c.PostForm("mobile")
	sendType := c.PostForm("sendType") // 短信类型 1 账户登陆/注册 2 验证旧手机 3 更换手机绑定 4 注销账号 10 绑定银行卡

	svc := cuser.New(c)
	defer svc.Engine.Close()
	syscode := svc.SendSmsCode(mobile, sendType)

	reply.Response(http.StatusOK, syscode)
}

// 短信验证码登陆
func SmsCodeLogin(c *gin.Context) {
	reply := errdef.New(c)
	mobile := c.PostForm("mobile")
	vcode := c.PostForm("vcode")
	channelId := c.PostForm("channel_id")
	platform, _ := strconv.Atoi(c.DefaultPostForm("platform", "0"))
	inviteCode := c.PostForm("invite_code")
	log.Log.Infof("invite_trace: mobileNum:%s, invite_code:%s, channelId:%s", mobile, inviteCode, channelId)

	svc := cuser.New(c)
	defer svc.Engine.Close()
	// 短信验证码登陆/注册
	syscode, user := svc.SmsCodeLogin(mobile, vcode, channelId, inviteCode, platform)
	if syscode != errdef.SUCCESS {
		log.Log.Errorf("sms_trace: 用户短信验证码登陆/注册失败，mobile:%+v", mobile)
		reply.Response(http.StatusOK, syscode)
		return
	}

	reply.Data["detail"] = user
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 手机一键登陆
func MobilePhoneLogin(c *gin.Context) {
	reply := errdef.New(c)
	platform, _ := strconv.Atoi(c.DefaultPostForm("platform", "0"))
	opToken := c.PostForm("op_token")
	operator := c.PostForm("operator")
	channelId := c.PostForm("channel_id")

	svc := cuser.New(c)
	defer svc.Engine.Close()
	// 手机一键登陆/注册
	syscode, user := svc.MobileLoginOrReg(platform, opToken, operator, channelId)
	if syscode != errdef.SUCCESS {
		log.Log.Error("user_trace: 用户登陆/注册失败")
		reply.Response(http.StatusOK, syscode)
		return
	}

	//log.Log.Debugf("freeLogin: user info: %+v", user)

	reply.Data["detail"] = user
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 用户信息
func UserInfo(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	svc := cuser.New(c)
	defer svc.Engine.Close()
	// 获取用户信息
	syscode, userInfo := svc.GetUserInfoByUserid(userId)
	if syscode != errdef.SUCCESS {
		reply.Response(http.StatusOK, errdef.USER_NOT_EXISTS)
		return
	}

	reply.Data["detail"] = userInfo
	reply.Response(http.StatusOK, errdef.SUCCESS)
}

// 修改用户信息
func EditUserInfo(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	nickname := c.PostForm("nickname")
	itemId := c.PostForm("itemId")

	if nickname == "" && itemId == "" {
		log.Log.Errorf("user_trace: invalid param, nickname:%s, itemId:%s", nickname, itemId)
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	// 修改用户信息
	syscode := svc.EditUserInfo(userId, nickname, itemId)
	reply.Response(http.StatusOK, syscode)
}

// 绑定设备token
func BindDeviceToken(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	deviceToken := c.PostForm("device_token")
	platform, err := strconv.Atoi(c.PostForm("platform"))
	if deviceToken == "" || err != nil {
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	syscode := svc.BindDeviceToken(userId, deviceToken, platform)
	reply.Response(http.StatusOK, syscode)
}

// 版本更新(load数据库)
func VersionUp(c *gin.Context) {
	reply := errdef.New(c)
	var versions []string
	versions = c.Request.Header["Version"]
	var version string
	if len(versions) > 0 {
		version = versions[0]
	}

	log.Log.Infof("configure_trace: cur client version:%s", version)

	// debug模式不校验强更版本
	//if conf.Global.Debug {
	//	return
	//}

	svc := cuser.New(c)
	defer svc.Engine.Close()
	syscode, upgrade := svc.VersionUp(version)
	if syscode != errdef.SUCCESS {
		reply.Response(http.StatusOK, errdef.SUCCESS)
		return
	}

	reply.Data["upgrade"] = upgrade
	reply.Response(http.StatusOK, errdef.SUCCESS)
	return
}

func RealAuth(c *gin.Context) {
	reply := errdef.New(c)
	cardNo := c.PostForm("idcard")
	realName := c.PostForm("realname")
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	log.Log.Infof("cardNo:%s, realName:%s, userId:%s", cardNo, realName, userId)
	svc := cuser.New(c)
	defer svc.Engine.Close()
	code := svc.UserRealAuth(userId, cardNo, realName)
	reply.Response(http.StatusOK, code)
}

func UserAvatarList(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := cuser.New(c)
	defer svc.Engine.Close()
	page := c.PostForm("page")
	size := c.PostForm("size")
	code, list := svc.UserAvatarList(userId, page, size)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func CheckSmsCode(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	mobileNum := c.PostForm("mobile")
	smsCode := c.PostForm("code")

	svc := cuser.New(c)
	defer svc.Engine.Close()
	sysCode := svc.CheckSmsCodeByOldMobileNum(userId, mobileNum, smsCode)
	reply.Response(http.StatusOK, sysCode)
}

func ChangeMobileNum(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	newMobileNum := c.PostForm("newMobileNum")
	oldMobileNum := c.PostForm("oldMobileNum")
	smsCode := c.PostForm("code")

	svc := cuser.New(c)
	defer svc.Engine.Close()
	code := svc.ChangeMobileNum(userId, newMobileNum, oldMobileNum, smsCode)
	reply.Response(http.StatusOK, code)
}

func CancelAccount(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	code := c.PostForm("code")

	svc := cuser.New(c)
	defer svc.Engine.Close()
	sysCode := svc.UserCancelAccount(userId, code)
	reply.Response(http.StatusOK, sysCode)
}

func LoginOut(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	svc := cuser.New(c)
	defer svc.Engine.Close()
	code := svc.UserLoginOut(userId)
	reply.Response(http.StatusOK, code)
}

func VisitorLogin(c *gin.Context) {
	reply := errdef.New(c)
	svc := cuser.New(c)
	defer svc.Engine.Close()
	//random := util.GenerateRandnum(10000, 99999)
	//mobile := fmt.Sprintf("%s%d", "266666", random)
	random := fmt.Sprint(util.GenerateRandnum(100, 999))
	inviteCode := c.PostForm("invite_code")
	//mobile := fmt.Sprintf("%s%d", "266666", random)

	code, info := svc.RegisterOfficialAccount(fmt.Sprintf("18888888%s", random),
		fmt.Sprintf("0110%s", random[1:]), "", inviteCode, 0)
	if code != errdef.SUCCESS {
		reply.Response(http.StatusOK, errdef.VISITOR_LOGIN_FAIL)
		return
	}

	reply.Data["detail"] = info
	reply.Response(http.StatusOK, code)
}

func WxAccessInfo(c *gin.Context) {
	reply := errdef.New(c)
	code := c.PostForm("code")
	if code == "" {
		log.Log.Errorf("user_trace: invalid code, code:%s", code)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := cuser.New(c)
	defer svc.Engine.Close()

	syscode, info := svc.GetWxAccessTokenInfo(code)
	if info != nil {
		reply.Data["open_id"] = info.Openid
	}

	reply.Response(http.StatusOK, syscode)
}

func InviteRank(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)

	svc := cuser.New(c)
	defer svc.Engine.Close()

	code, list := svc.InviteRankByRds()
	reply.Data["list"] = list
	reply.Data["invite_num"] = svc.GetInviteNum(userId)
	reply.Response(http.StatusOK, code)
}

// SetDealPass 设置交易密码
func SetDealPass(c *gin.Context) {
	reply := errdef.New(c)
	req := muser.SetUserDealPassRequest{}
	err := c.Bind(&req)
	if err != nil {
		reply.Response(http.StatusBadRequest, errdef.USER_DEAL_PASS_EMPTY)
		return
	}
	if req.DealPass != req.RepeatPass {
		reply.Response(http.StatusBadRequest, errdef.USER_DEAL_PASS_NOT_MATCH)
		return
	}
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := cuser.New(c)
	defer svc.Engine.Close()
	code := svc.SetDealPass(userId, &req)
	reply.Response(http.StatusOK, code)
}

// CheckDealPass 校验交易密码
func CheckDealPass(c *gin.Context) {
	reply := errdef.New(c)
	dealPass := c.PostForm("deal_pass")
	if dealPass == "" {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := cuser.New(c)
	defer svc.Engine.Close()
	code := svc.CheckDealPass(dealPass, userId)
	reply.Response(http.StatusOK, code)
}
