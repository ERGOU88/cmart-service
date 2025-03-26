package mlottery

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"github.com/go-xorm/xorm"
)

type LotteryModel struct {
	Engine *xorm.Session
}

// 中签概率
type Prate struct {
	Rate    int // 万分之 N 的中奖概率
	Total   int // 中签总数量，0 表示无限数量
	CodeA   int // 中签概率起始编码（包含）
	CodeB   int // 中签概率终止编码（包含）
	CurCode int // 中签编号
}

// 用户抽奖详情
type UserLotteryDetail struct {
	UserId string `json:"user_id"`
	//PrizeName       string  `json:"prize_name"`
	//PrizeImg        string  `json:"prize_img,omitempty"`
	PrizeLevel int `json:"prize_level"`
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
	WinLotteryTotal int    `json:"win_lottery_total" xorm:"not null default 0 comment('中签总数') INT(11)"`
	Status          int    `json:"status" xorm:"not null default 0 comment('活动状态（0. 关闭 1. 正常 2. 完成抽签）') index TINYINT(1)"`
	CreateAt        int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt        int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	ItemName        string `json:"item_name"`
	PartakeNum      int64  `json:"partake_num"`     // 参与人数
	WinLotteryNum   int    `json:"win_lottery_num"` // 中签人数
	NewUserNum      int    `json:"new_user_num"`    // 新增用户人数
	AssistNum       int64  `json:"assist_num"`      // 活动助力总人数
	ChannelId       string `json:"channel_id"`      // 藏品id_活动id
}

func NewLotteryModel(engine *xorm.Session) *LotteryModel {
	return &LotteryModel{Engine: engine}
}

// 设置抽奖锁
func (m *LotteryModel) SetLotteryLock(userId, lotteryType string) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.LOTTERY_LOCK, userId, lotteryType)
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
func (m *LotteryModel) SetLotteryLockExpire(userId, lotteryType string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.LOTTERY_LOCK, userId, lotteryType), 5)
}

// 执行成功 删除锁
func (m *LotteryModel) DelLotteryLock(userId, lotteryType string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.LOTTERY_LOCK, userId, lotteryType))
}

// 获取用户未使用的抽奖券总数
func (m *LotteryModel) GetLotteryCouponTotalByUser(userId string) (int64, error) {
	return m.Engine.Where("user_id=? AND coupon_type=2 AND status=0", userId).Count(&models.NftCoupon{})
}

// 获取用户未使用的抽签券总数
func (m *LotteryModel) GetDrawCouponTotalByUser(userId string) (int64, error) {
	return m.Engine.Where("user_id=? AND coupon_type=3 AND status=0", userId).Count(&models.NftCoupon{})
}

