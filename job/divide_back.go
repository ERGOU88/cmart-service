package job

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/tools/yop"
	"cmart-service/server/util"
)

func DivideBack() {
	rds := dao.NewRedisDao()
	ok, err := rds.SETNX(rdskey.JOB_DIVIDE_BACK_LOCK)
	if !ok || err != nil {
		return
	}

	//divideBack()
}

func divideBack() {
	cli := yop.NewYopClient(config.Global.YopPay.Mid, config.Global.YopPay.AppId, config.Global.YopPay.PrivateKey)
	res, err := cli.DivideBack(util.NewOrderId(), "2308200115003625148", "2308200111583625016", "1013202308200000007456894731", "1425.00", "1010202308200000007456903688")

	if nil != err {
		log.Log.Errorf("divideBack_trace: get yop pay Request fail, err:%v]", err)
	}

	if res != nil {
		if res.Result.Code != "OPR00000" {
			log.Log.Errorf("divideBack_trace: get yop pay params fail,  err:%s", res.Result.Message)
		}

		log.Log.Infof("divideBack_trace: res:%+v", res)

		if res.Result.Status == "SUCCESS" {
			log.Log.Infof("divideBack_trace: success")
			return
		}
	}
}
