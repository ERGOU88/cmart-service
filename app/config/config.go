package config

import (
	"errors"
	"fmt"
	"github.com/spf13/viper"
)

type Address struct {
	Ip   string
	Port int
}

type Addresses []Address

type MysqlType struct {
	Master    string
	Slave     []string
	MaxIdle   int
	MaxActive int
	LogPath   string
}

type RedisOption struct {
	DBId      int
	Name      string
	MaxIdle   int
	MaxActive int
}

type RedisType struct {
	Master  Address
	Slave   Addresses
	Options []RedisOption
}

type Config struct {
	// 公网服务
	PublicAddr string
	// 性能监控地址
	PprofAddr string
	// 开发（dev）、测试(test)、生产(prod)
	Mode string
	// 开放平台appid
	WechatAppid string
	// 开放平台secret
	WechatSecret string
	// nsq地址
	NsqAddr string
	// amqp dsn
	AmqpDsn string
	// 静态页
	StaticDomain string
	// 日志
	Log struct {
		Path      string
		Level     int
		ShowColor bool
	}

	// mysql
	Mysql struct {
		Main  MysqlType
		Venue MysqlType
	}

	// redis连接
	Redis struct {
		// 主服务
		Main RedisType
	}

	RedisPassword                      string
	WechatNotifyUrl                    string
	WechatRefundNotify                 string
	AlipayNotifyUrl                    string
	AlipayQuitUrl                      string
	AlipayReturnUrl                    string
	EpayNotifyUrl                      string
	EpayReturnUrl                      string
	AppleLinkPath                      string
	CertFilePath                       string
	KeyFilePath                        string
	Pkcs12FilePath                     string
	TencentImAppId                     int
	TencentImSecret                    string
	TencentImIdentifier                string
	ShareUrl                           string
	SeriesShareUrl                     string
	CollectionShareUrl                 string
	BlockChainQueryUrl                 string
	CustomerServiceUrl                 string
	PulsarServiceUrl                   string
	PulsarAuthentication               string
	PulsarPushTopic                    string
	PulsarPushTopicName                string
	PulsarOrderTopic                   string
	PulsarOrderTopicName               string
	PulsarApplePayTopic                string
	PulsarApplePayTopicName            string
	PulsarDisplaceTopic                string
	PulsarDisplaceTopicName            string
	PulsarBulkPurchaseTopic            string
	PulsarBulkPurchaseTopicName        string
	PulsarTransferTopic                string
	PulsarTransferTopicName            string
	PulsarHFDelayedAccountingTopic     string //汇付延迟分账
	PulsarHFDelayedAccountingTopicName string //汇付延迟分账
	GiftDurationLimit                  int
	AppointmentPushDuration            int
	BlockChainHost                     string
	BlockChainAppId                    string
	BlockChainAppKey                   string
	BlockChainDevUserHash              string
	BlockChainDevSecret                string
	BlockChainSysUserHash              string
	BlockChainClassId                  string
	BlockChainSysSecret                string
	HomePageUrl                        string
	MuseumDetailUrl                    string
	CanReqBlockChain                   bool
	CanSend                            bool
	DbLogPath                          string
	AssistanceUrl                      string
	ModelUrl                           string
	CollectionDetail                   string
	TransferRuleUrl                    string
	CashierUrl                         string
	WxCorpId                           string
	WxCustomerSvcUrl                   string
	AvataConfPath                      string
	PromotionUrl                       string
	WithdrawalUrl                      string
	AddBankCard                        string
	InvitationDetailUrl                string
	CollectionRankingUrl               string
	InformationDetailUrl               string
	LotteryUrl                         string
	DrawUrl                            string
	AppleReviewVer                     string

	PayLianLian struct {
		OidPartner string
		PublicKey  string
		PrivateKey string
		Notifyurl  string
		Debug      string
		IsProd     bool
	}

	SandePay struct {
		Mid                     string
		PublicKey               string
		PrivateKey              string
		FrontNotifyUrl          string
		NotifyUrl               string
		IsProd                  bool
		PayNotifyUrl            string
		PayConsignmentNotifyUrl string
		PayFrontUrl             string
		PayPublicKey            string
		AliNotifyUrl            string
		AliReturnUrl            string
	}

	YopPay struct {
		Mid             string
		AppId           string
		PrivateKey      string
		PublicKey       string
		WalletNotifyUrl string
		WalletReturnUrl string
		PayNotifyUrl    string
		PayFrontUrl     string
		CSNotifyUrl     string //结算回调
	}

	Debug           bool
	ZhiTanSecretKey string //智探密钥
	HuiFu           struct {
		Host             string //请求域名
		MerCustID        string //商户号
		PfxFileName      string //pfx证书路径
		PfxPass          string //pfx密码
		CertFile         string //解密证书
		OpenWalletNotify string //钱包开通回调地址
		OpenWalletReturn string //钱包开通跳转地址
		PayNotify        string //支付回调地址
		PayFrontUrl      string //支付同步跳转地址
		MerchantCustId   string //商户客户号
		MerchantAcctId   string //商户账户
	}
}

var Global Config

func (c *Config) Load(confFile string) error {
	// 实例
	v := viper.New()
	// 设置配置文件
	v.SetConfigFile(confFile)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return errors.New("no such config file")
		}

		return err
	}

	if err := v.Unmarshal(&Global); err != nil {
		fmt.Printf("unmarshal err:%s", err)
		return err
	}

	return nil
}
