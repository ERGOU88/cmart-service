package consts

// 事件
// EventType 事件类型
// 1001  系统类
// 1101  活动类
// 1201  预约藏品
// 1301  购买藏品
// 1401  系统赠送/用户间转赠藏品
// 1501  系统空投藏品
// 1601  优先购中签
// 1701  用户实名认证
// 1801  用户注册
// 1901  预约广播
// 2001  发售广播

const (
	EVENT_SYSTEM                 = 1001
	EVENT_ACTIVITY               = 1101
	EVENT_APPOINTMENT_COLLECTION = 1201
	EVENT_APPOINTMENT_BLINDBOX   = 1202
	EVENT_PURCHASED_COLLECTION   = 1301
	EVENT_TRANSFER_COLLECTION    = 1401
	EVENT_PARADROP_COLLECTION    = 1501
	EVENT_WIN_LOTTERY            = 1601
	EVENT_USER_REAL_AUTH         = 1701
	EVENT_USER_REGISTER          = 1801
	EVENT_APPONTMENT_BROADCAST   = 1901
	EVENT_SALE_BROADCAST         = 2001
	EVENT_SYNTHESIS_COLLECTION   = 2002
	EVENT_ORDER_LOCK             = 2002
	EVENT_ORDER_LOCK_CANCEL      = 2003

	EVEMT_PURCHASE_BLIND_BOX = 2004

	EVENT_APPONTMENT_BROADCAST_BOX = 2005
	EVENT_SALE_BROADCAST_BOX       = 2006

	EVENT_INVITE_RANK     = 2101
	EVENT_POINT_RANK      = 2201
	EVENT_LUCKY_RANK      = 2301
	EVENT_COLLECTION_RANK = 2401
	EVENT_PROXY_INVITE    = 2501

	EVENT_BLINDCASTING_RANK = 2601

	EVENT_TRANSFER_BLINDBOX = 2701 //2701  系统赠送/用户转增盲盒
	EVENT_PARADROP_BLINDBOX = 2801 // 2801  系统空投盲盒
)

const (
	// 事件消息
	EVENT_TOPIC = "event-topic"
)

const (
	EVENT_EXCHANGE_NAME = "event-exchange"
	EVENT_QUEUE         = "event-queue"
	EVENT_ROUTING_KEY   = "event-routing"
)

// direct交换器，匹配规则为：如果路由键匹配，消息就被投送到相关的队列
// fanout交换器中没有路由键的概念，会把消息发送到所有绑定在此交换器上面的队列中。
// topic交换器采用模糊匹配路由键的原则进行转发消息到队列中
const (
	EXCHANGE_DIRECT = "direct"
	EXCHANGE_FANOUT = "fanout"
	EXCHANGE_TOPIC  = "topic"
)
