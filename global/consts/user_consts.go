package consts

type PLATFORM int32

const (
	// android端
	ANDROID_PLATFORM    PLATFORM = iota
	// iOS端
	IOS_PLATFORM
	// 小程序端
	APPLET_PLATFORM
	// web端
	WEB_PLATFORM
)

const (
	// 手机用户
	TYPE_MOBILE    = 0
	// 微信用户
	TYPE_WECHAT    = 1
	// 微博用户
	TYPE_WEIBO     = 2
	// QQ用户
	TYPE_QQ        = 3
	// 微信小程序
	TYPE_APPLET    = 4
)

const (
	BOY_OR_GIRL  = 0
	BOY          = 1
	GIRL         = 2
)

const (
	// cookie存储的key
	COOKIE_NAME    = "auth"
	USER_ID        = "user_id"
	EXPIRE_TM      = "expire_tm"
	CHANNEL        = "channel"
	USER_STATUS    = "user_status"
	// todo: 默认头像
	DEFAULT_AVATAR = "https://animeta-1317471393.cos.ap-beijing.myqcloud.com/images/default_avatar.png"
)

const (
	// 昵称最长30个字符
	MAX_NAME_LEN      = 30
	// 昵称最少1个字符
	MIN_NAME_LEN      = 1
	// 签名最长140个字符
	MAX_SIGNATURE_LEN = 140
)

// 用户状态 1 正常 -1 封禁
const (
	USER_NORMAL = 1
	USER_FORBID = -1
)

const (
	//SECRET_KEY = "l6ZYq23nXblsmnqTp7xyaKVj96pkHn8gMMgZcgvS"
	//SECRET_ID  = "AKIDh5R7ON97fFGT7YG8R4GFTat2ae59t4Z4GV84"
	
	
	//SECRET_KEY = "AY5jIapHA58OFBvIL5lm31p0RJg7iV1eCZ2iKj4m"
	//SECRET_ID  = "AKIDn6wk2z509jEwg645xA97jl1xA1d9d51XL8rI"
	
	
	SECRET_KEY = "cQ6R9KNBcJwkku7kLmeJ71Qe23xRR4a4mrr2g8u"
	SECRET_ID  = "AKIDGKeyOWf7DJtWLQfJka3G4qTfkj5oct8gu6"
)

// 官方账号 上博uid
const (
	SHANGBO_UID = "888888"
)

// 拥有者类型
// 0 普通账号 1 官方账号 2 发行账号
const (
	OWNER_TYPE_USER     = 0
	OWNER_TYPE_OFFICIAL = 1
	OWNER_TYPE_DEV      = 2
)

// 0 用户登录 1 用户注册
const (
	OP_TYPE_LOGIN       = 0
	OP_TYPE_REG         = 1
)

// 1 短信注册
// 2 一键登录
const (
	REG_METHOD_SMS    = 1
	REG_METHOD_FREE   = 2
)
