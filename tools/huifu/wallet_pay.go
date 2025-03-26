package huifu

import (
	"cmart-service/server/global/app/log"
	"cmart-service/server/models"
	"cmart-service/server/models/mpay"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"
)

// WalletPay 钱包支付  https://hfnft.yuque.com/staff-so37qr/xq400r/tbg8xx
func (svc *HuifuPay) WalletPay(order *mpay.PayReqParam, userWallet *models.UserBindWallet, returnURL string, NotifyURL string) (payUrl string, err error) {
	var marketType = "1"
	if order.ProductType == 1 {
		marketType = "2"
	}

	params := WalletPayRequest{
		HuiFuCommonField: HuiFuCommonField{
			Version:   version,
			MerCustId: svc.MerCustID,
			OrderDate: time.Unix(int64(order.CreateAt), 0).Format("20060102"),
			OrderId:   order.OrderId,
			RetUrl:    fmt.Sprintf(returnURL, order.OrderId),
			BgRetUrl:  NotifyURL,
			//MerPriv:   "",
			//Extension: "",
		},
		UserCustId: userWallet.BizUserNo,
		//UserName:        "",
		//IdCardType:      "",
		//IdCard:          "",
		DivType:         "1", //延时分账
		DivDetails:      "",
		TransAmt:        fmt.Sprintf("%.2f", float64(order.Amount)/100),
		OrderExpireTime: time.Now().Add(5 * time.Minute).Format("20060102150405"),
		GoodsDesc:       fmt.Sprintf("购买《%s》", order.Extra.CollectionName),
		//GoodsType:       "",
		//DevInfoJson:"",
		//ObjectInfo: ,
		//TermType: "",
		LimitPay: "", //是否限制信用卡
	}
	devInfoJson, _ := json.Marshal(&DevInfoJson{
		DevType: "2",
		IpAddr:  order.Extra.ClientIp,
		MAC:     "",
		IMEI:    genIMEI(),
	})
	params.DevInfoJson = string(devInfoJson)
	objectInfo, _ := json.Marshal(&ObjectInfo{
		MarketType: marketType,
	})
	params.ObjectInfo = string(objectInfo)
	requestBt, _ := json.Marshal(params)
	log.Log.Debugf("汇付钱包支付请求报文, params: ", string(requestBt))
	checkValue, err := svc.Sign(params)
	if err != nil {
		return
	}
	formData := url.Values{}
	formData.Set("mer_cust_id", svc.MerCustID)
	formData.Set("version", version)
	formData.Set("check_value", checkValue.CheckValue)
	respBt, err := svc.DoRequest(svc.Host+payURL, formData)
	if err != nil {
		return
	}
	var resp CommonResponse
	err = json.Unmarshal(respBt, &resp)
	if err != nil {
		return
	}
	var payResult WalletPayResponse
	err = svc.Verify(resp.CheckValue, &payResult)
	if err != nil {
		return
	}
	reponseBt, _ := json.Marshal(payResult)
	log.Log.Debugf("汇付钱包支付响应报文, params: ", string(reponseBt))
	if payResult.RespCode == "C00000" {
		return payResult.PayUrl, nil
	}
	return "", errors.New(payResult.RespDesc)
}

// PayNotify 回调解析参数
func (svc *HuifuPay) PayNotify(params []byte) {
	var resp CommonResponse
	err := json.Unmarshal(params, &resp)
	if err != nil {
		return
	}
	var payResult WalletPayNotify
	err = svc.Verify(resp.CheckValue, &payResult)
	if err != nil {
		return
	}

}
