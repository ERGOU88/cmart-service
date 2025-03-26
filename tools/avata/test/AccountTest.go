package main

import (
	"cmart-service/server/tools/avata/config"
	"cmart-service/server/tools/avata/models/req"
	"cmart-service/server/tools/avata/service"
	"encoding/json"
	"github.com/sirupsen/logrus"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func main() {
	var (
		cfg = pflag.StringP("config", "c", "../conf/config.yaml", "../conf/config.yaml")
	)
	//geta("eqwer")
	if err := config.Init(*cfg); err != nil {
		panic(err)
	}
	logrus.Println(viper.GetString("nft.domain"), viper.GetString("nft.apiKey"))
	// 创建链账户
	accountCreate()
	// 批量创建链账户
	//accountsCreate()
	// 查询链账户
	//accountQuery()
	// 查询链账户操作记录
	//accountHistoryQuery()

}

// 创建链账户
func accountCreate() {
	param := new(req.AccountCreateReq)
	param.Name = "Animeta_test"
	param.OperationId = "-10"
	result, err := service.AccountCreate(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// 批量创建链账户
func accountsCreate() {
	param := new(req.AccountsCreateReq)
	param.OperationId = "safd23gvddaV9ewedcx4223"
	param.Count = 2
	result, err := service.AccountsCreate(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// 查询链账户
func accountQuery() {
	param := new(req.AccountQuery)
	param.OperationId = ""
	result, err := service.AccountQuery(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// 查询链账户操作记录
func accountHistoryQuery() {
	param := new(req.AccountHistoryQueryReq)
	param.Account = "iaa1d64yzft6saw9a83gjywklalkzh44gyxfdpc6l2"
	result, err := service.AccountHistoryQuery(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}
