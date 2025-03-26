package collection

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"cmart-service/server/dao"
	"cmart-service/server/models/mcollection"
	"testing"
)

func init() {
	dao.AppEngine = dao.InitXorm("root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4", "./log/db/db_nft_%s.log", "dev",
		[]string{"root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4"}, 128, 128)
	dao.InitRedis("10.1.3.12:6378", "")
}

func TestAddCollection(t *testing.T) {
	params := &mcollection.NftCollectionParams{
		BuyType:          1,
		CollectionDetail: "1",
		CollectionImage:  "1",
		CollectionName:   "1",
		CurPrice:         100,
		Display3d:        "https://cos.onsea.art/3d/1659600407778.gltf",
		IapProductId:     "2222",
		Introduction:     "222",
		SaleTime:         "2022-08-01 00:00:00",
		SellingPoint:     "222",
		Stock:            1,
		SeriesId:         26,
		TagId:            10,
		TotalStock:       3,
	}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := New(c)
	defer svc.Engine.Close()
	t.Log(svc.AddCollection(params))
}
