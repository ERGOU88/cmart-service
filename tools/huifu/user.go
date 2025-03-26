package huifu

import (
	"cmart-service/server/global/app/log"
	"cmart-service/server/models"
	"cmart-service/server/util"
	"encoding/json"
	"net/url"
	"time"
)

type OpenAccountConfig struct {
	OrderData int
	OrderNo   string
	ReturnURL string
	NotifyURL string
}

// OpenWallet 开通钱包  // https://hfnft.yuque.com/staff-so37qr/xq400r/sayrmf
func (svc *HuifuPay) OpenWallet(openAccountConfig *OpenAccountConfig, realInfo *models.UserRealAuth) (result *OpenWalletResponse, err error) {
	params := OpenWalletRequest{
		HuiFuCommonField: HuiFuCommonField{
			Version:   version,
			MerCustId: svc.MerCustID,
			OrderDate: time.Unix(int64(openAccountConfig.OrderData), 0).Format("20060102"),
			OrderId:   openAccountConfig.OrderNo,
			RetUrl:    openAccountConfig.ReturnURL,
			BgRetUrl:  openAccountConfig.NotifyURL,
			//MerPriv:   "",
			//Extension: "",
		},
		UserName:      realInfo.RealName,
		MarketType:    "2",
		AcctUsageType: "wallet",
		IdCard:        realInfo.IdCard,
		UserId:        realInfo.UserId,
		IdCardType:    "10",
		//UserMobile:    "",
	}
	bt, _ := json.Marshal(params)
	log.Log.Debugf("汇付钱包开通请求参数, params:%s", string(bt))
	checkValue, err := svc.Sign(params)
	if err != nil {
		log.Log.Errorf("汇付钱包开通 sign fail, err:%v", err)
		return
	}
	formData := url.Values{}
	formData.Set("mer_cust_id", svc.MerCustID)
	formData.Set("version", version)
	formData.Set("check_value", checkValue.CheckValue)
	respBt, err := svc.DoRequest(svc.Host+openWalletURL, formData)
	if err != nil {
		return
	}
	var resp CommonResponse
	err = json.Unmarshal(respBt, &resp)
	if err != nil {
		log.Log.Errorf("汇付钱包开通 huifu 解析响应 fail, err:%v", err)
		return
	}
	var openResult OpenWalletResponse
	err = svc.Verify(resp.CheckValue, &openResult)
	if err != nil {
		log.Log.Errorf("汇付钱包开通 huifu 解密 fail, err:%v", err)
		return
	}
	btResponse, _ := json.Marshal(&openResult)
	log.Log.Debugf("汇付钱包开通响应报文, response：%s", string(btResponse))
	return &openResult, nil
}
func (svc *HuifuPay) QueryWalletOpenStatus(bind *models.UserBindWallet) (queryResult *WalletOpenStatusQueryResponse, err error) {
	params := WalletStatusQueryRequest{
		MerCustId: svc.MerCustID,
		Version:   version,
		OrderDate: time.Unix(int64(bind.CreateAt), 0).Format("20060102"),
		OrderId:   bind.OrderId,
		TransType: "8",
	}
	checkValue, err := svc.Sign(params)
	if err != nil {
		log.Log.Errorf("汇付钱包查询 sign fail, err:%v", err)
		return
	}
	formData := url.Values{}
	formData.Set("mer_cust_id", svc.MerCustID)
	formData.Set("version", version)
	formData.Set("check_value", checkValue.CheckValue)
	respBt, err := svc.DoRequest(svc.Host+walletOpenStatusQuery, formData)
	if err != nil {
		return
	}
	var resp CommonResponse
	err = json.Unmarshal(respBt, &resp)
	if err != nil {
		log.Log.Errorf("汇付钱包查询 huifu 解析响应 fail, err:%v", err)
		return
	}
	err = svc.Verify(resp.CheckValue, &queryResult)
	if err != nil {
		log.Log.Errorf("汇付钱包查询 huifu 解密 fail, err:%v", err)
		return
	}
	return queryResult, nil
}
func (svc *HuifuPay) WalletManage(userId, userCustId string) (queryResult *OpenWalletResponse, err error) {
	params := WalletManageRequest{
		MerCustId:  svc.MerCustID,
		Version:    version,
		UserCustId: userCustId,
		UserId:     userId,
		OrderId:    util.NewOrderId(),
		OrderDate:  orderData(),
	}
	checkValue, err := svc.Sign(params)
	if err != nil {
		log.Log.Errorf("汇付钱包管理 sign fail, err:%v", err)
		return
	}
	formData := url.Values{}
	formData.Set("mer_cust_id", svc.MerCustID)
	formData.Set("version", version)
	formData.Set("check_value", checkValue.CheckValue)
	respBt, err := svc.DoRequest(svc.Host+walletMange, formData)
	if err != nil {
		return
	}
	var resp CommonResponse
	err = json.Unmarshal(respBt, &resp)
	if err != nil {
		log.Log.Errorf("汇付钱包管理 huifu 解析响应 fail, err:%v", err)
		return
	}
	err = svc.Verify(resp.CheckValue, &queryResult)
	if err != nil {
		log.Log.Errorf("汇付钱包管理 huifu 解密 fail, err:%v", err)
		return
	}
	return queryResult, nil
}

// OpenWalletNotify 钱包开通回调
func (svc *HuifuPay) OpenWalletNotify(params []byte) {
	var resp CommonResponse
	err := json.Unmarshal(params, &resp)
	if err != nil {
		return
	}
	var payResult OpenWalletNotify
	err = svc.Verify(resp.CheckValue, &payResult)
	if err != nil {
		return
	}
}
