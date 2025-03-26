package main

import (
	"cmart-service/server/backend/config"
	"cmart-service/server/backend/routers"
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/consts"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/job"
	"cmart-service/server/log/zap"
	"cmart-service/server/models/blockchain"
	"cmart-service/server/models/pprof"
	mq "cmart-service/server/pulsarmq"
	"cmart-service/server/pulsarmq/achieve/event"
	avataConf "cmart-service/server/tools/avata/config"
	"flag"
	"fmt"
	"github.com/garyburd/redigo/redis"
	"github.com/gin-gonic/gin"
	"os"
	"os/signal"
	"syscall"
	"time"
	//mq "cmart-service/server/pulsarmq"
	"cmart-service/server/redismq"

	//mq "cmart-service/server/pulsarmq"
	//"cmart-service/server/redismq"

	//"cmart-service/server/redismq"
	//mq "cmart-service/server/pulsarmq"
	"cmart-service/server/util"
)

var (
	configFile = flag.String("c", "config/backend_dev.yaml", "-c 配置文件")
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

// 初始化redis消息队列 [消费者]
func setupRedisMqConsumer() {
	// 铸造队列消费者
	go redismq.InitCastingMq()
	//go mq.InitCastingMq()
	//盲盒铸造消费队列
	go mq.InitBlindBoxCastingMq()
	// 异步空投藏品消费者
	go redismq.InitAirDropMq()
	// 异步空投盲盒消费者
	go redismq.InitBlindBoxAirDropMq()
	// 转赠券/电子券 异步生成队列
	go redismq.InitGenCouponMq()
	// 批量空投卡券
	go redismq.InitAirDropCouponMq()

	go redismq.InitSignal()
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

// 初始化藏品itemId
func setupItemId() {
	rds := dao.NewRedisDao()
	if _, err := rds.GetInt(rdskey.COLLECTION_ITEM_ID); err != nil && err == redis.ErrNil {
		rds.Set(rdskey.COLLECTION_ITEM_ID, 21000)
		return
	}
}

// snow id
func setupSnowId() {
	util.InitSnowId()
}

func setUpBlockChain() {
	blockchain.Init(config.Global.BlockChainHost, config.Global.BlockChainAppId, config.Global.BlockChainAppKey)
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
			time.Sleep(500 * time.Millisecond)
			fmt.Println("system quit")
			os.Exit(0)
		}
	}()
}

// 任务列表
func setupJob() {
	/*----同步藏品销量----*/
	go job.CheckCollection()
	/*----同步藏品销量----*/

	/*----检测管理后台定时推送 是否已发送----*/
	go job.CheckTimedNotify()
	/*----检测管理后台定时推送 是否已发送----*/

	go job.CheckCasting()

	go job.CheckTransfer()

	go job.DivideBack()
	// 创建官方账号
	//go job.CreateUser()
}

func setupAvataConf() {
	if err := avataConf.Init(config.Global.AvataConfPath); err != nil {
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
	setupRunMode()
	// 区块链
	//setUpBlockChain()
	// 区块链
	setupAvataConf()
	// 初始化藏品itemId
	setupItemId()
	// redis队列消费者
	setupRedisMqConsumer()

	if config.Global.Mode != string(consts.ModeLocal) {
		// 任务
		setupJob()
	}

	// register signals handler
	setupSignal()

	//setupJob()
	//初始化锁单消费队列
	event.InitLockOrderMq()
}

// @title 海上博物（后台）
// @version 1.0
func main() {
	gin.SetMode(gin.DebugMode)
	// 启动服务
	engine := gin.New()
	routers.InitRouters(engine)
	if err := engine.Run(config.Global.PublicAddr); err != nil {
		fmt.Printf("engine.Run err:%v", err)
		return
	}
}