// 获取奖品配置列表
func (m *LotteryModel) GetPrizeConfList(lotteryType string) ([]*models.PrizeConfig, error) {
	var list []*models.PrizeConfig
	if err := m.Engine.Where("status=1 AND lottery_type=?", lotteryType).Desc("prize_level").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 六等奖作为保底
func (m *LotteryModel) GetPrizeConfBySix() (*models.PrizeConfig, error) {
	info := &models.PrizeConfig{}
	ok, err := m.Engine.Where("status=1 AND prize_level=6 AND lottery_type=0").Desc("id").Limit(1).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 更新用户抽奖券状态
func (m *LotteryModel) UpdateLotteryCouponInfo(userId string, couponType, now, limit int) (int64, error) {
	return m.Engine.Where("user_id=? AND coupon_type=? AND status=0", userId, couponType).Asc("id").Limit(limit).Update(&models.NftCoupon{
		Status:   1,
		UpdateAt: now,
	})
}

func (m *LotteryModel) AddLotteryResult(result *models.WinningResult) (int64, error) {
	return m.Engine.InsertOne(result)
}

type AddPrizeParam struct {
	LotteryType int                  `json:"lottery_type"`
	Prizes      []models.PrizeConfig `json:"prizes"`
}

// 添加奖品配置
func (m *LotteryModel) AddPrizeConfig(list []models.PrizeConfig) (int64, error) {
	return m.Engine.InsertMulti(list)
}

const (
	UPDATE_PRIZE_CONFIG = "UPDATE prize_config SET status=0,update_at=? WHERE create_at<? AND status=1 AND lottery_type=?"
)

func (m *LotteryModel) UpdatePrizeConfig(now, lotteryType int) error {
	//return m.Engine.Where("create_at<?", now).Update(&models.PrizeConfig{
	//	Status: 0,
	//	UpdateAt: now,
	//})
	if _, err := m.Engine.Exec(UPDATE_PRIZE_CONFIG, now, now, lotteryType); err != nil {
		return err
	}

	return nil
}

type LotteryResult struct {
	Id        int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	UserId    string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	PrizeName string `json:"prize_name" xorm:"not null default '' comment('奖品名称') VARCHAR(128)"`
	PrizeType int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型 0 藏品 1 转赠券 2 实物类') TINYINT(2)"`
	//RelateId    string `json:"relate_id" xorm:"not null default '0' comment('关联藏品/转赠券id') VARCHAR(60)"`
	Status      int `json:"status" xorm:"not null default 0 comment('状态（0. 待兑奖 1. 已兑奖）') index TINYINT(1)"`
	CreateAt    int `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	HasWin      int `json:"has_win" xorm:"not null default 0 comment('是否中奖 0 未中奖 1 中奖') TINYINT(1)"`
	PrizeLevel  int `json:"prize_level" xorm:"not null default 0 comment('奖品等级 0 表示未中奖') INT(10)"`
	LotteryType int `json:"lottery_type" xorm:"not null default 0 comment('所属类型 0 抽奖 1 抽签') TINYINT(1)"`
}

type WinningResult struct {
	Id                int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	PrizeId           int    `json:"prize_id" xorm:"not null default 0 comment('奖品配置id') INT(11)"`
	PrizeImg          string `json:"prize_img" xorm:"not null default '' comment('奖品图') VARCHAR(512)"`
	UserId            string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	PrizeName         string `json:"prize_name" xorm:"not null default '' comment('奖品名称') VARCHAR(128)"`
	PrizeType         int    `json:"prize_type" xorm:"not null default 0 comment('奖品类型 0 藏品 1 转赠券 2 实物类') TINYINT(2)"`
	RelateId          string `json:"relate_id" xorm:"not null default '0' comment('关联藏品/转赠券id') VARCHAR(60)"`
	EntityId          string `json:"entity_id" xorm:"not null default '' comment('关联藏品铸造表id/抽奖券实体id/抽签券实体id') VARCHAR(256)"`
	Status            int    `json:"status" xorm:"not null default 0 comment('状态（0. 待兑奖 1. 已兑奖）') index TINYINT(1)"`
	IsDelete          int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	Extra             string `json:"extra" xorm:"comment('拓展字段 可记录相关信息') MEDIUMTEXT"`
	CreateAt          int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt          int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	HasWin            int    `json:"has_win" xorm:"not null default 0 comment('是否中奖 0 未中奖 1 中奖') TINYINT(1)"`
	PrizeLevel        int    `json:"prize_level" xorm:"not null default 0 comment('奖品等级 0 表示未中奖') INT(10)"`
	LotteryType       int    `json:"lottery_type" xorm:"not null default 0 comment('所属类型 0 抽奖 1 抽签') TINYINT(1)"`
	AvailableQuantity int    `json:"available_quantity" xorm:"not null default 1 comment('奖品可得藏品/抽奖券/抽签券数量') INT(8)"`
	MobileNum         string `json:"mobile_num" xorm:"-"`
}

func (m *LotteryModel) GetLotteryRecord(condition string, offset, size int) ([]*WinningResult, error) {
	var list []*WinningResult
	if err := m.Engine.Where(condition).Limit(size, offset).Desc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *LotteryModel) GetLotteryRecordById(id string) (*models.WinningResult, error) {
	info := &models.WinningResult{}
	ok, err := m.Engine.Where("id=?", id).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *LotteryModel) UpdateLotteryResultRecord(id, entityId string) (int64, error) {
	return m.Engine.Where("id=?", id).Cols("entity_id, status").Limit(1).Update(&models.WinningResult{
		EntityId: entityId,
		Status:   1,
	})
}

func (m *LotteryModel) GetTotalByCondition(condition string) (int64, error) {
	return m.Engine.Where(condition).Count(&models.WinningResult{})
}

func (m *LotteryModel) UpdateLotteryRecord(id, now int) (int64, error) {
	return m.Engine.Where("id=?", id).Update(&models.WinningResult{
		Status:   1,
		UpdateAt: now,
	})
}

type LotteryTotal struct {
	Count             int    `json:"count"`
	PrizeName         string `json:"prize_name"`
	PrizeId           int    `json:"prize_id"`
	CreateAt          int    `json:"create_at"`
	UpdateAt          int    `json:"update_at"`
	Status            int    `json:"status"`
	AvailableQuantity int    `json:"available_quantity"`
}

func (m *LotteryModel) GetLotteryTotalByPrize(offset, size int) ([]*LotteryTotal, error) {
	var list []*LotteryTotal
	sql := "SELECT count(1) AS count, any_value(wr.prize_name) AS prize_name, wr.prize_id, pc.create_at, pc.update_at, pc.status, pc.available_quantity FROM `winning_result` AS wr LEFT JOIN prize_config AS pc ON wr.prize_id=pc.id WHERE has_win=1 AND wr.lottery_type=0 GROUP BY wr.prize_id ORDER BY wr.prize_id DESC LIMIT ?, ?"
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取数据总数
func (m *LotteryModel) GetLotteryTotalNum() (int, error) {
	var list []*LotteryTotal
	sql := "SELECT wr.prize_id FROM `winning_result` AS wr LEFT JOIN prize_config AS pc ON wr.prize_id=pc.id WHERE has_win=1 AND wr.lottery_type=0 GROUP BY wr.prize_id ORDER BY wr.prize_id DESC"
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return 0, err
	}

	return len(list), nil
}

// 记录实物类奖品中奖数
func (m *LotteryModel) IncrLotteryDistributeNum(prizeId int) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.LOTTERY_DISTRIBUTE_NUM, prizeId), 1)
}

func (m *LotteryModel) SetLotteryStatus(status string) error {
	rds := dao.NewRedisDao()
	if err := rds.Set(rdskey.LOTTERY_STATUS, status); err != nil {
		return err
	}

	return nil
}

func (m *LotteryModel) GetLotteryStatus() (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.LOTTERY_STATUS)
}
