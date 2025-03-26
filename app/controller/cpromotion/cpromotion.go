package cpromotion

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models/mpay"
	"cmart-service/server/models/mpromotion"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"time"
)

type PromotionModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	//order      *morder.OrderModel
	user       *muser.UserModel
	pay        *mpay.PayModel
	//sms        *sms.SmsModel
	//collection *mcollection.CollectionModel
	//notify     *mnotify.NotifyModel
	//draw       *mdraw.DrawModel
	promotion  *mpromotion.PromotionModel
}

func New(c *gin.Context) PromotionModule {
	socket := dao.AppEngine.NewSession()
	return PromotionModule{
		context:    c,
		promotion:  mpromotion.NewPromotionModel(socket),
		user:       muser.NewUserModel(socket),
		pay:        mpay.NewPayModel(socket),
		Engine:     socket,
	}
}

func (svc *PromotionModule) HasProfit(total int) bool {
	if total > 0 {
		return true
	}

	return false
}

func (svc *PromotionModule) HasInvite(userId string) bool {
	condition := fmt.Sprintf("inviter_id='%s' AND status=1", userId)
	inviteInfo, err := svc.user.GetInviteInfo(condition, 0, 1)
	if err != nil {
		log.Log.Errorf("promotion_trace: get invite info fail, userId:%s, err:%s", userId, err)
	}

	if inviteInfo == nil {
		return false
	}

	return true
}

func (svc *PromotionModule) GetPromotionInfo(userId string) (int, *mpromotion.PromotionDetail) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("promotion_trace: user not exists, userId:%s", userId)
		return errdef.USER_NOT_EXISTS, nil
	}

	info, err := svc.promotion.GetUserBalance(userId)
	if err != nil {
		log.Log.Errorf("promotion_trace: get user info fail, userId:%s, err:%s", userId, err)
	}

	if info == nil {
		return errdef.USER_BALANCE_FAIL, nil
	}

	now := time.Now()
	beginDate := now.AddDate(0, 0, -6).Format(consts.FORMAT_DATE)
	endDate := now.Format(consts.FORMAT_DATE)

	resp := &mpromotion.PromotionDetail{
		Balance: fmt.Sprintf("%.2f", float64(info.Balance)/1e6),
		TotalProfit: fmt.Sprintf("%.2f", float64(info.Total)/1e6),
		InviteCode: user.InviteCode,
		UserId: user.UserId,
	}

	log.Log.Infof("resp:%+v", resp)

	profitRate, err := svc.promotion.GetProfitRate()
	if err != nil {
		log.Log.Errorf("promotion_trace: get profit rate fail, err:%s", err)
	}

	if profitRate != nil {
		resp.ProfitRate = profitRate.Rate
	}
	
	resp.ApplePayRate = 3000
	resp.PayRate = svc.GetPayFeeRate()
	//resp.PayRate = 200
	resp.List = svc.BuildProfitResp(userId, beginDate, endDate, int(info.Total))
	return errdef.SUCCESS, resp
}

func (svc *PromotionModule) GetPayFeeRate() int {
	rate, err := svc.pay.GetMaxPayFeeRateByChannel()
	if err != nil {
		log.Log.Errorf("config_trace: get pay fee rate fail, err:%s", err)
		return 0
	}
	
	return rate
}

func (svc *PromotionModule) BuildProfitResp(userId, beginDate, endDate string, totalProfit int) []*mpromotion.PromotionProfit {
	var profitList []*mpromotion.PromotionProfitInfo
	var inviteList []*muser.InviteTotalInfo
	hasProfit := svc.HasProfit(totalProfit)
	if hasProfit {
		profitList = svc.GetUserProfitByDate(userId, beginDate, endDate)
	}

	has := svc.HasInvite(userId)
	if has {
		inviteList = svc.GetInviteTotalByDate(userId, beginDate, endDate)
	}

	list := make([]*mpromotion.PromotionProfit, 0)
	_, dates := util.GetBetweenDates(beginDate, endDate)
	for _, date := range dates {
		detail := &mpromotion.PromotionProfit{
			Date: date,
			Profit: "0.00",
			SalesAmount: "0.00",
			InviteNum: 0,
			NetSales: "0.00",
		}
		if len(profitList) > 0 {
			for _, item := range profitList {
				log.Log.Infof("date:%s, item.Date:%s", date, item.Date)
				if item.Date == date {
					detail.Profit = fmt.Sprintf("%.2f", float64(item.Profit)/1e6)
					detail.SalesAmount = fmt.Sprintf("%.2f", float64(item.Sales)/100)
					detail.NetSales = fmt.Sprintf("%.2f", float64(item.SumNetSales)/100)
				}
			}
		}

		if len(inviteList) > 0 {
			for _, item := range inviteList {
				if item.Date == date {
					detail.InviteNum = item.Total
				}
			}
		}

		list = append(list, detail)
	}

	log.Log.Infof("list:%+v", list)

	return list
}

func (svc *PromotionModule) GetUserProfitByDate(userId, beginDate, endDate string) []*mpromotion.PromotionProfitInfo {
	list, err := svc.promotion.GetUserProfitList(userId, beginDate, endDate)
	if err != nil {
		log.Log.Errorf("promotion_trace: get user profit list fail, userId:%s, err:%s", userId, err)
		return []*mpromotion.PromotionProfitInfo{}
	}

	if list == nil {
		return []*mpromotion.PromotionProfitInfo{}
	}

	return list
}

func (svc *PromotionModule) GetInviteTotalByDate(userId, beginDate, endDate string) []*muser.InviteTotalInfo {
	list, err := svc.user.GetInviteTotalByDate(userId, beginDate, endDate)
	if err != nil {
		log.Log.Errorf("promotion_trace: get invite total by date fail, userId:%s, err:%s", userId, err)
		return []*muser.InviteTotalInfo{}
	}

	if list == nil {
		return []*muser.InviteTotalInfo{}
	}

	return list
}

func (svc *PromotionModule) GetUserInviteList(userId string, page, size int) (int, []*muser.InviteInfoResp) {
	condition := fmt.Sprintf("inviter_id=%s AND status=1", userId)
	offset := (page - 1) * size
	list, err := svc.user.GetInviteInfo(condition, offset, size)
	if err != nil {
		log.Log.Errorf("promotion_trace: get invite info fail, userId:%s, err:%s", userId, err)
		return errdef.USER_INVITE_LIST_FAIL, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*muser.InviteInfoResp{}
	}

	resp := make([]*muser.InviteInfoResp, len(list))
	for index, item := range list {
		info := &muser.InviteInfoResp{
			UserId: item.InviteeId,
			CreateAt: item.CreateAt,
			Date: time.Unix(int64(item.CreateAt), 0).Format(consts.FORMAT_TM),
		}
		resp[index] = info
	}

	return errdef.SUCCESS, resp
}
