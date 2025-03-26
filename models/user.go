package models

type User struct {
	Id            int64  `json:"id" xorm:"pk autoincr comment('主键id') BIGINT(20)"`
	NickName      string `json:"nick_name" xorm:"not null default '' comment('昵称') VARCHAR(45)"`
	MobileNum     string `json:"mobile_num" xorm:"not null default '' comment('手机号码') unique VARCHAR(60)"`
	Password      string `json:"password" xorm:"not null comment('用户密码') VARCHAR(128)"`
	UserId        string `json:"user_id" xorm:"not null comment('用户id') unique VARCHAR(60)"`
	Avatar        string `json:"avatar" xorm:"not null default '' comment('头像') VARCHAR(300)"`
	Status        int    `json:"status" xorm:"default 1 comment('1 正常 -1 封禁') TINYINT(1)"`
	HasRealAuth   int    `json:"has_real_auth" xorm:"default 0 comment('是否已实名认证 0 未实名认证 1 已实名认证') TINYINT(1)"`
	LastLoginTime int    `json:"last_login_time" xorm:"comment('最后登录时间') INT(11)"`
	Signature     string `json:"signature" xorm:"not null default '' comment('签名') VARCHAR(200)"`
	DeviceType    int    `json:"device_type" xorm:"comment('当前设备登录类型 0 android 1 iOS 2 小程序 3 web') TINYINT(4)"`
	ChannelId     string `json:"channel_id" xorm:"not null default '' comment('渠道id') VARCHAR(255)"`
	BackgroundImg string `json:"background_img" xorm:"not null default '' comment('背景图') VARCHAR(255)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	UserType      int    `json:"user_type" xorm:"not null default 0 comment('用户类型 0 手机号 1 微信 2 QQ 3 微博') TINYINT(4)"`
	RegIp         string `json:"reg_ip" xorm:"default ' ' comment('注册ip') VARCHAR(30)"`
	DeviceToken   string `json:"device_token" xorm:"not null default '' comment('设备token') VARCHAR(100)"`
	AccountType   int    `json:"account_type" xorm:"not null default 0 comment('账号类型 0 普通用户 1 官方账号 2 发行商') index TINYINT(4)"`
	UserHash      string `json:"user_hash" xorm:"not null default '' comment('用户对应的区块链hash') index VARCHAR(512)"`
	CancelStatus  int    `json:"cancel_status" xorm:"not null default 0 comment('账号注销状态 0 未注销 1 注销中 2 已注销') TINYINT(4)"`
	CancelTm      int    `json:"cancel_tm" xorm:"not null default 0 comment('注销时间') INT(11)"`
	UserSecret    string `json:"user_secret" xorm:"not null default '' comment('用户用于请求区块链密钥') VARCHAR(512)"`
	RegDeviceType int    `json:"reg_device_type" xorm:"comment('注册时设备来源 0 android 1 iOS 2 小程序 3 web') index TINYINT(4)"`
	InviteCode    string `json:"invite_code" xorm:"not null default '' comment('邀请码') VARCHAR(60)"`
	DealPass      string `json:"deal_pass" xorm:"comment('交易密码') CHAR(64)"`
}
