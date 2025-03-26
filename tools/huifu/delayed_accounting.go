package huifu

import (
	"cmart-service/server/models"
	"cmart-service/server/models/morder"
	utils "cmart-service/server/util"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

// DelayedAccounting 延迟分账
func (svc *HuifuPay) DelayedAccounting(order *models.NftOrders, divDetails string) (payResult DelayPayResponse, err error) {
	var extra = new(morder.OrderResp)
	err = json.Unmarshal([]byte(order.Extra), extra)
	if err != nil {
		return
	}
	// 可分账的金额
	//totalAmount := order.PayAmount - order.PlatformCommission
	params := DelayPay{
		Version:      version,
		MerCustId:    svc.MerCustID,
		OrderDate:    orderData(),
		OrderId:      utils.NewOrderId(),
		OrgOrderId:   order.OrderId,
		OrgOrderDate: time.Unix(int64(order.CreateAt), 0).Format("20060102"),
		OrgTransType: extra.RealPayMethod,
		TransAmt:     fmt.Sprintf("%.2f", float64(order.PayAmount)/100),
		//DivDetails: []DivDetails{
		//	DivDetails{
		//		DivCustId:   wallet.BizUserNo,
		//		DivAcctId:   wallet.MasterAccount,
		//		DivAmt:      fmt.Sprintf("%.2f", float64(totalAmount)/100),
		//		RiskDivType: "1",
		//	},
		//},
		DivDetails:   divDetails,
		ShareFeeMode: "",
		//MerPriv:      "",
		//Extension:    "",
	}
	checkValue, err := svc.Sign(params)
	if err != nil {
		return
	}
	formData := url.Values{}
	formData.Set("mer_cust_id", svc.MerCustID)
	formData.Set("version", version)
	formData.Set("check_value", checkValue.CheckValue)
	respBt, err := svc.DoRequest(svc.Host+delayedAccountingURL, formData)
	if err != nil {
		return
	}
	var resp CommonResponse
	err = json.Unmarshal(respBt, &resp)
	if err != nil {
		return
	}
	err = svc.Verify(resp.CheckValue, &payResult)
	if err != nil {
		return
	}
	return payResult, nil

}
