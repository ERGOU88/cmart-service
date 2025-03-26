package mfinance

import (
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models"
	"fmt"
	"github.com/go-xorm/xorm"
)

type FinanceModel struct {
	Engine *xorm.Session
}

type CashApproveParam struct {
	Id       int `json:"id" binding:"required"`
	Status   int `json:"status" binding:"required"`
	CashType int `json:"cash_type"`
}

func NewFinanceModel(engine *xorm.Session) *FinanceModel {
	return &FinanceModel{
		Engine: engine,
	}
}

// 获取订单收益流水[已付款 状态2 / 已退款 状态4]
func (m *FinanceModel) GetRevenueFlow(minDate, maxDate, orderId string, offset, size int) ([]*models.NftOrders, error) {
	var list []*models.NftOrders
	m.Engine.Where("date(from_unixtime(create_at)) >= ? AND date(from_unixtime(create_at)) <= ?",
		minDate, maxDate).In("pay_status", []int{2, 4}).Limit(size, offset)
	if orderId != "" {
		m.Engine.Where("order_id=?", orderId)
	}

	if err := m.Engine.Desc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

type RevenueFlowInfo struct {
	Id           int    `json:"id"`
	PayStatus    int    `json:"pay_status"`
	OrderId      string `json:"order_id"`
	PayAmount    int    `json:"amount"`
	Extra        string `json:"extra"`
	CreateAt     int    `json:"create_at"`
	Types        int    `json:"types"` // 1 订单 2 提现
	PayChannelId int    `json:"pay_channel_id"`
	CashType     int    `json:"cash_type"`
}

func (m *FinanceModel) GetNewRevenueFlow(minDate, maxDate, orderId string, offset, size int) ([]*RevenueFlowInfo, int, error) {
	var list []*RevenueFlowInfo
	var findList []*RevenueFlowInfo
	sql := "SELECT id,pay_status,order_id,pay_amount,extra, create_at, pay_channel_id, 1 as types, -1 as cash_type FROM nft_orders " +
		"WHERE date(from_unixtime(create_at)) >= ? AND date(from_unixtime(create_at)) <= ? AND pay_status=2 AND product_type=0"
	if orderId != "" {
		sql += fmt.Sprintf(" AND order_id='%s'", orderId)
	}

	sql += " UNION ALL SELECT id,status,user_id,amount,bank_name, create_at, 0 as pay_channel_id, 2 as types, cash_type FROM `cash_withdrawal_record` " +
		"WHERE date(from_unixtime(create_at)) >= ? AND date(from_unixtime(create_at)) <= ? "
	if orderId != "" {
		sql += fmt.Sprintf("AND id=%s ", orderId)
	}

	sql += "AND status=1 "
	if err := m.Engine.SQL(sql, minDate, maxDate, minDate, maxDate).Find(&findList); err != nil {
		log.Log.Errorf("finance_trace: get revenue total fail, err:%s", err)
	}

	sql += "ORDER BY create_at DESC LIMIT ?, ?"
	if err := m.Engine.SQL(sql, minDate, maxDate, minDate, maxDate, offset, size).Find(&list); err != nil {
		return nil, 0, err
	}

	return list, len(findList), nil
}

// 获取总收入 及 成功总单数
func (m *FinanceModel) GetTotalRevenue(minDate, maxDate string, payStatus []string) (int64, error) {
	if minDate != "" && maxDate != "" {
		m.Engine.Where("date(from_unixtime(create_at)) >= ? AND date(from_unixtime(create_at)) <= ? AND product_type=0",
			minDate, maxDate)
	}

	if len(payStatus) > 0 {
		m.Engine.In("pay_status", payStatus)
	}

	totalAmount, err := m.Engine.SumInt(models.NftOrders{}, "pay_amount")
	return totalAmount, err
}

// 获取用户/代理 总提现
func (m *FinanceModel) GetTotalWithdrawal(minDate, maxDate, searchType, keyword, cashType string, status []string) (int64, error) {
	if minDate != "" && maxDate != "" {
		m.Engine.Where("date(from_unixtime(create_at)) >= ? AND date(from_unixtime(create_at)) <= ?",
			minDate, maxDate)
	}

	if len(status) > 0 {
		m.Engine.In("status", status)
	}

	if cashType != "" {
		m.Engine.And("cash_type=?", cashType)
	}

	if searchType != "" && keyword != "" {
		m.Engine.And("?=?", searchType, keyword)
	}

	totalAmount, err := m.Engine.SumInt(models.CashWithdrawalRecord{}, "amount")
	return totalAmount, err
}

// 获取对应审核状态的提现总数
func (m *FinanceModel) GetTotalWithdrawalByStatus(minDate, maxDate string, status []string) int64 {
	if minDate != "" && maxDate != "" {
		m.Engine.Where("date(from_unixtime(create_at)) >= ? AND date(from_unixtime(create_at)) <= ?",
			minDate, maxDate)
	}

	if len(status) > 0 {
		m.Engine.In("status", status)
	}

	total, err := m.Engine.Count(&models.CashWithdrawalRecord{})
	if err != nil {
		log.Log.Errorf("finance_trace: get withdrawal total fail, err:%s", err)
	}

	return total
}

// 获取对应支付状态的订单总数
func (m *FinanceModel) GetTotalNumByPayStatus(minDate, maxDate string, payStatus []string) int64 {
	if minDate != "" && maxDate != "" {
		m.Engine.Where("date(from_unixtime(create_at)) >= ? AND date(from_unixtime(create_at)) <= ?",
			minDate, maxDate)
	}

	if len(payStatus) > 0 {
		m.Engine.In("pay_status", payStatus)
	}

	total, err := m.Engine.Count(&models.NftOrders{})
	if err != nil {
		log.Log.Errorf("finance_trace: get order total fail, err:%s", err)
	}

	return total
}

// 获取退款总金额 及 退款总单数
func (m *FinanceModel) GetTotalRefund(minDate, maxDate string) (int64, error) {
	m.Engine.Where("date(from_unixtime(create_at)) >= ? AND date(from_unixtime(create_at)) <= ?",
		minDate, maxDate).In("pay_status", []int{4})
	return m.Engine.SumInt(models.NftOrders{}, "pay_amount")
}

type WithdrawalDetail struct {
	Id         int    `json:"id"`
	UserId     string `json:"user_id"`
	Amount     int    `json:"amount"`
	AmountCn   string `json:"amount_cn" xorm:"-"`
	BankName   string `json:"bank_name"`
	CardNum    string `json:"card_num"`
	Open       string `json:"open"`
	Status     int    `json:"status"`
	MobileNum  string `json:"mobile_num"`
	CreateAt   int    `json:"create_at"`
	UpdateAt   int    `json:"update_at"`
	Balance    string `json:"balance"`
	Total      int    `json:"-"`
	TotalCn    string `json:"total_cn"`
	CurBalance int    `json:"cur_balance"`
}

func (m *FinanceModel) WithdrawalList(offset, size int, searchType, keyword, status, startUnixTime, endUnixTime, cashType string) ([]*WithdrawalDetail, int64, error) {
	sql := "SELECT cwr.*, ub.total AS total FROM cash_withdrawal_record AS cwr "
	totalSql := "SELECT count(1) FROM cash_withdrawal_record AS cwr "
	switch cashType {
	case "0":
		sql += "LEFT JOIN user_balance AS ub ON cwr.user_id=ub.user_id WHERE 1=1"
		totalSql += "LEFT JOIN user_balance AS ub ON cwr.user_id=ub.user_id WHERE 1=1"
	case "1":
		sql += "LEFT JOIN proxy_balance AS ub ON cwr.user_id=ub.account WHERE 1=1"
		totalSql += "LEFT JOIN proxy_balance AS ub ON cwr.user_id=ub.account WHERE 1=1"
	}

	if cashType != "" {
		sql += fmt.Sprintf(" AND `cwr`.cash_type=%s", cashType)
		totalSql += fmt.Sprintf(" AND `cwr`.cash_type=%s", cashType)
	}

	// 关键字查询
	if keyword != "" {
		sql += fmt.Sprintf(" and `cwr`.%s='%s'", searchType, keyword)
		totalSql += fmt.Sprintf(" and `cwr`.%s='%s'", searchType, keyword)
	}

	if status != "" {
		sql += fmt.Sprintf(" and `cwr`.status=%s", status)
		totalSql += fmt.Sprintf(" and `cwr`.status=%s", status)
	}

	// 时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `cwr`.`date_info` >= '%s'", startUnixTime)
			totalSql += fmt.Sprintf(" and `cwr`.`date_info` >= '%s'", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `cwr`.`date_info` between '%s' and '%s' ", startUnixTime, endUnixTime)
			totalSql += fmt.Sprintf(" and `cwr`.`date_info` between '%s' and '%s' ", startUnixTime, endUnixTime)
		}
	}

	total, err := m.Engine.SQL(totalSql).Count()
	if err != nil {
		log.Log.Errorf("withdrawal_trace: get total fail, err:%s", err)
	}
	// 排序
	sql += " ORDER BY"

	//sql += " ORDER BY no.id DESC LIMIT ?, ?"
	sql += " `cwr`.id DESC LIMIT ?, ?"

	var list []*WithdrawalDetail
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// 获取代理/用户 历史总提现
func (m *FinanceModel) GetTotalWithdrawalByCondition(condition string) (int64, error) {
	return m.Engine.Where(condition).SumInt(&models.CashWithdrawalRecord{}, "amount")
}
