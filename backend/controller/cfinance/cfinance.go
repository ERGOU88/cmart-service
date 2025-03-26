package cfinance

import (
	"cmart-service/server/models/mbank"
	"cmart-service/server/models/mpromotion"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/global/consts"
	"cmart-service/server/models/mfinance"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mpay"
	"cmart-service/server/util"
	"time"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models/mproxy"
	"fmt"
)

type FinanceModule struct {
	context    *gin.Context
	finance    *mfinance.FinanceModel
	pay        *mpay.PayModel
	promotion  *mpromotion.PromotionModel
	bank       *mbank.BankModel
	proxy      *mproxy.ProxyModel
	Engine     *xorm.Session
}

func New(c *gin.Context) FinanceModule {
	socket := dao.AppEngine.NewSession()
	return FinanceModule{
		context: c,
		finance: mfinance.NewFinanceModel(socket),
		pay:     mpay.NewPayModel(socket),
		bank:    mbank.NewBankModel(socket),
		promotion: mpromotion.NewPromotionModel(socket),
		proxy:   mproxy.NewProxyModel(socket),
		Engine:  socket,
	}
}

// 获取订单收益流水/提现流水
func (svc *FinanceModule) GetNewRevenueFlow(queryMinDate, queryMaxDate, orderId string, page, size int) (int, string, int, []mfinance.RevenueFlowRecord) {
	minDate := "0"
	maxDate := time.Now().Format(consts.FORMAT_DATE)
	if queryMinDate != "" && queryMaxDate != "" {
		minDate = queryMinDate
		maxDate = queryMaxDate
	}

	offset := (page - 1) * size
	list, totalNum, err := svc.finance.GetNewRevenueFlow(minDate, maxDate, orderId, offset, size)
	if err != nil {
		log.Log.Errorf("finance_trace: get revenue flow fail, err:%s", err)
		return errdef.ERROR, "0.00", 0, []mfinance.RevenueFlowRecord{}
	}

	if len(list) == 0 {
		return errdef.SUCCESS, "0.00", 0, []mfinance.RevenueFlowRecord{}
	}

	res := make([]mfinance.RevenueFlowRecord, 0)
	for _, item := range list {
		statusCn, amountCn := svc.GetStatusInfoCn(item.Types, item.PayAmount)
		info := mfinance.RevenueFlowRecord{
			Id:    item.Id,
			OrderId: item.OrderId,
			CreateAt: time.Unix(int64(item.CreateAt), 0).Format(consts.FORMAT_TM),
			Amount: amountCn,
			StatusCn: statusCn,
			Status: item.PayStatus,
		}

		if item.Types == 1 {
			ok, err := svc.pay.GetPaymentChannelById(item.PayChannelId)
			if ok && err == nil {
				info.PayChannel = svc.pay.PayChannel.Title
			}

			extra := morder.OrderResp{}
			if err := util.JsonFast.UnmarshalFromString(item.Extra, &extra); err == nil {
				info.MobileNum = util.HideMobileNum(extra.Mobile)
			}

			info.ProductName = extra.CollectionName
			info.ProductHash = extra.ItemHash
		}

		if item.Types == 2 {
			info.OrderId = ""
		}

		res = append(res, info)

		//// 如果是退款状态 则应同时有一条购买流水
		//if item.PayStatus == consts.ORDER_TYPE_REFUND {
		//	item.PayStatus = consts.ORDER_TYPE_PAID
		//	info.Status = consts.ORDER_TYPE_PAID
		//	info.StatusCn, info.Amount = svc.GetOrderInfoCn(item.PayStatus, item.Amount)
		//	res = append(res, info)
		//}
	}

	_, totalRevenue := svc.GetTotalRevenue(minDate, maxDate)
	_, totalWithdrawal := svc.GetTotalUserWithdrawal(minDate, maxDate)
	totalAmount := fmt.Sprintf("%.2f", float64(totalRevenue)/100 - float64(totalWithdrawal)/100)
	//totalNum := count + total

	//count, totalRevenue := svc.GetTotalRevenue(minDate, maxDate)
	//refundCount, _ := svc.GetTotalRefund(minDate, maxDate)
	//
	//totalAmount :=  fmt.Sprintf("%.2f", float64(totalRevenue)/100)
	//
	//// 总流水单数 = 成功订单数 + 退款订单数 * 2
	//// 退款订单 = 1条购买流水 + 1条退款流水
	//totalNum := count + refundCount * 2

	return errdef.SUCCESS, totalAmount, totalNum, res
}

