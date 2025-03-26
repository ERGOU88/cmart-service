package mrank

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
)

type RankModel struct {

}

type RankInfo struct {
	UserId     string    `json:"user_id"`
	Score      int       `json:"score"`
	Ranking    int       `json:"ranking"`
	Avatar     string    `json:"avatar"`
	NickName   string    `json:"nick_name"`
	MobileNum  string    `json:"mobile_num,omitempty"`
}

type InviteInfo struct {
	UserId       string    `json:"user_id"`             // 用户id
	TotalInvite  int       `json:"total_invite"`        // 总拉新
	WeekInvite   int       `json:"week_invite"`         // 周拉新
	ToDayInvite  int       `json:"today_invite"`        // 日拉新
	MonthInvite  int       `json:"month_invite"`        // 月拉新
	InviteCode   string    `json:"invite_code"`         // 邀请码
	WeekRanking  int       `json:"week_ranking"`        // 周排名
	TodayRanking int       `json:"today_ranking"`       // 当日排名
	TotalRanking int       `json:"total_ranking"`       // 总排名
	MonthRanking int       `json:"month_ranking"`       // 月排名
}

type SetInviteRank struct {
	MobileNum    string   `json:"mobile_num" binding:"required"`           // 手机号
	InviteNum    int      `json:"invite_num" binding:"required"`           // 拉新数
}

func NewRankModel() *RankModel {
	return &RankModel{}
}

// 更新拉新总榜
func (m *RankModel) UpdateInviteRank(userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.RANK_INVITE, 1, userId)
}

// 更新拉新日榜
func (m *RankModel) UpdateInviteRankByDay(date, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_INVITE_DAY, date), 1, userId)
}

// 更新拉新周榜
func (m *RankModel) UpdateInviteRankByWeek(begin, end, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_INVITE_WEEK, begin, end), 1, userId)
}

// 拉新周榜是否存在
func (m *RankModel) HasExistInviteWeekRank(begin, end string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.EXISTS(rdskey.MakeKey(rdskey.RANK_INVITE_WEEK, begin, end))
}

// 更新拉新月榜
func (m *RankModel) UpdateInviteRankByMonth(month, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_INVITE_MONTH, month), 1, userId)
}

// 更新幸运总榜
func (m *RankModel) UpdateLuckyRank(luckyScore int64, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.RANK_LUCKY, luckyScore, userId)
}

// 更新幸运日榜
func (m *RankModel) UpdateLuckyRankByDay(luckyScore int64, date, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_LUCKY_DAY, date), luckyScore, userId)
}

// 更新幸运周榜
func (m *RankModel) UpdateLuckyRankByWeek(luckyScore int64, begin, end, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_LUCKY_WEEK, begin, end), luckyScore, userId)
}

// 幸运周榜是否存在
func (m *RankModel) HasExistLuckyWeekRank(begin, end string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.EXISTS(rdskey.MakeKey(rdskey.RANK_LUCKY_WEEK, begin, end))
}

// 更新幸运月榜
func (m *RankModel) UpdateLuckyRankByMonth(luckyScore int64, month, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_LUCKY_MONTH, month), luckyScore, userId)
}

// 更新积分总榜
func (m *RankModel) UpdateIntegralRank(integral int64, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.RANK_INTEGRAL, integral, userId)
}

// 更新积分日榜
func (m *RankModel) UpdateIntegralRankByDay(integral int64, date, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_INTEGRAL_DAY, date), integral, userId)
}

// 更新积分周榜
func (m *RankModel) UpdateIntegralRankByWeek(integral int64, begin, end, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_INTEGRAL_WEEK, begin, end), integral, userId)
}

// 积分周榜是否存在
func (m *RankModel) HasExistIntegralWeekRank(begin, end string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.EXISTS(rdskey.MakeKey(rdskey.RANK_INTEGRAL_WEEK, begin, end))
}

// 更新积分月榜
func (m *RankModel) UpdateIntegralRankByMonth(integral int64, month, userId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.ZINCRBY(rdskey.MakeKey(rdskey.RANK_INTEGRAL_MONTH, month), integral, userId)
}

// 合并为拉新周榜
func (m *RankModel) InviteWeekUnionRank(begin, end string, keys []interface{}) error {
	res := []interface{}{1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0}
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.RANK_INVITE_WEEK, begin, end)
	return rds.ZUnionStore(key, 86400 * 360, keys, res, "SUM")
}

// 合并为幸运周榜
func (m *RankModel) LuckyWeekUnionRank(begin, end string, keys []interface{}) error {
	res := []interface{}{1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0}
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.RANK_LUCKY_WEEK, begin, end)
	return rds.ZUnionStore(key, 86400 * 360, keys, res, "SUM")
}

