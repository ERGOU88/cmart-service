package cannouncement

import (
	"cmart-service/server/app/config"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/models"
	"cmart-service/server/models/mannouncement"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
)

type Announcement struct {
	Engine *xorm.Session
	Redis  *dao.RedisDao
}

func New(c *gin.Context) Announcement {
	socket := dao.AppEngine.NewSession()
	return Announcement{
		Engine: socket,
	}
}

func (svc Announcement) AnnouncementList(req *mannouncement.AnnouncementListRequest) (int, *mannouncement.AnnouncementListResponse) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 20
	}
	resultList := make([]mannouncement.AnnouncementList, 0)
	db := svc.Engine
	announcementList := make([]models.NftAnnouncement, 0)
	if req.SearchContent != "" {
		db = db.Where("title like ?", "%"+req.SearchContent+"%")
	}
	if req.Typ != "" {
		db = db.Where("typ=?", req.Typ)
	} else if req.Typ == "4" {
		db = db.In("typ", []int{3, 4, 5})
	} else {
		db = db.In("typ", []int{1, 2, 4, 5})
	}
	db = db.Where("is_pub=1")
	db = db.Desc("is_top", "id").Limit(req.Size, (req.Page-1)*req.Size)
	err := db.Find(&announcementList)
	if err != nil {
		log.Log.Errorf("db.Find fail err:%v", err)
		return errdef.ERROR, nil
	}
	itemIds := make([]string, 0)
	for i, _ := range announcementList {
		o := announcementList[i]
		itemIds = append(itemIds, o.ItemId)
	}
	collectionMap := make(map[string]models.NftCollection)
	if len(itemIds) > 0 {
		collections := make([]models.NftCollection, 0)
		err = svc.Engine.In("item_id", itemIds).Find(&collections)
		if err != nil {
			log.Log.Errorf("db.Find fail err:%v", err)
			return errdef.ERROR, nil
		}
		for i, _ := range collections {
			o := collections[i]
			collectionMap[o.ItemId] = o
		}
	}
	for i, _ := range announcementList {
		o := announcementList[i]
		if o.Cover == "" {
			o.Cover = collectionMap[o.ItemId].CollectionImage
		}
		resultList = append(resultList, mannouncement.AnnouncementList{
			Id:             o.Id,
			IsTop:          o.IsTop,
			Title:          o.Title,
			CreateTime:     o.CreateAt,
			Creator:        "Animeta",
			CollectionName: collectionMap[o.ItemId].CollectionName,
			Icon:           o.Cover,
			DetailUrl:      fmt.Sprintf(config.Global.InformationDetailUrl, o.Id) + "&type=2",
		})
	}

	return errdef.SUCCESS, &mannouncement.AnnouncementListResponse{
		List: resultList,
	}
}

// AnnouncementDetail 公告详情
func (svc Announcement) AnnouncementDetail(announcementID int) (*mannouncement.AnnouncementDetail, int) {
	var announcement models.NftAnnouncement
	has, err := svc.Engine.Where("id = ?", announcementID).Get(&announcement)
	if !has || err != nil {
		log.Log.Errorf("db.Find announcement detail fail err:%v", err)
		return nil, errdef.ERROR
	}
	result := mannouncement.AnnouncementDetail{
		Typ:      announcement.Typ,
		ItemId:   announcement.ItemId,
		IsTop:    announcement.IsTop,
		IsPub:    announcement.IsPub,
		Cover:    announcement.Cover,
		Title:    announcement.Title,
		Content:  announcement.Content,
		CreateAt: announcement.CreateAt,
		UpdateAt: announcement.UpdateAt,
	}
	return &result, errdef.SUCCESS
}
