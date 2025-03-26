package redismq

import (
	"cmart-service/server/global/app/log"
	"cmart-service/server/pulsarmq/achieve/event"
)

// 藏品铸造消息队列
func InitCastingMq() {
	if err := event.CastingEvent(); err != nil {
		log.Log.Errorf("pulsar_trace: castingEvent fail, err:%s", err)
	}
	//event.InitSignal()
}

// InitBlindBoxCastingMq 盲盒铸造消费队列
func InitBlindBoxCastingMq() {
	if err := event.BlindBoxCastingEvent(); err != nil {
		log.Log.Errorf("pulsar_trace: castingEvent fail, err:%s", err)
	}
}

// 推送/短信 消息队列
func InitPushMq() {
	for i := 0; i < 6; i++ {
		go func() {
			if err := event.ConnectEventConsumer(); err != nil {
				log.Log.Errorf("pulsar_trace: connectEventConsumer fail, err:%s", err)
			}
		}()
	}
	//event.InitSignal()
}

// 订单异步处理 消息队列
func InitOrderMq() {
	for i := 0; i < 4; i++ {
		go func() {
			if err := event.OrderEvent(); err != nil {
				log.Log.Errorf("pulsar_trace: orderEvent fail, err:%s", err)
			}
		}()
	}

	//event.InitSignal()
}

// 校验苹果支付票据 消息队列
func InitApplePayMq() {
	for i := 0; i < 6; i++ {
		go func() {
			if err := event.ApplePayEvent(); err != nil {
				log.Log.Errorf("pulsar_trace: applePayEvent fail, err:%s", err)
			}
		}()
	}
	//event.InitSignal()
}

// 置换发放消息队列
func InitDisplaceMq() {
	for i := 0; i < 3; i++ {
		go func() {
			if err := event.DisplaceEventConsumer(); err != nil {
				log.Log.Errorf("pulsar_trace: displace event consumer fail, err:%s", err)
			}
		}()
	}
}

// 初始化批量购买队列
func InitBulkPurchaseMq() {
	go func() {
		if err := event.BulkPurchaseEventConsumer(); err != nil {
			log.Log.Errorf("pulsar_trace: bulk purchase event consumer fail, err:%s", err)
		}
	}()
}

func InitTransferMq() {
	for i := 0; i < 2; i++ {
		go func() {
			if err := event.TransferEventConsumer(); err != nil {
				log.Log.Errorf("pulsar_trace: transfer event consumer fail, err:%s", err)
			}
		}()
	}
}

// InitHFDelayedAccountingMq 汇付延迟分账消费队列
func InitHFDelayedAccountingMq() {
	go func() {
		if err := event.HFDelayedAccountingEventConsumer(); err != nil {
			log.Log.Errorf("pulsar_trace: transfer event consumer fail, err:%s", err)
		}
	}()
}
