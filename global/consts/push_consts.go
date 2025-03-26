package consts

type MessageType int32

const (
	// 系统类推送 0 [管理后台]
	MSG_TYPE_SYSTEM_NOTIFY MessageType = 0
	// 活动类推送消息
	MSG_TYPE_ACTIVITY_NOTIFY MessageType = 10000
	// 预约藏品推送
	MSG_TYPE_APPOINTMENT_COLLECTION_NOTIFY MessageType = 20000
	// 购买藏品推送
	MSG_TYPE_PURCHASED_COLLECTION_NOTIFY MessageType = 20001
	// 系统赠送藏品推送
	MSG_TYPE_GIVE_COLLECTION_NOTIFY MessageType = 20002
	// 系统空投藏品推送
	MSG_TYPE_PARADROP_COLLECTION_NOTIFY MessageType = 20003
	// 用户间转赠藏品推送
	MSG_TYPE_TRANSFER_COLLECTION_NOTIFY MessageType = 20004
	// 优先购中签推送
	MSG_ADVANCE_PURCHASE_WIN_LOTTERY_NOTIFY MessageType = 20005
	// 空投卡券推送
	MSG_TYPE_AIR_DROP_COUPON_NOTIFY MessageType = 20006
	// 中奖通知
	MSG_TYPE_LOTTERY_NOTIFY MessageType = 20007
	// 中签通知
	MSG_TYPE_DRAW_NOTIFY MessageType = 20008
	// 合成藏品推送
	MSG_TYPE_SYNTHESIS_COLLECTION_NOTIFY MessageType = 20009

	MSG_TYPE_DISPLACE_COLLECTION_NOTIFY MessageType = 20010

	MSG_TYPE_PURCHASED_BOX_NOTIFY MessageType = 20011

	MSG_TYPE_BULK_PURCHASE_NOTIFY MessageType = 20012

	// 系统赠送盲盒推送
	MSG_TYPE_GIVE_BLINDBOX_NOTIFY MessageType = 20002
	// 系统空投盲盒推送
	MSG_TYPE_PARADROP_BLINDBOX_NOTIFY MessageType = 20003
	// 汇付延迟分账推送
	MSG_TYPE_HF_DELAYED_ACCOUNTING_NOTIFY MessageType = 20003
)

var NotifyDoc = map[MessageType]string{
	MSG_TYPE_SYSTEM_NOTIFY:                  "系统类推送",
	MSG_TYPE_ACTIVITY_NOTIFY:                "活动类推送消息",
	MSG_TYPE_APPOINTMENT_COLLECTION_NOTIFY:  "预约藏品推送",
	MSG_TYPE_PURCHASED_COLLECTION_NOTIFY:    "购买藏品推送",
	MSG_TYPE_GIVE_COLLECTION_NOTIFY:         "赠送藏品推送",
	MSG_TYPE_PARADROP_COLLECTION_NOTIFY:     "空投藏品推送",
	MSG_TYPE_TRANSFER_COLLECTION_NOTIFY:     "转赠藏品推送",
	MSG_ADVANCE_PURCHASE_WIN_LOTTERY_NOTIFY: "优先购中签推送",
	MSG_TYPE_AIR_DROP_COUPON_NOTIFY:         "空投卡券推送",
	MSG_TYPE_LOTTERY_NOTIFY:                 "抽奖推送",
	MSG_TYPE_DRAW_NOTIFY:                    "抽签推送",
	MSG_TYPE_SYNTHESIS_COLLECTION_NOTIFY:    "合成藏品推送",
	MSG_TYPE_DISPLACE_COLLECTION_NOTIFY:     "置换藏品推送",
	MSG_TYPE_PURCHASED_BOX_NOTIFY:           "购买盲盒推送",
	MSG_TYPE_BULK_PURCHASE_NOTIFY:           "批量购买通知",
}

// 广播消息模版
const (
	APPOINTMENT_BROADCAST_MODEL = "《%s》开始预约啦~ %s正式发售，赶快去预约吧~"
	SALE_BROADCAST_MODEL        = "《%s》限量开售~ 手快有手慢无，赶紧去抢购啦~"
)
