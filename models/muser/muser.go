package muser

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/tools/tencentCloud"
	"cmart-service/server/util"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/go-xorm/xorm"
	"regexp"
	"strconv"
	"strings"
)

type UserModel struct {
	User           *models.User
	VersionControl *models.AppVersionControl
	Engine         *xorm.Session
	*base
}

type TencentImUser struct {
	UserId   string                 `json:"user_id"`
	NickName string                 `json:"nick_name"`
	Avatar   tencentCloud.BucketURI `json:"avatar"`
	Sign     string                 `json:"sign"`
}

func NewUserModel(engine *xorm.Session) *UserModel {
	return &UserModel{
		User:           new(models.User),
		VersionControl: new(models.AppVersionControl),
		Engine:         engine,
	}
}

// 后台封禁用户请求参数
type ForbidUserParam struct {
	Id string `json:"id"`
}

// 后台解封用户请求参数
type UnForbidUserParam struct {
	Id string `json:"id"`
}
type CommonUserIDRequest struct {
	Id int `json:"id" binding:"required"`
}
type ResetUserDealPassRequest struct {
	CommonUserIDRequest
	Pass string `json:"pass"`
}

// AirdropCollectionParams  空投藏品参数
type AirdropCollectionParams struct {
	ItemId   []string `json:"item_id" binding:"required"`    //拥有藏品ID
	ToItemId string   `json:"to_item_id" binding:"required"` //空投藏品ID
	Count    int      `json:"count"`                         //拥有某个藏品的数量
}

// AirdropUserCollectionParams  空投藏品参数
type AirdropUserCollectionParams struct {
	UserId   []string `json:"user_id" binding:"required"`    //拥有藏品ID
	ToItemId string   `json:"to_item_id" binding:"required"` //空投藏品ID
}

// 用户简单信息返回
type UserInfoResp struct {
	UID           string `json:"uid"`
	Nickname      string `json:"nickname"`
	Avatar        string `json:"avatar"`
	Verified      int    `json:"verified"`
	Address       string `json:"address"`
	Mobile        string `json:"mobile"`
	RealName      string `json:"real_name"`
	IsSetDealPass bool   `json:"is_set_deal_pass"`
}

type User struct {
	UID        string `json:"uid"` // 用户uid
	Token      string `json:"token"`
	Nickname   string `json:"nickname"`
	Avatar     string `json:"avatar"`
	Verified   int    `json:"verified"` // 1:已实名　0:未实名
	Address    string `json:"address"`
	Mobile     string `json:"mobile"`
	OpType     int    `json:"op_type"` // 0 登录 1 注册
	InviteCode string `json:"invite_code"`
}

// 登陆请求所需的参数
type LoginParams struct {
	Platform int `json:"platform" example:"0"` // 平台 0 android 1 iOS 2 web
	//Token     string   `binding:"required" json:"token" example:"客户端token"`
	OpToken  string `binding:"required" json:"op_token" example:"客户端返回的运营商token"`
	Operator string `binding:"required" json:"operator" example:"客户端返回的运营商，CMCC:中国移动通信, CUCC:中国联通通讯, CTCC:中国电信"`
}

// 用户反馈请求参数
type FeedbackParam struct {
	Phone    string `binding:"required" json:"phone" example:"手机号"`
	Describe string `json:"describe" example:"问题描述"`                    // 反馈内容
	Problem  string `binding:"required" json:"problem" example:"遇到的问题"` // 遇到的问题
	Pics     string `json:"pics" example:"图片列表"`                        // 图片（多张逗号分隔）
}

// 绑定设备token
type BindDeviceTokenParam struct {
	DeviceToken string `json:"device_token" binding:"required"` // 设备token（推送）
	Platform    int    `json:"platform"`                        // 平台 0 android 1 ios 2 web
}

// SetUserDealPassRequest 设置交易密码
type SetUserDealPassRequest struct {
	OldPass    string `form:"old_pass"`
	DealPass   string `form:"deal_pass" binding:"required"`
	RepeatPass string `form:"repeat_pass" binding:"required"`
}

