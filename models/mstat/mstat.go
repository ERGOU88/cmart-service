package mstat

import (
	"github.com/go-xorm/xorm"
	"fmt"
	"errors"
	"cmart-service/server/models"
)

type StatModel struct {
	Engine    *xorm.Session
}

type Stat struct {
	Sum           int64   `json:"sum"`
	Count         int64   `json:"count"`
	Avg           int64   `json:"avg"`
	Dt            string  `json:"dt,omitempty"`
	Id            int64   `json:"id,omitempty"`
	Name          string  `json:"name,omitempty"`
	Rate          string  `json:"rate,omitempty"`
}

// 新增用户数据
type NetAdditionInfo struct {
	Count         int64   `json:"count"`
	Dt            string  `json:"dt"`
	AndroidTotal  int64   `json:"android_total"`
	IosTotal      int64   `json:"ios_total"`
	H5Total       int64   `json:"h5_total"`
}

// 管理后台首页统计数据
type HomePageInfo struct {
	TopInfo        map[string]interface{}      `json:"top_info"`         // 顶部统计数据
	DauList        map[string]interface{}      `json:"dau_list"`         // 日活数据
	NewUserList    interface{}                 `json:"new_user_list"`    // 新增用户数据
	RetentionRate  []*RetentionRateInfo         `json:"retention_rate"`   // 留存率数据

	NextDayRetentionRate []*RetentionRateInfo   `json:"next_day_retention_rate"` // 次日留存率数据
}

func NewStatModel(engine *xorm.Session) *StatModel {
	return &StatModel{
		Engine: engine,
	}
}

// 获取总用户数
func (m *StatModel) GetTotalUser() (int64, error) {
	return m.Engine.Where("account_type=0").Count(&models.User{})
}

const (
	GET_DAU_BY_DATE = "SELECT count(DISTINCT user_id) AS count FROM `user_activity_record` WHERE date(FROM_UNIXTIME(create_at))=?"
)
// 通过日期获取日活
func (m *StatModel) GetDAUByDate(date string) (Stat, error) {
	stat := Stat{}
	if ok, err := m.Engine.SQL(GET_DAU_BY_DATE, date).Get(&stat); !ok || err != nil {
		return stat, err
	}

	return stat, nil
}

const (
	GET_MAU_BY_MONTH = "SELECT count(DISTINCT user_id) AS count FROM `user_activity_record` WHERE " +
		"LEFT(date(FROM_UNIXTIME(create_at)), 7)=?"
)
// 通过年月获取月活
func (m *StatModel) GetMAUByMonth(month string) (Stat, error) {
	stat := Stat{}
	if ok, err := m.Engine.SQL(GET_MAU_BY_MONTH, month).Get(&stat); !ok || err != nil {
		return stat, err
	}

	return stat, nil
}


const (
	GET_NET_ADDITION_BY_DATE = "SELECT count(1) AS count FROM `user` WHERE account_type=0 AND date(FROM_UNIXTIME(create_at))=?"
)
// 通过日期[年月日] 获取新增用户数
func (m *StatModel) GetNetAdditionByDate(date string) (Stat, error) {
	stat := Stat{}
	if ok, err := m.Engine.SQL(GET_NET_ADDITION_BY_DATE, date).Get(&stat); !ok || err != nil {
		return stat, err
	}

	return stat, nil
}

const (
	GET_DAU_BY_DAYS = "SELECT count(DISTINCT user_id) AS count, date(FROM_UNIXTIME(create_at)) AS dt FROM " +
		"user_activity_record WHERE date(FROM_UNIXTIME(create_at)) >= ? AND date(FROM_UNIXTIME(create_at)) <= ?  GROUP BY dt"
)
// 获取N天的日活数据
func (m *StatModel) GetDAUByDays(minDate, maxDate string) ([]*Stat, error) {
	var dauList []*Stat
	if err := m.Engine.SQL(GET_DAU_BY_DAYS, minDate, maxDate).Find(&dauList); err != nil {
		return dauList, err
	}

	return dauList, nil
}

