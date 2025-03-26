package coupon

import (
	"github.com/gin-gonic/gin"
	"github.com/go-xorm/xorm"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/errdef"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/models/mcoupon"
	"cmart-service/server/models/muser"
	"time"
)

type CouponModule struct {
	context     *gin.Context
	Engine      *xorm.Session
	user        *muser.UserModel
	coupon      *mcoupon.CouponModel
}

func New(c *gin.Context) CouponModule {
	socket := dao.AppEngine.NewSession()
	return CouponModule{
		context: c,
		user: muser.NewUserModel(socket),
		coupon: mcoupon.NewCouponModel(socket),
		Engine: socket,
	}
}

// 获取用户拥有的卡券列表 couponType 0 转赠券 1 电子券
func (svc *CouponModule) GetUserCouponList(page, size int, userId, couponType string) ([]*mcoupon.UserCouponInfo, int) {
	user := svc.user.FindUserByUserid(userId)
	if user == nil {
		log.Log.Errorf("coupon_trace: user not found, userId:%s", userId)
		return nil, errdef.USER_NOT_EXISTS
	}

	offset := (page - 1) * size
	list, err := svc.coupon.GetCouponList(offset, size, int(time.Now().Unix()), userId, couponType, "0")
	if err != nil {
		log.Log.Errorf("coupon_trace: get user coupon list fail, err:%s", err)
		return nil, errdef.COUPON_LIST_BY_USER_FAIL
	}

	if len(list) == 0 {
		return []*mcoupon.UserCouponInfo{}, errdef.SUCCESS
	}

	res := make([]*mcoupon.UserCouponInfo, len(list))
	for index, item := range list {
		info := &mcoupon.UserCouponInfo{
			Id: item.Id,
			Name: item.CouponName,
			CouponType: item.CouponType,
			CouponCode: item.CouponCode,
			IsMutex: item.IsMutex,
			ReductionTm: item.CouponReduction,
			UserId: item.UserId,
			ReceivedTm: item.ReceivedTm,
			Icon: item.Icon,
		}

		if item.ValidEndTm == 0 {
			info.HasTimeLimit = false
		}

		if item.ValidEndTm > 0 {
			info.HasTimeLimit = true
		    info.ValidEndTime = time.Unix(int64(item.ValidEndTm), 0).Format(consts.FORMAT_DATE)
		}

		res[index] = info
	}

	return res, errdef.SUCCESS
}


