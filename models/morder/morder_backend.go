package morder

import (
	"cmart-service/server/models"
	"fmt"
)

type NftOrderInfo struct {
	Id           int    `json:"id" xorm:"not null pk autoincr INT(11)"`
	OrderId      string `json:"order_id" xorm:"not null default '' comment('订单编号') unique VARCHAR(50)"`
	Transaction  string `json:"transaction" xorm:"not null default '' comment('第三方订单号') VARCHAR(100)"`
	PayStatus    int    `json:"pay_status" xorm:"not null default 0 comment('支付状态 0 待付款 1 已超时/已取消 2 已付款') index TINYINT(2)"`
	PayChannelId int    `json:"pay_channel_id" xorm:"not null default 0 comment('关联支付渠道id 1 支付宝 2 微信 3 苹果支付') INT(10)"`
	UserId       string `json:"user_id" xorm:"not null default '' comment('买家uid') VARCHAR(60)"`
	PayAmount    int    `json:"pay_amount" xorm:"not null default 0 comment('应付金额') INT(10)"`
	PayTime      int    `json:"pay_time" xorm:"not null default 0 comment('订单支付时间') INT(11)"`
	CreateAt     int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	ChannelId    int    `json:"channel_id" xorm:"not null default 0 comment('购买渠道，1001 android ; 1002 ios 1003 小程序 1004 h5') INT(10)"`
	ItemNo       string `json:"item_no"`
	//MobileNum    string `json:"mobile_num"`
	Mobile         string `json:"mobile"`
	CollectionName string `json:"collection_name"`
	//Name   string `json:"name"` // 藏品名称
	//Extra  string `json:"extra"`
	PayMethodStr       string `json:"pay_method_str"`
	PlatformCommission int    `json:"platform_commission" xorm:"not null default 0 comment('平台佣金') INT(11)"`

	Profit int64 `json:"profit"`
}

const (
	GET_ORDER_LIST_BY_BACKEND = "SELECT no.id, no.extra, no.order_id, no.create_at, no.channel_id, no.transaction, no.pay_amount, " +
		"no.pay_time, no.user_id, no.pay_channel_id, no.pay_status, ncr.casting_id FROM nft_orders AS no LEFT JOIN " +
		"nft_circulation_record AS ncr ON no.order_id = ncr.order_id ORDER BY id DESC LIMIT ?, ?"
)

