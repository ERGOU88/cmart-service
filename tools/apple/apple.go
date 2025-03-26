package apple

import (
	"context"
	"errors"
	"github.com/go-pay/gopay/apple"
)

const (
	APPLE_APP_ID     = "1632162734"
	// DD
	//APPLE_APP_SECRET = "0624d82d54cf46059fd25c29109a85a7"
	// ANIMETA
	APPLE_APP_SECRET = "25256e6e251e48f483e850b6ecc5fbc4"
	URL_SAN_BOX      = "https://sandbox.itunes.apple.com/verifyReceipt"
	// is the URL when your app is live in the App Store
	URL_PROD         = "https://buy.itunes.apple.com/verifyReceipt"
)

type Apple struct {
	Ctx    context.Context
	Url    string
}

func NewApple(prod string) *Apple {
	url := URL_SAN_BOX
	if prod == "prod" {
		// todo 使用正式地址
		url = URL_PROD
	}
	
	return &Apple{
		Url: url,
		Ctx: context.Background(),
	}
}

// iap校验接口
func (c *Apple) VerifyReceipt(receipt string) (*apple.VerifyResponse, error) {
	resp, err := apple.VerifyReceipt(c.Ctx, c.Url, APPLE_APP_SECRET, receipt)
	if err != nil {
		return nil, err
	}
	
	if resp == nil {
		return nil, errors.New("resp is nil")
	}
	
	//if resp.Status != 0 {
	//	return resp, errors.New(fmt.Sprintf("verify fail, status:%d", resp.Status))
	//}
	
	return resp, nil
}
