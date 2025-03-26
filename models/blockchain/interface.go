package blockchain

func Init(host, appId, appKey string) IBlockChain {
	BlockChain = NewBlockChain(host, appId, appKey)
	return BlockChain
}

type IBlockChain interface {
	/*
				区块链 获取发行平台tokenId
				@param id 营业执照
			    @param name 公司名称
		        @param mobile 手机号
		        @param timestamp 请求时间戳
	*/
	//GetDevelopTokenId(id, name, mobile string, timestamp int64) (*ResponseDevelopToken, error) //ok
	
	/*
			    区块链 获取用户tokenId
		        @param card_id 身份证号
		        @param name 姓名
		        @param mobile 手机号
	            @param uType 用户类型，0普通用户 1平台
		        @param timestamp 请求时间戳
	*/
	GetUserTokenId(cardId, name, mobile, uType string, timestamp int64) (*ResponseUserToken, error) //ok
	
	/*
			    区块链 藏品铸造
				@param minter_token_id 铸造者tokenId
				@param nft_token 商品，json后的base64值
		        @param secret    用户secret
		        @param product_no 藏品标识 例：SHM20001
		        @param timestamp 请求时间戳
	*/
	Casting(minterTokenId, nftToken, secret, productNo string, timestamp int64) (*ResponseCasting, error)
	
	
	/*
	   区块链 藏品交易
	   @param from_token_id 转赠人token id
	   @param to_token_id 受赠人token id
	   @param nft_token_id 藏品token id
	   @param from_secret 用户secret
	   @param timestamp 请求时间戳
	*/
	Transfer(fromTokenId, toTokenId, nftTokenId, fromSecret string, timestamp int64) (*ResponseTransfer, error)
	
	/*
	   区块链 藏品铸造结果
	   @param product_no 藏品itemId
	   @param timestamp 请求时间戳
	*/
	GetCastingResult(productNo string, timestamp int64) (*ResponseCastingResult, error)
}


