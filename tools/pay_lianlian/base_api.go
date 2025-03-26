package pay_lianlian

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"cmart-service/server/tools/pay_lianlian/xhttp"
)

// 收款-统一下单
//	文档地址：https://open.lianlianpay.com/apis/unified-payment.html
func (w *Client) UnifiedOrder(ctx context.Context, bm BodyMap) (orderRsp *UnifiedOrderResponse, err error) {
	err = bm.CheckEmptyError("no_order", "name_goods", "money_order", "notify_url", "user_id")
	if err != nil {
		return nil, err
	}
	var bs []byte
	if w.IsProd {
		bs, err = w.doProdPost(ctx, bm, tradeCreate, nil)
	} else {
		bm.Set("money_order", 0.01)
		bs, err = w.doProdPost(ctx, bm, tradeCreate, nil)
	}
	
	if err != nil {
		return nil, err
	}
	orderRsp = new(UnifiedOrderResponse)
	if err = json.Unmarshal(bs, orderRsp); err != nil {
		return nil, fmt.Errorf("[%w]: %v, bytes: %s", xhttp.UnmarshalErr, err, string(bs))
	}
	if orderRsp.RetCode != RET_CODE_SUCCESS {
		return nil, errors.New(orderRsp.RetMsg)
	}
	return orderRsp, nil
}

// 文档地址 https://open.lianlianpay.com/docs/accp/accpstandard/accp-tradecreate.html
func (w *Client) TradeCreate(ctx context.Context, bm BodyMap) (orderRsp *TradeCreateResponse, err error) {
	err = bm.CheckEmptyError("timestamp", "oid_partner", "txn_type", "notify_url", "user_id")
	if err != nil {
		return nil, err
	}
	
	var bs []byte
	if w.IsProd {
		bs, err = w.doProdPost(ctx, bm, tradeCreate, nil)
	} else {
		//bm.Set("money_order", 0.01)
		bs, err = w.doProdPost(ctx, bm, tradeCreate, nil)
	}
	
	if err != nil {
		return nil, err
	}
	
	orderRsp = new(TradeCreateResponse)
	if err = json.Unmarshal(bs, orderRsp); err != nil {
		return nil, fmt.Errorf("[%w]: %v, bytes: %s", xhttp.UnmarshalErr, err, string(bs))
	}
	
	if orderRsp.RetCode != RET_CODE_SUCCESS {
		return nil, errors.New(orderRsp.RetMsg)
	}
	
	return orderRsp, nil
}

// 文档地址 https://open.lianlianpay.com/docs/accp/accpstandard/get-random.html
func (w *Client) GetPasswordRandom(ctx context.Context, bm BodyMap) (orderRsp *GetRandomResponse, err error) {
	err = bm.CheckEmptyError("timestamp", "oid_partner", "user_id", "flag_chnl", "pkg_name", "app_name")
	if err != nil {
		return nil, err
	}
	var bs []byte
	if w.IsProd {
		bs, err = w.doProdPost(ctx, bm, getRandom, nil)
	} else {
		bs, err = w.doProdPost(ctx, bm, getRandom, nil)
	}
	
	if err != nil {
		return nil, err
	}
	
	orderRsp = new(GetRandomResponse)
	if err = json.Unmarshal(bs, orderRsp); err != nil {
		return nil, fmt.Errorf("[%w]: %v, bytes: %s", xhttp.UnmarshalErr, err, string(bs))
	}
	
	if orderRsp.RetCode != RET_CODE_SUCCESS {
		return nil, errors.New(orderRsp.RetMsg)
	}
	
	return orderRsp, nil
}

// 银行卡快捷支付文档 https://open.lianlianpay.com/docs/accp/accpstandard/payment-bankcard.html
func (w *Client) PaymentBankCard(ctx context.Context, bm BodyMap) (orderRsp *PaymentBankCardResponse, err error) {
	err = bm.CheckEmptyError("timestamp", "oid_partner", "user_id")
	if err != nil {
		return nil, err
	}
	var bs []byte
	if w.IsProd {
		bs, err = w.doProdPost(ctx, bm, payBankCard, nil)
	} else {
		bs, err = w.doProdPost(ctx, bm, payBankCard, nil)
	}
	
	if err != nil {
		return nil, err
	}
	
	orderRsp = new(PaymentBankCardResponse)
	if err = json.Unmarshal(bs, orderRsp); err != nil {
		return nil, fmt.Errorf("[%w]: %v, bytes: %s", xhttp.UnmarshalErr, err, string(bs))
	}
	
	if orderRsp.RetCode != RET_CODE_SUCCESS {
		return nil, errors.New(orderRsp.RetMsg)
	}
	
	return orderRsp, nil
}

// 交易二次短信验证 https://open.lianlianpay.com/docs/accp/accpstandard/validation-sms.html
func (w *Client) ValidationSms(ctx context.Context, bm BodyMap) (orderRsp *ValidationSmsResponse, err error) {
	err = bm.CheckEmptyError("timestamp", "oid_partner")
	if err != nil {
		return nil, err
	}
	
	var bs []byte
	if w.IsProd {
		bs, err = w.doProdPost(ctx, bm, validationSms, nil)
	} else {
		bs, err = w.doProdPost(ctx, bm, validationSms, nil)
	}
	
	if err != nil {
		return nil, err
	}
	
	orderRsp = new(ValidationSmsResponse)
	if err = json.Unmarshal(bs, orderRsp); err != nil {
		return nil, fmt.Errorf("[%w]: %v, bytes: %s", xhttp.UnmarshalErr, err, string(bs))
	}
	
	if orderRsp.RetCode != RET_CODE_SUCCESS {
		return nil, errors.New(orderRsp.RetMsg)
	}
	
	return orderRsp, nil
}
