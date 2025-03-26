package jwt

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models/muser"
	"fmt"
	jwt_lib "github.com/dgrijalva/jwt-go"
	"github.com/dgrijalva/jwt-go/request"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"time"
)

const JWT_SECRET = "SEgfcgHT#456!@#WE$%!"

// 验证token的中间件
func JwtAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.Contains(path, "/backend/v1/admin/ad/login") || strings.Contains(path, "/backend/v1/admin/login") ||
			strings.Contains(path, "/backend/v1/proxy/login") {
			c.Next()
			return
		}

		channel, _ := c.Get(consts.CHANNEL)
		if channel == consts.PLT_TYPE_H5 {
			if strings.Contains(path, "/api/v1/collection/detail") || strings.Contains(path, "/api/v1/collection/series/detail") {
				c.Next()
				return
			}
		}

		reply := errdef.New(c)
		data, err := request.ParseFromRequest(c.Request, request.OAuth2Extractor, func(token *jwt_lib.Token) (interface{}, error) {
			b := []byte(JWT_SECRET)
			return b, nil
		})

		if data != nil {
			log.Log.Debugf("jwt_data:%+v", data)
			c.Set("jwt_data", data)
		}

		// 如果jwt校验失败
		if err != nil {
			log.Log.Errorf("jwt_trace: auth fail, err:%s", err)
			reply.Response(http.StatusOK, errdef.INVALID_TOKEN)
			c.Abort()
			return
		}

		if strings.Contains(path, "/backend/v1") {
			c.Next()
			return
		}

		userId := GetUserInfo(c, consts.USER_ID)
		token, err := GetUserJwt(userId)
		if token == "" && err == redis.ErrNil {
			// token已过期
			reply.Response(http.StatusOK, errdef.INVALID_TOKEN)
			c.Abort()
			return
		}

		// 正式环境 校验是否其他设备登录
		if config.Global.Mode == string(consts.ModeProd) {
			if token != "" && err == nil {
				// 校验当前用户token 与 redis存储的 是否一致 不一致提示其他设备登录
				if data.Raw != token {
					log.Log.Errorf("jwt_trace: other device login, userId:%s", userId)
					reply.Response(http.StatusOK, errdef.OTHER_DEVICE_LOGIN)
					c.Abort()
					return
				}
			}
		}

		go RecordActiveInfo(GetUserInfo(c, consts.USER_ID), c.ClientIP(), path)
		c.Next()
	}
}

// 获取用户jwt
func GetUserJwt(userId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.USER_AUTH, userId))
}

// 获取jwt过期时间
func GetExpireTime(c *gin.Context) float64 {
	tokenMap, err := Decode(c)
	if err != nil {
		return 0
	}

	v, ok := tokenMap["exp"]
	if !ok {
		return 0
	}

	expire := v.(float64)
	return expire
}

// 获取用户信息
func GetUserInfo(c *gin.Context, key string) string {
	tokenMap, err := Decode(c)
	if err != nil {
		return ""
	}

	v, ok := tokenMap[key]
	if !ok {
		return ""
	}

	return v.(string)
}

// 解析token的内容
func Decode(c *gin.Context) (map[string]interface{}, error) {
	di, exist := c.Get("jwt_data")
	if !exist {
		return nil, fmt.Errorf("no jwt_data")
	}

	data := di.(*jwt_lib.Token)
	mapData := data.Claims.(jwt_lib.MapClaims)

	return mapData, nil
}

type JwtInfo struct {
	Key string      `json:"key"`
	Val interface{} `json:"val"`
}

// 生成jwt
func GenerateJwt(c *gin.Context, info []JwtInfo) (string, error) {
	token, err := Put(c, JWT_SECRET, info...)
	if err != nil {
		return "", err
	}

	return token, nil
}

func Put(c *gin.Context, secret string, kvs ...JwtInfo) (string, error) {
	di, exist := c.Get("jwt_data")
	var mapClaims jwt_lib.MapClaims
	var token *jwt_lib.Token
	if !exist {
		token = jwt_lib.New(jwt_lib.GetSigningMethod("HS256"))
		var ok bool
		mapClaims, ok = token.Claims.(jwt_lib.MapClaims)
		if !ok {
			mapClaims = jwt_lib.MapClaims{}
		}
	} else {
		token = di.(*jwt_lib.Token)
		mapClaims = token.Claims.(jwt_lib.MapClaims)
	}

	for _, kv := range kvs {
		mapClaims[kv.Key] = kv.Val
	}

	token.Claims = mapClaims
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("sign token err:%s", err)
	}

	//c.Header("Authorization", fmt.Sprintf("Bearer %s", tokenString))
	c.Header("Authorization", tokenString)
	return tokenString, nil
}

func Auth(c *gin.Context) (bool, error) {
	data, err := request.ParseFromRequest(c.Request, request.OAuth2Extractor, func(token *jwt_lib.Token) (interface{}, error) {
		b := []byte(JWT_SECRET)
		return b, nil
	})

	if data != nil {
		log.Log.Debugf("jwt_data:%+v", data)
		c.Set("jwt_data", data)
	}

	// 如果jwt校验失败
	if err != nil {
		log.Log.Errorf("jwt_trace: auth fail, err:%s", err)
		return false, err
	}

	return true, nil
}

// todo: 可优化为 用户每日只记录一次活跃
func RecordActiveInfo(userid, ip, path string) {
	if userid == "" {
		return
	}

	session := dao.AppEngine.NewSession()
	defer session.Close()
	now := time.Now()
	umodel := muser.NewUserModel(session)
	//condition := fmt.Sprintf("user_id='%s'", userid)
	//cols := "last_login_time"
	//umodel.User.LastLoginTime = now
	//if _, err := umodel.UpdateUserInfos(cols, condition); err != nil {
	//	log.Log.Errorf("jwt_trace: update login time fail, userId:%s, err:%s", userid, err)
	//}

	dt := now.Format(consts.FORMAT_DATE)
	rds := dao.NewRedisDao()
	num, err := rds.INCRBY(rdskey.MakeKey(rdskey.USER_ACTIVITY_RECORD, userid, dt), 1)
	if err != nil {
		log.Log.Errorf("jwt_trace: incr fail, err:%s", err)
	}

	if num > 1 {
		return
	}

	if _, err := umodel.AddActivityRecord(userid, ip, path, dt, int(now.Unix())); err != nil {
		log.Log.Errorf("jwt_trace: record activity user fail, userId:%s, err:%s", userid, err)
	}

	rds.EXPIRE(rdskey.MakeKey(rdskey.USER_ACTIVITY_RECORD, userid, dt), rdskey.KEY_EXPIRE_DAY)

	return
}
