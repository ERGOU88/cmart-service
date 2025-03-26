package synthesis

import (
	"cmart-service/server/app/controller/csynthesis"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/util"
	"encoding/hex"
	"github.com/gin-gonic/gin"
	"net/http"
)

func SynthesisProcess(c *gin.Context) {
	reply := errdef.New(c)
	id := c.PostForm("activity_id")
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	//bts, _ := hex.DecodeString(param)
	//info, err := util.AesDecrypt(bts, []byte(consts.AES_SECRET))
	//if err != nil {
	//	log.Log.Errorf("activity_trace: aes decrypt fail, str:%s, err:%s", id, err)
	//	reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
	//	return
	//}

	selected := c.PostForm("selected")
	//if selected == nil {
	//	log.Log.Errorf("activity_trace: invalid selected, selected:%+v", selected)
	//	reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
	//	return
	//}
	mp := make(map[string]string, 0)
	if err := util.JsonFast.Unmarshal([]byte(selected), &mp); err != nil {
		log.Log.Errorf("activity_trace: unmarshal selected fail, str:%s, err:%s", selected, err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	svc := csynthesis.New(c)
	defer svc.Engine.Close()

	code, result := svc.UserSynthesis(id, userId, mp)
	reply.Data["detail"] = result
	reply.Response(http.StatusOK, code)
}

func ActivityList(c *gin.Context) {
	reply := errdef.New(c)
	page, size := util.PageInfo(c.PostForm("page"), c.PostForm("size"))

	svc := csynthesis.New(c)
	defer svc.Engine.Close()

	code, list, total := svc.GetActivityList(page, size)
	reply.Data["list"] = list
	reply.Data["total"] = total
	reply.Response(http.StatusOK, code)
}

func ActivityDetail(c *gin.Context) {
	reply := errdef.New(c)
	param := c.PostForm("param")
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	bts, _ := hex.DecodeString(param)
	info, err := util.AesDecrypt(bts, []byte(consts.AES_SECRET))
	if err != nil {
		log.Log.Errorf("activity_trace: aes decrypt fail, str:%s, err:%s", string(bts), err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	acId := string(info)
	svc := csynthesis.New(c)
	defer svc.Engine.Close()

	code, detail := svc.GetActivityDetail(acId, userId)
	reply.Data["detail"] = detail
	reply.Response(http.StatusOK, code)
}

func AutoSynthesisProcess(c *gin.Context) {
	reply := errdef.New(c)
	param := c.PostForm("param")
	bts, _ := hex.DecodeString(param)
	info, err := util.AesDecrypt(bts, []byte(consts.AES_SECRET))
	if err != nil {
		log.Log.Errorf("activity_trace: aes decrypt fail, str:%s, err:%s", string(bts), err)
		reply.Response(http.StatusOK, errdef.INVALID_PARAMS)
		return
	}

	acId := string(info)

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := csynthesis.New(c)
	defer svc.Engine.Close()

	code, result := svc.GetAutoSynthesisParams(acId, userId)
	reply.Data["detail"] = result
	reply.Response(http.StatusOK, code)

}
