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
	// 文件地址
	FileAddr string
	// amqp dsn
	AmqpDsn string
	// redis密码
	RedisPassword string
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

	SandePay struct {
		Mid            string
		PublicKey      string
		PrivateKey     string
		FrontNotifyUrl string
		NotifyUrl      string
		IsProd         bool
		PayNotifyUrl   string
		PayFrontUrl    string
		PayPublicKey   string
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

	TencentImAppId                  int
	TencentImSecret                 string
	TencentImIdentifier             string
	BlockChainHost                  string
	BlockChainAppId                 string
	BlockChainAppKey                string
	BlockChainDevUserHash           string
	BlockChainDevSecret             string
	BlockChainSysUserHash           string
	BlockChainSysSecret             string
	BlockChainClassId               string
	PulsarServiceUrl                string
	PulsarAuthentication            string
	PulsarCastingTopic              string
	PulsarCastingTopicName          string
	PulsarPushTopic                 string
	PulsarPushTopicName             string
	PulsarOrderLockTopic            string //锁单队列地址
	PulsarOrderLockTopicName        string //锁单队列名称
	PulsarOrderLockReleaseTopic     string //锁单释放队列地址
	PulsarOrderLockReleaseTopicName string //锁单释放队列名称
	PulsarBlindBoxTopic             string //盲盒铸造队列
	PulsarBlindBoxTopicName         string //盲盒铸造队列名称
	CanReqBlockChain                bool
	LdapHost                        string
	LdapPort                        int
	AvataConfPath                   string
	GiftDurationLimit               int
	Debug                           bool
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
