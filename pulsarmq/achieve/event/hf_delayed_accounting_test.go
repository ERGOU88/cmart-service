package event

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"testing"
)

func init() {
	dao.AppEngine = dao.InitXorm("nft:XKpRZfRiMGFtajHw@tcp(82.157.239.63:3306)/nft?charset=utf8mb4", "./log/db/db_nft_%s.log", "dev",
		[]string{"nft:XKpRZfRiMGFtajHw@tcp(82.157.239.63:3306)/nft?charset=utf8mb4"}, 128, 128)
	dao.InitRedis("82.157.239.63:6379", "adminpwd")
}
func TestHFDelayedAccountingConsumer(t *testing.T) {
	// 配置
	if err := config.Global.Load("/Users/jamie/GoObject/src/animeta/anm-service/app/config/app_local.yaml"); err != nil {
		t.Errorf("Load config error %v\n", err)
	}
	var msg = []byte("{\"user_id\":\"20000793\",\"eventType\":20003,\"ts\":1694020105,\"data\":\"eyJvcmRlcklkIjoiMjMwOTA3MDEwNDQwMTY2MTY2MTkiLCJ0cmFkZU5vIjoiIiwiYW1vdW50IjowLCJ1c2VySWQiOiIyMDAwMDc5MyIsIm93bmVySWQiOiIiLCJwYXlUaW1lIjoiMjAyMy0wOS0wN1QwMTowODoyNS4xNzkyNzIwNjQrMDg6MDAifQ==\",\"process_tm\":1694020104,\"msg_id\":16616924}")
	if err := HFDelayedAccountingConsumer(msg); err != nil {
		t.Errorf("HFDelayedAccountingConsumer() error = %v", err)
	}
}

func TestHFDelayedAccountingConsumer1(t *testing.T) {
	// 配置
	if err := config.Global.Load("/Users/jamie/GoObject/src/animeta/anm-service/app/config/app_local.yaml"); err != nil {
		t.Errorf("Load config error %v\n", err)
	}
	bt := []byte("{\"user_id\":\"20031487\",\"eventType\":20003,\"ts\":1694084797,\"data\":\"eyJvcmRlcklkIjoiMjMwOTA3MTkwMzQ1MzMzMzA3MiIsInRyYWRlTm8iOiIiLCJhbW91bnQiOjAsInVzZXJJZCI6IjIwMDMxNDg3Iiwib3duZXJJZCI6IiIsInBheVRpbWUiOiIyMDIzLTA5LTA3VDE5OjA2OjM3LjUyMzk5MTU2NSswODowMCJ9\",\"process_tm\":1694084797,\"msg_id\":3333311}")
	if err := HFDelayedAccountingConsumer(bt); err != nil {
		t.Errorf("HFDelayedAccountingConsumer() error = %v", err)
	}
}