var validPhone = regexp.MustCompile(`^1\d{10}$`)

// 检验手机号
func (m *UserModel) CheckCellPhoneNumber(mobileNum string) bool {
	return validPhone.MatchString(mobileNum)
}

// 手机号查询用户
func (m *UserModel) FindUserByPhone(mobileNum string) (*models.User, error) {
	m.User = new(models.User)
	ok, err := m.Engine.Where("mobile_num=?", mobileNum).Get(m.User)
	if err != nil {
		log.Log.Errorf("user_trace: find user by phone err:%s", err)
		return nil, err
	}

	if !ok {
		return nil, nil
	}

	return m.User, nil
}

// userid查询用户
func (m *UserModel) FindUserByDb(userId string) *models.User {
	m.User = new(models.User)
	ok, err := m.Engine.Where("user_id=?", userId).Get(m.User)
	if !ok || err != nil {
		log.Log.Errorf("user_trace: find user by userid err:%s, user:%v", err, m.User)
		return nil
	}

	return m.User
}

func (m *UserModel) FindUserByUserid(userId string) *models.User {
	uInfo, err := m.FindUserByRds(userId)
	if uInfo != nil && err == nil {
		return uInfo
	}

	// redis无 数据库load
	dbInfo := m.FindUserByDb(userId)
	if dbInfo != nil {
		m.SetUserToRds(userId, dbInfo)
	}

	return dbInfo
}

// 从redis获取用户信息
func (m *UserModel) FindUserByRds(userId string) (*models.User, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.USER_INFO, userId))
	if info == "" || err != nil {
		return nil, err
	}

	uInfo := &models.User{}
	if err := util.JsonFast.UnmarshalFromString(info, uInfo); err != nil {
		return nil, err
	}

	return uInfo, nil
}

// 用户信息设置到redis
func (m *UserModel) SetUserToRds(userId string, uInfo *models.User) error {
	info, err := util.JsonFast.MarshalToString(uInfo)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.USER_INFO, userId), rdskey.KEY_EXPIRE_MIN*10, info)
}

// 从redis删除用户缓存
func (m *UserModel) DelUserByRds(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.USER_INFO, userId))
}

// 通过用户hash地址 查询用户
func (m *UserModel) FindUserByHashAddr(hashAddr string) (*models.User, error) {
	info := new(models.User)
	ok, err := m.Engine.Where("user_hash=?", hashAddr).Get(info)
	if !ok || err != nil {
		log.Log.Errorf("user_trace: find user by hash err:%s, user:%v", err, info)
		return nil, err
	}

	return info, nil
}

func (m *UserModel) FindUserByNickName(keyword string) (*models.User, error) {
	info := new(models.User)
	ok, err := m.Engine.Where("nick_name=?", keyword).Get(info)
	if !ok || err != nil {
		log.Log.Errorf("user_trace: find user by hash err:%s, user:%v", err, info)
		return nil, err
	}

	return info, nil
}

// userid列表查询用户
func (m *UserModel) FindUserByUserids(userIds string, offset, size int) []*models.User {
	var list []*models.User
	sql := fmt.Sprintf("SELECT * FROM user WHERE user_id in(%s) ORDER BY id DESC LIMIT ?, ?", userIds)
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		log.Log.Errorf("user_trace: get user list err:%s", err)
		return nil
	}

	return list
}

// 分页获取用户列表（后台）
func (m *UserModel) GetUserList(offset, size int) []*models.User {
	var list []*models.User
	if err := m.Engine.Desc("id").Limit(size, offset).Find(&list); err != nil {
		log.Log.Errorf("user_trace: get user list err:%s", err)
		return []*models.User{}
	}

	return list
}

// 添加用户
func (m *UserModel) AddUser() error {
	if _, err := m.Engine.InsertOne(m.User); err != nil {
		log.Log.Errorf("user_trace: add user err:%s", err)
		return err
	}

	return nil
}

