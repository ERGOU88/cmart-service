package clottery

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models"
	"cmart-service/server/models/mcollection"
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/models/mlottery"
	"cmart-service/server/models/mnotify"
	"cmart-service/server/models/muser"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"time"
)

type LotteryModule struct {
	context    *gin.Context
	Engine     *xorm.Session
	user       *muser.UserModel
	lottery    *mlottery.LotteryModel
	collection *mcollection.CollectionModel
	notify     *mnotify.NotifyModel
	coupon     *mcoupon.CouponModel
}

func New(c *gin.Context) LotteryModule {
	socket := dao.AppEngine.NewSession()
	return LotteryModule{
		context:    c,
		user:       muser.NewUserModel(socket),
		lottery:    mlottery.NewLotteryModel(socket),
		collection: mcollection.NewCollectionModel(socket),
		coupon:     mcoupon.NewCouponModel(socket),
		Engine:     socket,
	}
}

func (svc *LotteryModule) SetPrize(list []models.PrizeConfig, lotteryType int) int {
	if err := svc.Engine.Begin(); err != nil {
		log.Log.Errorf("lottery_trace: session begin fail, err:%s", err)
		return errdef.ERROR
	}

	if len(list) == 0 {
		svc.Engine.Rollback()
		return errdef.INVALID_PARAMS
	}

	now := int(time.Now().Unix())
	rate := 0
	//ids := make([]int, len(list))
	newList := make([]models.PrizeConfig, len(list))
	for index, item := range list {
		rate += item.MaxNum - item.MinNum + 1
		//if index == 0 {
		//	rate = list[index].MaxNum
		//}
		//
		//if index > 0 {
		//	rate += list[index].MaxNum - list[index - 1].MaxNum
		//}

		//if item.Id > 0 {
		//	ids[index] = item.Id
		//}

		info := models.PrizeConfig{
			PrizeImg:          item.PrizeImg,
			Price:             item.Price,
			PrizeType:         item.PrizeType,
			RelateId:          item.RelateId,
			PrizeName:         item.PrizeName,
			MaxNum:            item.MaxNum,
			MinNum:            item.MinNum,
			Count:             item.Count,
			Rate:              item.Rate,
			Status:            1,
			Title:             item.Title,
			PrizeLevel:        item.PrizeLevel,
			CreateAt:          now,
			UpdateAt:          now,
			LotteryType:       lotteryType,
			AvailableQuantity: item.AvailableQuantity,
		}

		newList[index] = info
	}

	if rate != 10000 {
		log.Log.Errorf("lottery_trace: invalid rate, rate:%v", rate)
		svc.Engine.Rollback()
		return errdef.INVALID_PARAMS
	}

	if _, err := svc.lottery.AddPrizeConfig(newList); err != nil {
		log.Log.Errorf("lottery_trace: add prize list fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}

	//if len(ids) > 0 {
	if err := svc.lottery.UpdatePrizeConfig(now, lotteryType); err != nil {
		log.Log.Errorf("lottery_trace: update prize config fail, err:%s", err)
		svc.Engine.Rollback()
		return errdef.ERROR
	}
	//}

	svc.Engine.Commit()

	svc.context.Set(consts.ADMIN_OP_TYPE, consts.OP_TYPE_ADD)
	svc.context.Set(consts.LOG_CONTENT, fmt.Sprintf("设置奖品配置, 奖品列表:%+v", newList))
	return errdef.SUCCESS
}

func (svc *LotteryModule) GetPrizeList(lotteryType string) (int, []*models.PrizeConfig) {
	list, err := svc.lottery.GetPrizeConfList(lotteryType)
	if err != nil {
		log.Log.Errorf("lottery_trace: get prize list fail, err:%s", err)
		return errdef.ERROR, nil
	}

	if len(list) == 0 {
		return errdef.SUCCESS, []*models.PrizeConfig{}
	}

	return errdef.SUCCESS, list
}

func (svc *LotteryModule) GetLotteryRecord(page, size int, userId, status string) ([]*mlottery.WinningResult, int, int) {
	offset := (page - 1) * size
	condition := fmt.Sprint("has_win=1 AND is_delete=0 AND lottery_type=0")
	if userId != "" {
		condition += fmt.Sprintf(" AND user_id=%s", userId)
	}

	if status != "" {
		condition += fmt.Sprintf(" AND status=%s", status)
	}

	list, err := svc.lottery.GetLotteryRecord(condition, offset, size)
	if err != nil {
		log.Log.Errorf("lottery_trace: get lottery record fail, err:%s", err)
		return nil, errdef.ERROR, 0
	}

	if len(list) == 0 {
		return []*mlottery.WinningResult{}, errdef.SUCCESS, 0
	}

	for _, item := range list {
		user := svc.user.FindUserByUserid(item.UserId)
		if user != nil {
			item.MobileNum = user.MobileNum
		}
	}

	total, err := svc.lottery.GetTotalByCondition(condition)
	if err != nil {
		log.Log.Errorf("lottery_trace: get lottery total fail, err:%s", err)
	}

	return list, errdef.SUCCESS, int(total)
}

func (svc *LotteryModule) UpdateRecord(param *models.WinningResult) int {
	if _, err := svc.lottery.UpdateLotteryRecord(param.Id, int(time.Now().Unix())); err != nil {
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *LotteryModule) GetLotteryTotalByPrize(page, size int) ([]*mlottery.LotteryTotal, int, int) {
	offset := (page - 1) * size
	list, err := svc.lottery.GetLotteryTotalByPrize(offset, size)
	if err != nil {
		log.Log.Errorf("lottery_trace: get lottery total fail, err:%s", err)
		return nil, 0, errdef.ERROR
	}

	if len(list) == 0 {
		return []*mlottery.LotteryTotal{}, 0, errdef.SUCCESS
	}

	count, err := svc.lottery.GetLotteryTotalNum()
	if err != nil {
		log.Log.Errorf("lottery_trace: get lottery total num fail, err:%s", err)
	}

	return list, count, errdef.SUCCESS
}

func (svc *LotteryModule) SetLotteryStatus(status string) int {
	if err := svc.lottery.SetLotteryStatus(status); err != nil {
		return errdef.ERROR
	}

	return errdef.SUCCESS
}

func (svc *LotteryModule) GetLotteryStatus() (int, string) {
	status, err := svc.lottery.GetLotteryStatus()
	if err != nil && err != redis.ErrNil {
		log.Log.Errorf("lottery_trace: get lottery status fail, err:%s", err)
		return errdef.ERROR, ""
	}

	if status == "" {
		status = "1"
	}

	return errdef.SUCCESS, status
}
