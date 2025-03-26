package mcoupon

import (
	"cmart-service/server/models"
	"time"
	"fmt"
)

// 管理后台获取券列表
// status 0-未使用、1-已使用、2-已过期、3-冻结 、4-已强制失效
func (m *CouponModel) GetCouponListByBackend(offset, size, now int, batchId, queryType, userId, couponType, status string) ([]*models.NftCoupon, error) {
	var list []*models.NftCoupon
	if userId != "" {
		m.Engine.Where("user_id = ?", userId)
	}

	if status != "" {
		m.Engine.Where("status=?", status)
	}

	if batchId != "" {
		m.Engine.Where("batch_id=?", batchId)
	}

	if queryType != "" {
		if queryType == "0" {
			m.Engine.Where("user_id != ''")
		} else {
			m.Engine.Where("user_id=''")
		}
	}

	if now > 0 {
		m.Engine.Where("valid_end_tm > ? OR valid_end_tm=0", now)
	}

	if err := m.Engine.Where("coupon_type=?", couponType).Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	fmt.Println(m.Engine.LastSQL())

	return list, nil
}

// 获取卡券总数
// status 0-未使用、1-已使用、2-已过期、3-冻结 、4-已强制失效
func (m *CouponModel) GetTotalCouponByBackend(batchId, queryType, userId, status string, couponType int) (int64, error) {
	m.Engine.Where("coupon_type=?", couponType)
	if status != "" {
		m.Engine.Where("status=?", status)
	}

	if userId != "" {
		m.Engine.Where("user_id=? AND (valid_end_tm > ? OR  valid_end_tm=0)", userId, time.Now().Unix())
	}

	if batchId != "" {
		m.Engine.Where("batch_id=?", batchId)
	}

	if queryType != "" {
		if queryType == "0" {
			m.Engine.Where("user_id != ''")
		} else {
			m.Engine.Where("user_id='' ")
		}
	}

	return m.Engine.Count(&models.NftCoupon{})
}
