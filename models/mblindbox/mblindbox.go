package mblindbox

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"errors"
	"github.com/go-xorm/xorm"
	"time"
)

type BlindBoxModel struct {
	Box     *models.NftBlind
	Sale    *models.NftBlindConsignmentSale
	Product *models.NftBlindConsignmentSaleProduct
	Record  *models.NftBlindCirculationRecord
	Engine  *xorm.Session
	Rds     *dao.RedisDao
}

func NewBlindBoxModel(engine *xorm.Session) *BlindBoxModel {
	rds := dao.NewRedisDao()
	return &BlindBoxModel{
		Box:     new(models.NftBlind),
		Sale:    new(models.NftBlindConsignmentSale),
		Product: new(models.NftBlindConsignmentSaleProduct),
		Engine:  engine,
		Rds:     rds,
	}
}

// 通过售卖id 获取售卖商品记录
func (m *BlindBoxModel) GetNftBlindConsignmentSaleProductByID(saleId, userId string) (*models.NftBlindConsignmentSaleProduct, error) {
	// 更新 table为已锁定
	rowEffectNum, err := m.Engine.Table(m.Product).Where("id = ? and is_lock =0 AND owner_id != ?", saleId, userId).Update(map[string]interface{}{
		"is_lock": 1,
	})
	if err != nil {
		return nil, err
	}
	if rowEffectNum == 0 {
		return nil, errors.New("rowEffectNum =0 ,sale product is lock")
	}
	info := &models.NftBlindConsignmentSaleProduct{}
	ok, err := m.Engine.Where("id=?", saleId).Get(info)
	if !ok || err != nil {
		return nil, err
	}
	return info, nil
}

// 通过售卖id 获取售卖商品记录
func (m *BlindBoxModel) GetBaseNftBlindConsignmentSaleProductByID(saleId string) (*models.NftBlindConsignmentSaleProduct, error) {
	info := &models.NftBlindConsignmentSaleProduct{}
	ok, err := m.Engine.Where("id=?", saleId).Get(info)
	if !ok || err != nil {
		return nil, err
	}
	return info, nil
}

// 通过售卖id 获取售卖商品记录
func (m *BlindBoxModel) UnLockBlindBoxConsignmentSaleProductByID(saleId string) error {
	// 更新 table为已锁定
	_, err := m.Engine.Table(m.Product).Where("id = ? and is_lock =1", saleId).Update(map[string]interface{}{
		"is_lock": 0,
	})
	if err != nil {
		return err
	}
	return nil
}

// 通过售卖id 获取售卖商品记录
func (m *BlindBoxModel) SaleOut(saleId string) error {
	// 更新 table为已锁定
	_, err := m.Engine.Table(m.Product).Where("id = ? and sale_out =0", saleId).Update(map[string]interface{}{
		"sale_out":    1,
		"sale_out_at": time.Now().Unix(),
	})
	if err != nil {
		return err
	}
	return nil
}

// 自动锁定售卖记录
func (m *BlindBoxModel) AutoLockBlindBoxConsignmentSaleProduct(blindId, userId string) (*models.NftBlindConsignmentSaleProduct, error) {
	var list []*models.NftBlindConsignmentSaleProduct
	if err := m.Engine.Where("blind_id=? and sale_out=0 and is_lock =0 and owner_id !=?", blindId, userId).OrderBy("sale_price asc ").Limit(50).Find(&list); err != nil {
		return nil, err
	}
	var res *models.NftBlindConsignmentSaleProduct
	for i, _ := range list {
		product := list[i]
		// 更新 table为已锁定
		rowEffectNum, err := m.Engine.Table(m.Product).Where("id=? and is_lock =0", product.Id).Update(map[string]interface{}{
			"is_lock": 1,
		})
		if err != nil {
			return nil, err
		}
		if rowEffectNum == 1 {
			res = product
			break
		}
	}
	return res, nil
}

// 获取寄售配置表
func (m *BlindBoxModel) GetNftBlindConsignmentSale(blindId string) (*models.NftBlindConsignmentSale, error) {
	info := &models.NftBlindConsignmentSale{}
	ok, err := m.Engine.Where("blind_id=?", blindId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取购买的售卖数量
func (m *BlindBoxModel) GetSaleCount(userId string, blindId string) (int64, error) {
	count, err := m.Engine.Join("left", "nf5_order_product", "nf5_order_product.order_id=nft_orders.order_id").Where("nft_orders.pay_status=2", userId, blindId).Count(new(models.NftOrderProduct))
	return count, err
}

func (m *BlindBoxModel) GetConsignmentRecordById(id string) (*models.NftBlindConsignmentSaleProduct, error) {
	info := &models.NftBlindConsignmentSaleProduct{}
	ok, err := m.Engine.Where("id=?", id).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取用户寄售记录
func (m *BlindBoxModel) GetUserConsignmentRecord(userId, blindId string, orderNum int) (*models.NftBlindConsignmentSaleProduct, error) {
	info := &models.NftBlindConsignmentSaleProduct{}
	ok, err := m.Engine.Where("owner_id=? AND blind_id=? AND order_num=? AND sale_out=0", userId, blindId, orderNum).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *BlindBoxModel) GetBlindBoxByItemId(blindId string) (*models.NftBlind, error) {
	var blind = models.NftBlind{}
	_, err := m.Engine.Where("blind_id = ?", blindId).Get(&blind)
	if err != nil {
		return nil, err
	}
	return &blind, nil
}

// GetBlindOpeningMediaUrl 查询媒体地址
func (m *BlindBoxModel) GetBlindOpeningMediaUrl(ids []int) (map[int]string, error) {
	var medias []models.NftCommonMedia
	err := m.Engine.In("id", ids).Find(&medias)
	if err != nil {
		return nil, err
	}
	var res = make(map[int]string)
	for _, media := range medias {
		res[media.Id] = media.MediaUrl
	}
	return res, nil
}


// 获取后台设置的藏品售罄状态
func (m *BlindBoxModel) GetSoldOutStatus(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt(rdskey.MakeKey(rdskey.BLINDBOX_SOLD_OUT, itemId))
}