const (
	GET_NET_ADDITION_TOTAL = "SELECT count(1) AS count FROM user WHERE account_type=0 AND " +
		"date(FROM_UNIXTIME(create_at)) >= ? AND date(FROM_UNIXTIME(create_at)) <= ? "
)

// 获取N天的新增用户总数
func (m *StatModel) GetNetAdditionTotalByDays(minDate, maxDate string) (*Stat, error) {
	var stat *Stat
	if ok, err := m.Engine.SQL(GET_NET_ADDITION_TOTAL, minDate, maxDate).Get(stat);!ok || err != nil {
		return nil, err
	}

	return stat, nil
}

//const (
//	GET_NET_ADDITION_BY_DAYS = "SELECT count(1) AS count, date(FROM_UNIXTIME(create_at)) AS dt FROM user WHERE account_type=0 " +
//		" AND date(FROM_UNIXTIME(create_at)) >= ? AND date(FROM_UNIXTIME(create_at)) <= ?  GROUP BY dt"
//)
// 获取N天的新增用户数据 [reg_device_type 0 android 1 ios 3 h5]
func (m *StatModel) GetNetAdditionByDays(minDate, maxDate string) ([]*NetAdditionInfo, error) {
	sql := "SELECT count(1) AS count,sum(if(reg_device_type=0, 1, 0)) AS android_total, sum(if(reg_device_type=1, 1, 0)) " +
		"AS ios_total, sum(if(reg_device_type=3, 1, 0)) AS h5_total, date(FROM_UNIXTIME(create_at)) AS dt FROM user WHERE account_type=0 "

	sql += " AND date(FROM_UNIXTIME(create_at)) >= ? AND date(FROM_UNIXTIME(create_at)) <= ? GROUP BY dt"
	var statList []*NetAdditionInfo
	if err := m.Engine.SQL(sql, minDate, maxDate).Find(&statList); err != nil {
		return statList, err
	}

	return statList, nil
}

// 获取总下单用户/某日下单用户
func (m *StatModel) GetOrderUser(date string) (*Stat, error) {
	sql := "select count(distinct(user_id)) AS count from nft_orders where pay_status=2 "
	if date != "" {
		sql += fmt.Sprintf("AND date(from_unixtime(create_at)) = '%s'", date)
	}
	
	stat := &Stat{}
	ok, err := m.Engine.SQL(sql).Get(stat)
	if !ok || err != nil {
		return nil, err
	}
	
	return stat, nil
}

