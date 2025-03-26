package cinformation

import (
	"cmart-service/server/app/config"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/minformation"
	"cmart-service/server/models/muser"
	"fmt"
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
func (svc *InfoModule) GetInformationList(page, size int) (int, []*minformation.BenefitInfo) {
	offset := (page - 1) * size
	list, err := svc.information.GetInformationList("status=0", offset, size)
	if err != nil {
		log.Log.Errorf("info_trace: get information list fail, err:%s", err)
		return errdef.INFORMATION_LIST_FAIL, nil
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
			JumpParam: fmt.Sprintf(config.Global.InformationDetailUrl, item.Id),
			JumpType: item.JumpType,
			CreateAt: item.CreateAt,
			IsTop: item.IsTop,
			Abstract: item.Abstract,
		}

	    svc.BuildRespInfo(info)
		resp[index] = info
	}

	return errdef.SUCCESS, resp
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

func (svc *InfoModule) GetInformationDetail(id string) (int, *models.BenefitInformation) {
	if id == "" {
		return errdef.INVALID_PARAMS, nil
	}

	info := svc.information.GetInfoDetailById(id)
	if info == nil {
		return errdef.INFORMATION_DETAIL_FAIL, nil
	}

	return errdef.SUCCESS, info
}
