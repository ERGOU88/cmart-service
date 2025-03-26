package mdraw

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/util"
	"time"
)

// 助力 展示内容信息
type AssistanceContentInfo struct {
	ItemId       string `json:"item_id"`       // 藏品id
	ItemName     string `json:"item_name"`     // 藏品名称
	ItemCover    string `json:"item_cover"`    // 藏品封面
	ItemPrice    string `json:"item_price"`    // 藏品价格
	ItemTag      string `json:"item_tag"`      // 藏品标签
	ItemStock    int    `json:"item_stock"`    // 藏品库存
	SellingPoint string `json:"selling_point"` // 藏品卖点
}

type AssistanceDetail struct {
	UserId        string `json:"user_id"`        // 发起者用户id
	Avatar        string `json:"avatar"`         // 发起者头像
	NickName      string `json:"nick_name"`      // 发起者昵称
	RemainTm      int    `json:"remain_tm"`      // 助力结束剩余时长 0 表示已结束
	AssistanceNum int    `json:"assistance_num"` // 可助力人数
	AssistedNum   int    `json:"assisted_num"`   // 已助力人数

	CurUserId     string `json:"cur_user_id"`    // 当前用户id 未登录为空
	CurAvatar     string `json:"cur_avatar"`     // 当前用户头像
	HasAssistance bool   `json:"has_assistance"` // 当前用户是否已助力

	AssistanceList []*AssistanceUserInfo `json:"assistance_list"` // 助力用户列表
	Content        AssistanceContentInfo `json:"content"`         // 内容
	ChannelId      string                `json:"channel_id"`      // 渠道id
}

// 助力用户信息
type AssistanceUserInfo struct {
	UserId   string `json:"user_id"`
	Avatar   string `json:"avatar"`
	NickName string `json:"nick_name"`
}

// 记录用户发起的助力
func (m *DrawModel) InitAssistanceRecord(info *models.InitiateAssistanceRecord) (int64, error) {
	return dao.AppEngine.InsertOne(info)
}

// 获取用户发起的助力
func (m *DrawModel) GetInitAssistanceRecordByDb(userId, activityId string) (*models.InitiateAssistanceRecord, error) {
	info := &models.InitiateAssistanceRecord{}
	ok, err := dao.AppEngine.Where("user_id=? AND activity_id=?", userId, activityId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 从redis获取用户发起的助力信息
func (m *DrawModel) GetInitAssistanceRecordByRds(userId, activityId string) (*models.InitiateAssistanceRecord, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.DRAW_INIT_ASSIST_INFO, userId, activityId))
	if info == "" || err != nil {
		return nil, err
	}

	rInfo := &models.InitiateAssistanceRecord{}
	if err := util.JsonFast.UnmarshalFromString(info, rInfo); err != nil {
		return nil, err
	}

	return rInfo, nil
}

// 从redis/mysql 获取用户发起的助力信息
func (m *DrawModel) GetInitAssistanceRecord(userId, activityId string) (*models.InitiateAssistanceRecord, error) {
	info, err := m.GetInitAssistanceRecordByRds(userId, activityId)
	if info != nil && err == nil {
		return info, err
	}

	// redis无 数据库load
	dbInfo, err := m.GetInitAssistanceRecordByDb(userId, activityId)
	if dbInfo != nil && err == nil {
		// 设置到redis
		m.SetInitAssistInfoToRds(userId, activityId, dbInfo)
	}

	return dbInfo, nil
}

// 用户发起的助力信息设置到redis
func (m *DrawModel) SetInitAssistInfoToRds(userId, activityId string, rInfo *models.InitiateAssistanceRecord) error {
	info, err := util.JsonFast.MarshalToString(rInfo)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.DRAW_INIT_ASSIST_INFO, userId, activityId), rdskey.KEY_EXPIRE_MIN*60, info)
}

// 删除用户发起的助力信息缓存
func (m *DrawModel) DelInitAssistInfoByRds(userId, activityId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.DRAW_INIT_ASSIST_INFO, userId, activityId))
}

