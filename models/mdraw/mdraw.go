package mdraw

import (
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/models"
)

type DrawModel struct {}


// 中签概率
type Prate struct {
	Rate    int     // 万分之 N 的中奖概率
	Total   int     // 中签总数量，0 表示无限数量
	CodeA   int     // 中签概率起始编码（包含）
	CodeB   int     // 中签概率终止编码（包含）
	CurCode int     // 中签编号
}

// 用户抽签详情
type UserDrawDetail struct {
	UserId          string  `json:"user_id"`
	AppointmentNum  int     `json:"appointment_num"`   // 预约总数
	AssistanceNum   int64   `json:"assistance_num"`    // 助力人数
	BaseRate        int     `json:"base_rate"`         // 基础概率 万分率 万分之N
	RealRate        int     `json:"real_rate"`         // 实际概率 基础概率 * 助力人数
	RemainTm        int     `json:"remain_tm"`         // 抽签结束剩余时长
	*Prate
}

// 活动详情
type ActivityDetail struct {
	Id                int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ItemId            string `json:"item_id" xorm:"not null default '' comment('抽签活动关联的物品id[藏品等]') index VARCHAR(128)"`
	Title             string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(512)"`
	Introduction      string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(512)"`
	BeginTm           int    `json:"begin_tm" xorm:"not null default 0 comment('抽签活动开始时间') INT(11)"`
	EndTm             int    `json:"end_tm" xorm:"not null default 0 comment('抽签活动结束时间') INT(11)"`
	ActivityType      int    `json:"activity_type" xorm:"not null default 0 comment('活动类型 0. 抽签提前购') index TINYINT(1)"`
	WinLotteryTotal   int    `json:"win_lottery_total" xorm:"not null default 0 comment('中签总数') INT(11)"`
	Status            int    `json:"status" xorm:"not null default 0 comment('活动状态（0. 关闭 1. 正常 2. 完成抽签）') index TINYINT(1)"`
	CreateAt          int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt          int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	ItemName          string `json:"item_name"`
	PartakeNum        int64  `json:"partake_num"`       // 参与人数
	WinLotteryNum     int    `json:"win_lottery_num"`   // 中签人数
	NewUserNum        int    `json:"new_user_num"`      // 新增用户人数
	AssistNum         int64  `json:"assist_num"`        // 活动助力总人数
	ChannelId         string `json:"channel_id"`        // 藏品id_活动id
}

func NewDrawModel() *DrawModel {
	return &DrawModel{}
}

// 通过活动id获取抽签活动
func (m *DrawModel) GetDrawLotsActivityById(activityId string) (*models.DrawLotsActivity, error) {
	info := &models.DrawLotsActivity{}
	ok, err := dao.AppEngine.Where("id=?", activityId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取活动列表
func (m *DrawModel) FindActivityList(condition string, offset, size int) ([]*models.DrawLotsActivity, int64, error) {
	var list []*models.DrawLotsActivity

	if err := dao.AppEngine.Where(condition).Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, 0, err
	}

	total, err := dao.AppEngine.Where(condition).Count(&models.DrawLotsActivity{})
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil

}

// 添加抽签活动
func (m *DrawModel) AddDrawLotsActivity(session *xorm.Session, info *models.DrawLotsActivity) (int64, error) {
	return session.InsertOne(info)
}

func (m *DrawModel) UpdateDrawLotsActivity(session *xorm.Session, id, cols string, mp map[string]interface{}) (int64, error) {
	if cols != "" {
		session.Cols(cols)
	}

	return session.Table(&models.DrawLotsActivity{}).Where("id=?", id).Update(mp)
}

// 添加中签结果
func (m *DrawModel) AddDrawResult(info *models.DrawResult) (int64, error) {
	return dao.AppEngine.InsertOne(info)
}

// 获取某用户的中签结果
func (m *DrawModel) GetDrawResult(userId, activityId, itemId string) (*models.DrawResult, error) {
	info := &models.DrawResult{}
	ok, err := dao.AppEngine.Where("activity_id=? AND item_id=? AND user_id=?", activityId, itemId, userId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取活动中签结果集
func (m *DrawModel) FindDrawResultList(activityId string, offset, size int) ([]*models.DrawResult, int64, error) {
	var list []*models.DrawResult
	engine := dao.AppEngine
	if err := engine.Where("activity_id=? AND status=0", activityId).Limit(size, offset).Find(&list); err != nil {
		return nil, 0, err
	}

	total, err := engine.Where("activity_id=? AND status=0", activityId).Count(&models.DrawResult{})
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}
