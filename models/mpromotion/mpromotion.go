package mpromotion

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"time"
	"github.com/go-xorm/xorm"
)

type PromotionModel struct {
	Engine        *xorm.Session
}

func NewPromotionModel(engine *xorm.Session) *PromotionModel {
	return &PromotionModel{
		Engine: engine,
	}
}


// 获取全民分润比例
func (m *PromotionModel) GetProfitRate() (*models.PromotionProfitRate, error) {
	rate := &models.PromotionProfitRate{}

	ok, err := dao.AppEngine.Desc("id").Limit(1).Get(rate)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, nil
	}

	return rate, nil
}

func (m *PromotionModel) AddProfitRate(rate, minAmount, maxAmount int) error {
	now := int(time.Now().Unix())
	profitRate := &models.PromotionProfitRate{
		Rate: rate,
		MinAmount: minAmount,
		MaxAmount: maxAmount,
		CreateAt: now,
		UpdateAt: now,
	}

	if _, err := m.Engine.InsertOne(profitRate); err != nil {
		return err
	}

	return nil
}

func (m *PromotionModel) UpdateProfitRate(id, rate, minAmount, maxAmount int) (int64, error) {
	now := int(time.Now().Unix())
	profitRate := &models.PromotionProfitRate{
		Rate: rate,
		MaxAmount: maxAmount,
		MinAmount: minAmount,
		UpdateAt: now,
	}

	return dao.AppEngine.Where("id=?", id).Update(profitRate)
}

// 添加分润记录
func (m *PromotionModel) AddProfitRecord(divisibleAmount, channelRate, payChannelId, rate, profit, payAmount, devideType, profitType int, orderId, orderUid, uid string) (int64, error) {
	now := time.Now()
	tm := int(now.Unix())
	date := now.Format(consts.FORMAT_DATE)
	record := &models.PromotionProfitRecord{
		Rate: rate,
		Profit: int64(profit),
		PayAmount: payAmount,
		OrderUserId: orderUid,
		OrderId: orderId,
		UserId: uid,
		CreateAt: tm,
		UpdateAt: tm,
		DateInfo: date,
		DivideType: devideType,
		ProfitType: profitType,
		DivisibleAmount: int64(divisibleAmount),
		ChannelRate: channelRate,
		ChannelType: payChannelId,
	}

	return m.Engine.InsertOne(record)
}

func (m *PromotionModel) AddUserBalance(userId string, balance, total int) (int64, error) {
	now := int(time.Now().Unix())

	info := &models.UserBalance{
		UserId: userId,
		Balance: int64(balance),
		Total: int64(total),
		CreateAt: now,
		UpdateAt: now,
	}

	return m.Engine.InsertOne(info)
}


const (
	UPDATE_USER_BALANCE = "UPDATE `user_balance` SET `balance` = `balance` + ?, `total`= `total` + ?, `update_at`=? WHERE `user_id`=? " +
		"AND `balance` + ? >= 0 AND `total` + ? >=0 LIMIT 1"
)
func (m *PromotionModel) UpdateUserBalance(profit, amount int, userId string) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_USER_BALANCE, profit, amount, time.Now().Unix(), userId, profit, amount)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

func (m *PromotionModel) GetUserBalance(userId string) (*models.UserBalance, error) {
	info := &models.UserBalance{}

	ok, err := m.Engine.Where("user_id=?", userId).Get(info)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, nil
	}

	return info, nil
}

type PromotionDetail struct {
	InviteCode      string    `json:"invite_code"`
	UserId          string    `json:"user_id"`
	TotalProfit     string    `json:"total_profit"`
	Balance         string    `json:"balance"`
	ProfitRate      int       `json:"profit_rate"`
	List            []*PromotionProfit `json:"list"`
	ApplePayRate    int       `json:"apple_pay_rate"`
	PayRate         int       `json:"pay_rate"`
}

type PromotionProfit struct {
	InviteNum     int         `json:"invite_num"`   // 拉新数
	Profit        string      `json:"profit"`       // 收益
	Date          string      `json:"date"`         // 日期
	SalesAmount   string      `json:"sales_amount"` // 销售额
	NetSales      string      `json:"net_sales"`    // 净销售额
}

type PromotionProfitInfo struct {
	Date    string    `json:"date"`
	Profit  int       `json:"profit"`
	SumNetSales int   `json:"sum_net_sales"`
	Sales   int       `json:"sales"`
}

const (
	GET_USER_PROFIT_LIST = "SELECT date_info AS date, sum(profit) AS profit, sum(pay_amount) AS sales, sum(divisible_amount) AS sum_net_sales FROM promotion_profit_record " +
		"WHERE user_id=? AND date_info>=? AND date_info<=? GROUP BY date_info"
)
// 获取用户分润列表[7日]
func (m *PromotionModel) GetUserProfitList(userId, beginDate, endDate string) ([]*PromotionProfitInfo, error) {
	var list []*PromotionProfitInfo
	if err := m.Engine.SQL(GET_USER_PROFIT_LIST, userId, beginDate, endDate).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 添加用户提现记录
func (m *PromotionModel) AddUserWithdrawalRecord(info *models.CashWithdrawalRecord) (int64, error) {
	return m.Engine.InsertOne(info)
}

func (m *PromotionModel) GetWithdrawalRecordByCondition(condition string) (*models.CashWithdrawalRecord, error) {
	info := &models.CashWithdrawalRecord{}
	ok, err := m.Engine.Where(condition).Get(info)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, nil
	}

	return info, nil
}

func (m *PromotionModel) UpdateWithdrawalRecordInfo(condition, cols string, info *models.CashWithdrawalRecord) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(info)
}

func (m *PromotionModel) GetTotalProfitByCondition(condition string) (int64, error) {
	return m.Engine.Where(condition).SumInt(&models.PromotionProfitRecord{}, "profit")
}