// 留存率信息
type RetentionRateInfo struct {
	Dt                string      `json:"dt"`
	NewUsers          int64       `json:"new_users"`
	NextDayRate       string      `json:"next_day_rate"`
	TwoDayRate        string      `json:"two_day_rate"`
	ThreeDayRate      string      `json:"three_day_rate"`
	FourDayRate       string      `json:"four_day_rate"`
	FiveDayRate       string      `json:"five_day_rate"`
	SixDayRate        string      `json:"six_day_rate"`
	OneWeekRate       string      `json:"one_week_rate"`
	TwoWeekRate       string      `json:"two_week_rate"`
	ThirtyDayRate     string      `json:"thirty_day_rate"`
	NinetyDayRate     string      `json:"ninety_day_rate"`
	HalfYearRate      string      `json:"half_year_rate"`
}
// 获取用户留存率 queryType != 1 只查次日留存率
// todo: 现在user_activity_record表 记录的是用户活跃流水 如果需用此方法统计 则 每日用户活跃记录 只能记录一条
func (m *StatModel) GetUserRetentionRate(queryType, minDate, maxDate string) ([]*RetentionRateInfo, error) {
	var rateList []*RetentionRateInfo
	sql := "SELECT " +
		"date(FROM_UNIXTIME(u.create_at)) dt," +
		"count(DISTINCT u.user_id) new_users," +
		"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=1) / count(DISTINCT u.user_id) * 100, 2), '%') next_day_rate"

	if queryType == "1" {
		sql += ",concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=2) / count(DISTINCT u.user_id) * 100, 2), '%') two_day_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=3) / count(DISTINCT u.user_id) * 100, 2), '%') three_day_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=4) / count(DISTINCT u.user_id) * 100, 2), '%') four_day_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=5) / count(DISTINCT u.user_id) * 100, 2), '%') five_day_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=6) / count(DISTINCT u.user_id) * 100, 2), '%') six_day_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=7) / count(DISTINCT u.user_id) * 100, 2), '%') one_week_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=14) / count(DISTINCT u.user_id) * 100, 2), '%') two_week_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=30) / count(DISTINCT u.user_id) * 100, 2), '%') thirty_day_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=90) / count(DISTINCT u.user_id) * 100, 2), '%') ninety_day_rate," +
			"concat(round(sum(datediff(from_unixtime(uar.create_at), from_unixtime(u.create_at))=180) / count(DISTINCT u.user_id) * 100, 2), '%') half_year_rate "
	}

	sql += " FROM user AS u LEFT JOIN user_activity_record AS uar ON u.user_id=uar.user_id"
	sql += " WHERE u.account_type=0"
	if minDate != "" && maxDate != "" {
		sql += " AND date(FROM_UNIXTIME(u.create_at)) >= ? AND date(FROM_UNIXTIME(u.create_at)) <= ? "
	}

	sql += "GROUP BY date(FROM_UNIXTIME(u.create_at))"

	if err := m.Engine.SQL(sql, minDate, maxDate).Find(&rateList); err != nil {
		return rateList, err
	}

	return rateList, nil
}

// 获取用户留存率 次日留存率
func (m *StatModel) GetUserRetentionRateV2(minDate, maxDate string) ([]*RetentionRateInfo, error) {
	var rateList []*RetentionRateInfo
	sql := "SELECT log_day AS dt, count(distinct user_id_d0) AS new_users, " +
		"concat(round(count(distinct user_id_d1) / count(distinct user_id_d0)* 100, 2), '%') next_day_rate " +
		"FROM(SELECT log_day, a.user_id_d0, b.user_id AS user_id_d1 FROM (SELECT date(from_unixtime(create_at)) AS log_day, " +
		"user_id AS user_id_d0 FROM `user` where account_type=0 "
	if minDate != "" && maxDate != "" {
		sql += " AND date(FROM_UNIXTIME(create_at)) >= ? AND date(FROM_UNIXTIME(create_at)) <= ? "
	}

	sql += "GROUP BY user_id ORDER BY log_day) a LEFT JOIN user_activity_record b ON " +
		"datediff(date(from_unixtime(b.create_at)),a.log_day) = 1 AND a.user_id_d0 = b.user_id) AS g GROUP BY log_day"

	if err := m.Engine.SQL(sql, minDate, maxDate).Find(&rateList); err != nil {
		return rateList, err
	}

	return rateList, nil
}

// 获取忠诚用户
func (m *StatModel) GetLoyaltyUsers(date string) (int64, error) {
	sql := "SELECT date(from_unixtime(create_at)) AS dt, count(distinct(user_id)) AS count FROM user_activity_record " +
		"WHERE 1=1 "

	if date != "" {
		sql += fmt.Sprintf("AND date(from_unixtime(create_at))='%s'", date)
	}

	sql += " GROUP BY dt"

	stat := Stat{}
	ok, err := m.Engine.SQL(sql).Get(&stat)
	if !ok && err != nil {
		return 0, errors.New("get loyalty users fail")
	}

	fmt.Println(m.Engine.LastSQL())

	return stat.Count, nil
}

// 获取订单总数
func (m *StatModel) GetOrderCount(status []int) (int64, error) {
	if len(status) > 0 {
		m.Engine.In("pay_status", status)
	}

	return m.Engine.Count(&models.NftOrders{})
}