func (m *UserModel) UpdateUser() (int64, error) {
	return m.Engine.Where("id=?", m.User.Id).Update(m.User)
}

// 昵称是否重复
func (m *UserModel) IsRepeatOfNickName(nickName, userId string) bool {
	count, _ := m.Engine.Where("nick_name = ? and user_id != ?", nickName, userId).Count(&models.User{})
	if count > 0 {
		return true
	}

	return false
}

// 更新用户信息
func (m *UserModel) UpdateUserInfo() error {
	if _, err := m.Engine.Where("id=?", m.User.Id).
		Cols("avatar, nick_name, update_at").
		Update(m.User); err != nil {
		return err
	}

	return nil
}

// 更新用户信息
func (m *UserModel) UpdateUserInfos(cols, condition string) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(m.User)
}

// 更新用户状态
func (m *UserModel) UpdateUserStatus(id string) error {
	if _, err := m.Engine.Where("id=?", id).Cols("status, update_at").Update(m.User); err != nil {
		log.Log.Errorf("user_trace: update user status err:%s", err)
		return err
	}

	return nil
}

// 注销用户账号
func (m *UserModel) CancelUserAccount(user *models.User) (int64, error) {
	return m.Engine.Where("id=?", user.Id).Cols("cancel_status, mobile_num, update_at").Update(user)
}

// 添加系统头像请求参数
type AddSystemAvatarParams struct {
	Avatar    string `json:"avatar"`
	Sortorder int    `json:"sortorder"`
}

// 获取用户总数
func (m *UserModel) GetUserTotalCount() int64 {
	count, err := m.Engine.Where("account_type=0").Count(&models.User{})
	if err != nil {
		return 0
	}

	return count
}

// 获取用户总数
func (m *UserModel) GetUserTotalCountByKeyWord(searchType, keyword, status, cancelStatus, orderType, orderName, itemId,
	channelId string, minTm, maxTm, total int, userIds []string) int64 {

	idArr := make([]string, 0)
	flag := false
	if itemId != "" {
		uSql := "SELECT"
		uSql += " `ncc`.`owner_id`"
		uSql += " FROM"
		uSql += " `nft_collection_casting` AS `ncc`"
		uSql += " LEFT JOIN `user` AS `u` ON `u`.`user_id` = `ncc`.`owner_id` "
		uSql += " WHERE"
		uSql += " `ncc`.`owner_type` = 0 "
		uSql += " AND `u`.`has_real_auth` = 1 "
		uSql += fmt.Sprintf(" and item_id IN ( %s ) ", "'"+strings.Join(strings.Split(itemId, ","), "','")+"'")
		uSql += " GROUP BY"
		uSql += " `ncc`.`owner_id` "
		uSql += " HAVING"
		uSql += " count("
		uSql += " DISTINCT ( `ncc`.`item_id` ))= " + strconv.Itoa(len(strings.Split(itemId, ",")))

		if total > 0 {
			uSql += fmt.Sprintf(" AND count(1) >=%d ", total)
		}

		if err := m.Engine.SQL(uSql).Find(&idArr); err != nil {
			return 0
		}
		flag = true
	}

	sql := "SELECT"
	sql += " count(DISTINCT(`u`.`user_id`))"
	sql += " FROM"
	sql += " `user` AS `u`"
	sql += " LEFT JOIN `nft_collection_casting` AS `ncc` ON `u`.`user_id` = `ncc`.`owner_id` "
	sql += " WHERE `u`.`account_type`=0"

	if flag {
		idStr := "'" + strings.Join(idArr, "','") + "'"
		sql += fmt.Sprintf(" and `owner_id` IN (%s)", idStr)
	}

	if !flag && len(userIds) > 0 {
		uids := strings.Join(userIds, ",")
		sql += fmt.Sprintf(" AND u.`user_id` IN (%s)", uids)
	}

	if channelId != "" {
		sql += fmt.Sprintf(" and `channel_id` IN (%s)", channelId)
	}

	//关键字查询
	if keyword != "" {
		if searchType == "uid" {
			sql += " and `u`.`user_id` =" + keyword + " "
		} else {
			sql += " and `u`.`" + searchType + "` LIKE '%" + keyword + "%' "
		}
	}

	//状态查询
	if status != "" {
		sql += fmt.Sprintf(" AND u.status='%s' ", status)
	}

	//注销状态查询
	if cancelStatus != "" {
		sql += fmt.Sprintf(" AND u.cancel_status='%s' ", cancelStatus)
	}

	if minTm > 0 && maxTm > 0 {
		sql += fmt.Sprintf(" AND u.create_at >= %d AND u.create_at <= %d ", minTm, maxTm)
	}

	/*if itemId != "" {
		itemIdStr := "'" + strings.Join(strings.Split(itemId, ","), "','") + "'"
		sql += fmt.Sprintf(" AND `item_id` IN ( %s ) ", itemIdStr)
	}*/
	log.Log.Infof("user_trace: sql :%s", sql)
	count, err := m.Engine.SQL(sql).Count()
	if err != nil {
		return 0
	}

	return count
}

