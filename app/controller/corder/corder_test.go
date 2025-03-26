package corder

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"cmart-service/server/dao"
	"cmart-service/server/models/morder"
	"testing"
)
func init() {
	dao.AppEngine = dao.InitXorm("root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4", "./log/db/db_nft_%s.log", "dev",
	[]string{"root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4"}, 128, 128)
	dao.InitRedis("10.1.3.12:6378", "")
}

func BenchmarkPlaceOrder(b *testing.B) {
	for i := 0; i < b.N; i++{
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		svc := New(c)
		params := &morder.PlaceOrderReq{
			UserId: "333333",
			ItemId: "SHM20006",
		}
		if code, _ := svc.PlaceOrder(params); code != 200 {
			b.Logf("code:%d", code)
		}
	}
}
