package blockchain

import (
	"fmt"
)

type blockchain struct {
	Host    string
	AppId   string
	AppKey  string
}

var BlockChain IBlockChain

type (
	BaseResponse struct {
		Msg       string `json:"msg"`                // 错误信息 success表成功
		Code      int    `json:"code"`               // 200 表示处理成功，非 200 表示失败
		Timestamp string `json:"timestamp"`          // 响应时间
	}
	
	ResponseDevelopToken struct {
		BaseResponse
		Data struct {
			TokenId  string    `json:"token_id"`
			Secret   string    `json:"secret"`
		} `json:"data"`
	}
	
	ResponseUserToken struct {
		BaseResponse
		Data struct {
			TokenId  string    `json:"address"`
			Secret   string    `json:"password"`
		} `json:"data"`
	}
	
	ResponseCasting struct {
		BaseResponse
		Data struct {
			TokenId  string    `json:"nft_token_hash"`
		} `json:"data"`
	}
	
	ResponseTransfer struct {
		Data struct {
			TxHash string    `json:"transaction_hash"`
		} `json:"data"`
		BaseResponse
	}
	
	ResponseCastingResult struct {
		BaseResponse
		Data struct {
			Number  int `json:"number"`
		} `json:"data"`
	}
)


const (
	BLOCK_CHAIN_HOST   = "http://chain-gateway-qa.bluetrans.cn:8081"
	GET_USER_TOKEN_URL = "/nft/user_token_id"
	GET_DEV_TOKEN_URL  = "/nft/platform"
	CASTING_URL        = "/nft/mint"
	TRANSFER_URL       = "/nft/transfer"
	// 铸造结果
	CASTING_RES_URL    = "/nft/balance"

)

func NewBlockChain(host, appId, appKey string) *blockchain {
	return &blockchain{
		Host: host,
		AppId: appId,
		AppKey: appKey,
	}
}

func (bc *blockchain) GetDevelopTokenId(id, name, mobile string, timestamp int64) (*ResponseDevelopToken, error) {
	param := map[string]interface{}{
		"id": id,
		"name": name,
		"mobile": mobile,
		"app_id": bc.AppId,
		"sign":  BuildSign(GET_DEV_TOKEN_URL, bc.AppId, bc.AppKey, timestamp),
		"timestamp": timestamp,
	}
	
	fmt.Printf("request:%+v", param)
	
	resp, err := HttpPostBody(GenRequestUrl(bc.Host, GET_DEV_TOKEN_URL), param)
	if err != nil {
		return nil, err
	}
	
	result := &ResponseDevelopToken{}
	if err := JsonFast.Unmarshal(resp, result); err != nil {
		return nil, err
	}
	
	return result, nil
}

func (bc *blockchain) GetUserTokenId(cardId, name, mobile, uType string, timestamp int64) (*ResponseUserToken, error) {
	param := map[string]interface{}{
		"card_id": cardId,
		"name": name,
		"mobile": mobile,
		"app_id": bc.AppId,
		"sign":  BuildSign(GET_USER_TOKEN_URL, bc.AppId, bc.AppKey, timestamp),
		"timestamp": timestamp,
		"type": uType,
	}
	
	resp, err := HttpPostBody(GenRequestUrl(bc.Host, GET_USER_TOKEN_URL), param)
	if err != nil {
		return nil, err
	}
	
	result := &ResponseUserToken{}
	if err := JsonFast.Unmarshal(resp, result); err != nil {
		return nil, err
	}
	
	return result, nil
}

func (bc *blockchain) Casting(minterTokenId, nftToken, secret, productNo string, timestamp int64) (*ResponseCasting, error) {
	param := map[string]interface{}{
		"minter_token_id": minterTokenId,
		"nft_token": nftToken,
		//"secret": secret,
		"timestamp": timestamp,
		"app_id": bc.AppId,
		"sign":  BuildSign(CASTING_URL, bc.AppId, bc.AppKey, timestamp),
		"product_no": productNo,
	}
	
	resp, err := HttpPostBody(GenRequestUrl(bc.Host, CASTING_URL), param)
	if err != nil {
		return nil, err
	}
	
	result := &ResponseCasting{}
	if err := JsonFast.Unmarshal(resp, result); err != nil {
		return nil, err
	}
	
	return result, nil
}

func (bc *blockchain) Transfer(fromTokenId, toTokenId, nftTokenId, fromSecret string, timestamp int64) (*ResponseTransfer, error) {
	param := map[string]interface{}{
		"from_token_id": fromTokenId,
		"to_token_id": toTokenId,
		"nft_token_hash": nftTokenId,
		"from_secret": fromSecret,
		"timestamp": timestamp,
		"app_id": bc.AppId,
		"sign":  BuildSign(TRANSFER_URL, bc.AppId, bc.AppKey, timestamp),
	}
	
	resp, err := HttpPostBody(GenRequestUrl(bc.Host, TRANSFER_URL), param)
	if err != nil {
		return nil, err
	}
	
	result := &ResponseTransfer{}
	if err := JsonFast.Unmarshal(resp, result); err != nil {
		return nil, err
	}
	
	return result, nil
}

// 获取铸造数量
func (bc *blockchain) GetCastingResult(productNo string, timestamp int64) (*ResponseCastingResult, error) {
	param := map[string]interface{}{
		"product_no": productNo,
		"timestamp": timestamp,
		"app_id": bc.AppId,
		"sign":  BuildSign(CASTING_RES_URL, bc.AppId, bc.AppKey, timestamp),
	}
	
	resp, err := HttpGet(GenRequestUrl(bc.Host, CASTING_RES_URL), param)
	if err != nil {
		return nil, err
	}
	
	result := &ResponseCastingResult{}
	if err := JsonFast.Unmarshal(resp, result); err != nil {
		return nil, err
	}
	
	return result, nil
}
