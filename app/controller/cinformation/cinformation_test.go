package cinformation

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"cmart-service/server/dao"
	"testing"
	. "github.com/smartystreets/goconvey/convey"
)

func init() {
	dao.AppEngine = dao.InitXorm("root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4", "./log/db/db_nft_%s.log", "dev",
		[]string{"root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4"}, 128, 128)
	dao.InitRedis("10.1.3.12:6378", "")
}

func TestNewGetReceiveAtNotify(t *testing.T) {
	Convey("获取福利资讯列表", t, func() {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		svc := New(c)
		code, _ := svc.GetInformationList( 1, 10)
		So(code, ShouldEqual, 200)
	})
}
