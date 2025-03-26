package client

import (
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"github.com/gin-gonic/gin"
	"net/http"
	"cmart-service/server/app/config"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/util"
	"fmt"
	"strconv"
)

// @Summary 初始化接口 (ok)
// @Tags 通用接口
// @Version 1.0
// @Description
// @Accept json
// @Produce  json
// @Param   AppId         header    string 	true  "AppId" default(android)
// @Param   Timestamp     header    string 	true  "请求时间戳 单位：秒"
// @Param   Sign          header    string 	true  "签名 md5签名32位值"
// @Param   Version 	  header    string 	true  "版本" default(1.0.0)
// @Success 200 {string} json "{"code":200,"data":{},"msg":"success","tm":"1588888888"}"
// @Failure 500 {string} json "{"code":500,"data":{},"msg":"fail","tm":"1588888888"}"
// @Router /api/v1/client/init [get]
func InitInfo(c *gin.Context) {
	// 生成secret
	gid := util.GenSecret(util.MIX_MODE, 16)
	reply := errdef.New(c)
	reply.Data["gid"] = gid

	type H5Info struct {
		PrivacyTreaty    string   `json:"privacy_treaty"`           // 隐私协议
		UserTreaty       string   `json:"user_treaty"`              // 用户协议
		//CommonProblem    string   `json:"common_problem"`           // 常见问题
		//About            string   `json:"about"`                    // 关于
		//Feedback         string   `json:"feedback"`                 // 问题反馈
		CollectionDetail string   `json:"collection_detail"`          // 藏品详情
		ModelUrl         string   `json:"model_url"`                  // 模型地址
		TransferRule     string   `json:"transfer_rule"`
		CashierUrl       string   `json:"cashier_url"`                // 收银台
		PromotionUrl        string  `json:"promotion_url"`            // 推广赚钱
		WithdrawalUrl       string  `json:"withdrawal_url"`           // 提现
		AddBankCard         string  `json:"add_bankcard_url"`         // 添加银行卡
		InvitationDetailUrl string  `json:"invitation_detail_url"`    // 邀请详情
		CollectionRankingUrl   string  `json:"collection_ranking_url"`// 藏品排行
		LotteryUrl string `json:"lottery_url"`                        // 抽奖地址
		DrawUrl    string `json:"draw_url"`                           // 抽签地址
	}

	h5Info := &H5Info{
		PrivacyTreaty: fmt.Sprintf("%s%s", config.Global.StaticDomain, "/pages/privacy.html"),
		UserTreaty: fmt.Sprintf("%s%s", config.Global.StaticDomain, "/pages/tos.html"),
		CollectionDetail: config.Global.CollectionDetail,
		ModelUrl: config.Global.ModelUrl,
		TransferRule: config.Global.TransferRuleUrl,
		CashierUrl: config.Global.CashierUrl,
		PromotionUrl: config.Global.PromotionUrl,
		WithdrawalUrl: config.Global.WithdrawalUrl,
		AddBankCard: config.Global.AddBankCard,
		InvitationDetailUrl: config.Global.InvitationDetailUrl,
		CollectionRankingUrl: config.Global.CollectionRankingUrl,
		LotteryUrl: config.Global.LotteryUrl,
		DrawUrl: config.Global.DrawUrl,
		//Feedback: fmt.Sprintf("%s%s", config.Global.StaticDomain, "/problemfeedback"),
		//About: fmt.Sprintf("%s%s", config.Global.StaticDomain, "/about"),
		//CommonProblem: fmt.Sprintf("%s%s", config.Global.StaticDomain, "/problemcommon"),
	}

	type QrCodeInfo struct {
		CustomerService     string   `json:"customer_service"`
		//Entity              string   `json:"entity"`
		WxCorpId            string   `json:"wx_corp_id"`             // 微信企业id
		WxCustomerSvcUrl    string   `json:"wx_customer_svc_url"`    // 客服url
	}

	qrcodeInfo := &QrCodeInfo{
		CustomerService: config.Global.CustomerServiceUrl,
		WxCorpId: config.Global.WxCorpId,
		WxCustomerSvcUrl: config.Global.WxCustomerSvcUrl,
		// todo: 未确认
		//Entity: "https://nft-1253904687.cos.ap-shanghai.myqcloud.com/customer_service.jpg",
	}
	
	channel, _ := c.Get(consts.CHANNEL)
	channelInt, _ := strconv.Atoi(channel.(string))
	log.Log.Infof("client_trace: channel:%s, version:%+v", channel, c.Request.Header["Version"])
	if channelInt == consts.PLT_TYPE_IOS {
		reply.Data["can_send"] = false
		var versions []string
		versions = c.Request.Header["Version"]
		var version string
		if len(versions) > 0 {
			version = versions[0]
		}
		// 如果是苹果审核版本
		if version == config.Global.AppleReviewVer {
			reply.Data["can_send"] = true
		}
	}
	
	reply.Data["qrcode_info"] = qrcodeInfo
	reply.Data["blockchain_query_url"] = config.Global.BlockChainQueryUrl

	reply.Data["h5_info"] = h5Info
	reply.Response(http.StatusOK, errdef.SUCCESS)
}