// 添加好友助力记录
func (m *DrawModel) AddFriendAssistanceRecord(info *models.FriendAssistanceRecord) (int64, error) {
	return dao.AppEngine.InsertOne(info)
}

// 从db获取好友助力记录
func (m *DrawModel) FindFriendAssistListByDb(cols, assistanceId, userId, activityId string) ([]*models.FriendAssistanceRecord, error) {
	var list []*models.FriendAssistanceRecord
	if cols != "" {
		dao.AppEngine.Cols(cols)
	}

	if err := dao.AppEngine.Where("activity_id=? AND assistance_id=? AND user_id=?", activityId, assistanceId, userId).
		Asc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 从redis获取好友助力记录
func (m *DrawModel) FindFriendAssistListByRedis(userId, activityId string) ([]string, error) {
	rds := dao.NewRedisDao()
	return rds.ZRANGEString(rdskey.MakeKey(rdskey.DRAW_ASSIST_USER, userId, activityId), 0, 3)
}

// redis记录助力用户 userId 助力发起者 toUserId 助力者 tm 助力时间
func (m *DrawModel) RecordAssistUserByRds(userId, toUserId, activityId string, tm int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZADD(rdskey.MakeKey(rdskey.DRAW_ASSIST_USER, userId, activityId), tm, toUserId)
}

// redis获取好友助力总数
func (m *DrawModel) GetFriendAssistTotalByRds(userId, activityId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZCARD(rdskey.MakeKey(rdskey.DRAW_ASSIST_USER, userId, activityId))
}

// 从redis/mysql 获取好友助力总数
func (m *DrawModel) GetFriendAssistTotal(assistanceId, userId, activityId string) (int64, error) {
	total, err := m.GetFriendAssistTotalByRds(userId, activityId)
	if total > 0 && err == nil {
		return total, nil
	}

	return m.GetFriendAssistTotalByDb(assistanceId, userId, activityId)
}

// 从redis/mysql 获取好友助力记录
func (m *DrawModel) FindFriendAssistList(cols, assistanceId, userId, activityId string) ([]string, error) {
	uids, err := m.FindFriendAssistListByRedis(userId, activityId)
	if len(uids) > 0 && err == nil {
		return uids, nil
	}

	list, err := m.FindFriendAssistListByDb(cols, assistanceId, userId, activityId)
	if err != nil {
		return []string{}, err
	}

	if list == nil {
		return []string{}, nil
	}

	now := int(time.Now().Unix())
	arr := make([]string, len(list))
	for index, item := range list {
		arr[index] = item.AssistUserId
		m.RecordAssistUserByRds(userId, item.AssistUserId, activityId, now+index)
	}

	return arr, nil
}

// 获取好友助力总数
func (m *DrawModel) GetFriendAssistTotalByDb(assistanceId, userId, activityId string) (int64, error) {
	total, err := dao.AppEngine.Where("activity_id=? AND assistance_id=? AND user_id=?", activityId, assistanceId, userId).Count(&models.FriendAssistanceRecord{})
	if err != nil {
		return 0, err
	}

	return total, nil
}

// 获取某活动下 用户给他人助力的次数
func (m *DrawModel) GetUserAssistTimesByDb(userId, activityId string) (int64, error) {
	total, err := dao.AppEngine.Where("activity_id=? AND assist_user_id=?", activityId, userId).Count(&models.FriendAssistanceRecord{})
	if err != nil {
		return 0, err
	}

	return total, nil
}

// 获取A用户给B用户的助力记录
func (m *DrawModel) GetAssistanceByUserId(assistanceId, userId, activityId, assistUserId string) (*models.FriendAssistanceRecord, error) {
	info := &models.FriendAssistanceRecord{}
	ok, err := dao.AppEngine.Where("activity_id=? AND assistance_id=? AND user_id=? AND assist_user_id=?", activityId, assistanceId,
		userId, assistUserId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取活动的助力总人数
func (m *DrawModel) GetTotalAssistByActivityId(activityId string) (int64, error) {
	total, err := dao.AppEngine.Where("activity_id=?", activityId).Count(&models.FriendAssistanceRecord{})
	if err != nil {
		return 0, err
	}

	return total, nil
}
