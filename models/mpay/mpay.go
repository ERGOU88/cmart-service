package mpay

import (
	"cmart-service/server/models"
	"cmart-service/server/models/morder"
	"github.com/go-xorm/xorm"
	"time"
)

type PayModel struct {
	Engine     *xorm.Session
	PayChannel *models.NftPaymentChannel
}

// 支付请求参数
type PayReqParam struct {
	PayType  int    `json:"pay_type"` // 1 支付宝 2 微信 3 苹果内购
	OrderId  string `json:"order_id"` // 订单id
	UserId   string
	Platform int // 0 app  1 小程序 2 h5
	Subject  string
	Amount   int
	CreateAt int
	OpenId   string

	CardNo           string
	IdNo             string
	Telephone        string
	RealName         string
	ProductType      int               // 商品类型 0一级市场商品类型  1二级市场寄售商品
	SalerAccountType int               `json:"salerAccountType" xorm:"-"` //'账号类型 0 普通用户 1 官方账号 2 发行商'
	Extra            *morder.OrderResp `json:"extra" xorm:"-"`
}

func NewPayModel(engine *xorm.Session) *PayModel {
	return &PayModel{
		Engine:     engine,
		PayChannel: new(models.NftPaymentChannel),
	}
}

// 通过id和状态获取支付渠道配置
func (m *PayModel) GetPaymentChannel(payChannelId int) (bool, error) {
	m.PayChannel = new(models.NftPaymentChannel)
	return m.Engine.Where("status=0 AND id=?", payChannelId).Get(m.PayChannel)
}

// 通过id获取支付渠道配置
func (m *PayModel) GetPaymentChannelById(payChannelId int) (bool, error) {
	m.PayChannel = new(models.NftPaymentChannel)
	return m.Engine.Where("id=?", payChannelId).Get(m.PayChannel)
}

// 获取苹果内购交易记录
func (m *PayModel) GetApplePayTransaction(transactionId string) (*models.ApplePayTranscation, error) {
	info := new(models.ApplePayTranscation)
	ok, err := m.Engine.Where("transaction_id=?", transactionId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 添加苹果内购交易记录
func (m *PayModel) AddApplePayTransaction(info *models.ApplePayTranscation) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 更新苹果内购处理状态 1 为已处理
func (m *PayModel) UpdateApplePayTransactionStatus(info *models.ApplePayTranscation) (int64, error) {
	return m.Engine.Where("id=?", info.Id).Update(info)
}

type PayChannel struct {
	Id         int    `json:"id" xorm:"not null pk autoincr INT(10)"`
	Title      string `json:"title" xorm:"comment('名称') VARCHAR(255)"`
	Icon       string `json:"icon" xorm:"comment('icon') VARCHAR(255)"`
	Background string `json:"background" xorm:"VARCHAR(255)"`
	Status     int    `json:"status" xorm:"comment('状态 0 可用，1禁用') TINYINT(4)"`
	Desc       string `json:"desc" xorm:"VARCHAR(255)"`
	Identifier string `json:"identifier" xorm:"comment('支付渠道标识') VARCHAR(255)"`
	CreateAt   int    `json:"create_at" xorm:"INT(11)"`
	UpdateAt   int    `json:"update_at" xorm:"INT(11)"`
}

// 获取可用的支付通道
func (m *PayModel) GetPayChannelList() ([]*PayChannel, error) {
	var list []*PayChannel
	if err := m.Engine.Table(&models.NftPaymentChannel{}).Desc("sort").Where("status=0").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

type PayChannelDetail struct {
	Id         int    `json:"id" xorm:"not null pk autoincr INT(10)"`
	Title      string `json:"title" xorm:"comment('名称') VARCHAR(255)"`
	Icon       string `json:"icon" xorm:"comment('icon') VARCHAR(255)"`
	Background string `json:"background" xorm:"VARCHAR(255)"`
	Status     int    `json:"status" xorm:"comment('状态 0 可用，1禁用') TINYINT(4)"`
	Desc       string `json:"desc" xorm:"VARCHAR(255)"`
	Identifier string `json:"identifier" xorm:"comment('支付渠道标识') VARCHAR(255)"`
	CreateAt   int    `json:"create_at" xorm:"INT(11)"`
	UpdateAt   int    `json:"update_at" xorm:"INT(11)"`
}

// 获取支付通道列表
func (m *PayModel) GetPayChannelDetailList() ([]*PayChannelDetail, error) {
	var list []*PayChannelDetail
	if err := m.Engine.Table(&models.NftPaymentChannel{}).Where("id != 1001 AND id != 1002").Desc("sort").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *PayModel) AddPayChannel(info *models.NftPaymentChannel) (int64, error) {
	return m.Engine.InsertOne(info)
}

func (m *PayModel) UpdatePayChannel(info *models.NftPaymentChannel) (int64, error) {
	return m.Engine.Where("id=?", info.Id).Update(info)
}

type SetPayFeeRateParam struct {
	Rate int `json:"rate" binding:"required"`
}

// 扩大10000倍 例如10.05% = 1005
func (m *PayModel) SetAllPayChannelRate(rate int) (int64, error) {
	return m.Engine.Update(&models.NftPaymentChannel{
		UpdateAt: int(time.Now().Unix()),
		Rate:     rate,
	})
}

// 获取最大的通道费率
func (m *PayModel) GetMaxPayFeeRateByChannel() (int, error) {
	info := &models.NftPaymentChannel{}
	sql := "SELECT * FROM nft_payment_channel WHERE 1=1 ORDER BY rate DESC LIMIT 1"
	ok, err := m.Engine.SQL(sql).Get(info)
	if !ok || err != nil {
		return 0, err
	}

	return info.Rate, nil
}