// 获取订单收益流水[已成功/已付款]
func (svc *FinanceModule) GetRevenueFlow(queryMinDate, queryMaxDate, orderId string, page, size int) (int, string, int64, []mfinance.RevenueFlowRecord) {

	minDate := "0"
	maxDate := time.Now().Format(consts.FORMAT_DATE)
	if queryMinDate != "" && queryMaxDate != "" {
		minDate = queryMinDate
		maxDate = queryMaxDate
	}

	offset := (page - 1) * size
	list, err := svc.finance.GetRevenueFlow(minDate, maxDate, orderId, offset, size)
	if err != nil {
		return errdef.ERROR, "0.00", 0, []mfinance.RevenueFlowRecord{}
	}

	if len(list) == 0 {
		return errdef.SUCCESS, "0.00", 0, []mfinance.RevenueFlowRecord{}
	}

	res := make([]mfinance.RevenueFlowRecord, 0)
	for _, item := range list {
		statusCn, amountCn := svc.GetOrderInfoCn(item.PayStatus, item.PayAmount)
		info := mfinance.RevenueFlowRecord{
			Id:    item.Id,
			OrderId: item.OrderId,
			CreateAt: time.Unix(int64(item.CreateAt), 0).Format(consts.FORMAT_TM),
			Amount: amountCn,
			StatusCn: statusCn,
			Status: item.PayStatus,
		}

		ok, err := svc.pay.GetPaymentChannelById(item.PayChannelId)
		if ok && err == nil {
			info.PayChannel = svc.pay.PayChannel.Title
		}

		extra := morder.OrderResp{}
		if err := util.JsonFast.UnmarshalFromString(item.Extra, &extra); err == nil {
			info.MobileNum = util.HideMobileNum(extra.Mobile)
		}

		info.ProductName = extra.CollectionName
		info.ProductHash = extra.ItemHash
		res = append(res, info)

		// 如果是退款状态 则应同时有一条购买流水
		if item.PayStatus == consts.ORDER_TYPE_REFUND {
			item.PayStatus = consts.ORDER_TYPE_PAID
			info.Status = consts.ORDER_TYPE_PAID
			info.StatusCn, info.Amount = svc.GetOrderInfoCn(item.PayStatus, item.PayAmount)
			res = append(res, info)
		}
	}

	count, totalRevenue := svc.GetTotalRevenue(minDate, maxDate)
	total, totalWithdrawal := svc.GetTotalUserWithdrawal(minDate, maxDate)
	totalAmount := fmt.Sprintf("%.2f", float64(totalRevenue)/100 - float64(totalWithdrawal)/100)
	totalNum := count + total

	return errdef.SUCCESS, totalAmount, totalNum, res
}

// 获取退款总额 及 退单总数
func (svc *FinanceModule) GetTotalRefund(minDate, maxDate string) (int64, int64) {
	totalRefund, err := svc.finance.GetTotalRevenue(minDate, maxDate, []string{"4"})
	if err != nil {
		log.Log.Errorf("finance_trace: get total refund fail, err:%s", err)
	}

	total := svc.finance.GetTotalNumByPayStatus(minDate, maxDate, []string{"4"})

	return total, totalRefund
}

// 用户和代理总提现
func (svc *FinanceModule) GetTotalUserWithdrawal(minDate, maxDate string) (int64, int64) {
	totalAmount, err := svc.finance.GetTotalWithdrawal(minDate, maxDate, "", "", "", []string{"1"})
	if err != nil {
		log.Log.Errorf("finance_trace: get total refund fail, err:%s", err)
	}

	total := svc.finance.GetTotalWithdrawalByStatus(minDate, maxDate, []string{"1"})

	return total, totalAmount
}

// 获取总收益 及 成功订单总数
func (svc *FinanceModule) GetTotalRevenue(minDate, maxDate string) (int64, int64) {
	totalAmount, err := svc.finance.GetTotalRevenue(minDate, maxDate, []string{"2"})
	if err != nil {
		log.Log.Errorf("finance_trace: get total revenue fail, err:%s", err)
	}

	total := svc.finance.GetTotalNumByPayStatus(minDate, maxDate, []string{"2"})

	return total, totalAmount
}

func (svc *FinanceModule) GetStatusInfoCn(types, amount int) (string, string) {
	var statusCn, amountCn string
	switch types {
	case 1:
		statusCn = "购买"
		amountCn = fmt.Sprintf("%.2f", float64(amount)/100)
	case 2:
		statusCn = "佣金提现"
		amountCn = fmt.Sprintf("%.2f", float64(amount)/100)
	}

	return statusCn, amountCn
}

func (svc *FinanceModule) GetOrderInfoCn(status, payAmount int) (string, string) {
	var statusCn, amountCn string
	switch status {
	// 已支付 展示购买
	case consts.ORDER_TYPE_PAID:
		statusCn = "购买"
		amountCn = fmt.Sprintf("%.2f", float64(payAmount)/100)
	// 已退款 展示退款
	case consts.ORDER_TYPE_REFUND:
		statusCn = "退款"
		amountCn = fmt.Sprintf("%.2f", float64(payAmount)/100)
	}

	return statusCn, amountCn

}

