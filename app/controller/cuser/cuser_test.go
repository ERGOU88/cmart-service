package cuser

import (
	"cmart-service/server/dao"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/muser"
	//"github.com/gin-gonic/gin"
	//"net/http/httptest"
	"testing"
)

func init() {
	dao.AppEngine = dao.InitXorm("root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4", "./log/db/db_nft_%s.log", "dev",
		[]string{"root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4"}, 128, 128)
	dao.InitRedis("10.1.3.12:6378", "")
	blockchain.Init("http://chain-gateway-qa.bluetrans.cn:8081", blockchain.APP_ID, blockchain.APP_KEY)
}

//func TestRegisterUser(t *testing.T) {
//
//
//	c, _ := gin.CreateTestContext(httptest.NewRecorder())
//	svc := New(c)
//
//	for i := 0; i < 2000; i++ {
//		mobileNum := fmt.Sprintf("18888%d", util.GenerateRandnum(100000, 999999))
//		t.Log(svc.RegisterOfficialAccount(mobileNum, "", "", 1))
//	}
//}

func TestRealAuth(t *testing.T) {
	//c, _ := gin.CreateTestContext(httptest.NewRecorder())
	//svc := New(c)
	
	session := dao.AppEngine.NewSession()
	defer session.Close()
	uModel := muser.NewUserModel(session)
	
	resp, err := uModel.UserRealAuth("362524199306200017", "陈涛")
	t.Logf("resp:%+v, err:%s", resp, err)
}
