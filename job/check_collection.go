package job

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"time"
)

// 检测藏品 同步藏品销量
func CheckCollection() {
	//执行功能
	//ticker := time.NewTicker(time.Second)
	//now := time.Now()
	////计算下一个零点
	//next := now.Add(time.Hour * 24)
	//next = time.Date(next.Year(), next.Month(), next.Day(), 2, 0, 0, 0, next.Location()) //凌晨2点执行
	//ticker := time.NewTicker(next.Sub(now))
	//
	//defer ticker.Stop()

	now := time.Now()
	//计算下一个零点
	next := now.Add(time.Hour * 24)
	next = time.Date(next.Year(), next.Month(), next.Day(), 2, 0, 0, 0, next.Location()) //凌晨2点执行
	ticker := time.NewTicker(next.Sub(now))

	defer ticker.Stop()

	//ticker := time.NewTicker(time.Second * 5)
	//defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			checkCollectionSaleNum()
		}
	}
}

// 同步藏品销量 redis to mysql
func checkCollectionSaleNum() {
	session := dao.AppEngine.NewSession()
	defer session.Close()
	collectionModel := mcollection.NewCollectionModel(session)
	list, _ := collectionModel.GetAllCollectionList() //获取全部藏品

	if len(list) > 0 {
		for _, item := range list {
			//reserveAirSystemNum, _ := collectionModel.GetAirCollectionNum(item.BlindId)
			//dbAirSystemNum, _ := collectionModel.GetTransferCollectionListTotal("3", item.BlindId, "", "", "", "")
			////已售数 = 销售数 - 空投数
			////if item.SaleNum == 0 { //不存在就取redis
			//rdsSaleNum, err := collectionModel.GetCollectionSaleNumByRds(item.BlindId)
			//if err == nil && rdsSaleNum > 0 && reserveAirSystemNum != dbAirSystemNum {
			//	log.Log.Infof("collection_check_trace:totalSaleNum:%d,dbAirNum:%d,ReserveFreeSystemNum:%d", rdsSaleNum, dbAirSystemNum, reserveAirSystemNum)
			//	num := int(rdsSaleNum) - int(reserveAirSystemNum)
			//
			//	dbSaleNum := int(rdsSaleNum) - int(dbAirSystemNum)
			//
			//	if dbSaleNum > num {
			//		realNum := dbSaleNum - num
			//		if realNum > 0 && int(rdsSaleNum) > realNum {

			//			log.Log.Errorf("collection_check_trace: dbSaleNum:%d, num:%d, realNum:%d", dbSaleNum, num, realNum)
			//			if _, err := collectionModel.IncrCollectionSaleNumByRds(item.BlindId, int64(realNum*-1)); err != nil {
			//				log.Log.Errorf("collection_check_trace: incr collection sale num fail, err:%s", err)
			//			}
			//		}
			//	}
			//
			//}

			//status, err := collectionModel.GetSoldOutStatus(item.BlindId)
			saleNum, _ := collectionModel.GetSoldOutCollectionNum(item.ItemId)
			if saleNum <= 0 {
				continue
			}

			cols := "sale_num"
			mp := make(map[string]interface{})
			mp["sale_num"] = saleNum
			status, err := collectionModel.GetSoldOutStatus(item.ItemId)
			if status == 1 && err == nil {
				cols += ",display_status"
				mp["display_status"] = 5
			}

			if _, err := collectionModel.UpdateCollection(item.Id, cols, mp); err != nil {
				log.Log.Errorf("saleJob_trace: update collection fail, itemId:%s, err:%s", item.ItemId, err)
			}

			stock := &models.NftCollectionStock{
				ItemId:       item.ItemId,
				PurchasedNum: int(saleNum),
			}

			cols = "purchased_num"
			if _, err := collectionModel.UpdateCollectionStockInfo(cols, stock); err != nil {
				log.Log.Errorf("saleJob_trace: json string to map fail, err:%s", err)
			}
		}
	}
	return
}
