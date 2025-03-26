package msynthesis

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"github.com/go-xorm/xorm"
)

type SynthesisModel struct {
	Engine *xorm.Session
}

type CollectionDetail struct {
	Name         string     `json:"name"`
	ItemId       string     `json:"itemid"`
	MediaUrl     string     `json:"media_url"`
	Details      string     `json:"details"`
	Quantity     int        `json:"quantity"`
	Type         string     `json:"type"`
	Tag          string     `json:"tag"`
	Developer    string     `json:"developer"`
	Devurl       string     `json:"devurl"`
	Roty1        int        `json:"roty1"`
	Roty2        int        `json:"roty2"`
	Prvurl       string     `json:"prvurl"`
	DynamicImg   string     `json:"dynamicImg"`
	SellingPoint string     `json:"sellingPoint"`
	CreateAt     int        `json:"create_at"`
	Params3d     *Params3d  `json:"params3d"`      // 3D模型相关参数
	ContractAddr string     `json:"contract_addr"` // 合约地址
	Owned        int        `json:"owned"`
	LevelInfo    *LevelInfo `json:"level_info"`
}

type ActivityParams struct {
	OldActivityId int                            `json:"old_activity_id,omitempty"`
	Activity      *models.SynthesisActivity      `json:"activity"`
	Condition     []models.SynthesisConditions   `json:"conditions"`
	Config        []models.SynthesisResultConfig `json:"config"`
}

type SetStatusParam struct {
	Id     int `json:"id"`
	Status int `json:"status"` // 1开启 0关闭
}

type ActivityInfo struct {
	Activity  *models.SynthesisActivity       `json:"activity"`
	Condition []*models.SynthesisConditions   `json:"conditions"`
	Config    []*models.SynthesisResultConfig `json:"config"`
}

// 灯光配置
type LightInfo struct {
	PointLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
	} `json:"PointLight"`
	AmbientLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
	} `json:"AmbientLight"`
	DirectionalLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
		Position  struct {
			X int `json:"x"`
			Y int `json:"y"`
			Z int `json:"z"`
		} `json:"position"`
	} `json:"DirectionalLight"`
	HemisphereLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
	} `json:"HemisphereLight"`
	SpotLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
		Position  struct {
			X int `json:"x"`
			Y int `json:"y"`
			Z int `json:"z"`
		} `json:"position"`
	} `json:"SpotLight"`
}

type Params3d struct {
	//RotationX int `json:"rotationX"`
	//RotationZ int `json:"rotationZ"`
	//RotationY int `json:"rotationY"`
	//PositionX int `json:"positionX"`
	//PositionY int `json:"positionY"`
	////MultiplyScalar int `json:"multiplay_scalar"`
	//Fov   int       `json:"fov"`
	//Light LightInfo `json:"light"`
	//
	//NotRotation         bool   `json:"notRotation"`
	//Animation           string `json:"animation"`
	//AnimationFull       string `json:"animationFull"`
	//AnimationsTimeScale int    `json:"animationsTimeScale"`
	Nr bool       `json:"nR"`
	Rx int        `json:"rX"`
	Ry int        `json:"rY"`
	Rz int        `json:"rZ"`
	Px int        `json:"pX"`
	Py int        `json:"pY"`
	F  int        `json:"f"`
	A  string     `json:"a"`
	Af string     `json:"af"`
	As int        `json:"as"`
	C  int        `json:"c"`
	E  int        `json:"e"`
	L  *LightInfo `json:"l"`
}

type LevelInfo struct {
	LevelNum  int    `json:"level_num"`
	LevelName string `json:"level_name"`
	IconUrl   string `json:"icon_url"`
}

func NewSynthesisModel(engine *xorm.Session) *SynthesisModel {
	return &SynthesisModel{
		Engine: engine,
	}
}

