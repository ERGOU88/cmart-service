package cinformation

import (
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/minformation"
	"cmart-service/server/models/muser"
	"fmt"
	"cmart-service/server/util"
	"time"
)

type InfoModule struct {
	context     *gin.Context
	Engine      *xorm.Session
	user        *muser.UserModel
	collection  *mcollection.CollectionModel
	information *minformation.InfoModel
}

func New(c *gin.Context) InfoModule {
	socket := dao.AppEngine.NewSession()
	return InfoModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		information: minformation.NewInfoModel(socket),
		Engine:     socket,
	}
}

// 获取福利资讯列表
func (svc *InfoModule) GetInformationList(page, size int) (int, []*minformation.BenefitInfo, int64) {
	offset := (page - 1) * size
	list, err := svc.information.GetInformationList("", offset, size)
	if err != nil {
		log.Log.Errorf("info_trace: get information list fail, err:%s", err)
		return errdef.INFORMATION_LIST_FAIL, nil, 0
	}

	resp := make([]*minformation.BenefitInfo, len(list))
	for index, item := range list {
		info := &minformation.BenefitInfo{
			Id: item.Id,
			Cover: item.Cover,
			ItemId: item.ItemId,
			Title:  item.Title,
			Content:item.Content,
			InfoType: item.InfoType,
			JumpParam: item.JumpParam,
			JumpType: item.JumpType,
			CreateAt: item.CreateAt,
			IsTop: item.IsTop,
			Sortorder: item.Sortorder,
			Status: item.Status,
			Extra: item.Extra,
			Abstract: item.Abstract,
		}

		svc.BuildRespInfo(info)
		resp[index] = info
	}

	return errdef.SUCCESS, resp, svc.GetInformationTotal("")
}

func (svc *InfoModule) GetInformationTotal(condition string) int64 {
	total, err := svc.information.GetInformationTotal(condition)
	if err != nil {
		log.Log.Errorf("info_trace: get info total fail, err:%s", err)
	}

	return total
}

func (svc *InfoModule) BuildRespInfo(info *minformation.BenefitInfo) {
	switch info.InfoType {
	case consts.BENEFIT_INFO_TYPE_AIRDROP:
		collection, err := svc.collection.GetCollectionByItemId(info.ItemId)
		if err != nil || collection == nil {
			log.Log.Errorf("info_trace: get collection by itemId fail, itemId:%s, err:%s", info.ItemId, err)
			return
		}

		cInfo := &minformation.CollectionSimpleInfo{
			CollectionImage: collection.CollectionImage,
			CollectionName: collection.CollectionName,
			DynamicImg: collection.DynamicImg,
			SellingPoint: collection.SellingPoint,
			CollectionType: collection.CollectionType,
		}

		stockInfo, err := svc.collection.GetCollectionStockInfo(collection.ItemId)
		if err != nil {
			log.Log.Errorf("info_trace: get stock info fail, itemId:%d, err:%s", collection.ItemId, err)
		}

		if stockInfo != nil {
			cInfo.Stock = stockInfo.Stock
		}

		tag, err := svc.collection.GetTagInfo(fmt.Sprint(collection.TagId))
		if err != nil {
			log.Log.Errorf("info_trace: get tag info fail, tagId:%d, err:%s", collection.TagId, err)
		}

		if tag != nil {
			cInfo.Tag = tag.TagName
		}

		info.Detail = cInfo
	}

	return
}

func (svc *InfoModule) VerifyInfoParam(info *models.BenefitInformation) int {
	switch info.InfoType {
	case consts.COLLECTION_TYPE_AIRDROP:
		collection, err := svc.collection.GetCollectionByItemId(info.ItemId)
		if err != nil {
			log.Log.Errorf("info_trace: get collection by itemId fail, itemId:%s, err:%s", info.ItemId, err)
			return errdef.COLLECTION_INFO_FAIL
		}

		if collection == nil {
			log.Log.Errorf("info_trace: collection not found, itemId:%s", info.ItemId)
			return errdef.COLLECTION_NOT_EXISTS
		}
	}

	return errdef.SUCCESS
}

// 添加福利资讯
func (svc *InfoModule) AddInformation(info *models.BenefitInformation) int {
	if code := svc.VerifyInfoParam(info); code != errdef.SUCCESS {
		return code
	}

	now := int(time.Now().Unix())
	info.CreateAt = now
	info.UpdateAt = now
	if _, err := svc.information.AddInformation(info); err != nil {
		log.Log.Errorf("info_trace: add information fail, info:%+v, err:%s", info, err)
		return errdef.INFORMATION_ADD_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("新增空投福利资讯 ID【%d】", info.Id))
	return errdef.SUCCESS
}

func (svc *InfoModule) UpdateInformation(info *models.BenefitInformation) int {
	if code := svc.VerifyInfoParam(info); code != errdef.SUCCESS {
		return code
	}

	now := int(time.Now().Unix())
	info.CreateAt = now
	info.UpdateAt = now
	mp := util.StructToMap(*info, 0)
	if _, err := svc.information.UpdateInformation(fmt.Sprint(info.Id), mp); err != nil {
		log.Log.Errorf("info_trace: update information fail, info:%+v, err:%s", info, err)
		return errdef.INFORMATION_UPDATE_FAIL
	}

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("编辑空投福利资讯 ID【%d】", info.Id))

	return errdef.SUCCESS
}
