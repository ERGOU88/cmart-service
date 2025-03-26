package muser

import (
	"errors"
	"fmt"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/util"
	"time"
)

type mobileRegister struct {
	*base
}

// 实例
func NewMobileRegister() *mobileRegister {
	r := &mobileRegister{&base{}}
	return r
}

// 用户手机注册
func (r *mobileRegister) Register(u *UserModel, platform int, mobileNum, clientIp, channelId string) error {
	key := rdskey.MakeKey(rdskey.LOGIN_REPEAT, consts.TYPE_MOBILE, mobileNum)
	// 验证重复注册
	ok, err := IsReapeat(key)
	if !ok || err != nil{
		log.Log.Errorf("reg_trace: repeat register mobile num %s", mobileNum)
		return errors.New("repeat register")
	}

	rds := dao.NewRedisDao()
	if _, err := rds.EXPIRE64(key, rdskey.KEY_EXPIRE_MIN); err != nil {
		log.Log.Errorf("reg_trace: expire login repeat key err:%s", err)
	}

	if channelId == "" {
		channelId = fmt.Sprint(platform)
	}

	r.newUser(u, platform, mobileNum, clientIp, channelId)

	return nil
}

// 设置用户相关信息
func (r *mobileRegister) newUser(u *UserModel, platform int, phone, clientIp, channelId string) *UserModel {
	now := time.Now().Unix()
	// 8位uid
	u.SetUid(u.GetUserID())
	u.SetNickName(r.newDefaultNickName(phone))
	u.SetPhone(phone)
	u.SetAvatar(r.defaultAvatar())
	u.SetDeviceType(platform)
	u.SetCreateAt(now)
	u.SetUpdateAt(now)
	u.SetLastLoginTime(now)
	u.SetPassword("")
	u.SetUserType(consts.TYPE_MOBILE)
	u.SetLastLoginTime(now)
	u.SetRegisterIp(clientIp)
	u.SetUserStatus()
	u.SetChannelId(channelId)
	u.SetRegDeviceType(platform)
	u.SetInviteCode(u.GetUserInviteCode())
	// todo:
	//hash := util.GenSecret(util.MIX_MODE, 18)
	//u.SetUserHash(hash)
	return u
}

// 默认昵称
func (r *mobileRegister) newDefaultNickName(mobileNum string) string {
	str := mobileNum
	length := len(str)
	// 手机号后4位
	str = str[len(str)-4: length]
	return  fmt.Sprintf("收藏家%d%s", util.GenerateRandnum(10000, 99999), str)
}

// 验证重复
func IsReapeat(key string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SETNX(key)
}