func (svc *FinanceModule) WithdrawalApprove(params *mfinance.CashApproveParam) int {
	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("finance_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	condition := fmt.Sprintf("id=%d", params.Id)
	record, err := svc.promotion.GetWithdrawalRecordByCondition(condition)
	if err != nil {
		log.Log.Errorf("finance_trace: get withdrawal record fail, id:%d, err:%s", params.Id, err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	if record == nil {
		log.Log.Errorf("finance_trace: record not found, id:%d", params.Id)
		svc.Engine.Rollback()
		return errdef.WITHDRAWAL_GET_FAIL
	}

	if record.Status != 0 {
		log.Log.Errorf("finance_trace: withdrawal has reviewed, id:%d", params.Id)
		svc.Engine.Rollback()
		return errdef.WITHDRAWAL_HAS_REVIEWED
	}

	condition = fmt.Sprintf("id=%d AND status=0", params.Id)

	record.Status = params.Status
	record.UpdateAt = int(time.Now().Unix())
	cols := "status, update_at"
	affected, err := svc.promotion.UpdateWithdrawalRecordInfo(condition, cols, record)
	if affected != 1 || err != nil {
		log.Log.Errorf("finance_trace: update withdrawal record info fail, record:%+v, err:%s", record, err)
		svc.Engine.Rollback()
		return errdef.WITHDRAWAL_REVIEW_FAIL
	}

	switch params.Status {
	// 提现审核通过
	case 1:

	case 2:
		switch params.CashType {
		case 0:
			// 提现金额退还到余额
			affected, err := svc.promotion.UpdateUserBalance(record.Amount * 10000, 0, record.UserId)
			if affected != 1 || err != nil {
				log.Log.Errorf("finance_trace: update user balance fail, record:%+v, err:%s", record, err)
				svc.Engine.Rollback()
				return errdef.WITHDRAWAL_REVIEW_FAIL
			}
		case 1:
			affected, err := svc.proxy.UpdateProxyBalance(record.Amount * 10000, 0, record.UserId)
			if affected != 1 || err != nil {
				log.Log.Errorf("finance_trace: update proxy balance fail, record:%+v, err:%s", record, err)
				svc.Engine.Rollback()
				return errdef.WITHDRAWAL_REVIEW_FAIL
			}
		default:
			log.Log.Errorf("finance_trace: invalid cashType, cashType:%d", params.CashType)
			svc.Engine.Rollback()
			return errdef.INVALID_PARAMS
		}

	default:
		log.Log.Errorf("finance_trace: invalid status, id:%d, status:%d", params.Id, params.Status)
		svc.Engine.Rollback()
		return errdef.INVALID_PARAMS
	}

	svc.Engine.Commit()
	return errdef.SUCCESS
}

func (svc *FinanceModule) WithdrawalList(page, size int, searchType, keyword, status, startUnixTime, endUnixTime, cashType string) ([]*mfinance.WithdrawalDetail, int64, int) {
	offset := (page - 1) * size
	list, total, err := svc.finance.WithdrawalList(offset, size, searchType, keyword, status, startUnixTime, endUnixTime, cashType)
	if err != nil {
		log.Log.Errorf("finance_trace: get withdrawal list fail, err:%s", err)
		return nil, 0, errdef.ERROR
	}

	if len(list) == 0 {
		return []*mfinance.WithdrawalDetail{}, 0, errdef.SUCCESS
	}

	for _, item := range list {
		item.AmountCn = fmt.Sprintf("%.2f", float64(item.Amount)/100)
		switch cashType {
		case "0":
			balance, err := svc.promotion.GetUserBalance(item.UserId)
			if err != nil {
				log.Log.Errorf("finance_trace: get user balance fail, userId:%s, err:%s", item.UserId, err)
			}

			if balance != nil {
				item.Balance = fmt.Sprintf("%.2f", float64(item.CurBalance)/100)
				item.TotalCn = fmt.Sprintf("%.2f", float64(item.Total)/1e6)
			}

		case "1":
			balance, err := svc.proxy.GetProxyBalance(item.UserId)
			if err != nil {
				log.Log.Errorf("finance_trace: get proxy balance fail, account:%s, err:%s", item.UserId, err)
			}

			if balance != nil {
				item.Balance = fmt.Sprintf("%.2f", float64(item.CurBalance)/100)
				item.TotalCn =  fmt.Sprintf("%.2f", float64(item.Total)/1e6)
			}
		}
	}

	return list, total, errdef.SUCCESS
}

// 获取总提现金额
func (svc *FinanceModule) GetTotalWithdrawal(minDate, maxDate, searchType, keyword, cashType string) int64 {
	total, err := svc.finance.GetTotalWithdrawal(minDate, maxDate, searchType, keyword, cashType, []string{"1"})
	if err != nil {
		log.Log.Errorf("finance_trace: get total withdrawal fail, err:%s", err)
	}

	return total
}
