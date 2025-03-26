package protocol

import "time"

// 事件
// EventType 事件类型
// 1001  系统类
// 1101  活动类
// 1201  预约藏品
// 1301  购买藏品
// 1401  转赠藏品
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

// 转赠藏品事件
type TransferEvent struct {
	UserHash   string `json:"user_hash"`    // 转赠人hash地址
	ItemId     string `json:"item_id"`      // 藏品id
	ToUserHash string `json:"to_user_hash"` // 被转赠人hash地址
	ActionName string `json:"action_name"`  // 行为 转赠/赠送/空投
}

// 铸造藏品事件
type CastingEvent struct {
	ItemId        string `json:"item_id"`        // 藏品id
	TotalStock    int    `json:"total_stock"`    // 总发行量
	Stock         int    `json:"stock"`          // 总发售量
	ReserveSystem int    `json:"reserve_system"` // 预留给系统
	ReserveSh     int    `json:"reserve_sh"`     // 预留给上博
	OrderNum      int    `json:"orderNum"`       // 编号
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

// AirDropEvent 空投事件
type AirDropEvent struct {
	ItemId           string `json:"item_id"` // 藏品id
	ToItemId         string `json:"to_item_id"`
	MobileNum        string `json:"mobile_num"` // 手机号
	UserId           string `json:"user_id"`
	TotalNum         int    `json:"total_num"`
	Xid              int64  `json:"xid"`
	Status           bool   `json:"status"`
	SysId            string `json:"sys_id"`
	UserName         string `json:"user_name"`
	RoleName         string `json:"role_name"`
	IsNew            bool   `json:"is_new"`
	OpertionUniqueId string `json:"opertion_unique_id"`
}

// BlindAirDropEvent 盲盒空投事件
type BlindAirDropEvent struct {
	BlindId          string `json:"blind_id"` // 藏品id
	ToBlindId        string `json:"to_item_id"`
	MobileNum        string `json:"mobile_num"` // 手机号
	UserId           string `json:"user_id"`
	TotalNum         int    `json:"total_num"`
	Xid              int64  `json:"xid"`
	Status           bool   `json:"status"`
	SysId            string `json:"sys_id"`
	UserName         string `json:"user_name"`
	RoleName         string `json:"role_name"`
	IsNew            bool   `json:"is_new"`
	OpertionUniqueId string `json:"opertion_unique_id"`
}

// 用户注册事件
type UserRegEvent struct {
	ChannelId string `json:"channel_id"` // 渠道id
	RegMethod int32  `json:"reg_method"` // 1 短信注册 2 一键登录
}

// 生成转赠券/电子券事件
type GenCouponEvent struct {
	CurNum     int    `json:"cur_num"`
	BatchId    int    `json:"batch_id"`    // 券批次id
	Quota      int    `json:"quota"`       // 配额
	CouponType int    `json:"coupon_type"` // 券类型 0 转赠券 1 电子券
	CouponCode string `json:"coupon_code"` // 券码
}

// 空投转赠券/电子券事件
type AirDropCouponEvent struct {
	BatchId          int64  `json:"batch_id"`   // 券批次id
	ItemIds          string `json:"item_ids"`   // 筛选条件（拥有哪些藏品组合）
	MobileNum        string `json:"mobile_num"` // 用户手机号
	UserId           string `json:"user_id"`    // 用户id
	TotalNum         int    `json:"total_num"`  // 总空投数量
	Xid              int64  `json:"xid"`
	SysId            string `json:"sys_id"`
	UserName         string `json:"user_name"`
	RoleName         string `json:"role_name"`
	OpertionUniqueId string `json:"opertion_unique_id"` // 操作唯一标识
}

// 用户拉新事件
type InviteUserEvent struct {
	InviterId  string    `json:"inviter_id"`  //  邀请人id
	InviteeId  string    `json:"invitee_id"`  //  被邀请人
	InviteCode string    `json:"invite_code"` //  邀请码
	Tm         int       `json:"tm"`          //  邀请时间
	Now        time.Time `json:"now"`
}

// 幸运值排行
type UserLuckyEvent struct {
	UserId string    `json:"user_id"`
	Score  int64     `json:"score"` // 幸运值
	Tm     int       `json:"tm"`
	Now    time.Time `json:"now"`
}

// 用户积分排行
type UserIntegralEvent struct {
	UserId   string    `json:"user_id"`
	Integral int64     `json:"integral"` // 积分
	Tm       int       `json:"tm"`
	Now      time.Time `json:"now"`
}
