package muser

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"time"
)

type base struct {
}

// 获取版本号
func (m *base) getVersion(c *gin.Context) string {
	return c.GetHeader("Version")
}

// 获取设备类型
func (m *base) getDeviceType(c *gin.Context) int {
	switch util.GetClient(c.Request.UserAgent()) {
	case util.IPHONE, util.IPad, util.Ios:
		return int(consts.IOS_PLATFORM)
	case util.ANDROID:
		return int(consts.ANDROID_PLATFORM)
	default:
		return int(consts.ANDROID_PLATFORM)
	}
}

// 默认头像
func (m *base) defaultAvatar() string {
	return consts.DEFAULT_AVATAR
}

// 默认昵称
func (m *base) getNickName(nickName string) string {
	if nickName == "" {
		nickName = "FPV用户"
	}

	nickNameNum, err := m.IncrNickNameNum()
	if err != nil {
		log.Log.Errorf("social_trace: user nickname incr err:%s", err)
	}

	if nickNameNum < 10 {
		return fmt.Sprintf("%s0%d%d", nickName, nickNameNum, util.GenerateRandnum(10000, 99999))
	}

	return fmt.Sprintf("%s%d%d", nickName, nickNameNum, util.GenerateRandnum(10000, 99999))
}

func (m *base) IncrNickNameNum() (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCR(rdskey.USER_NICKNAME_INCR)
}

type tcyAddResult struct {
	sig string
	err error
}

// 注册腾讯云im用户，返回sig
//func (m *base) tcyAddUser(u *models.Users) chan tcyAddResult {
//	ch := make(chan tcyAddResult, 1)
//	go func() {
//		t1 := time.Now()
//		sig, err := im.Im.AddUser(u.UserId, u.NickName, u.Avatar)
//		if err != nil {
//			ch <- tcyAddResult{"", err}
//		}
//
//		if err == nil && sig != "" {
//			ch <- tcyAddResult{sig, err}
//		}
//
//		log.Log.Debug("register tencent cloud user: %dms", time.Now().Sub(t1)/time.Millisecond)
//	}()
//
//	return ch
//}

// 设置用户信息
func (m *base) newUser(u *UserModel, c *gin.Context, avatar, nickName string, gender, socialType int) {
	now := time.Now().Unix()
	m.setDefaultInfo(u, avatar)
	u.SetUserType(socialType)
	u.SetDeviceType(m.getDeviceType(c))
	u.SetNickName(m.getNickName(nickName))
	u.SetLastLoginTime(now)
	// todo 暂时先使用时间 + 4位随机数 生成uid
	u.SetUid(u.GetUserID())
	u.SetCreateAt(now)
	u.SetUpdateAt(now)
	u.SetPassword("")
	return
}

// 设置默认信息
func (m *base) setDefaultInfo(u *UserModel, avatar string) {
	u.SetAvatar(consts.DEFAULT_AVATAR)
	if avatar != "" {
		u.SetAvatar(avatar)
	}
}

// uid 8位
func (m *base) getUserID() string {
	uid := fmt.Sprint(util.GetXID())
	if len(uid) == 8 {
		return uid
	}

	rds := dao.NewRedisDao()
	ok, err := rds.EXISTS(rdskey.USER_ID_INCR)
	if err != nil {
		log.Log.Errorf("user_trace: uid incr err:%s", err)
		return uid
	}

	if !ok {
		rds.Set(rdskey.USER_ID_INCR, 10240102)
	}

	num := util.GenerateRandnum(1, 33)
	incrUid, err := rds.INCRBY(rdskey.USER_ID_INCR, int64(num))
	if err != nil {
		log.Log.Errorf("user_trace: uid incr err:%s", err)
	}

	return fmt.Sprint(incrUid)
}
