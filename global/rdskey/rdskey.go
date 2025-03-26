package rdskey

import (
	"fmt"
)

const (
	KEY_EXPIRE_MIN  = 60 * 1
	KEY_EXPIRE_HOUR = 60 * 60
	KEY_EXPIRE_DAY  = 60 * 60 * 24
	KEY_EXPIRE_WEEK = KEY_EXPIRE_DAY * 7
)

const (
	SUGAR = "nft:"
)

const (
	LOGIN_REPEAT               = SUGAR + "login_repeat_type:%d_sid:%s" // 拦截重复注册的问题{拼接设备类型 + 手机号码/unionid}
	USER_AUTH                  = SUGAR + "key_user_auth_%s"            // 保存用户token {拼接user_id}
	USER_ID                    = SUGAR + "key_user_id_%s"              // 保存用户id {拼接token}
	USER_NICKNAME_INCR         = SUGAR + "user_nickname_incr"          // 用户昵称自增
	USER_ID_INCR               = SUGAR + "user_id_incr"                // 用户id自增
	USER_TENCENT_IM_GUEST_SIGN = SUGAR + "user_im_guest_sign"          // 腾讯im游客签名 [多个游客复用签名]
	USER_READ_MSG_ID           = SUGAR + "user_read_msg_id_%s"         // 用户读取的消息
	USER_INFO                  = SUGAR + "user_info_%s"                // 用户信息 拼接uid

	USER_ACTIVITY_RECORD = SUGAR + "user_ac_record_%s_%s" // 记录用户活跃 （uid + 年月日）

	SMS_INTERVAL_NUM      = SUGAR + "sms:interval_num:%s_%s" // 一天内同一手机发送验证码次数{拼接年月日_手机号码}
	SMS_INTERVAL_TM       = SUGAR + "sms:interval_tm:%s_%s"  // 验证码间隔时间60秒 {拼接短信类型_手机号}
	SMS_CODE              = SUGAR + "sms:code:%s_%s"         // 验证码内容{拼接短信类型_手机号}
	SMS_CHANGE_MOBILE_NUM = SUGAR + "sms:change_mobile_%s"   // 用户更换手机号时 记录第一步 验证旧手机号是否成功

	BANNER_INFO = SUGAR + "banner_info_%d" // banner列表存储到redis 拼接类型

	MSG_PUSH_EVENT_KEY      = SUGAR + "push_event_key"        // 推送消息（App推送 短信通知等）
	MSG_CASTING_EVENT_KEY   = SUGAR + "push_casting_event"    // 藏品铸造
	MSG_ORDER_EVENT_KEY     = SUGAR + "push_order_event"      // 订单事件
	MSG_APPLE_PAY_EVENT_KEY = SUGAR + "push_apple_pay_event"  // 苹果支付
	MSG_PUSH_TO_ADVERT_SYS  = SUGAR + "push_to_advert_sys"    // 用户购买、预约事件 通知广告系统
	MSG_GEN_COUPON_KEY      = SUGAR + "push_gen_coupon_event" // 生成转赠券/电子券

	ORDER_EXPIRE_INFO = SUGAR + "order_expire_info" // 需过期的订单id集合

	NFT_ORDER_EXPIRE     = SUGAR + "nft_order_expire"  // 需处理支付超时的订单
	ORDER_PRE_INFO       = SUGAR + "order_pre_%s"      // 订单预购信息 {拼接用户id} 所有藏品 在付款时间内 只可下单一次
	ORDER_INFO           = SUGAR + "order_info_%s"     // 订单信息缓存
	ORDER_RECEIPT_STATUS = SUGAR + "order_receipt_%s"  // 是否接收到苹果支付票据 1 表示接收到了 5分钟过期 {拼接订单id}
	ORDER_TIME_OUT       = SUGAR + "order_time_out_%s" // 处理订单超时

	WECHAT_ACCESS_TOKEN = SUGAR + "wx_access_token" // 微信授权令牌

	DRAW_ASSIST_USER      = SUGAR + "draw_assist_user_%s_%s"      // 记录助力用户 {拼接助力发起者id_活动id}
	DRAW_WIN_USER         = SUGAR + "draw_win_user_%d_%s"         // 记录中签用户 {拼接 活动id_藏品id}
	DRAW_INCR_WIN_NUM     = SUGAR + "draw_incr_win_num_%d_%s"     // 中签数自增 {拼接 活动id_藏品id}
	DRAW_JOB_EXEC         = SUGAR + "draw_job_exec"               // 执行抽签任务 分布式锁
	DRAW_INIT_ASSIST_INFO = SUGAR + "draw_init_assist_info_%s_%s" // 用户发起的助力数据 {拼接用户id_活动id}
	CHECK_CAST_JOB_EXEC   = SUGAR + "check_cast_job_exec"         // 查询铸造
	QUERY_TRANSFER_JOB    = SUGAR + "check_transfer_job"          // 查询交易

	COLLECTION_APPOINTMENT_USER = SUGAR + "collection_appointment_user_%s"      // 记录预约藏品的用户{拼接藏品id}
	COLLECTION_INCR_NUM         = SUGAR + "collection_incr_num_%s"              // 藏品序号自增 {拼接藏品itemId}
	COLLECTION_ORDER_NUM        = SUGAR + "collection_order_num_%s"             // 存储售卖的所有藏品序号 {拼接藏品itemId}
	COLLECTION_ORDER_NUM_SYS    = SUGAR + "collection_order_num_sys_%s"         // 系统所预留的藏品序列 {拼接藏品itemId}
	COLLECTION_STOCK            = SUGAR + "collection_stock_%s"                 // 藏品库存缓存 {拼接藏品itemId}
	COLLECTION_ITEM_ID          = SUGAR + "collection_item_id"                  // 初始化藏品itemId
	COLLECTION_CANCEL_CAST      = SUGAR + "collection_cancel_cast_%s"           // 记录取消铸造的藏品id {拼接藏品itemId}
	COLLECTION_CASTING_LOCK     = SUGAR + "casting_lock_%s"                     // 铸造锁 拼接藏品id
	COLLECTION_INFO             = SUGAR + "collection_info_%s"                  // 藏品信息 拼接藏品id
	COLLECTION_SERIES           = SUGAR + "collection_series_%s"                // 藏品主题信息 拼接主题id
	COLLECTION_SERIES_DETAIL    = SUGAR + "collection_series_detail_%s"         // 藏品主题详情 拼接主题id
	COLLECTION_SERIES_LIST      = SUGAR + "series_list_%d_%d_%d"                // 藏品系列 列表 {拼接offset limit isReview}
	COLLECTION_USER_LIST        = SUGAR + "collection_u_list_%s_%d"             // 用户/馆藏 藏品列表 {拼接 用户id 用户类型} todo：暂时load所有
	COLLECTION_USER_DETAIL      = SUGAR + "collection_u_detail_%s_%s"           // 用户/馆藏 藏品详情 {拼接 铸造id 用户id}
	COLLECTION_LATEST_LAUNCH    = SUGAR + "collection_latest_launch_%d_%d"      // 最新上线 {拼接 offset limit}
	COLLECTION_TAG              = SUGAR + "collection_tag_%s"                   // 藏品标签 {拼接标签id}
	COLLECTION_CREATOR          = SUGAR + "collection_creator_%s"               // 藏品授权方 {拼接授权方id}
	COLLECTION_SOLD_OUT         = SUGAR + "collection_sold_out_%s"              // 后台设置/取消藏品售罄状态
	COLLECTION_INCR_SALE_NUM    = SUGAR + "collection_incr_sale_num_%s"         // 添加销量 {拼接藏品itemId}
	COLLECTION_AIR_DROP_LOCK    = SUGAR + "collection_air_drop_lock_%s"         // 批量空投锁
	COLLECTION_AIR_LIST         = SUGAR + "collection_air_drop_list_c"          // 空投藏品队列
	COLLECTION_AIR_TOTAL_NUM    = SUGAR + "collection_air_drop_total_num_%s_%s" // 空投总数
	COLLECTION_TRANS_LOCK       = SUGAR + "collection_trans_lock_%s_%d"         // 转赠锁 {拼接用户id_藏品铸造id}
	COLLECTION_LIST_INFO        = SUGAR + "collection_list_info_%d_%d"          // 藏品列表缓存信息
	COLLECTION_CAST_NUM         = SUGAR + "collection_cast_num_%s"              // 记录藏品成功铸造数量 {拼接藏品id}
	COLLECTION_CAST_LOCK        = SUGAR + "collection_cast_lock"                // 铸造锁

	COLLECTION_NOT_REQ_BLOCKCHAIN = SUGAR + "collection_not_req_blockchain" // 不请求区块链的藏品集合

	COUPON_BATCH_INFO      = SUGAR + "coupon_batch_info_%s"        // 券批次信息 {拼接券批次id}
	COUPON_GEN_SUCCESS_NUM = SUGAR + "coupon_gen_num_%s"           // 成功生成的券数量 {拼接券批次id}
	COUPON_AIR_DROP_LOCK   = SUGAR + "coupon_air_drop_lock_%s"     // 批量空投券锁 {拼接唯一操作id}
	COUPON_AIR_DROP_LIST   = SUGAR + "coupon_air_drop_list"        // 批量空投券队列
	COUPON_AIR_DROP_TOTAL  = SUGAR + "coupon_air_drop_total_%s_%d" // 批量空投成功总数 {拼接批次id_xid}
	COUPON_ID              = SUGAR + "coupon_id_%s"                // 生成的券id集合 {拼接批次id}

	RANK_EVENT           = SUGAR + "rank_event"               // 各类排行榜事件
	RANK_INVITE          = SUGAR + "rank_invite"              // 拉新排行总榜
	RANK_LUCKY           = SUGAR + "rank_lucky"               // 幸运排行总榜
	RANK_INVITE_DAY      = SUGAR + "rank_invite_day_%s"       // 拉新排行日榜
	RANK_LUCKY_DAY       = SUGAR + "rank_luck_day_%s"         // 幸运排行日榜
	RANK_INVITE_WEEK     = SUGAR + "rank_invite_week_%s_%s"   // 拉新排行周榜
	RANK_LUCKY_WEEK      = SUGAR + "rank_lucky_week_%s_%s"    // 幸运排行周榜 {拼接本周开始日期_结束日期}
	RANK_INVITE_MONTH    = SUGAR + "rank_invite_month_%s"     // 拉新排行月榜
	RANK_LUCKY_MONTH     = SUGAR + "rank_lucky_month_%s"      // 幸运排行月榜
	RANK_INTEGRAL        = SUGAR + "rank_integral"            // 积分排行总榜
	RANK_INTEGRAL_DAY    = SUGAR + "rank_integral_day_%s"     // 积分排行日榜
	RANK_INTEGRAL_WEEK   = SUGAR + "rank_integral_week_%s_%s" // 积分排行周榜
	RANK_INTEGRAL_MONTH  = SUGAR + "rank_integral_month_%s"   // 积分排行月榜
	RANK_INVITE_ACTIVITY = SUGAR + "rank_invite_activity"     // 拉新活动
	RANK_INVITE_USER     = SUGAR + "rank_invite_user"         // 记录有效拉新的用户

	PUSH_BROADCAST = SUGAR + "push_broadcast_%d" // 记录推送的广播消息 {拼接广播类型}

	BANK_WITHDRAWAL_LOCK        = SUGAR + "bank_withdrawal_lock_%s"        // 用户提现锁 {拼接用户id}
	BANK_WITHDRAWAL_REVIEW_LOCK = SUGAR + "bank_withdrawal_review_lock_%s" // 用户提现审核锁{拼接提现id}

	INVITE_CODE_INCR = SUGAR + "invite_code_incr" // 代理邀请码
	GEN_CODE_TIMES   = SUGAR + "gen_code_times"   // 生成邀请码次数

	OPEN_WALLET_URL    = SUGAR + "open_wallet_url_%s"      // 开通钱包 {拼接订单id}
	INCR_SAND_USER_NO  = SUGAR + "incr_sand_user_no_%s"    // 自增杉德用户id {拼接用户id}
	INCR_SAND_ORDER_NO = SUGAR + "incr_sand_order_no"      // 自增杉德订单id
	SANDE_PAY_URL      = SUGAR + "sande_pay_url_%s"        // 杉德钱包支付地址{拼接订单id}
	SANDE_TRANS_URL    = SUGAR + "sande_trans_url_%s"      // 杉德会员转账地址{拼接订单id}
	YOP_PAY_URL        = SUGAR + "yop_pay_url_%s"          // 易宝钱包支付地址{拼接订单id}
	EPAY_URL           = SUGAR + "epay_url_%s"             // 易联支付钱包地址{拼接订单id}
	WALLET_LOCK        = SUGAR + "wallet_lock_%s"          // 防止用户重复点击开通钱包{拼接用户id}
	OPEN_WALLET_TIMES  = SUGAR + "open_wallet_times_%s_%s" // 记录用户每日销户-开户的次数 每日最多两次{拼接uid + 日期}

	LOTTERY_LOCK           = SUGAR + "LOTTERY_LOCK_%s_%s"        // 抽奖锁{拼接用户id_抽奖类型}
	LOTTERY_DISTRIBUTE_NUM = SUGAR + "LOTTERY_DISTRIBUTE_NUM_%d" // 抽奖奖品已发放数量{拼接奖品id}
	LOTTERY_STATUS         = SUGAR + "LOTTERY_STATUS"            // 抽奖状态
	LOTTERY_ENTITY_ID      = SUGAR + "lottery_entity_id_%d"      // 中奖藏品/奖券/抽签券id {拼接winning_result表id}
	SYNTHESIS_LOCK         = SUGAR + "synthesis_lock_%s_%s"      // 合成锁{拼接用户id_合成活动id}
	SYNTHESIS_NUM          = SUGAR + "synthesis_num_%s"          // 已成功合成数量{拼接活动配置id}
	JOB_DESTRUCTION_LOCK   = SUGAR + "job_destruction_lock"      // 销毁藏品任务锁
	JOB_CREATE_USER_LOCK   = SUGAR + "create_user_lock"          // 创建官方用户任务锁
	JOB_DIVIDE_BACK_LOCK   = SUGAR + "divide_back_lock"          // 申请分账资金归还
	JOB_ADD_RESULT_LOCK    = SUGAR + "add_result_lock"           // 添加合成结果锁

	JOB_SALE_LIST_LOCK     = SUGAR + "job_sale_list_lock_%d"     // 销售列表任务锁
	JOB_SALE_BOX_LIST_LOCK = SUGAR + "job_sale_box_list_lock_%d" // 盲盒销售列表任务锁
	SALE_LIST_SLOT         = SUGAR + "sale_list_slot"
	SALE_LIST_SLOT_DATA    = SUGAR + "sale_list_slot_data_%d"

	SALE_BOX_LIST_SLOT      = SUGAR + "sale_box_list_slot"
	SALE_BOX_LIST_SLOT_DATA = SUGAR + "sale_box_list_slot_data_%d"

	JOB_CHECK_CIRCULATION = SUGAR + "job_check_circulation"

	JOB_SALE_DIVIDE_ORDER_LOCK = SUGAR + "job_divide_lock" // 分账订单锁

	JOB_SALE_DIVIDE_BULK_ORDER_LOCK = SUGAR + "job_bulk_divide_lock" // 批量购买分账订单锁

	JOB_SALE_DIVIDE_MERCHANT_ORDER_LOCK = SUGAR + "job_divide_merchant_lock" // 分账到商户
	PUB_LOCK                            = SUGAR + "pub_lock_%s_%s"           // 设置发布寄售锁 {拼接uid_castingId}

	DISPLACE_LOCK      = SUGAR + "displace_lock_%s_%s"   // 置换锁{拼接用户id_合成活动id}
	DISPLACE_NUM       = SUGAR + "displace_num_%s"       // 已成功置换数量{拼接活动配置id}
	DISPLACE_ENTITY_ID = SUGAR + "displace_entity_id_%d" // 置换的藏品/奖券/抽签券id {拼接result_record表id}

	ORDER_LIMIT_TIMES  = SUGAR + "order_limit_times_%s_%s"  // 记录二级市场连续未支付订单次数 {拼接user_id_年月日时}
	ORDER_FORBID_TIMES = SUGAR + "order_forbid_times_%s_%s" // 记录用户当天被封禁的总次数 {拼接user_id_年月日}

	ORDER_FORBID_STATUS = SUGAR + "order_forbid_status_%s" // 用户禁止下单状态

	BLINDBOX_ITEM_ID       = SUGAR + "blind_box_item_id"      //盲盒自增id
	BLINDBOX_INCR_NUM      = SUGAR + "blind_box_incr_num_%s"  // 盲盒序号自增 {拼接藏品itemId}
	BLINDBOX_CANCEL_CAST   = SUGAR + "blind_cancel_cast_%s"   //记录取消铸造盲盒id {拼接盲盒itemId}
	BLINDBOX_ORDER_NUM_SYS = SUGAR + "blind_order_num_sys_%s" // 系统所预留的藏品序列 {拼接藏品itemId}
	BLINDBOX_ORDER_NUM     = SUGAR + "blind_order_num_%s"     // 存储售卖的所有盲盒序号 {拼接藏品itemId}

	BLINDBOX_STOCK         = SUGAR + "blind_stock_%s"             // 盲盒库存缓存 {拼接盲盒Id}
	BLINDBOX_CASTING_LOCK  = SUGAR + "blind_casting_lock_%s"      // 铸造锁 拼接盲盒id
	BLINDBOX_INFO          = SUGAR + "blind_info_%s"              // 盲盒信息 拼接盲盒id
	BLINDBOX_SERIES        = SUGAR + "blind_series_%s"            // 盲盒主题信息 拼接主题id
	BLINDBOX_SERIES_DETAIL = SUGAR + "blind_series_detail_%s"     // 盲盒主题详情 拼接主题id
	BLINDBOX_SERIES_LIST   = SUGAR + "blind_series_list_%d_%d_%d" // 盲盒系列 列表 {拼接offset limit isReview}
	BLINDBOX_USER_LIST     = SUGAR + "blind_u_list_%s_%d"         // 用户 盲盒列表 {拼接 用户id 用户类型} todo：暂时load所有
	BLINDBOX_USER_DETAIL   = SUGAR + "blind_u_detail_%s_%s"       // 用户 盲盒详情 {拼接 铸造id 用户id}
	BLINDBOX_LATEST_LAUNCH = SUGAR + "blind_latest_launch_%d_%d"  // 最新上线 {拼接 offset limit}
	BLINDBOX_TAG           = SUGAR + "blind_tag_%s"               // 盲盒标签 {拼接标签id}

	BLINDBOX_APPOINTMENT_USER = SUGAR + "blind_appointment_user_%s"
	BLINDBOX_SOLD_OUT         = SUGAR + "blind_sold_out_%s"              // 后台设置/取消藏品售罄状态
	BLINDBOX_INCR_SALE_NUM    = SUGAR + "blind_incr_sale_num_%s"         // 添加销量 {拼接盲盒Id}
	BLINDBOX_AIR_DROP_LOCK    = SUGAR + "blind_air_drop_lock_%s"         // 批量空投锁
	BLINDBOX_AIR_LIST         = SUGAR + "blind_air_drop_list_c"          // 空投盲盒队列
	BLINDBOX_AIR_TOTAL_NUM    = SUGAR + "blind_air_drop_total_num_%s_%s" // 空投总数
	BLINDBOX_LIST_INFO        = SUGAR + "blind_list_info_%d_%d"          // 盲盒列表缓存信息
	BLINDBOX_CAST_NUM         = SUGAR + "blind_cast_num_%s"              // 记录盲盒成功铸造数量 {拼接盲盒id}

	BLINDBOX_LOCK           = SUGAR + "box_open_%s"           // 开盒锁{拼接用户id}
	BLINDBOX_DISTRIBUTE_NUM = SUGAR + "box_distribute_num_%d" // 盲盒藏品已发放数量{拼接盲盒藏品配置id}
	BLINDBOX_STATUS         = SUGAR + "box_open_status"       // 开盒状态

	BULK_PURCHASE_LOCK = SUGAR + "bulk_purchase_lock_%s" // 批量购买锁 {拼接user_id}

	JOB_HF_DELAYED_ACCOUNTING_LOCK = SUGAR + "job_hf_delayed_accounting_lock_%s" // 汇付分账订单锁
)

// make redis key
func MakeKey(key_fmt string, keys ...interface{}) string {
	return fmt.Sprintf(key_fmt, keys...)
}