// 设置注册ip
func (m *UserModel) SetRegisterIp(ip string) {
	m.User.RegIp = ip
}

// 设置uid
func (m *UserModel) SetUid(uid string) {
	m.User.UserId = uid
}

// 设置昵称
func (m *UserModel) SetNickName(name string) {
	m.User.NickName = name
}

// 设置手机号
func (m *UserModel) SetPhone(mobileNum string) {
	m.User.MobileNum = mobileNum
}

// 设置用户头像
func (m *UserModel) SetAvatar(avatar string) {
	m.User.Avatar = avatar
}

// 设置用户类型
func (m *UserModel) SetUserDeviceType(utype int) {
	m.User.DeviceType = utype
}

// 设置设备token
func (m *UserModel) SetDeviceToken(deviceToken string) {
	m.User.DeviceToken = deviceToken
}

// 当前设备登录类型
func (m *UserModel) SetDeviceType(deviceType int) {
	m.User.DeviceType = deviceType
}

// 注册时设备登录来源
func (m *UserModel) SetRegDeviceType(deviceType int) {
	m.User.RegDeviceType = deviceType
}

func (m *UserModel) SetInviteCode(inviteCode string) {
	m.User.InviteCode = inviteCode
}

// 设置用户状态
func (m *UserModel) SetStatus(status int) {
	m.User.Status = status
}

// 设置创建时间
func (m *UserModel) SetCreateAt(tm int64) {
	m.User.CreateAt = int(tm)
}

// 设置更新时间
func (m *UserModel) SetUpdateAt(tm int64) {
	m.User.UpdateAt = int(tm)
}

// 设置密码
func (m *UserModel) SetPassword(password string) {
	m.User.Password = password
}

// 设置用户类型 1 手机号 2 微信 3 QQ 4 微博
func (u *UserModel) SetUserType(userType int) {
	u.User.UserType = userType
}

// 设置用户实名状态 1 已实名
func (u *UserModel) SetRealAuthStatus(status int) {
	u.User.HasRealAuth = status
}

// 设置用户区块链密钥
func (u *UserModel) SetUserSecret(secret string) {
	u.User.UserSecret = secret
}

// 设置登陆时间
func (u *UserModel) SetLastLoginTime(tm int64) {
	u.User.LastLoginTime = int(tm)
}

// 设置用户状态
func (u *UserModel) SetUserStatus() {
	u.User.Status = consts.USER_NORMAL
}

// 设置用户来源渠道
func (u *UserModel) SetChannelId(channelId string) {
	u.User.ChannelId = channelId
}