// GetOrderListByBackend 获取订单列表
func (m *OrderModel) GetOrderListByBackend(offset, size int, searchType string, keyword string, payChannelId string, payStatus string, startUnixTime string, endUnixTime string, orderType string, orderName string) ([]*NftOrderInfo, error) {
	sql := "SELECT no.id, no.order_id, no.create_at, no.channel_id, no.transaction, no.pay_amount, no.platform_commission, no.item_no, " +
		"no.pay_time, no.user_id, no.pay_channel_id, no.pay_status, ncr.casting_id ,`op`.`mobile`,`op`.`collection_name`,`op`.`item_no` FROM nft_orders AS no LEFT JOIN " +
		"nft_circulation_record AS ncr ON no.order_id = ncr.order_id left join nft_order_product as `op` on no.order_id = `op`.order_id where 1=1 AND no.product_type=0 "

	//关键字查询
	if keyword != "" {
		sql += fmt.Sprintf(" and `op`.%s='%s'", searchType, keyword)
	}

	//支付方式查询
	if payChannelId != "" {
		sql += fmt.Sprintf(" and `no`.`pay_channel_id` in (%s)", payChannelId)
	}

	//支付状态查询
	if payStatus != "" {
		sql += fmt.Sprintf(" and `no`.`pay_status` in (%s)", payStatus)
	}

	//时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `no`.`create_at` >= %s", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `no`.`create_at` between %s and %s ", startUnixTime, endUnixTime)
		}
	}

	//排序
	sql += " ORDER BY"
	if orderName != "" {
		sql += fmt.Sprintf(" `no`.%s %s,", orderName, orderType)
	}

	//sql += " ORDER BY no.id DESC LIMIT ?, ?"
	sql += " no.id DESC LIMIT ?, ?"

	var list []*NftOrderInfo
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *OrderModel) GetAllWaterOrderList(status string) ([]*models.NftOrders, error) {
	var list []*models.NftOrders
	sql := "SELECT"
	sql += " `no`.`id`,"
	sql += " `no`.`order_id`,"
	sql += " `no`.`create_at`,"
	sql += " `no`.`channel_id`,"
	sql += " `no`.`transaction`,"
	sql += " `no`.`pay_amount`,"
	sql += " `no`.`pay_time`,"
	sql += " `no`.`user_id`,"
	sql += " `no`.`pay_channel_id`,"
	sql += " `no`.`pay_status`,"
	sql += " `no`.`extra`,"
	sql += " `ncr`.`casting_id`,"
	sql += " `op`.`mobile`,"
	sql += " `op`.`collection_name`,"
	sql += " `op`.`item_no`,`op`.`item_hash` "
	sql += " FROM"
	sql += " `nft_orders` AS `no`"
	sql += " LEFT JOIN `nft_circulation_record` AS `ncr` ON `no`.`order_id` = `ncr`.`order_id`"
	sql += " LEFT JOIN `nft_order_product` AS `op` ON `no`.`order_id` = `op`.`order_id` "
	sql += " WHERE 1=1"

	if status != "" {
		sql += " and `no`.`pay_status` =  " + status
	}

	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *OrderModel) GetWaterOrderListBackend(offset, size int, searchType string, keyword string, startTime string, endTime string, orderType string, orderName string) ([]*NftOrderInfo, error) {
	sql := "SELECT"
	sql += " `no`.`id`,"
	sql += " `no`.`order_id`,"
	sql += " `no`.`create_at`,"
	sql += " `no`.`channel_id`,"
	sql += " `no`.`transaction`,"
	sql += " `no`.`pay_amount`,"
	sql += " `no`.`pay_time`,"
	sql += " `no`.`user_id`,"
	sql += " `no`.`pay_channel_id`,"
	sql += " `no`.`pay_status`,"
	sql += " `no`.`extra`,"
	sql += " `ncr`.`casting_id`,"
	sql += " `op`.`mobile`,"
	sql += " `op`.`collection_name`,"
	sql += " `op`.`item_no`,`op`.`item_hash` "
	sql += " FROM"
	sql += " `nft_orders` AS `no`"
	sql += " LEFT JOIN `nft_circulation_record` AS `ncr` ON `no`.`order_id` = `ncr`.`order_id`"
	sql += " LEFT JOIN `nft_order_product` AS `op` ON `no`.`order_id` = `op`.`order_id` "
	sql += " WHERE"
	sql += " `no`.`pay_status` = 2 "

	//关键字查询
	if keyword != "" {
		sql += fmt.Sprintf(" and `no`.%s='%s'", searchType, keyword)
	}

	//时间查询
	if startTime != "" && startTime != "0" {
		if startTime > endTime {
			sql += fmt.Sprintf(" and `no`.`create_at` >= %s", startTime)
		} else if startTime <= endTime {
			sql += fmt.Sprintf(" and `no`.`create_at` between %s and %s ", startTime, endTime)
		}
	}

	//排序
	sql += " ORDER BY"
	if orderName != "" {
		sql += fmt.Sprintf(" `no`.%s %s,", orderName, orderType)
	}

	sql += " `no`.`id` DESC LIMIT ?, ?"

	var list []*NftOrderInfo
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

/*// 获取订单列表
func (m *OrderModel) GetOrderListByBackend(offset, size int, orderId string) ([]*NftOrderInfo, error) {
	sql := "SELECT no.id, no.extra, no.order_id, no.create_at, no.channel_id, no.transaction, no.pay_amount, " +
		"no.pay_time, no.user_id, no.pay_channel_id, no.pay_status, ncr.casting_id FROM nft_orders AS no LEFT JOIN " +
		"nft_circulation_record AS ncr ON no.order_id = ncr.order_id "
	if orderId != "" {
		offset = 0
		size = 1
		sql += fmt.Sprintf(" WHERE no.order_id='%s'", orderId)
	}

	sql += " ORDER BY no.id DESC LIMIT ?, ?"

	var list []*NftOrderInfo
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}*/
