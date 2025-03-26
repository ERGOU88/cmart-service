package blockchain

import (
	"testing"
	"time"
)

func TestGenDevelop(t *testing.T) {
	bc := NewBlockChain("https://jinghua-chain-h5.dawa.fun", APP_ID, APP_KEY)
	// 22位

	//id := "202207271044000000001010"
	//name := "首都博物馆馆藏"
	//mobile := "16666666666"

	id := "202207271044000000001030"
	name := "京华数藏发行222"
	mobile := "17777777770"

	tm := time.Now().Unix()
	if _, err := bc.GetUserTokenId(id, name, mobile, "1", tm); err != nil {
		t.Logf("err:%v", err)
	}
}

func TestToken(t *testing.T) {
	//bc := NewBlockChain("http://chain-app-api-qa.jinghua.art", APP_ID, APP_KEY)
	//id := "41112319920916403X"
	//name := "潘艺杰"
	//mobile := "13372863526"
	//tm := time.Now().Unix()
	//if _, err := bc.GetUserTokenId(id, name, mobile, "0", tm); err != nil {
	//	t.Logf("err:%v", err)
	//}
}

func TestCasting(t *testing.T) {
	bc := NewBlockChain("http://chain-app-api-qa.jinghua.art", APP_ID, APP_KEY)
	param := &NftTokenParam{
		No:       "SHM10002#100/100",
		Name:     "青铜器",
		Creator:  "吴亦凡",
		Platform: "上海博物馆",
		Detail:   "介绍",
		Image:    "https://nft-1253904687.cos.ap-shanghai.myqcloud.com/images/1655112936238.jpeg",
		Source:   "https://cos.okart.vip/1657522521.glb",
		Type:     3,
		SaleTime: 1688888888,
		Extend:   "",
		Price:    10000,
	}
	nftToken := GenNftToken(param)
	_, err := bc.Casting(DEVELOP_USER_HASH, nftToken, DEVELOP_USER_SECRET, "SHM10002", time.Now().Unix())
	t.Logf("err:%s", err)
}

func TestTransfer(t *testing.T) {
	//bc := NewBlockChain("http://chain-app-api-qa.jinghua.art", APP_ID, APP_KEY)
	//toTokenId := "0xe42dc7084e75ac57b960f74c2e50ea61ad21fdbe"
	//nftTokenId := "0xcf44d2b05f67ac44cb2cf90b4f2030e6874b26371175d36791f3b26b9e5ce37d"
	//_, err := bc.Transfer(DEVELOP_USER_HASH, toTokenId, nftTokenId, DEVELOP_USER_SECRET, time.Now().Unix())
	//t.Logf("transfer err:%s", err)
}

func TestCastingRes(t *testing.T) {
	//bc := NewBlockChain()
	//res, err := bc.GetCastingResult("SHM20028", time.Now().Unix())
	//if err != nil {
	//	t.Logf("err:%s", err)
	//}
	//
	//t.Logf("res:%+v", res)
}