// 通过活动id获取合成活动
func (m *SynthesisModel) GetActivityById(activityId string) (*ActivityDetail, error) {
	info := &ActivityDetail{}
	ok, err := dao.AppEngine.Table(&models.SynthesisActivity{}).Where("id=?", activityId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

type ActivityDetail struct {
	Id             int    `json:"id" xorm:"not null pk autoincr comment('主键id') INT(11)"`
	Title          string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(256)"`
	ItemId         string `json:"item_id" xorm:"not null default '' comment('可合成的藏品id') VARCHAR(128)"`
	Introduction   string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(512)"`
	Cover          string `json:"cover" xorm:"not null default '' comment('封面图') VARCHAR(256)"`
	Quota          int    `json:"quota" xorm:"not null default 0 comment('活动配额') INT(11)"`
	BeginTm        int    `json:"begin_tm" xorm:"not null default 0 comment('开始时间') INT(11)"`
	EndTm          int    `json:"end_tm" xorm:"not null default 0 comment('结束时间') INT(11)"`
	ActivityStatus int    `json:"activity_status" xorm:"-"` // 0 未开启 1 已开启 2 已结束
	ReqParam       string `json:"req_param" xorm:"-"`       // 用语请求合成详情页参数
	//SynthesisType int    `json:"synthesis_type" xorm:"not null default 0 comment('合成类型 0 藏品') TINYINT(2)"`
	Status         int                   `json:"status" xorm:"not null default 0 comment('状态 0 关闭 1 开启') index TINYINT(2)"`
	CollectionInfo *CollectionDetail     `json:"collection_info,omitempty" xorm:"-"`
	Condition      []*SynthesisCondition `json:"condition" xorm:"-"`
}

// 管理后台查询
type ActivityDetailByBackend struct {
	Id             int                  `json:"id" xorm:"not null pk autoincr comment('主键id') INT(11)"`
	Title          string               `json:"title" xorm:"not null default '' comment('标题') VARCHAR(256)"`
	ItemId         string               `json:"item_id" xorm:"not null default '' comment('可合成的藏品id') VARCHAR(128)"`
	Introduction   string               `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(512)"`
	Cover          string               `json:"cover" xorm:"not null default '' comment('封面图') VARCHAR(256)"`
	Quota          int                  `json:"quota" xorm:"not null default 0 comment('活动配额') INT(11)"`
	BeginTm        int                  `json:"begin_tm" xorm:"not null default 0 comment('开始时间') INT(11)"`
	EndTm          int                  `json:"end_tm" xorm:"not null default 0 comment('结束时间') INT(11)"`
	ActivityStatus int                  `json:"activity_status" xorm:"-"` // 0 未开启 1 已开启 2 已结束
	Status         int                  `json:"status" xorm:"not null default 0 comment('状态 0 关闭 1 开启') index TINYINT(2)"`
	ResultInfo     map[int][]ResultInfo `json:"result_info" xorm:"-"`
}

type ResultInfo struct {
	SuccessNum   int    `json:"success_num" xorm:"-"`            // 合成成功数量
	SuccessRate  int    `json:"success_rate,omitempty" xorm:"-"` // 成功概率
	FailNum      int    `json:"fail_num" xorm:"-"`
	FailRate     int    `json:"fail_rate,omitempty" xorm:"-"`
	StopRate     int    `json:"stop_rate,omitempty" xorm:"-"`
	StopNum      int    `json:"stop_num" xorm:"-"`
	MutationRate int    `json:"mutation_rate,omitempty" xorm:"-"`
	MutationName string `json:"mutation_name,omitempty" xorm:"-"`
	MutationNum  int    `json:"mutation_num" xorm:"-"`
	SuccessName  string `json:"success_name,omitempty" xorm:"-"`
}

type SynthesisCondition struct {
	Id              int    `json:"id" xorm:"not null pk autoincr comment('主键id') INT(11)"`
	ActivityId      int    `json:"activity_id" xorm:"not null comment('关联合成活动表id') index INT(11)"`
	ItemId          string `json:"item_id" xorm:"not null default '' comment('合成所需的藏品id') VARCHAR(128)"`
	Count           int    `json:"count" xorm:"not null comment('合成所需的藏品数量') INT(11)"`
	Prvurl          string `json:"prvurl" xorm:"-"`
	Name            string `json:"name" xorm:"-"`
	NeedDestruction int    `json:"need_destruction,omitempty"`
}

// 获取活动列表
func (m *SynthesisModel) FindActivityList(condition string, offset, size int) ([]*ActivityDetail, int64, error) {
	var list []*ActivityDetail

	if err := dao.AppEngine.Table(&models.SynthesisActivity{}).Where(condition).Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, 0, err
	}

	total, err := dao.AppEngine.Where(condition).Count(&models.SynthesisActivity{})
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil

}

// 通过活动id 获取 合成条件
func (m *SynthesisModel) GetSynthesisConditionById(activityId string) ([]*SynthesisCondition, error) {
	var list []*SynthesisCondition
	if err := m.Engine.Table(&models.SynthesisConditions{}).Where("activity_id=? AND status=0", activityId).Asc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取合成结果配置(概率等)
func (m *SynthesisModel) GetResultConfigByActivityId(activityId string) ([]*models.SynthesisResultConfig, error) {
	var list []*models.SynthesisResultConfig
	if err := m.Engine.Where("activity_id=? AND status=1", activityId).Asc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 通过活动id获取合成活动 [管理后台]
func (m *SynthesisModel) GetActivityDetailById(activityId string) (*models.SynthesisActivity, error) {
	info := &models.SynthesisActivity{}
	ok, err := dao.AppEngine.Where("id=?", activityId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 通过活动id 获取 合成条件 [管理后台]
func (m *SynthesisModel) GetConditionById(activityId string) ([]*models.SynthesisConditions, error) {
	var list []*models.SynthesisConditions
	if err := m.Engine.Where("activity_id=? AND status=0", activityId).Asc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 添加合成活动
func (m *SynthesisModel) AddActivity(info *models.SynthesisActivity) (int64, error) {
	return m.Engine.InsertOne(info)
}

func (m *SynthesisModel) UpdateActivity(id, cols string, mp map[string]interface{}) (int64, error) {
	engine := m.Engine
	if cols != "" {
		engine.Cols(cols)
	}

	return engine.Table(&models.SynthesisActivity{}).Where("id=?", id).Update(mp)
}

// 设置合成锁
func (m *SynthesisModel) SetSynthesisLock(userId, acId string) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.SYNTHESIS_LOCK, userId, acId)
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
func (m *SynthesisModel) SetSynthesisLockExpire(userId, acId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.SYNTHESIS_LOCK, userId, acId), 5)
}

// 执行成功 删除锁
func (m *SynthesisModel) DelSynthesisLock(userId, acId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.SYNTHESIS_LOCK, userId, acId))
}

// 记录已合成的数量
func (m *SynthesisModel) IncrSynthesisNum(id string, num int64) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.SYNTHESIS_NUM, id), num)
}

