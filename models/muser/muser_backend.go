package muser

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models"
	"fmt"
	"strconv"
	"strings"
)

// 用户信息（后台）
type UserInfo struct {
	Id              int64    `json:"id" example:"1000000000000"`
	UserId          string   `json:"user_id" example:"2009011314521111"`
	Avatar          string   `json:"avatar" example:"头像地址"`
	MobileNum       string   `json:"mobile_num" example:"13177656222"`
	NickName        string   `json:"nick_name" example:"昵称 陈二狗"`
	District        string   `json:"city"`
	Status          int32    `json:"status" example:"0"`
	Sex             string   `json:"sex"`
	RegIp           string   `json:"reg_ip" example:"192.168.0.108"`
	LastLoginTime   int      `json:"last_login_time" example:"1600000000"`
	Platform        int      `json:"platform" example:"0"`
	UserType        int32    `json:"user_type" example:"0"`
	UserHash        string   `json:"user_hash"`
	RealName        string   `json:"real_name"`
	IdCard          string   `json:"id_card"`
	TotalCollection int64    `json:"total_collection"  example:"100"` // 藏品总数
	CancelStatus    int      `json:"cancel_status"`
	CancelTm        int      `json:"cancel_tm"`
	CreateAt        int      `json:"create_at"`
	ChannelId       string   `json:"channel_id"`
	ChannelName     string   `json:"channel_name"`
	TotalProfit     int      `json:"total_profit"`
	TotalSales      int      `json:"total_sales"`
	TotalInvite     int      `json:"total_invite"`
	Balance         int      `json:"balance"`
	Invites         []string `json:"invites"`
	Count           int      `json:"count,omitempty"`
}

// GetUserListByKeyWord 根据关键字查询用户列表
func (m *UserModel) GetUserListByKeyWord(searchType, keyword, status, cancelStatus, orderType, orderName, itemId,
	channelId string, minTm, maxTm, offset, size, total int, userIds []string) ([]*UserInfo, error) {
	idArr := make([]string, 0)
	flag := false
	if itemId != "" {
		uSql := "SELECT"
		uSql += " `ncc`.`owner_id`"
		uSql += " FROM"
		uSql += " `nft_collection_casting` AS `ncc`"
		uSql += " LEFT JOIN `user` AS `u` ON `u`.`user_id` = `ncc`.`owner_id` "
		uSql += " WHERE"
		uSql += " `ncc`.`owner_type` = 0  AND `ncc`.is_delete=0 "
		uSql += " AND `u`.`has_real_auth` = 1 "
		uSql += fmt.Sprintf(" and item_id IN ( %s ) ", itemId)
		uSql += " GROUP BY"
		uSql += " `ncc`.`owner_id` "
		uSql += " HAVING"
		uSql += " count("
		uSql += " DISTINCT ( `ncc`.`item_id` ))= " + strconv.Itoa(len(strings.Split(itemId, ",")))

		if total > 0 {

			uSql += fmt.Sprintf(" AND count(1) >= %d", total)
		}

		if err := m.Engine.SQL(uSql).Find(&idArr); err != nil {
			return nil, err
		}
		flag = true
	}

	sql := " SELECT"
	sql += " `u`.`id`,`u`.`user_id`,`u`.`nick_name`,`u`.`mobile_num`,`u`.`avatar`,`u`.`user_type`,`u`.`STATUS`,`u`.`cancel_tm`,"
	sql += "`u`.`cancel_status`,`u`.`channel_id`,`u`.`last_login_time`,`u`.`create_at`,`u`.`user_hash`,`u`.`reg_ip`,count(`ncc`.`id`) AS total_collection"
	sql += " FROM"
	sql += " `user` AS `u`"
	sql += " LEFT JOIN `nft_collection_casting` AS `ncc` ON `u`.`user_id` = `ncc`.`owner_id` AND `ncc`.is_delete=0 "
	sql += " WHERE `u`.`account_type`=0 "

	if flag {
		idStr := "'" + strings.Join(idArr, "','") + "'"
		sql += fmt.Sprintf(" AND `user_id` IN (%s)", idStr)
	}

	if !flag && len(userIds) > 0 {
		uids := strings.Join(userIds, ",")
		sql += fmt.Sprintf(" AND u.`user_id` IN (%s)", uids)
	}

	log.Log.Infof("user_trace: sql:%s", sql)

	if channelId != "" {
		sql += fmt.Sprintf(" AND `channel_id` IN (%s)", channelId)
	}

	//关键字查询
	if keyword != "" {
		if searchType == "uid" {
			sql += " and `u`.`user_id` =" + keyword + " "
		} else {
			sql += " and `u`.`" + searchType + "` LIKE '%" + keyword + "%' "
		}
	}
	//状态查询
	if status != "" {
		sql += fmt.Sprintf(" AND u.status='%s' ", status)
	}

	//注销状态查询
	if cancelStatus != "" {
		sql += fmt.Sprintf(" AND u.cancel_status='%s' ", cancelStatus)
	}

	if minTm > 0 && maxTm > 0 {
		sql += fmt.Sprintf(" AND u.create_at >= %d AND u.create_at <= %d ", minTm, maxTm)
	}

	sql += " GROUP BY `u`.`user_id`"

	//排序查询
	sql += " ORDER BY"
	if orderName != "" {
		sql += fmt.Sprintf(" %s %s", orderName, orderType)
	} else {
		sql += " `u`.`id` DESC"
	}

	sql += " LIMIT ?, ?"

	fmt.Println(sql)
	var list []*UserInfo
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *UserModel) GetUserListByBackend(userId, userHash, mobileNum string, offset, size int) ([]*UserInfo, error) {
	sql := "SELECT u.id, u.user_id, u.nick_name, u.mobile_num, u.avatar, u.user_type,u.status, u.cancel_tm, u.cancel_status," +
		" u.last_login_time, u.create_at, u.user_hash, ur.real_name, ur.city, ur.id_card, total_collection FROM user AS u " +
		"LEFT JOIN  user_real_auth AS ur ON u.user_id=ur.user_id LEFT JOIN (select ncc.owner_id, count(ncc.id) " +
		"as total_collection from nft_collection_casting as ncc WHERE ncc.status=1 group by ncc.owner_id) as ncc " +
		"on u.user_id=ncc.owner_id WHERE u.account_type=0 "

	if userId != "" {
		sql += fmt.Sprintf("AND u.user_id='%s' ", userId)
	}

	if userHash != "" {
		sql += fmt.Sprintf(" AND u.user_hash='%s' ", userHash)
	}

	if mobileNum != "" {
		sql += fmt.Sprintf(" AND u.mobile_num='%s' ", mobileNum)
	}

	sql += " ORDER BY u.id DESC LIMIT ?, ?"
	var list []*UserInfo
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 通过主键id获取用户信息
func (m *UserModel) GetUserById(id string) *models.User {
	uInfo := &models.User{}
	ok, err := dao.AppEngine.Where("id=?", id).Get(uInfo)
	if !ok || err != nil {
		return nil
	}

	return uInfo
}
