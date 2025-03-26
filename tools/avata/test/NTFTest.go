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
		cfg = pflag.StringP("config", "c", "../conf/config.yaml", "..conf/config.yaml")
	)
	//geta("eqwer")
	if err := config.Init(*cfg); err != nil {
		panic(err)
	}

	logrus.Println(viper.GetString("nft.domain"))

	// 创建 NFT 类别
	nftClassCreate()
	//查询 NFT 类别
	//nftClassQuery()
	//查询 NFT 类别详情
	//nftClassDetailQuery()
	//转让 NFT 类别
	//nftClassTransfer()
	//发行 NFT
	//nftCreate()
	//转让 NFT
	//nftTransfer()
	//编辑 NFT
	//nftEdit()
	//销毁 NFT
	//nftDelete()
	//查询 NFT
	//nftQuery()
	//查询 NFT 详情
	//nftDetailQuery()
	//查询 NFT 操作记录
	//nftHistoryQuery()
}

// nftClassCreate 创建 NFT 类别
func nftClassCreate() {
	param := new(req.NFTClassCreateReq)
	param.Name = "二次元"
	param.Symbol = "animeta"
	param.Owner = "0x2320BAD6c0b1807290F4f0bCCA989AAf09fDeb42"
	param.OperationId = "-11"
	result, err := service.NFTClassesCreate(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// nftClassQuery 查询 NFT 类别
func nftClassQuery() {
	param := new(req.NFTClassQueryReq)
	//param.Owner = "iaa12raqplxcer2lqcp0j8s9s8mq6sfyhxzkhtqtqe"
	param.Owner = "0xB88B15d07Ca923eCA5cDfCaC9F24BFAAAdA0A7Ab"
	result, err := service.NFTClassesQuery(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// nftClassDetailQuery 查询 NFT 类别详情
func nftClassDetailQuery() {
	classId := "avata232b584c954d6ef5376c4dfade289891b1b2b987a1c1aa94a108b4a4113d11ee"
	result, err := service.NFTClassesDetailQuery(classId)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// nftClassTransfer 转让 NFT 类别
func nftClassTransfer() {
	param := new(req.NFTClassTransferReq)
	param.PathParam.ClassId = "avata232b584c954d6ef5376c4dfade289891b1b2b987a1c1aa94a108b4a4113d11ee"
	param.PathParam.Owner = "iaa12raqplxcer2lqcp0j8s9s8mq6sfyhxzkhtqtqe"
	param.RequestBody.Recipient = "iaa1mg0ullv2vmceqzy83dv2ts7y782tvcxvcpf90l"
	param.RequestBody.OperationId = "safd23gvddaV9ewedcx4238"
	result, err := service.NFTClassesTransfer(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// 发行 NFT
func nftCreate() {
	param := new(req.NFTCreateReq)
	param.PathParam.ClassId = "0x26A33A566B990160506a17f36DB2Df6740ACf967"
	param.RequestBody.Name = "小丑"
	param.RequestBody.Uri = "https://cos.jinghua.art/images/1680071122192.png"
	param.RequestBody.OperationId = "safd23gvddaV9ewedcx42472"
	result, err := service.NFTCreate(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// 转让 NFT
func nftTransfer() {
	param := new(req.NFTTransferReq)
	param.PathParam.ClassId = "0x26A33A566B990160506a17f36DB2Df6740ACf967"
	param.PathParam.Owner = "0xB88B15d07Ca923eCA5cDfCaC9F24BFAAAdA0A7Ab"
	param.PathParam.NftId = "1"
	param.RequestBody.Recipient = "0xaeCDDcB4A94CdEAAdb25FB103ef3dc225D812bc8"
	param.RequestBody.OperationId = "-1"
	result, err := service.NFTTransfer(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// 编辑 NFT
func nftEdit() {
	param := new(req.NFTEditReq)
	param.PathParam.ClassId = "avata232b584c954d6ef5376c4dfade289891b1b2b987a1c1aa94a108b4a4113d11ee"
	param.PathParam.Owner = "iaa16ykw9e8m3kr6uhejxwryt7q2glfq0ldutn8vsh"
	param.PathParam.NftId = "avata150019a88d8f5089da056da58ebcca410a0101c47d71cff8597d906867de9c68"
	param.RequestBody.Name = "ntf.name.edit.01"
	param.RequestBody.OperationId = "safd23gvddaV9ewedcx4245"
	result, err := service.NFTEdit(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// 销毁 NFT
func nftDelete() {
	param := new(req.NFTDeleteReq)
	param.PathParam.ClassId = "avata232b584c954d6ef5376c4dfade289891b1b2b987a1c1aa94a108b4a4113d11ee"
	param.PathParam.Owner = "iaa16ykw9e8m3kr6uhejxwryt7q2glfq0ldutn8vsh"
	param.PathParam.NftId = "avata150019a88d8f5089da056da58ebcca410a0101c47d71cff8597d906867de9c68"
	param.RequestBody.OperationId = "safd23gvddaV9ewedcx4246"
	result, err := service.NFTDelete(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

// nftQuery 查询 NFT
func nftQuery() {
	param := new(req.NFTQueryReq)
	param.Id = "avata150019a88d8f5089da056da58ebcca410a0101c47d71cff8597d906867de9c68"
	result, err := service.NFTQuery(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

func nftDetailQuery() {
	classId := "avata232b584c954d6ef5376c4dfade289891b1b2b987a1c1aa94a108b4a4113d11ee"
	nftId := "avatad31537652834dfcca0cba9d8660c72669873b871b58e0d98dc2834fbf6d6ab50"
	result, err := service.NFTDetailQuery(classId, nftId)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}

func nftHistoryQuery() {
	param := new(req.NFTHistoryQueryReq)
	param.PathParam.ClassId = "avata232b584c954d6ef5376c4dfade289891b1b2b987a1c1aa94a108b4a4113d11ee"
	param.PathParam.NftId = "avata150019a88d8f5089da056da58ebcca410a0101c47d71cff8597d906867de9c68"
	param.RequestBody.SortBy = "DATE_ASC"
	result, err := service.NFTHistoryQuery(param)
	if err.Err != nil {
		logrus.Error(err.Err)
	}
	byteResultStr, _ := json.Marshal(result)
	logrus.Println(string(byteResultStr))
	byteErrStr, _ := json.Marshal(err)
	logrus.Error(string(byteErrStr))
}