func (m *SynthesisModel) GetSynthesisNum(id string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt(rdskey.MakeKey(rdskey.SYNTHESIS_NUM, id))
}

func (m *SynthesisModel) AddSynthesisResultRecord(result *models.SynthesisResultRecord) (int64, error) {
	return m.Engine.InsertOne(result)
}

// 添加合成配置
func (m *SynthesisModel) AddResultConfig(list []models.SynthesisResultConfig) (int64, error) {
	return m.Engine.InsertMulti(list)
}

// 添加合成条件
func (m *SynthesisModel) AddSynthesisCondition(list []models.SynthesisConditions) (int64, error) {
	return m.Engine.InsertMulti(list)
}

const (
	UPDATE_RESULT_CONFIG = "UPDATE synthesis_result_config SET status=0,update_at=? WHERE create_at<? AND status=1 AND activity_id=?"
)

func (m *SynthesisModel) UpdateResultConfig(now int, acId string) error {
	if _, err := m.Engine.Exec(UPDATE_RESULT_CONFIG, now, now, acId); err != nil {
		return err
	}

	return nil
}

const (
	UPDATE_CONDITION = "UPDATE synthesis_conditions SET status=1,update_at=? WHERE create_at<? AND status=0 AND activity_id=?"
)

func (m *SynthesisModel) UpdateSynthesisCondition(now int, acId string) error {
	if _, err := m.Engine.Exec(UPDATE_CONDITION, now, now, acId); err != nil {
		return err
	}

	return nil
}

func (m *SynthesisModel) GetActivityListByBackend(offset, size int) ([]*ActivityDetailByBackend, error) {
	var list []*ActivityDetailByBackend
	if err := m.Engine.Table(&models.SynthesisActivity{}).Limit(size, offset).Desc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *SynthesisModel) GetActivityTotal() (int64, error) {
	return m.Engine.Count(&models.SynthesisActivity{})
}

// 通过类型获取合成结果记录数量 0 失败 1 中止 2 成功 3 变异
func (m *SynthesisModel) GetResultRecordTotalByType(resultType, resultId int) (int64, error) {
	return m.Engine.Where("result_type=? AND result_id=?", resultType, resultId).Count(&models.SynthesisResultRecord{})
}

const (
	GET_DESTRUCTION_SUMMARY = "select item_id,count(1) as count from nft_collection_casting where is_delete > 0 group by item_id"
)

type DestructionSummary struct {
	ItemId string `json:"item_id"`
	Count  int    `json:"count"`
	Name   string `json:"name" xorm:"-"`
}