// 合并为积分周榜
func (m *RankModel) IntegralWeekUnionRank(begin, end string, keys []interface{}) error {
	res := []interface{}{1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0}
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.RANK_INTEGRAL_WEEK, begin, end)
	return rds.ZUnionStore(key, 86400 * 360, keys, res, "SUM")
}

// 获取拉新总榜
func (m *RankModel) GetInviteRank(start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.RANK_INVITE, start, end, false)
}

// 获取拉新日榜
func (m *RankModel) GetInviteRankByDay(date string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_INVITE_DAY, date),  start, end, false)
}

// 获取拉新周榜
func (m *RankModel) GetInviteRankByWeek(beginDate, endDate string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_INVITE_WEEK, beginDate, endDate), start, end, false)
}

// 获取拉新月榜
func (m *RankModel) GetInviteRankByMonth(month string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_INVITE_MONTH, month), start, end, false)
}

// 获取积分总榜
func (m *RankModel) GetIntegralRank(start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.RANK_INTEGRAL, start, end, false)
}

// 获取积分日榜
func (m *RankModel) GetIntegralRankByDay(date string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_INTEGRAL_DAY, date), start, end, false)
}

// 获取积分周榜
func (m *RankModel) GetIntegralRankByWeek(beginDate, endDate string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_INTEGRAL_WEEK, beginDate, endDate), start, end, false)
}

// 获取积分月榜
func (m *RankModel) GetIntegralRankByMonth(month string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_INTEGRAL_MONTH, month), start, end, false)
}

// 获取幸运总榜
func (m *RankModel) GetLuckyRank(start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.RANK_LUCKY, start, end, false)
}

// 获取幸运日榜
func (m *RankModel) GetLuckyRankByDay(date string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_LUCKY_DAY, date), start, end, false)
}

// 获取幸运周榜
func (m *RankModel) GetLuckyRankByWeek(beginDate, endDate string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_LUCKY_WEEK, beginDate, endDate), start, end, false)
}

// 获取幸运月榜
func (m *RankModel) GetLuckyRankByMonth(month string, start, end int) ([]dao.ItemScore, error) {
	rds := dao.NewRedisDao()
	return rds.ZRangeWithScores(rdskey.MakeKey(rdskey.RANK_LUCKY_MONTH, month), start, end, false)
}

func (m *RankModel) GetRankingByInvite(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.RANK_INVITE, userId)
}

func (m *RankModel) GetRankingByInviteDay(date, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_INVITE_DAY, date), userId)
}

func (m *RankModel) GetRankingByInviteWeek(beginDate, endDate, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_INVITE_WEEK, beginDate, endDate), userId)
}

func (m *RankModel) GetRankingByByInviteMonth(month, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_INVITE_MONTH, month), userId)
}

func (m *RankModel) GetRankingByLucky(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.RANK_LUCKY, userId)
}

func (m *RankModel) GetRankingByLuckyDay(date, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_LUCKY_DAY, date), userId)
}

func (m *RankModel) GetRankingByLuckyWeek(beginDate, endDate, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_LUCKY_WEEK, beginDate, endDate), userId)
}

func (m *RankModel) GetRankingByByLuckyMonth(month, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_LUCKY_MONTH, month), userId)
}

func (m *RankModel) GetRankingByIntegral(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.RANK_INTEGRAL, userId)
}

func (m *RankModel) GetRankingByIntegralDay(date, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_INTEGRAL_DAY, date), userId)
}

func (m *RankModel) GetRankingByIntegralWeek(beginDate, endDate, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_INTEGRAL_WEEK, beginDate, endDate), userId)
}

func (m *RankModel) GetRankingByByIntegralMonth(month, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZREVRANK(rdskey.MakeKey(rdskey.RANK_INTEGRAL_MONTH, month), userId)
}

// 获取总拉新数
func (m *RankModel) GetInviteNum(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZSCORE(rdskey.RANK_INVITE, userId)
}

// 获取日拉新数
func (m *RankModel) GetInviteNumByDay(date, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZSCORE(rdskey.MakeKey(rdskey.RANK_INVITE_DAY, date), userId)
}

// 获取周拉新数
func (m *RankModel) GetInviteNumByWeek(beginDate, endDate, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZSCORE(rdskey.MakeKey(rdskey.RANK_INVITE_WEEK, beginDate, endDate), userId)
}

// 获取月拉新数
func (m *RankModel) GetInviteNumByMonth(month, userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.ZSCORE(rdskey.MakeKey(rdskey.RANK_INVITE_MONTH, month), userId)
}
