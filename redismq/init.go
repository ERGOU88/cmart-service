package redismq

import (
	"cmart-service/server/redismq/achieve/event"
)

func InitRedisMq() {
	event.LoopPopStatEvent()
}

func InitOrderMq() {
	event.LoopOrderEvent()
}

func InitApplePayMq() {
	event.LoopAppPayEvent()
}

// 藏品铸造队列
func InitCastingMq() {
	event.LoopCastingEvent()
}

// InitAirDropMq 批量空投藏品
func InitAirDropMq() {
	event.LoopAirDropEvent() //藏品组合空投
}

func InitBlindBoxAirDropMq() {
	event.LoopBlindAirDropEvent() //盲盒组合空投
}

// 转赠券/电子券 异步生成队列
func InitGenCouponMq() {
	event.LoopGenCouponEvent()
}

// 批量空投卡券
func InitAirDropCouponMq() {
	event.LoopCouponAirDropEvent()
}

// 各类排行榜
func InitRankMq() {
	go func() {
		event.LoopRankEvent()
	}()
}

func InitSignal() {
	event.InitSignal()
}
