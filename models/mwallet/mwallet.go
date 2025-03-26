package mwallet

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"fmt"
	"github.com/go-xorm/xorm"
)

type WalletModel struct {
	Engine *xorm.Session
}

func NewWalletModel(engine *xorm.Session) *WalletModel {
	return &WalletModel{
		Engine: engine,
	}
}

type WalletInfo struct {
	Id            int    `json:"id" xorm:"not null pk autoincr comment('主键id') INT(10)"`
	Title         string `json:"title" xorm:"not null default '' comment('名称') VARCHAR(255)"`
	Icon          string `json:"icon" xorm:"not null default '' comment('icon') VARCHAR(255)"`
	Background    string `json:"background" xorm:"not null default '' comment('背景') VARCHAR(255)"`
	Status        int    `json:"status" xorm:"not null default 0 comment('状态 0 可用，1禁用') TINYINT(4)"`
	Sort          int    `json:"sort" xorm:"not null default 0 comment('排序') TINYINT(4)"`
	Desc          string `json:"desc" xorm:"not null default '' comment('描述') VARCHAR(255)"`
	BindStatus    int    `json:"bind_status" xorm:"-"` // 0 未绑定 1 已绑定
	AvailableBal  string `json:"availableBal"`         // 可用余额
	FrozenBal     string `json:"frozenBal"`            // 冻结余额
	AccountStatus string `json:"accountStatus"`        // 00：正常 01：冻结 09：销户
	Identifier    string `json:"identifier" xorm:"comment('钱包标识') VARCHAR(255)"`
}

func (m *WalletModel) GetWalletList() ([]*WalletInfo, error) {
	var list []*WalletInfo
	if err := m.Engine.Table(&models.WalletDetail{}).Desc("sort").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *WalletModel) GetWalletById(walletId string) (*models.WalletDetail, error) {
	info := &models.WalletDetail{}
	ok, err := m.Engine.Where("id=?", walletId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

type WalletNames struct {
	Title string `json:"title"`
}

func (m *WalletModel) GetWalletByIds(walletIds []int) ([]string, error) {
	var list []string
	if err := m.Engine.Table(&models.WalletDetail{}).Cols("title").In("id", walletIds).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *WalletModel) GetWalletByIdentify(identify string) (*models.WalletDetail, error) {
	info := &models.WalletDetail{}
	ok, err := m.Engine.Where("identifier=?", identify).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 存储杉德开通云账户的地址
func (m *WalletModel) RecordSetWalletToRds(orderId, openUrl string) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.OPEN_WALLET_URL, orderId), rdskey.KEY_EXPIRE_MIN*6, openUrl)
}

func (m *WalletModel) GenSandBizUserNo(userId string) (string, error) {
	rds := dao.NewRedisDao()
	num, err := rds.INCRBY(rdskey.MakeKey(rdskey.INCR_SAND_USER_NO, userId), 1)
	if err != nil {
		return userId, err
	}

	return fmt.Sprintf("%s_%d", userId, num), nil
}

func (m *WalletModel) GenSandOrderNo(orderNo string) (string, error) {
	rds := dao.NewRedisDao()
	num, err := rds.INCRBY(rdskey.INCR_SAND_ORDER_NO, 1)
	if err != nil {
		return orderNo, err
	}

	return fmt.Sprintf("%s_%d", orderNo, num), nil
}

// 记录用户杉德云账户事件
func (m *WalletModel) AddSandeAccountEvent(event *models.SandeAccountEvents) (int64, error) {
	return m.Engine.InsertOne(event)
}

// 记录用户易宝云账户事件
func (m *WalletModel) AddYopAccountEvent(event *models.YopAccountEvents) (int64, error) {
	return m.Engine.InsertOne(event)
}

// 记录用户汇付云账户事件
func (m *WalletModel) AddHuiFuAccountEvent(event *models.HuifuAccountEvents) (int64, error) {
	return m.Engine.InsertOne(event)
}

// 记录用户绑定的钱包
func (m *WalletModel) RecordUserBindWallet(info *models.UserBindWallet) (int64, error) {
	return m.Engine.InsertOne(info)
}

func (m *WalletModel) UpdateUserBindWallet(cols string, info *models.UserBindWallet) (int64, error) {
	return m.Engine.Where("id=?", info.Id).Cols(cols).Limit(1).Update(info)
}

func (m *WalletModel) GetUserBindWalletByCondition(condition string) (*models.UserBindWallet, error) {
	info := &models.UserBindWallet{}
	ok, err := m.Engine.Where(condition).Desc("id").Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 存储杉德支付链接
func (m *WalletModel) SaveSandePayUrl(orderId, payUrl string) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.SANDE_PAY_URL, orderId), consts.PAYMENT_DURATION, payUrl)
}

// 存储易宝支付链接
func (m *WalletModel) SaveYopPayUrl(orderId, payUrl string) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.YOP_PAY_URL, orderId), consts.PAYMENT_DURATION, payUrl)
}

// 获取杉德支付链接
func (m *WalletModel) GetSandePayUrl(orderId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.SANDE_PAY_URL, orderId))
}

func (m *WalletModel) GetSandeTransUrl(orderId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.SANDE_TRANS_URL, orderId))
}
func (m *WalletModel) SaveSandeTransUrl(orderId, payUrl string) error {
	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.SANDE_TRANS_URL, orderId), consts.PAYMENT_DURATION, payUrl)
}

// 获取杉德支付链接
func (m *WalletModel) GetYopPayUrl(orderId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.Get(rdskey.MakeKey(rdskey.YOP_PAY_URL, orderId))
}

// 记录用户每日开通钱包次数
func (m *WalletModel) RecordOpenWalletTimes(uid, dt string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.OPEN_WALLET_TIMES, uid, dt), 1)
}

// 获取用户每日开通钱包次数
func (m *WalletModel) GetOpenWalletTimes(uid, dt string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.OPEN_WALLET_TIMES, uid, dt))
}
