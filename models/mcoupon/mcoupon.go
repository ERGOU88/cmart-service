package mcoupon

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/util"
	"github.com/go-xorm/xorm"
	"time"
)

type CouponModel struct {
	Engine *xorm.Session
}

// 添加券批次参数
type AddCouponBatchParam struct {
	BatchName       string   `json:"batch_name" xorm:"not null default '' comment('批次名称') VARCHAR(50)"`
	CouponName      string   `json:"coupon_name" xorm:"not null comment('转赠券/电子券标题') VARCHAR(64)" binding:"required"`
	Icon            string   `json:"icon" xorm:"not null default '' comment('图片') VARCHAR(256)"`
	CouponType      int      `json:"coupon_type" xorm:"not null default 0 comment('0 转赠券 1 电子券') index INT(2)"`
	CouponReduction int      `json:"coupon_reduction" xorm:"not null default 0 comment('券减免转赠时长/金额') INT(11)"`
	Quota           int      `json:"quota" xorm:"not null default 0 comment('配额：发券数量') INT(10)"` // 配额 0 表示数量没有限制
	StartTime       int      `json:"start_time" xorm:"not null default 0 comment('发放开始时间') INT(11)"`
	EndTime         int      `json:"end_time" xorm:"not null default 0 comment('发放结束时间 0表示没有限制') INT(11)"`
	ValidType       int      `json:"valid_type" xorm:"not null default 1 comment('时效:0 表示没有限制 1相对时效（领取后N天有效） 2绝对时效（领取后XXX-XXX时间段有效）') TINYINT(1)"`
	ValidStartTm    int      `json:"valid_start_tm" xorm:"not null default 0 comment('使用开始时间 0 表示没有限制') INT(11)"`
	ValidEndTm      int      `json:"valid_end_tm" xorm:"not null default 0 comment('使用结束时间 0 表示没有限制') INT(11)"`
	ValidDuration   int      `json:"valid_duration" xorm:"not null default 0 comment('自领取之日起有效时长 0 表示没有限制') INT(11)"`
	IsMutex         int      `json:"is_mutex"`         // 0 可叠加使用 1 不可叠加使用
	CouponCodes     []string `json:"coupon_codes"`     // 券码列表
	IsPermanentUse  int      `json:"is_permanent_use"` // 是否可永久使用 0 单次消耗 1 永久使用
}

// 空投券请求参数
type AirDropCouponReq struct {
	ItemIds       []string `json:"item_ids" binding:"required"`        // 筛选条件藏品id列表
	CouponBatchId int      `json:"coupon_batch_id" binding:"required"` // 赠送的券批次id
}

// 设置券批次 及 所属批次的券无效
type SetStatusReq struct {
	BatchId int64 `json:"batch_id" binding:"required"`
	//Status      int      `json:"status"`    // 1 生效 2 强制失效
}

type AirDropReq struct {
	CouponBatchId int      `json:"coupon_batch_id" binding:"required"` // 赠送的券批次id
	MobileList    []string `json:"mobile_list" binding:"required"`
}

// 用户卡券信息
type UserCouponInfo struct {
	Id           int64  `json:"id"` // 券id
	Name         string `json:"name"`
	CouponType   int    `json:"coupon_type"`    // 0 转赠券 1 电子券
	CouponCode   string `json:"coupon_code"`    // 券码
	ValidEndTime string `json:"valid_end_time"` // 有效结束时间 没有限制 则为空
	HasTimeLimit bool   `json:"has_time_limit"` // 是否有时效限制  true表示有 false表示无
	IsMutex      int    `json:"is_mutex"`       // 0 可叠加使用 1 不可叠加使用
	ReductionTm  int    `json:"reduction_tm"`   // 可减时长
	UserId       string `json:"user_id"`
	ReceivedTm   int    `json:"received_tm"` // 获取时间
	Icon         string `json:"icon"`        // 券icon
}

func NewCouponModel(engine *xorm.Session) *CouponModel {
	return &CouponModel{
		Engine: engine,
	}
}

// 添加券批次信息
func (m *CouponModel) AddCouponBatch(batch *models.NftCouponBatch) (int64, error) {
	return m.Engine.Insert(batch)
}

// 添加券信息
func (m *CouponModel) AddCouponInfo(coupon *models.NftCoupon) (int64, error) {
	return m.Engine.Insert(coupon)
}

