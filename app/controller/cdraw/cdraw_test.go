package cdraw

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"testing"
	"time"
)

func init() {
	dao.AppEngine = dao.InitXorm("root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4", "./log/db/db_nft_%s.log", "dev",
		[]string{"root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4"}, 128, 128)
	dao.InitRedis("10.1.3.12:6378", "")
}

//func TestAes(t *testing.T) {
//	uri, err := util.AesEncrypt([]byte(fmt.Sprintf("%d_%s_%s_%s", 2222, "aaaaa", "SHM2000/01#01", "1")), []byte(consts.AES_SECRET))
//	if err != nil {
//		t.Errorf("err:%s", err)
//		return
//	}
//
//	t.Logf("uri:%s", uri)
//
//	encryInfo  := fmt.Sprintf("%x", string(uri))
//	t.Logf("encryInfo:%s", encryInfo)
//	uriBts, _ := hex.DecodeString(encryInfo)
//	params, err := util.AesDecrypt(uriBts, []byte(consts.AES_SECRET))
//	if err != nil {
//		t.Errorf("err:%s", err)
//		return
//	}
//
//	t.Logf("params:%s", string(params))
//
//	return
//}

func TestAddDrawUser(t *testing.T) {
	var list []*models.User
	if err := dao.AppEngine.Cols("user_id").Where("id>0 AND account_type=0").Asc("id").Limit(2000, 0).Find(&list); err != nil {
		t.Errorf("err:%s", err)
		return
	}

	itemId := "SHM20297"
	rds := dao.NewRedisDao()
	now := int(time.Now().Unix())
	for _, user := range list {
		info := &models.NftUserAppointmentRecord{
			UserId: user.UserId,
			ItemId: itemId,
			CreateAt: now,
			UpdateAt: now,
		}

		if _, err := dao.AppEngine.InsertOne(info); err != nil {
			t.Errorf("insert fail, err:%s", err)
			continue
		}

		num, err := rds.SADD(rdskey.MakeKey(rdskey.COLLECTION_APPOINTMENT_USER, itemId), user.UserId)
		if err != nil {
			t.Errorf("num:%d, err:%s", num, err)
		}
	}
}
