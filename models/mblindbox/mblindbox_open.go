package mblindbox

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
)

// 中签概率
type Prate struct {
	Rate    int // 万分之 N 的中奖概率
	Total   int // 中签总数量，0 表示无限数量
	CodeA   int // 中签概率起始编码（包含）
	CodeB   int // 中签概率终止编码（包含）
	CurCode int // 中签编号
}

// 用户抽奖详情
type UserOpenBoxDetail struct {
	UserId    string     `json:"user_id"`
	PrizeName string     `json:"prize_name"`
	PrizeImg  string     `json:"prize_img"`
	LevelInfo *LevelInfo `json:"level_info"`
}

// 活动详情
type ActivityDetail struct {
	Id              int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ItemId          string `json:"item_id" xorm:"not null default '' comment('抽签活动关联的物品id[藏品等]') index VARCHAR(128)"`
	Title           string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(512)"`
	Introduction    string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(512)"`
	BeginTm         int    `json:"begin_tm" xorm:"not null default 0 comment('抽签活动开始时间') INT(11)"`
	EndTm           int    `json:"end_tm" xorm:"not null default 0 comment('抽签活动结束时间') INT(11)"`
	ActivityType    int    `json:"activity_type" xorm:"not null default 0 comment('活动类型 0. 抽签提前购') index TINYINT(1)"`
	WinOpenBoxTotal int    `json:"win_OpenBox_total" xorm:"not null default 0 comment('中签总数') INT(11)"`
	Status          int    `json:"status" xorm:"not null default 0 comment('活动状态（0. 关闭 1. 正常 2. 完成抽签）') index TINYINT(1)"`
	CreateAt        int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt        int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	ItemName        string `json:"item_name"`
	PartakeNum      int64  `json:"partake_num"`     // 参与人数
	WinOpenBoxNum   int    `json:"win_OpenBox_num"` // 中签人数
	NewUserNum      int    `json:"new_user_num"`    // 新增用户人数
	AssistNum       int64  `json:"assist_num"`      // 活动助力总人数
	ChannelId       string `json:"channel_id"`      // 藏品id_活动id
}

// 设置抽奖锁
func (m *BlindBoxModel) SetOpenBoxLock(userId string) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.BLINDBOX_LOCK, userId)
	b, err := rds.SETNX(key)
	if err != nil {
		return false, err
	}

	if !b {
		return false, nil
	}

	return true, nil
}

// 设置锁过期时间
func (m *BlindBoxModel) SetOpenBoxLockExpire(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.BLINDBOX_LOCK, userId), 5)
}

// 执行成功 删除锁
func (m *BlindBoxModel) DelOpenBoxLock(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_LOCK, userId))
}

// 获取用户未使用的抽奖券总数
func (m *BlindBoxModel) GetOpenBoxCouponTotalByUser(userId string) (int64, error) {
	return m.Engine.Where("user_id=? AND coupon_type=2 AND status=0", userId).Count(&models.NftCoupon{})
}

// 获取用户未使用的抽签券总数
func (m *BlindBoxModel) GetDrawCouponTotalByUser(userId string) (int64, error) {
	return m.Engine.Where("user_id=? AND coupon_type=3 AND status=0", userId).Count(&models.NftCoupon{})
}