// 获取券批次列表 0 生成中 1 生效 2强制失效
func (m *CouponModel) GetCouponBatchList(offset, size int, couponType, status string) ([]*models.NftCouponBatch, error) {
	var list []*models.NftCouponBatch
	if status != "" {
		m.Engine.Where("status=?", status)
	}

	if err := m.Engine.Where("coupon_type=?", couponType).Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取券批次总数
func (m *CouponModel) GetCouponBatchTotal(couponType, status string) (int64, error) {
	if status != "" {
		m.Engine.Where("status=?", status)
	}

	return m.Engine.Where("coupon_type=?", couponType).Count(&models.NftCouponBatch{})
}

// 获取券列表
// status 0-未使用、1-已使用、2-已过期、3-冻结 、4-已强制失效
func (m *CouponModel) GetCouponList(offset, size, now int, userId, couponType, status string) ([]*models.NftCoupon, error) {
	var list []*models.NftCoupon
	if userId != "" {
		m.Engine.Where("user_id = ?", userId)
	}

	if status != "" {
		m.Engine.Where("status=?", status)
	}

	if now > 0 {
		m.Engine.Where("valid_end_tm > ? OR valid_end_tm=0", now)
	}

	if err := m.Engine.Where("coupon_type=?", couponType).Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取卡券总数
// status 0-未使用、1-已使用、2-已过期、3-冻结 、4-已强制失效
func (m *CouponModel) GetTotalCoupon(userId, status string, couponType int) (int64, error) {
	m.Engine.Where("coupon_type=?", couponType)
	if status != "" {
		m.Engine.Where("status=?", status)
	}

	if userId != "" {
		m.Engine.Where("user_id=? AND (valid_end_tm > ? OR  valid_end_tm=0)", userId, time.Now().Unix())
	}

	return m.Engine.Count(&models.NftCoupon{})
}

// 用户是否拥有永久批量券
func (m *CouponModel) HasPermanentUseBulkCoupon(couponType int, userId string) (bool, error) {
	info := &models.NftCoupon{}
	ok, err := m.Engine.Where("coupon_type=? AND user_id=? AND status=0 AND is_permanent_use=1", couponType, userId).Get(info)
	if !ok || err != nil {
		return false, err
	}

	if info != nil {
		return true, nil
	}

	return false, nil
}

func (m *CouponModel) GetTotalCouponByBatchId(batchId, couponType string) (int64, error) {
	return m.Engine.Where("coupon_type=? AND batch_id=? AND user_id != ''", couponType, batchId).Count(&models.NftCoupon{})
}

// 通过批次id从mysql获取券批次信息
func (m *CouponModel) GetCouponBatchByDb(batchId string) (*models.NftCouponBatch, error) {
	info := &models.NftCouponBatch{}
	ok, err := m.Engine.Where("id=?", batchId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 通过批次id 从redis/mysql 获取券批次信息
func (m *CouponModel) GetCouponBatchById(batchId string) (*models.NftCouponBatch, error) {
	info, err := m.GetCouponBatchByRds(batchId)
	if info != nil && err == nil {
		return info, err
	}

	// redis无 数据库load
	dbInfo, err := m.GetCouponBatchByDb(batchId)
	if dbInfo != nil && err == nil {
		// 设置到redis
		m.SetCouponBatchToRds(batchId, dbInfo)
	}

	return dbInfo, err
}

// 券批次信息设置到redis
func (m *CouponModel) SetCouponBatchToRds(batchId string, info *models.NftCouponBatch) error {
	cInfo, err := util.JsonFast.MarshalToString(info)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COUPON_BATCH_INFO, batchId), rdskey.KEY_EXPIRE_HOUR*2, cInfo)
}

// 删除redis中的券批次信息
func (m *CouponModel) DelCouponBatchByRds(batchId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COUPON_BATCH_INFO, batchId))
}

// 更新券批次信息
func (m *CouponModel) UpdateCouponBatchInfo(id, cols string, mp map[string]interface{}) (int64, error) {
	if cols != "" {
		m.Engine.Cols(cols)
	}

	return m.Engine.Table(&models.NftCouponBatch{}).Where("id=?", id).Update(mp)
}

// 从redis获取券批次信息
func (m *CouponModel) GetCouponBatchByRds(batchId string) (*models.NftCouponBatch, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COUPON_BATCH_INFO, batchId))
	if info == "" || err != nil {
		return nil, err
	}

	uInfo := &models.NftCouponBatch{}
	if err := util.JsonFast.UnmarshalFromString(info, uInfo); err != nil {
		return nil, err
	}

	return uInfo, nil
}

// 记录生成转赠券/电子券的成功数量
func (m *CouponModel) IncrGenSuccessNum(batchId string, num int64) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.COUPON_GEN_SUCCESS_NUM, batchId), num)
}

// 记录生成的所有券id
func (m *CouponModel) SAddCouponId(batchId string, couponId int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.COUPON_ID, batchId), couponId)
}

// 随机弹出一个券id
func (m *CouponModel) SPopCouponId(batchId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SPOP(rdskey.MakeKey(rdskey.COUPON_ID, batchId))
}

// 获取券剩余数量
func (m *CouponModel) SCardCouponId(batchId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SCARD(rdskey.MakeKey(rdskey.COUPON_ID, batchId))
}

// 通过id获取券信息
func (m *CouponModel) GetCouponInfoById(couponId string) (*models.NftCoupon, error) {
	info := &models.NftCoupon{}
	ok, err := m.Engine.Where("id=?", couponId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 更新券信息
func (m *CouponModel) UpdateCouponInfo(condition, cols string, mp map[string]interface{}) (int64, error) {
	if cols != "" {
		m.Engine.Cols(cols)
	}

	return m.Engine.Table(&models.NftCoupon{}).Where(condition).Update(mp)
}

// 通过券id列表 获取券列表
func (m *CouponModel) GetCouponListByIds(couponIds []string) ([]*models.NftCoupon, error) {
	var list []*models.NftCoupon
	if err := m.Engine.In("id", couponIds).Find(&list); err != nil {
		return nil, err
	}

	m.Engine.LastSQL()
	return list, nil
}

// 根据卡券id列表更新券信息
func (m *CouponModel) UpdateCouponInfoByIds(ids []int64, info *models.NftCoupon) (int64, error) {
	return m.Engine.In("id", ids).Update(info)
}

// 更新卡券批次使用数量
func (m *CouponModel) UpdateCouponBatchUsedCount(batchId int64, count int) error {
	sql := "UPDATE `nft_coupon_batch` SET used_count = used_count + ? WHERE id=?"
	if _, err := m.Engine.Exec(sql, count, batchId); err != nil {
		return err
	}

	return nil
}

// 更新批量购买券状态为已使用
func (m *CouponModel) UpdateBulkCouponInfo(userId string, couponType, now, limit int) (int64, error) {
	return m.Engine.Where("user_id=? AND coupon_type=? AND status=0 AND is_permanent_use=0", userId, couponType).Asc("id").Limit(limit).Update(&models.NftCoupon{
		Status:   1,
		UpdateAt: now,
	})
}
