package wallet

import (
	"bytes"
	"cmart-service/server/app/config"
	"cmart-service/server/app/controller/cwallet"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/middleware/jwt"
	"cmart-service/server/tools/huifu"
	"cmart-service/server/tools/sande/util"
	"github.com/gin-gonic/gin"
	"github.com/yop-platform/yop-go-sdk/yop/utils"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
)

func WalletList(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	svc := cwallet.New(c)
	defer svc.Engine.Close()

	code, list := svc.GetWalletList(userId)
	reply.Data["list"] = list
	reply.Response(http.StatusOK, code)
}

func OpenWallet(c *gin.Context) {
	reply := errdef.New(c)
	userId := jwt.GetUserInfo(c, consts.USER_ID)
	walletId := c.DefaultPostForm("wallet_id", "1")
	orderId := c.PostForm("order_id")
	svc := cwallet.New(c)
	defer svc.Engine.Close()
	code, openUrl := svc.OpenWallet(userId, walletId, orderId)
	reply.Data["open_url"] = openUrl
	reply.Response(http.StatusOK, code)
}

func WalletSandeNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("sande_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sande_trace: bs %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("sande_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sande_trace: params:%+v", params)

	svc := cwallet.New(c)
	defer svc.Engine.Close()
	sign := params.Get("sign")
	data := params.Get("data")

	if b := svc.VerifySandeSign(data, sign); !b {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	query := params.Encode()
	msg, err := url.QueryUnescape(query)
	if err != nil {
		log.Log.Error("sande_trace: QueryUnescape failed: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	if err := svc.RecordSandeCloudAccountInfo(data, msg); err != nil {
		log.Log.Error("sande_trace: record sande account info fail, err: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "respCode=000000")
}

func WalletPay(c *gin.Context) {
	reply := errdef.New(c)
	svc := cwallet.New(c)
	defer svc.Engine.Close()

	userId := jwt.GetUserInfo(c, consts.USER_ID)
	orderId := c.PostForm("order_id")
	walletId := c.PostForm("wallet_id")

	code, passwordUrl := svc.WalletPay(userId, orderId, walletId)
	reply.Data["password_url"] = passwordUrl
	reply.Response(http.StatusOK, code)
}

func WalletYopNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("yop_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("WalletYopNotify yop_trace: bs %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("yop_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("yop_trace: params:%+v", params)

	svc := cwallet.New(c)
	defer svc.Engine.Close()
	cipher := params.Get("response")

	prvKey := util.LoadPrivateKeyBody(config.Global.YopPay.PrivateKey)
	pubKey := util.LoadPublicKeyBody(config.Global.YopPay.PublicKey)

	data, err := utils.DecryptCallback(pubKey, prvKey, cipher)
	if err != nil {
		log.Log.Errorf("DecryptCallback: err:%s, cipher:%v", err.Error(), cipher)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("yopOpenNotify: data:%s", data)
	if err := svc.RecordYopCloudAccountInfo(data); err != nil {
		log.Log.Error("yop_trace: record sande account info fail, err: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "success")
}

func WalletHuiFuNotify(c *gin.Context) {
	bs, err := io.ReadAll(c.Request.Body)
	defer c.Request.Body.Close()
	if err != nil {
		log.Log.Errorf("huifu_trace: read body fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}
	log.Log.Info("huifu_trace read body :", string(bs))
	c.Request.Body = io.NopCloser(bytes.NewReader(bs))
	var req huifu.HuiFuNotify
	err = c.ShouldBind(&req)
	if err != nil {
		log.Log.Errorf("huifu_trace: bind params fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}
	log.Log.Infof("huifu wallet notify: %#v", req)
	huiFuService := huifu.NewHuifuPay(config.Global.HuiFu.Host, config.Global.HuiFu.MerCustID, config.Global.HuiFu.PfxFileName, config.Global.HuiFu.PfxPass, config.Global.HuiFu.CertFile)
	var response huifu.OpenWalletNotify
	err = huiFuService.Verify(req.CheckValue, &response)
	if err != nil {
		log.Log.Errorf("huifu_trace: verify check_value fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}
	svc := cwallet.New(c)
	defer svc.Engine.Close()
	if err := svc.RecordHuiFuCloudAccountInfo(&response); err != nil {
		log.Log.Error("yop_trace: record sande account info fail, err: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "success")
}
func WalletReOpenYopNotify(c *gin.Context) {
	req := c.Request
	bs, err := ioutil.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		log.Log.Errorf("sande_trace: ioutil readall fail, err:%s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("WalletReOpenYopNotify yop_trace: bs %s", string(bs))
	params, err := url.ParseQuery(string(bs))
	if err != nil {
		log.Log.Errorf("sande_trace: err:%s, params:%v", err.Error(), params)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("sande_trace: params:%+v", params)

	svc := cwallet.New(c)
	defer svc.Engine.Close()
	cipher := params.Get("response")

	prvKey := util.LoadPrivateKeyBody(config.Global.YopPay.PrivateKey)
	pubKey := util.LoadPublicKeyBody(config.Global.YopPay.PublicKey)

	data, err := utils.DecryptCallback(pubKey, prvKey, cipher)
	if err != nil {
		log.Log.Errorf("DecryptCallback: err:%s, cipher:%v", err.Error(), cipher)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	log.Log.Infof("yopReOpenNotify: data:%s", data)

	if err := svc.RecordYopCloudAccountInfo(data); err != nil {
		log.Log.Error("yop_trace: record sande account info fail, err: %s", err)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	c.String(http.StatusOK, "success")
}