// 设置用户hash地址
func (u *UserModel) SetUserHash(hashAddr string) {
	u.User.UserHash = hashAddr
}
func (u *UserModel) SetDealPass(pass string) {
	u.User.DealPass = pass
}
func (m *UserModel) GetUserID() string {
	uid := fmt.Sprint(util.GetXID())
	//if len(uid) == 8 {
	//	return uid
	//}
	rds := dao.NewRedisDao()
	ok, err := rds.EXISTS(rdskey.USER_ID_INCR)
	if err != nil {
		log.Log.Errorf("user_trace: uid incr err:%s", err)
		return uid
	}

	if !ok {
		rds.Set(rdskey.USER_ID_INCR, 20000000)
	}

	num := util.GenerateRandnum(1, 33)
	incrUid, err := rds.INCRBY(rdskey.USER_ID_INCR, int64(num))
	if err != nil {
		log.Log.Errorf("user_trace: uid incr err:%s", err)
	}

	return fmt.Sprint(incrUid)
}

// 获取用户token
func (m *UserModel) GetUserToken(uid string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.USER_AUTH, uid))
}

// 保存token(90天过期)
func (m *UserModel) SaveUserToken(uid, token string) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.USER_AUTH, uid), rdskey.KEY_EXPIRE_DAY*90, token)
}

// 删除用户token
func (m *UserModel) DelUserToken(uid string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.USER_AUTH, uid))
}

// key->token  val->uid
func (m *UserModel) SaveUidByToken(uid, token string) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.USER_ID, token), rdskey.KEY_EXPIRE_DAY*90, uid)
}

// 生成邀请码
func (m *UserModel) GenInviteCode() string {
	return fmt.Sprint(util.GetXID())
}

var count int
var failCount int

// 获取用户邀请码
func (m *UserModel) GetUserInviteCode() string {
	//if len(uid) == 8 {
	//	return uid
	//}

	//shareCode = fmt.Sprint(incr)
	//lenth := 6 - len(shareCode)
	//if lenth > 0 {
	//	util.GenSecret(util.MIX_MODE, 6)
	//}
	shareCode := util.GenSecret(util.MIX_MODE, 6)
	inviter := m.FindUserByInviteCode(shareCode)
	if inviter != nil {
		shareCode = fmt.Sprint(util.GetXID())
		failCount++
		log.Log.Errorf("user_trace: invite code already exists, inviter:%+v, shareCode:%s", inviter, shareCode)
		rds := dao.NewRedisDao()
		ok, err := rds.EXISTS(rdskey.INVITE_CODE_INCR)
		if err != nil {
			log.Log.Errorf("proxy_trace: uid incr err:%s", err)
			return shareCode
		}

		if !ok {
			rds.Set(rdskey.INVITE_CODE_INCR, 1)
		}

		incr, err := rds.INCRBY(rdskey.GEN_CODE_TIMES, 1)
		if err != nil {
			log.Log.Errorf("proxy_trace: uid incr err:%s", err)
		}

		if incr%3 == 0 {
			return shareCode
		}

		fmt.Printf("\r\nfail:%v", count)
		return m.GetUserInviteCode()
	}

	count++
	fmt.Printf("\r\nsuccess:%v", count)
	return shareCode
}

// 获取token
func (m *UserModel) GenUserToken(uid, password string) string {
	auth := uid + "_" + strings.ToLower(util.Md5String(uid+"|"+password))
	return auth
}

// 最终按加密规则token校验
func (m *UserModel) TokenValid(account, password, hashcode string) (b bool) {
	md := strings.ToLower(util.MD5(fmt.Sprintf("%s|%s", account, util.Md5String(password))))
	log.Log.Debugf("@@@@@hashcode:%s, md:%s", hashcode, md)
	return md == hashcode
}

