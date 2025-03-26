package main

import (
	"cmart-service/server/app/controller/cblindbox"
	"cmart-service/server/app/controller/csale"
	"cmart-service/server/job"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/paylianlian"
	mq "cmart-service/server/pulsarmq"
	"cmart-service/server/redismq"
	"flag"
	"fmt"
	"github.com/gin-gonic/gin"

	"cmart-service/server/app/config"
	"cmart-service/server/app/routers"
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/log/zap"
	"cmart-service/server/models/pprof"
	"cmart-service/server/util"
	//"cmart-service/server/redismq"
	//"cmart-service/server/redismq"
	"os"
	"os/signal"
	"syscall"
	//pp "github.com/gin-contrib/pprof"
	avataConf "cmart-service/server/tools/avata/config"
)

var (
	configFile = flag.String("c", "config/app_dev.yaml", "-c 配置文件")
)

// 配置
func setupConfig() error {
	flag.Parse()
	if err := config.Global.Load(*configFile); err != nil {
		fmt.Printf("Load config error %v\n", err)
		return err
	}

	if config.Global.Debug {
		fmt.Println(fmt.Sprintf("conf is %+v\n", config.Global))
	}

	return nil
}

// 日志
func setupLogger() {
	// 初始化日志
	log.Log = zap.InitZapLog(config.Global.Log.Path, config.Global.Log.ShowColor, config.Global.Log.Level)
	log.Log.Debug("setup log success")
}

// 初始化mysql
func setupMysql() {
	dao.AppEngine = dao.InitXorm(config.Global.Mysql.Main.Master, config.Global.Mysql.Main.LogPath, config.Global.Mode,
		config.Global.Mysql.Main.Slave, config.Global.Mysql.Main.MaxIdle, config.Global.Mysql.Main.MaxActive)
}

// 初始化redis
func setupRedis() {
	rdshost := fmt.Sprintf("%s:%d", config.Global.Redis.Main.Master.Ip, config.Global.Redis.Main.Master.Port)
	dao.InitRedis(rdshost, config.Global.RedisPassword)
}

// 性能监控
func setupPprof() {
	pprof.Start(config.Global.PprofAddr)
}

// 设置模式
func setupRunMode() {
	gin.SetMode(gin.DebugMode)
	if config.Global.Mode == string(consts.ModeTest) {
		gin.SetMode(gin.TestMode)
	}

	if config.Global.Mode == string(consts.ModeProd) {
		gin.SetMode(gin.ReleaseMode)
	}
}

// snow id
func setupSnowId() {
	util.InitSnowId()
}

func setUpBlockChain() {
	blockchain.Init(config.Global.BlockChainHost, config.Global.BlockChainAppId, config.Global.BlockChainAppKey)
}

// 初始化redis消息队列 [消费者]
func setupRedisMqConsumer() {
	//go redismq.InitRedisMq()

	//go redismq.InitApplePayMq()

	redismq.InitRankMq()
}

// pulsar消息队列 [消费者]
func setupPulsarMqConsumer() {
	mq.InitPushMq()
	mq.InitApplePayMq()
	mq.InitDisplaceMq()
	mq.InitTransferMq()
	//mq.InitOrderMq()
	mq.InitBulkPurchaseMq()
	//延迟分账消费者
	mq.InitHFDelayedAccountingMq()

}

// SIGHUP 终端控制进程结束(终端连接断开), 十进制：1
// SIGQUIT 用户发送QUIT字符(Ctrl+/)触发, 十进制值：3
// SIGTERM 结束程序(可以被捕获、阻塞或忽略), 十进制值：15
// SIGINT 用户发送INTR字符(Ctrl+C)触发, 十进制值：2
// SIGSTOP 停止进程(不能被捕获、阻塞或忽略), 十进制值：17,19,23
// register signals handler
func setupSignal() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		select {
		case <-sigChan:
			// 停止消费
			//nsq.Stop()
			// 停止生产
			//nsq.NsqProducer.Stop()
			log.Log.Info("system quit")
			os.Exit(0)
		}
	}()
}

// 任务列表
func setupJob() {
	/*----检测订单超时----*/
	go job.CheckOrder()
	/*----检测订单超时----*/

	/*----检测注销账号----*/
	go job.CheckUserAccount()
	/*----检测注销账号----*/

	/*----赠送1号藏品给馆藏----*/
	//go job.CollectionTransfer()
	/*----赠送1号藏品给馆藏----*/

	/*----优先购抽签任务----*/
	go job.DrawProcess()
	/*----优先购抽签任务----*/

	/*----执行nft销毁----*/
	go job.CollectionDestruction()
	/*----执行nft销毁----*/

	go job.DividerOrderTask()

	go job.DividerBulkPurchaseOrderTask()
	// 手续费分账给商户账户
	go job.DividerOrderForMerchant()

	go job.CheckCirculation()

	// 创建官方账号
	go job.CreateUser()
}

func setupAvataConf() {
	if err := avataConf.Init(config.Global.AvataConfPath); err != nil {
		panic(err)
	}
}

func setupPayLianLian() {
	client, err := paylianlian.NewLianLianPay(config.Global.PayLianLian.OidPartner, config.Global.PayLianLian.PrivateKey,
		config.Global.PayLianLian.PublicKey, config.Global.PayLianLian.Debug, config.Global.PayLianLian.IsProd)
	if client == nil || err != nil {
		panic(err)
	}
}

func init() {
	// 配置
	if err := setupConfig(); err != nil {
		panic(err)
	}

	// 日志
	setupLogger()
	// mysql
	setupMysql()
	// redis
	setupRedis()
	// 性能监控
	//setupPprof()
	// snow id
	setupSnowId()
	// 设置运行模式
	//setupRunMode()
	// 区块链
	//setUpBlockChain()
	// 初始化链配置
	setupAvataConf()
	// 初始化连连支付
	//setupPayLianLian()

	// 初始化redis消息队列 [消费者]
	//setupRedisMqConsumer()
	// 初始化pulsar消息队列 [消费者]
	setupPulsarMqConsumer()
	// 初始化redis消息队列 [消费者]
	setupRedisMqConsumer()
	// 本地运行时 不执行定时任务
	if config.Global.Mode != string(consts.ModeLocal) {
		// 任务
		setupJob()
	}
	//go job.DividerOrderTask()
	// register signals handler
	setupSignal()
}

// @title Animeta
// @version 1.0
func main() {
	gin.SetMode(gin.DebugMode)
	// 启动服务
	engine := gin.New()
	//pp.Register(engine)
	routers.InitRouters(engine)
	// 跑二级售卖列表数据
	go csale.NewSaleModule().RunSaleCollectionListTask()
	// 二级售卖盲盒列表数据
	go cblindbox.NewBlindBoxModule().RunSaleBlindBoxListTask()
	//go csale.NewSaleModule().RunDivideOrderTask()
	if err := engine.Run(config.Global.PublicAddr); err != nil {
		fmt.Printf("engine.Run err:%v", err)
		return
	}
}