// 销毁汇总
func (m *SynthesisModel) GetDestructionSummary() ([]*DestructionSummary, error) {
	var list []*DestructionSummary
	sql := "select item_id,count(1) as count from nft_collection_casting where is_delete > 0 group by item_id"
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

type SynthesisResultRecord struct {
	Id             int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ResultId       int    `json:"result_id" xorm:"not null default 0 comment('合成结果配置id') INT(11)"`
	ResultImg      string `json:"result_img" xorm:"not null default '' comment('合成结果图') VARCHAR(512)"`
	UserId         string `json:"user_id" xorm:"not null default '' comment('用户id') index VARCHAR(60)"`
	ResultName     string `json:"result_name" xorm:"not null default '' comment('合成结果名称') VARCHAR(128)"`
	ResultType     int    `json:"result_type" xorm:"not null default 0 comment('合成结果类型  0 合成失败 1 合成中止(不销毁合成材料) 2 合成成功 3 合成变异') index TINYINT(2)"`
	RelateId       string `json:"relate_id" xorm:"not null default '0' comment('关联合成藏品的itemid') VARCHAR(60)"`
	DestructionIds string `json:"destruction_ids" xorm:"not null default '' comment('关联需销毁藏品的id 铸造表id（多个)') VARCHAR(256)"`
	EntityId       int    `json:"entity_id" xorm:"not null default 0 comment('关联藏品铸造表id') INT(11)"`
	Status         int    `json:"status" xorm:"not null default 0 comment('状态（0. 待发放 1. 已发放）') index TINYINT(1)"`
	IsDelete       int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	CreateAt       int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	HasSuccess     int    `json:"has_success" xorm:"not null default 0 comment('是否合成成功 0 失败 1 成功') TINYINT(1)"`
	SynthesisName  string `json:"synthesis_name" xorm:"not null default '' comment('合成的藏品名称') VARCHAR(128)"`

	ActivityId   int    `json:"activity_id" xorm:"-"`
	ActivityName string `json:"activity_name" xorm:"-"`
	MobileNum    string `json:"mobile_num" xorm:"-"`
}

// 合成流水
func (m *SynthesisModel) GetSynthesisRecord(offset, size int) ([]*SynthesisResultRecord, error) {
	var list []*SynthesisResultRecord
	if err := m.Engine.Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *SynthesisModel) GetSynthesisRecordTotal() (int64, error) {
	return m.Engine.Count(&models.SynthesisResultRecord{})
}

// 通过配置id 获取 合成条件 [管理后台]
func (m *SynthesisModel) GetResultConditionById(id int) (*models.SynthesisConditions, error) {
	condition := &models.SynthesisConditions{}
	ok, err := m.Engine.Where("id=?", id).Asc("id").Get(condition)
	if !ok || err != nil {
		return nil, err
	}

	return condition, nil
}

// 通过合成结果id获取合成结果
func (m *SynthesisModel) GetResultRecordById(id string) (*models.SynthesisResultRecord, error) {
	info := &models.SynthesisResultRecord{}
	ok, err := m.Engine.Where("id=?", id).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

type NftCollectionCasting struct {
	Id        int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	ItemId    string `json:"item_id" xorm:"not null comment('藏品id') index VARCHAR(128)"`
	ItemNo    string `json:"item_no" xorm:"not null comment('藏品唯一编号') unique VARCHAR(128)"`
	ItemHash  string `json:"item_hash" xorm:"not null comment('藏品铸造后对应的hash') VARCHAR(512)"`
	OwnerId   string `json:"owner_id" xorm:"not null comment('藏品所有者id') index VARCHAR(128)"`
	OwnerType int    `json:"owner_type" xorm:"not null default 0 comment('所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户') index TINYINT(1)"`
	CreateAt  int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	ReceiveAt int    `json:"receive_at" xorm:"not null default 0 comment('获取时间') index INT(11)"`
	OrderNum  int    `json:"order_num" xorm:"not null default 0 comment('藏品序号') index INT(11)"`
	IsDelete  int    `json:"is_delete" xorm:"not null default 0 comment('销毁状态 0 未销毁 1 待销毁 2 销毁中 3 已销毁') TINYINT(1)"`
	Name      string `json:"name" xorm:"-"`
	UpdateAt  int    `json:"update_at" xorm:"-"`
}

func (m *SynthesisModel) GetCastingInfoByIds(ids []string) ([]*NftCollectionCasting, error) {
	var list []*NftCollectionCasting
	if err := m.Engine.Where("is_delete > 0").In("id", ids).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *SynthesisModel) GetCirculationRecordByCastingId(castingId string) (*models.NftCirculationRecord, error) {
	record := &models.NftCirculationRecord{}
	ok, err := m.Engine.Where("record_type=6 AND casting_id=?", castingId).Get(record)
	if !ok || err != nil {
		return nil, err
	}

	return record, nil
}