// 添加用户实名信息
func (m *UserModel) AddRealAuthInfo(info *models.UserRealAuth) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 获取用户实名信息
func (m *UserModel) GetRealAuthInfoByIdCard(idCard string) (*models.UserRealAuth, error) {
	info := &models.UserRealAuth{}
	ok, err := m.Engine.Where("id_card=?", idCard).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// GetRealAuthInfoByUserId 根据userId获取用户实名信息
func (m *UserModel) GetRealAuthInfoByUserId(userId string) (*models.UserRealAuth, error) {
	info := &models.UserRealAuth{}
	ok, err := m.Engine.Where("user_id=?", userId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 查询 注销账号的用户们
func (m *UserModel) FindCancelAccountUser() ([]*models.User, error) {
	var list []*models.User
	if err := m.Engine.Where("cancel_status=1").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 校验token
func (m *UserModel) VerifyToken(token string) (int, string) {
	var userid, hashcode string
	ks := strings.Split(token, "_")
	if len(ks) != 2 {
		log.Log.Errorf("len(ks) != 2")
		ks = strings.Split(token, "%09")
	}

	if len(ks) == 2 {
		userid = ks[0]
		hashcode = ks[1]
	}

	if len(hashcode) <= 0 {
		log.Log.Errorf("len(hashcode) <= 0")
		return errdef.UNAUTHORIZED, ""
	}

	rdsToken, err := m.GetUserToken(userid)
	if err != nil && err == redis.ErrNil {
		log.Log.Errorf("token_trace: get user token by redis err:%s", err)
		return errdef.UNAUTHORIZED, ""
	}

	// token是否和redis存储的一致
	if res := strings.Compare(rdsToken, token); res != 0 {
		log.Log.Errorf("token_trace: token not match, server token:%s, client token:%s", rdsToken, token)
		return errdef.INVALID_TOKEN, ""
	}

	log.Log.Debugf("client token:%s, server token:%s", token, rdsToken)

	if userid != "" {
		// 给token续约
		if err := m.SaveUserToken(userid, token); err != nil {
			log.Log.Errorf("token_trace: save user token err:%s", err)
		}
	}

	return errdef.SUCCESS, userid
}

// 添加用户活跃记录
func (m *UserModel) AddActivityRecord(userId, ip, path, date string, now int) (int64, error) {
	record := &models.UserActivityRecord{
		UserId:   userId,
		CreateAt: now,
		UpdateAt: now,
		ClientIp: ip,
		Uri:      path,
		DateInfo: date,
	}

	// todo:虚拟列create_time_index 不允许指定值
	return m.Engine.Cols("user_id, create_at, update_at, client_ip, uri, date_info").InsertOne(record)
}

func (m *UserModel) GetUserInfoByItemId(itemId string) ([]*UserInfo, error) {
	sql := "SELECT"
	sql += " `u`.`mobile_num`,`u`.`user_id`"
	sql += " FROM"
	sql += " `nft_collection_casting` AS `ncc`"
	sql += " LEFT JOIN `user` AS `u` ON `ncc`.`owner_id` = `u`.`user_id` "
	sql += " WHERE"
	sql += " `ncc`.`owner_type` = 0 "
	sql += fmt.Sprintf(" and `item_id` =  '%s' ", itemId)

	var list []*UserInfo
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *UserModel) GetUserListByItemId(itemId string) ([]*UserInfo, error) {
	sql := "SELECT"
	sql += " `u`.*, count(ncc.id) as count "
	sql += " FROM"
	sql += " `nft_collection_casting` AS `ncc`"
	sql += " LEFT JOIN `user` AS `u` ON `ncc`.`owner_id` = `u`.`user_id`"
	sql += " WHERE 1=1"

	if itemId != "" {
		sql += fmt.Sprintf(" and `ncc`.`item_id` in(%s) ", itemId)
	}
	sql += " AND `ncc`.`owner_type` =0 AND `ncc`.is_delete=0 group by `u`.`user_id`"
	sql += " HAVING count(DISTINCT ( item_id ))=" + strconv.Itoa(len(strings.Split(itemId, ",")))

	var list []*UserInfo
	log.Log.Infof("sql:%s", sql)
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *UserModel) GetUserListByIdList(userId string) ([]*UserInfo, error) {
	sql := "SELECT"
	sql += " *"
	sql += " FROM"
	sql += " `user`"
	sql += " WHERE `account_type`=0"

	if userId != "" {
		sql += fmt.Sprintf(" and `user_id` in(%s) ", userId)
	}

	var list []*UserInfo
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 通过渠道id获取用户列表
func (m *UserModel) FindUserListByChannelId(cols, channelId string) ([]*models.User, error) {
	var list []*models.User
	if cols != "" {
		m.Engine.Cols(cols)
	}

	if err := m.Engine.Where("channel_id=?", channelId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 通过邀请码获取用户
func (m *UserModel) FindUserByInviteCode(inviteCode string) *models.User {
	user := &models.User{}
	ok, err := m.Engine.Where("invite_code = ?", inviteCode).Get(user)
	if !ok || err != nil {
		return nil
	}

	return user
}

// 邀请记录
type InviteInfoResp struct {
	UserId   string `json:"user_id"`
	CreateAt int    `json:"create_at"`
	Date     string `json:"date"`
}

func (m *UserModel) GetInviteInfo(condition string, offset, size int) ([]*models.UserInviteRecord, error) {
	var list []*models.UserInviteRecord
	engine := m.Engine
	engine.Where(condition)
	if offset >= 0 && size > 0 {
		engine.Limit(size, offset)
	}

	if err := engine.Find(&list); err != nil {
		return nil, err
	}
	log.Log.Infof(engine.LastSQL())

	return list, nil
}

// 添加邀请记录
func (m *UserModel) AddInviteRecord(inviterId, inviteeId, inviteCode, dateInfo string, inviteType, now int) (int64, error) {
	record := &models.UserInviteRecord{
		InviteeId:  inviteeId,
		InviterId:  inviterId,
		InviteCode: inviteCode,
		CreateAt:   now,
		UpdateAt:   now,
		DateInfo:   dateInfo,
		InviteType: inviteType,
	}

	return m.Engine.Cols("invitee_id, inviter_id, invite_code, date_info, invite_type, create_at, update_at").InsertOne(record)
}

type InviteTotalInfo struct {
	Date  string `json:"date"`
	Total int    `json:"total"`
}

const (
	GET_INVITE_TOTAL_BY_DATE = "SELECT date_info AS date,count(id) AS total FROM user_invite_record WHERE inviter_id=? AND date_info>=? " +
		"AND date_info<=? GROUP BY date_info" //ORDER BY date_info DESC"
)

func (m *UserModel) GetInviteTotalByDate(inviterId, beginDate, endDate string) ([]*InviteTotalInfo, error) {
	var list []*InviteTotalInfo
	if err := m.Engine.SQL(GET_INVITE_TOTAL_BY_DATE, inviterId, beginDate, endDate).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

type InviteRankInfo struct {
	InviterId string `json:"inviter_id"`
	Count     int    `json:"count"`
	NickName  string `json:"nick_name" xorm:"-"`
	Avatar    string `json:"avatar" xorm:"-"`
}

const (
	GET_INVITE_RANK = "select inviter_id,count(distinct(invitee_id)) as count from user_invite_record AS uir " +
		"LEFT JOIN nft_orders AS nor ON uir.`invitee_id`=nor.user_id WHERE nor.pay_status=2 AND uir.invite_type=0 " +
		"AND uir.create_at>=1685595600 AND uir.create_at<=1685808000 GROUP BY inviter_id ORDER BY count DESC LIMIT 10"
)

func (m *UserModel) GetInviteRank() ([]*InviteRankInfo, error) {
	var list []*InviteRankInfo
	if err := m.Engine.SQL(GET_INVITE_RANK).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *UserModel) GetInviteRankByRds(start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.RANK_INVITE_ACTIVITY, start, end, false)
}

// 获取用户有效拉新数
func (m *UserModel) GetInviteNum(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZSCORE(rdskey.RANK_INVITE_ACTIVITY, userId)
}

// 更新有效拉新总榜
func (m *UserModel) UpdateInviteRankByRds(integral int64, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.RANK_INVITE_ACTIVITY, integral, userId)
}

func (m *UserModel) RecordInviteUser(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.RANK_INVITE_USER, userId)
}

func (m *UserModel) HasExistsByInviteUser(userId string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SISMEMBER(rdskey.RANK_INVITE_USER, userId)
}
