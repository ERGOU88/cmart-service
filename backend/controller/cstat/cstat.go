package cstat

import (
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/global/consts"
	"cmart-service/server/models/morder"
	"cmart-service/server/models/mstat"
	"cmart-service/server/models/muser"
	"cmart-service/server/util"
	"cmart-service/server/global/backend/errdef"
	"cmart-service/server/global/backend/log"
	"time"
)

type StatModule struct {
	context *gin.Context
	Engine  *xorm.Session
	user    *muser.UserModel
	stat    *mstat.StatModel
	order   *morder.OrderModel
}

func New(c *gin.Context) StatModule {
	socket := dao.AppEngine.NewSession()
	return StatModule{
		context: c,
		user:    muser.NewUserModel(socket),
		stat:    mstat.NewStatModel(socket),
		order:   morder.NewOrderModel(socket),
		Engine:  socket,
	}
}

// 管理后台首页统计数据
func (svc *StatModule) GetHomePageInfo(queryMinDate, queryMaxDate string) (int, mstat.HomePageInfo) {
	days := 7
	minDate := time.Now().AddDate(0, 0, -days).Format(consts.FORMAT_DATE)
	maxDate := time.Now().Format(consts.FORMAT_DATE)
	if queryMinDate != "" && queryMaxDate != "" {
		minDate = queryMinDate
		maxDate = queryMaxDate
		min, err := time.Parse(consts.FORMAT_DATE, queryMinDate)
		if err != nil {
			log.Log.Errorf("stat_trace: time.Parse fail, err:%s", err)
			return errdef.ERROR, mstat.HomePageInfo{}
		}

		max, err := time.Parse(consts.FORMAT_DATE, queryMaxDate)
		if err != nil {
			log.Log.Errorf("stat_trace: time.Parse fail, err:%s", err)
			return errdef.ERROR, mstat.HomePageInfo{}
		}

		days = util.GetDiffDays(max, min)
		log.Log.Infof("##########days:%d", days)
	}

	today := time.Now().Format(consts. FORMAT_DATE)
	// 日活
	dau, err := svc.stat.GetDAUByDate(today)
	if err != nil {
		log.Log.Errorf("stat_trace: get dau by date fail, err:%s", err)
		return errdef.ERROR, mstat.HomePageInfo{}
	}

	// 总用户数
	totalUser, err := svc.stat.GetTotalUser()
	if err != nil {
		log.Log.Errorf("stat_trace: get total by date fail, err:%s", err)
		return errdef.ERROR, mstat.HomePageInfo{}
	}

	month := time.Now().Format(consts.FORMAT_MONTH)
	// 月活
	mau, err := svc.stat.GetMAUByMonth(month)
	if err != nil {
		log.Log.Errorf("stat_trace: get mau by month fail, err:%s", err)
		return errdef.ERROR, mstat.HomePageInfo{}
	}

	newUsers, err := svc.stat.GetNetAdditionByDate(today)
	if err != nil {
		log.Log.Errorf("stat_trace: get net addition by date fail, err:%s", err)
		return errdef.ERROR, mstat.HomePageInfo{}
	}

	//totalOrder, err := svc.stat.GetOrderCount([]int{2, 4})
	//if err != nil {
	//	log.Log.Errorf("stat_trace: get order count fail, err:%s", err)
	//	return errdef.ERROR, mstat.HomePageInfo{}
	//}

	dailyLoyaltyUsers, err := svc.stat.GetLoyaltyUsers(today)
	if err != nil {
		log.Log.Errorf("stat_trace: get loyalty users fail, err:%s", err)
		//return errdef.ERROR, mstat.HomePageInfo{}
	}

	homepageInfo := mstat.HomePageInfo{
		TopInfo: make(map[string]interface{}, 0),
	}
	homepageInfo.TopInfo["dau"] = dau.Count
	homepageInfo.TopInfo["total_user"] = totalUser
	homepageInfo.TopInfo["mau"] = mau.Count
	homepageInfo.TopInfo["new_users"] = newUsers.Count
	homepageInfo.TopInfo["daily_loyalty_users"] = dailyLoyaltyUsers
	
	
	homepageInfo.TopInfo["total_order_user"] = 0
	homepageInfo.TopInfo["daily_order_user"] = 0
	orderUser, err := svc.stat.GetOrderUser("")
	if err != nil {
		log.Log.Errorf("stat_trace: get order user fail, err:%s", err)
	}
	
	if orderUser != nil {
		homepageInfo.TopInfo["total_order_user"] = orderUser.Count
	}
	
	dailyOrderUser, err := svc.stat.GetOrderUser(today)
	if err != nil {
		log.Log.Errorf("stat_trace: get order user fail, err:%s", err)
	}
	
	if dailyOrderUser != nil {
		homepageInfo.TopInfo["daily_order_user"] = dailyOrderUser.Count
	}
	
	dauList, err := svc.stat.GetDAUByDays(minDate, maxDate)
	if err != nil {
		log.Log.Errorf("stat_trace: get dau by days fail, err:%s", err)
		return errdef.SUCCESS, homepageInfo
	}

	homepageInfo.DauList =  svc.ResultInfoByDate(dauList, days, maxDate)

	newUserList, err := svc.stat.GetNetAdditionByDays(minDate, maxDate)
	if err != nil {
		log.Log.Errorf("stat_trace: get new users by days fail, err:%s", err)
		return errdef.SUCCESS, homepageInfo
	}
	homepageInfo.NewUserList = newUserList

	// 次日留存率
	nextDayRetentionRate, err := svc.stat.GetUserRetentionRateV2(minDate, today)
	if err != nil {
		log.Log.Errorf("stat_trace: get user retentionRate fail, err:%s", err)
		return errdef.SUCCESS, homepageInfo
	}

	homepageInfo.NextDayRetentionRate = svc.RetentionResultInfo(nextDayRetentionRate, days, maxDate)
	// 留存率详情
	//retentionRate, err := svc.stat.GetUserRetentionRate("1", minDate, maxDate)
	//homepageInfo.RetentionRate = svc.RetentionResultInfo(retentionRate, days, maxDate)
	return errdef.SUCCESS, homepageInfo
}

// 留存率返回数据
func (svc *StatModule) RetentionResultInfo(data []*mstat.RetentionRateInfo, days int, maxDate string) []*mstat.RetentionRateInfo {
	max, err := time.Parse(consts.FORMAT_DATE, maxDate)
	if err != nil {
		return nil
	}

	if len(data) == 0 {
		for i := days; i >= 0; i-- {
			date := max.AddDate(0, 0, -i).Format("2006-01-02")

			res := &mstat.RetentionRateInfo{
				Dt:       date,
				NewUsers: 0,
			}

			data = append(data, res)
		}
	}

	return data
}

func (svc *StatModule) ResultInfoByDate(data []*mstat.Stat, days int, maxDate string) map[string]interface{} {
	mapList := make(map[string]interface{})
	max, err := time.Parse(consts.FORMAT_DATE, maxDate)
	if err != nil {
		return nil
	}

	for i := 0; i <= days; i++ {
		date := max.AddDate(0, 0, -i).Format("2006-01-02")
		for _, v := range data {
			if v.Dt == date {
				mapList[date] = v.Count
			}
		}

		if _, ok := mapList[date]; !ok {
			mapList[date] = 0
		}
	}

	return mapList
}