// 获取盲盒奖品配置列表
func (m *BlindBoxModel) GetPrizeConfList(blindId string) ([]*models.NftBlindBoxPrize, error) {
	var list []*models.NftBlindBoxPrize
	if err := m.Engine.Where("status=0 AND blind_id=?", blindId).Desc("prize_level").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 六等奖作为保底
func (m *BlindBoxModel) GetProtectPrizeConf(blindId string) (*models.NftBlindBoxPrize, error) {
	info := &models.NftBlindBoxPrize{}
	ok, err := m.Engine.Where("status=0 AND is_protect=1 AND blind_id=?", blindId).Desc("id").Limit(1).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *BlindBoxModel) AddOpenBoxResult(result *models.NftBlindOpenRecord) (int64, error) {
	return m.Engine.InsertOne(result)
}

type OpenBoxResult struct {
	Id        int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	UserId    string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	PrizeName string `json:"prize_name" xorm:"not null default '' comment('奖品名称') VARCHAR(128)"`
	PrizeType int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型 0 藏品 1 转赠券 2 实物类') TINYINT(2)"`
	//RelateId    string `json:"relate_id" xorm:"not null default '0' comment('关联藏品/转赠券id') VARCHAR(60)"`
	Status       int    `json:"status" xorm:"not null default 0 comment('状态（0. 待兑奖 1. 已兑奖）') index TINYINT(1)"`
	CreateAt     int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	BlindBoxName string `json:"blindbox_name"`
	BlindId      string `json:"blind_id" xorm:"not null default '0' comment('盲盒id') VARCHAR(32)"`
	PrizeImg     string `json:"prize_img" xorm:"not null default '' comment('奖品主图') VARCHAR(256)"`
	UserAddr     string `json:"user_addr" xorm:"-"`
}

type WinningResult struct {
	//Id         int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	//PrizeId    int    `json:"prize_id" xorm:"not null default 0 comment('奖品配置id') INT(11)"`
	//PrizeImg   string `json:"prize_img" xorm:"not null default '' comment('奖品图') VARCHAR(512)"`
	//UserId     string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	//PrizeName  string `json:"prize_name" xorm:"not null default '' comment('奖品名称') VARCHAR(128)"`
	//PrizeType  int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型 0 藏品 1 转赠券 2 实物类') TINYINT(2)"`
	//RelateId   string `json:"relate_id" xorm:"not null default '0' comment('关联藏品/转赠券id') VARCHAR(60)"`
	//EntityId   int    `json:"entity_id" xorm:"not null default 0 comment('关联藏品铸造表id/转赠券实体id') INT(11)"`
	//Status     int    `json:"status" xorm:"not null default 0 comment('状态（0. 待兑奖 1. 已兑奖）') index TINYINT(1)"`
	//IsDelete   int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	//Extra      string `json:"extra" xorm:"comment('拓展字段 可记录相关信息') MEDIUMTEXT"`
	//CreateAt   int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	//UpdateAt   int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	//HasWin     int    `json:"has_win" xorm:"not null default 0 comment('是否中奖 0 未中奖 1 中奖') TINYINT(1)"`
	//PrizeLevel int    `json:"prize_level" xorm:"not null default 0 comment('奖品等级 0 表示未中奖') INT(10)"`
	MobileNum string `json:"mobile_num" xorm:"-"`

	Id            int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	BlindId       string `json:"blind_id" xorm:"not null default '0' comment('盲盒id') VARCHAR(32)"`
	BlindNo       string `json:"blind_no" xorm:"not null default '' comment('盲盒唯一编号') VARCHAR(512)"`
	UserId        string `json:"user_id" xorm:"not null default '' comment('盲盒开启者用户id') index VARCHAR(60)"`
	PrizeType     int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型(1藏品，2奖券)') index TINYINT(1)"`
	PrizeId       string `json:"prize_id" xorm:"not null default '' comment('奖品id') VARCHAR(128)"`
	PrizeName     string `json:"prize_name" xorm:"not null default '' comment('奖品名称') VARCHAR(128)"`
	PrizeImg      string `json:"prize_img" xorm:"not null default '' comment('奖品主图') VARCHAR(256)"`
	EntityId      int    `json:"entity_id" xorm:"not null default 0 comment('关联奖品铸造表id（如盲盒铸造）') INT(11)"`
	Status        int    `json:"status" xorm:"not null default 0 comment('状态（0. 未开启 1. 已开启）') index TINYINT(1)"`
	IsDelete      int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	HasSuccess    int    `json:"has_success" xorm:"not null default 0 comment('是否开启成功 0 失败 1 成功') TINYINT(1)"`
	Extra         string `json:"extra" xorm:"comment('拓展字段 可记录相关信息') MEDIUMTEXT"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	BlindEntityId int    `json:"blind_entity_id" xorm:"comment('关联盲盒铸造id') INT(11)"`
}

func (m *BlindBoxModel) GetOpenBoxRecord(condition string, offset, size int) ([]*WinningResult, error) {
	var list []*WinningResult
	if err := m.Engine.Table(&models.NftBlindOpenRecord{}).Where(condition).Limit(size, offset).Desc("create_at").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *BlindBoxModel) GetTotalByCondition(condition string) (int64, error) {
	return m.Engine.Where(condition).Count(&models.NftBlindOpenRecord{})
}

func (m *BlindBoxModel) UpdateOpenBoxRecord(id, now int) (int64, error) {
	return m.Engine.Where("id=?", id).Update(&models.NftBlindOpenRecord{
		Status:   1,
		UpdateAt: now,
	})
}

type OpenBoxTotal struct {
	Count     int    `json:"count"`
	PrizeName string `json:"prize_name"`
	PrizeId   int    `json:"prize_id"`
	CreateAt  int    `json:"create_at"`
	UpdateAt  int    `json:"update_at"`
	Status    int    `json:"status"`
}

func (m *BlindBoxModel) GetOpenBoxTotalByPrize(offset, size int) ([]*OpenBoxTotal, error) {
	var list []*OpenBoxTotal
	sql := "SELECT count(1) AS count, any_value(wr.prize_name) AS prize_name, wr.prize_id, pc.create_at, pc.update_at, pc.status FROM `winning_result` AS wr LEFT JOIN prize_config AS pc ON wr.prize_id=pc.id WHERE has_win=1 AND wr.OpenBox_type=0 GROUP BY wr.prize_id ORDER BY wr.prize_id DESC LIMIT ?, ?"
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取数据总数
func (m *BlindBoxModel) GetOpenBoxTotalNum() (int, error) {
	var list []*OpenBoxTotal
	sql := "SELECT wr.prize_id FROM `winning_result` AS wr LEFT JOIN prize_config AS pc ON wr.prize_id=pc.id WHERE has_win=1 AND wr.OpenBox_type=0 GROUP BY wr.prize_id ORDER BY wr.prize_id DESC"
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return 0, err
	}

	return len(list), nil
}

// 记录中奖数
func (m *BlindBoxModel) IncrOpenBoxDistributeNum(prizeId, num int) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.BLINDBOX_DISTRIBUTE_NUM, prizeId), int64(num))
}

func (m *BlindBoxModel) SetOpenBoxStatus(status string) error {
	rds := dao.NewRedisDao()
	if err := rds.Set(rdskey.BLINDBOX_STATUS, status); err != nil {
		return err
	}

	return nil
}

func (m *BlindBoxModel) GetOpenBoxStatus() (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.BLINDBOX_STATUS)
}
