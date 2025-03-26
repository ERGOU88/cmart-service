package consts

type Types int

// 0 发行 1 购买（发放） 2 系统赠送 3 系统空投 4 用户间转赠 5 合成 6 销毁 7 二级市场购买 8 置换
const (
	TYPE_ISSUE Types = iota
	TYPE_GRANT
	TYPE_PRESENT
	TYPE_PARADROP
	TYPE_TRANSFER
	TYPE_SYNTHESIS
	TYPE_DESTRUCTION

	TYPE_SECONDARY

	TYPE_DISPLACE = 8
)

// 管理后台转赠类型 0 赠送  1 空投
const (
	TRANSFER_TYPE = 0
	PARADROP_TYPE = 1
)

// 铸造成功的藏品是否已使用 0 未使用 1 已使用
const (
	NOT_USED = 0
	IN_USED  = 1
)

// 后台操作类型  1 转赠藏品 2 空投藏品 3 合成藏品 4 销毁 5 置换
const (
	OP_TYPE_TRANSFER    = 1
	OP_TYPE_PARADROP    = 2
	OP_TYPE_SYNTHESIS   = 3
	OP_TYPE_DESTRUCTION = 4

	OP_TYPE_DISPLACE = 5
)

// 后台设置客户端展示状态    0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄
const (
	DISPLAY_STATUS_SOLDOUT = 5
)

// 藏品类型 0 用于售卖 1 用于空投
const (
	COLLECTION_TYPE_SALE    = 0
	COLLECTION_TYPE_AIRDROP = 1
)

// 标签类型
// 1 空投福利
const (
	LABEL_TYPE_AIRDROP = 1
)

// 合约地址
const (
	CONTRACT_ADDR = "0x26A33A566B990160506a17f36DB2Df6740ACf967"
)
