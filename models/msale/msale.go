package msale

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"errors"
	"fmt"
	"github.com/go-xorm/xorm"
	"time"
)

type SaleModel struct {
	Collection *models.NftCollection
	Sale       *models.NftCollectionConsignmentSale
	Product    *models.NftCollectionConsignmentSaleProduct
	Record     *models.NftCirculationRecord
	Engine     *xorm.Session
	Rds        *dao.RedisDao
}

func NewSaleModel(engine *xorm.Session) *SaleModel {
	rds := dao.NewRedisDao()
	return &SaleModel{
		Collection: new(models.NftCollection),
		Sale:       new(models.NftCollectionConsignmentSale),
		Product:    new(models.NftCollectionConsignmentSaleProduct),
		Engine:     engine,
		Rds:        rds,
	}
}

// 通过售卖id 获取售卖商品记录
func (m *SaleModel) GetNftCollectionConsignmentSaleProductByID(saleId, userId string) (*models.NftCollectionConsignmentSaleProduct, error) {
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
	info := &models.NftCollectionConsignmentSaleProduct{}
	ok, err := m.Engine.Where("id=?", saleId).Get(info)
	if !ok || err != nil {
		return nil, err
	}
	return info, nil
}

// 通过售卖id 获取售卖商品记录
func (m *SaleModel) GetBaseNftCollectionConsignmentSaleProductByID(saleId string) (*models.NftCollectionConsignmentSaleProduct, error) {
	info := &models.NftCollectionConsignmentSaleProduct{}
	ok, err := m.Engine.Where("id=?", saleId).Get(info)
	if !ok || err != nil {
		return nil, err
	}
	return info, nil
}

// 通过售卖id 获取售卖商品记录
func (m *SaleModel) UnLockCollectionConsignmentSaleProductByID(saleId string) error {
	// 更新 table为已锁定
	_, err := m.Engine.Table(m.Product).Where("id = ? and is_lock =1", saleId).Update(map[string]interface{}{
		"is_lock": 0,
	})
	if err != nil {
		return err
	}
	return nil
}

func (m *SaleModel) UnLockConsignmentSaleProductByIDS(saleIds []int64) error {
	// 更新 table为已锁定
	_, err := m.Engine.Table(m.Product).Where("is_lock =1").In("id", saleIds).Update(map[string]interface{}{
		"is_lock": 0,
	})
	if err != nil {
		return err
	}
	return nil
}

// 通过售卖id 获取售卖商品记录
func (m *SaleModel) SaleOut(saleId string) error {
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
func (m *SaleModel) AutoLockCollectionConsignmentSaleProduct(itemId, userId string, walletId int) (*models.NftCollectionConsignmentSaleProduct, error) {
	var list []*models.NftCollectionConsignmentSaleProduct

	if walletId > 0 {
		if err := m.Engine.Where(fmt.Sprintf("item_id=? and sale_out=0 and is_lock =0 and owner_id !=? and wallet_ids = '[%d]'", walletId), itemId, userId).OrderBy("sale_price asc ").Limit(50).Find(&list); err != nil {
			return nil, err
		}

	} else {
		if err := m.Engine.Where("item_id=? and sale_out=0 and is_lock =0 and owner_id !=?", itemId, userId).OrderBy("sale_price asc ").Limit(50).Find(&list); err != nil {
			return nil, err
		}
	}

	var res *models.NftCollectionConsignmentSaleProduct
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

func (m *SaleModel) BulkPurchaseConsignmentSaleProduct(itemId, userId string, walletId, minPrice, maxPrice, count int) ([]*models.NftCollectionConsignmentSaleProduct, error) {
	var list []*models.NftCollectionConsignmentSaleProduct
	if err := m.Engine.Where(fmt.Sprintf("item_id=? and sale_out=0 and is_lock =0 and owner_id !=? and sale_price>=? and sale_price<=? and wallet_ids='[%d]'", walletId), itemId, userId, minPrice, maxPrice).OrderBy("sale_price asc ").Limit(500).Find(&list); err != nil {
		return nil, err
	}

	log.Log.Infof(m.Engine.LastSQL())

	res := make([]*models.NftCollectionConsignmentSaleProduct, 0)
	for i, _ := range list {
		product := list[i]
		// 更新 table为已锁定
		rowEffectNum, err := m.Engine.Table(m.Product).Where("id=? and is_lock =0", product.Id).Update(map[string]interface{}{
			"is_lock": 1,
		})
		if err != nil {
			continue
		}
		if rowEffectNum == 1 {
			res = append(res, product)

			if len(res) == count {
				break
			}
		}
	}

	return res, nil
}

// 获取寄售配置表
func (m *SaleModel) GetNftCollectionConsignmentSale(itemId string) (*models.NftCollectionConsignmentSale, error) {
	info := &models.NftCollectionConsignmentSale{}
	ok, err := m.Engine.Where("item_id=?", itemId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取购买的售卖数量
func (m *SaleModel) GetSaleCount(userId string, itemId string) (int64, error) {
	count, err := m.Engine.Join("left", "nf5_order_product", "nf5_order_product.order_id=nft_orders.order_id").Where("nft_orders.pay_status=2", userId, itemId).Count(new(models.NftOrderProduct))
	return count, err
}

func (m *SaleModel) GetConsignmentRecordById(id string) (*models.NftCollectionConsignmentSaleProduct, error) {
	info := &models.NftCollectionConsignmentSaleProduct{}
	ok, err := m.Engine.Where("id=?", id).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取用户寄售记录
func (m *SaleModel) GetUserConsignmentRecord(userId, itemId string, orderNum int) (*models.NftCollectionConsignmentSaleProduct, error) {
	info := &models.NftCollectionConsignmentSaleProduct{}
	ok, err := m.Engine.Where("owner_id=? AND item_id=? AND order_num=? AND sale_out=0", userId, itemId, orderNum).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 设置批量购买锁
func (m *SaleModel) SetBulkPurchaseLock(userId string) (bool, error) {
	rds := dao.NewRedisDao()
	key := rdskey.MakeKey(rdskey.BULK_PURCHASE_LOCK, userId)
	b, err := rds.SETNX(key)
	if err != nil {
		return false, err
	}

	if !b {
		return false, nil
	}

	return true, nil
}

// 设置锁过期时间
func (m *SaleModel) SetBulkPurchaseLockExpire(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.EXPIRE(rdskey.MakeKey(rdskey.BULK_PURCHASE_LOCK, userId), 15)
}

// 执行成功 删除锁
func (m *SaleModel) DelBulkPurchaseLock(userId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BULK_PURCHASE_LOCK, userId))
}

// 获取正在寄售藏品的铸造id
func (m *SaleModel) GetOnConsignmentByCondition(userId, itemId string, ownerType int) ([]string, error) {
	var ids []string
	if err := m.Engine.Table(&models.NftCollectionConsignmentSaleProduct{}).Cols("casting_id").Where("owner_id=? AND owner_type=? AND sale_out=0 AND item_id=?", userId, ownerType, itemId).Find(&ids); err != nil {
		return nil, err
	}

	return ids, nil
}
