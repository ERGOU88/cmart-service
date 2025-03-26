package announcement

import (
	"cmart-service/server/app/controller/cannouncement"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/models/mannouncement"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func announcementList(c *gin.Context) {
	reply := errdef.New(c)
	svc := cannouncement.New(c)
	defer svc.Engine.Close()

	size := c.PostForm("size")
	page := c.PostForm("page")
	searchContent := c.PostForm("searchContent")
	typ := c.PostForm("typ")

	sizeInt, _ := strconv.Atoi(size)
	pageInt, _ := strconv.Atoi(page)

	req := &mannouncement.AnnouncementListRequest{
		Size:          sizeInt,
		Page:          pageInt,
		SearchContent: searchContent,
		Typ:           typ,
	}
	code, detail := svc.AnnouncementList(req)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

// announcementDetail 公告详情
func announcementDetail(c *gin.Context) {
	announcementID := c.PostForm("id")
	id, err := strconv.Atoi(announcementID)
	reply := errdef.New(c)
	if err != nil || id == 0 {
		reply.Response(http.StatusBadRequest, errdef.INVALID_PARAMS)
		return
	}
	svc := cannouncement.New(c)
	defer svc.Engine.Close()
	detail, code := svc.AnnouncementDetail(id)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}
