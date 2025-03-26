package avata

import (
	"cmart-service/server/global/app/log"
	"cmart-service/server/tools/avata/models/dto"
	"cmart-service/server/tools/avata/models/req"
	"cmart-service/server/tools/avata/service"
	"errors"
)

type AvataModel struct {

}

func NewAvataModel() *AvataModel {
	return &AvataModel{}
}

// 创建链账户
func (m *AvataModel) CreateAccount(name, opId string) (*dto.AccountCreateDTO, error) {
	param := new(req.AccountCreateReq)
	param.Name = name
	param.OperationId = opId
	result, err := service.AccountCreate(param)
	if err.Err != nil {
		return nil, err.Err
	}
	
	if result.StatusCode != 200 {
		return nil, errors.New("request create account fail")
	}
	
	return &result, nil
}

// 创建NFT类别
func (m *AvataModel) CreateClass(name, hashAddr, symbol, opId string) (*dto.NFTClassCreateDTO, error) {
	param := new(req.NFTClassCreateReq)
	param.Name = name
	param.Symbol = symbol
	param.Owner = hashAddr
	param.OperationId = opId
	result, err := service.NFTClassesCreate(param)
	if err.Err != nil {
		return nil, err.Err
	}
	
	if result.StatusCode != 200 {
		return nil, errors.New("request create class fail")
	}
	
	return &result, nil
}

// 上链交易结果查询
func (m *AvataModel) TransferQuery(taskId string) (*dto.TransferQueryDTO, error) {
	result, err := service.TransferQuery(taskId)
	if err.Err != nil {
		return nil, err.Err
	}
	
	return &result, nil
}

// 历史操作查询
func (m *AvataModel) NftHistoryQuery(classId, nftId, sortBy, offset, limit, txHash string) (*dto.NFTHistoryQueryDTO, error) {
	param := new(req.NFTHistoryQueryReq)
	param.PathParam.ClassId = classId
	param.PathParam.NftId = nftId
	param.RequestBody.SortBy = sortBy
	param.RequestBody.Offset = offset
	param.RequestBody.Limit = limit
	param.RequestBody.TxHash = txHash
	result, err := service.NFTHistoryQuery(param)
	if err.Err != nil {
		return nil, err.Err
	}
	
	return &result, nil
}

// 查询用户名下nft
func (m *AvataModel) NftQuery(owner, offset, limit string) (*dto.NFTQueryDTO, error) {
	param := new(req.NFTQueryReq)
	param.PageKey = offset
	param.Limit = limit
	param.Owner = owner
	param.SortBy = "DATE_DESC"
	param.CountTotal = "1"
	result, err := service.NFTQuery(param)
	if err.Err != nil {
		log.Log.Errorf("nft_trace: query fail, err:%+v", err)
		return nil, err.Err
	}
	
	return &result, nil
}

// 发行 NFT
func (m *AvataModel) NftCreate(classId, name, uri, opId string) (*dto.NFTCreateDTO, error) {
	param := new(req.NFTCreateReq)
	param.PathParam.ClassId = classId
	param.RequestBody.Name = name
	param.RequestBody.Uri = uri
	param.RequestBody.OperationId = opId
	result, err := service.NFTCreate(param)
	if err.Err != nil {
		return nil, err.Err
	}
	
	return &result, nil
}

// 转让 NFT
func (m *AvataModel) NftTransfer(classId, hashAddr, recipient, nftId, opId string) (*dto.NFTTransferDTO, error) {
	param := new(req.NFTTransferReq)
	param.PathParam.ClassId = classId
	param.PathParam.Owner = hashAddr
	param.PathParam.NftId = nftId
	param.RequestBody.Recipient = recipient
	param.RequestBody.OperationId = opId
	result, err := service.NFTTransfer(param)
	if err.Err != nil {
		return nil, err.Err
	}
	
	return &result, nil
}

// 销毁nft
func (m *AvataModel) NftDelete(classId, owner, nftId, opId string) (*dto.NFTDeleteDTO, error)  {
	param := new(req.NFTDeleteReq)
	param.PathParam.ClassId = classId
	param.PathParam.Owner = owner
	param.PathParam.NftId = nftId
	param.RequestBody.OperationId = opId
	result, err := service.NFTDelete(param)
	if err.Err != nil {
		return nil, err.Err
	}
	
	return &result, nil
}
