package mbank

import (
	"cmart-service/server/dao"
	"testing"
)

func init() {
	dao.AppEngine = dao.InitXorm("root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4", "./log/db/db_nft_%s.log", "dev",
		[]string{"root:bluetrans888@tcp(10.1.3.12:3306)/nft?charset=utf8mb4"}, 128, 128)
	dao.InitRedis("10.1.3.12:6378", "")
}

func TestRealAuth(t *testing.T) {
	session := dao.AppEngine.NewSession()
	defer session.Close()
	m := NewBankModel(session)
	resp, err := m.ValidateBankCard("6221111111111111", "", "13188888888", "陈")
	t.Logf("resp:%+v, err:%s", resp, err)
}

