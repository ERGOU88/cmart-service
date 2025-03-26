package protocol

import "time"

// 事件
// EventType 事件类型
// 1001  系统类
// 1101  活动类
// 1201  预约藏品
// 1301  购买藏品
// 1401  转赠藏品
// 1501  空投藏品
// 1601  优先购中签
type Event struct {
	UserId    string `json:"user_id"` // 用户id
	EventType int32  `json:"eventType"`
	Ts        int    `json:"ts"` // 发送时间
	Data      []byte `json:"data"`
	ProcessTm int    `json:"process_tm"` // 处理时间
	MsgId     int64  `json:"msg_id"`     // 消息id
}

// 预约藏品事件
type AppointmentEvent struct {
	ItemId   string `json:"item_id"`   // 藏品id
	SaleTime int    `json:"sale_time"` // 发售时间
}

// 购买藏品事件
type PurchasedEvent struct {
	ItemId string `json:"item_id"` // 藏品id
}

// system notify
type PushSystemNotifyEvent struct {
	Content string `json:"content"`
	MsgType int32  `json:"msg_type"`
}

// 转赠/赠送/空投藏品事件
type TransferEvent struct {
	UserInfo   string `json:"user_info"`    // 用户间转赠 使用转赠人hash地址  系统赠送/系统空投 则默认为Animeta
	ItemId     string `json:"item_id"`      // 藏品id
	ToUserHash string `json:"to_user_hash"` // 被转赠人hash地址
	ActionName string `json:"action_name"`  // 行为 转赠/赠送/空投
	MsgType    int    `json:"msg_type"`     //
}

// 铸造藏品事件
type CastingEvent struct {
	ItemId        string `json:"item_id"`        // 藏品id
	TotalStock    int    `json:"total_stock"`    // 总发行量
	Stock         int    `json:"stock"`          // 总发售量
	ReserveSystem int    `json:"reserve_system"` // 预留给系统
	ReserveSh     int    `json:"reserve_sh"`     // 预留给上博
}

// 下单事件
type PlaceOrderEvent struct {
	ItemId string `json:"item_id"` // 藏品id
	UserId string `json:"user_id"` // 用户id
}

// 苹果支付事件（校验票据）
type ApplePayEvent struct {
	Mode          string `json:"mode"`
	UserId        string `json:"user_id"`
	OrderId       string `json:"order_id"`
	ProductId     string `json:"product_id"`
	TransactionId string `json:"transaction_id"`
	Receipt       string `json:"receipt"`
}

// 藏品优先购中签事件
type WinLotteryEvent struct {
	ItemId   string `json:"item_id"`   // 藏品id
	SaleTime int    `json:"sale_time"` // 发售时间
}

// 广播消息事件 (预约、发售等)
type BroadcastMsgEvent struct {
	ItemId   string `json:"item_id"`   // 藏品id
	Mode     string `json:"mode"`      // 运行环境
	SendUser string `json:"send_user"` // 发送人
}

// 置换事件
type PushDisPlaceEvent struct {
	RelateId   string `json:"relate_id"`   // 藏品/抽奖券/抽签券id
	UserId     string `json:"user_id"`     // 用户id
	RelateType int    `json:"relate_type"` // 关联类型 0 藏品 1 抽奖券 2 抽签券
	Id         int    `json:"id"`          // result_record表id
}

type BulkPurchaseEvent struct {
	OrderId string `json:"order_id"`
}

// OrderLockEvent 锁单事件
type OrderLockEvent struct {
	ItemID      string `json:"itemId"`
	UserID      string `json:"userId"`
	UserMobile  string `json:"userMobile"`
	OrderLockID int64  `json:"orderLockId"`
}

// OrderLockTimeoutEvent 锁单事件
type OrderLockTimeoutEvent struct {
	OrderId     string `json:"orderId"`
	ItemId      string `json:"itemId"`
	LockOrderId int64  `json:"lockOrderId"`
	UserID      string `json:"userId"` //买家userid
}

type BlindBoxCastingEvent struct {
	BlindId       string `json:"blind_id"`
	TotalStock    int    `json:"total_stock"`    // 总发行量
	Stock         int    `json:"stock"`          // 总发售量
	ReserveSystem int    `json:"reserve_system"` // 预留给系统
	ReserveSh     int    `json:"reserve_sh"`     // 预留给上博
}

// 异步转让
type PushTransferEvent struct {
	RelateId   string `json:"relate_id"`   // 藏品/抽奖券/抽签券id
	UserId     string `json:"user_id"`     // 用户id
	RelateType int    `json:"relate_type"` // 关联类型 0 藏品 1 抽奖券 2 抽签券
	Id         int    `json:"id"`          // winning_result表id
}

// PushHFDelayedAccountingEvent 汇付延迟分账
type PushHFDelayedAccountingEvent struct {
	OrderId string    `json:"orderId"`
	TradeNo string    `json:"tradeNo"` //平台唯一订单号
	Amount  int       `json:"amount"`
	UserId  string    `json:"userId"`  //买家id
	OwnerId string    `json:"ownerId"` //卖家id
	PayTime time.Time `json:"payTime"`
}
