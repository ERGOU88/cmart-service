package mnotify

import (
	"github.com/go-xorm/xorm"
	"cmart-service/server/global/app/log"
	"cmart-service/server/models"
	"fmt"
)

type NotifyModel struct {
	SystemNotify   *models.SystemMessage
	Engine         *xorm.Session
}

// 实例
func NewNotifyModel(engine *xorm.Session) *NotifyModel {
	return &NotifyModel{
		SystemNotify: new(models.SystemMessage),
		Engine: engine,
	}
}

// 获取系统通知
func (m *NotifyModel) GetSystemNotify(userId string, offset, size int) []*models.SystemMessage {
	sql := "SELECT `id`, `cover`, `send_type`, `receive_id`, `system_topic`, `system_content`, `send_time`, `extra`, " +
		"`status`, `jump_type`, `jump_param` FROM system_message "
	if userId != "" {
		sql = fmt.Sprintf("%s WHERE receive_id=%s AND send_status=0 OR send_default=1 AND send_status=0", sql, userId)
	} else {
		sql = fmt.Sprintf("%s WHERE receive_id='' AND send_default=1 AND send_status=0", sql)
	}

	sql = fmt.Sprintf("%s ORDER BY id DESC LIMIT %d, %d", sql, offset, size)

	var list []*models.SystemMessage
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil
	}

	return list
}


// 通过id获取通知详情
func (m *NotifyModel) GetSystemNotifyById(systemId string) *models.SystemMessage {
	msg := new(models.SystemMessage)
	ok, err := m.Engine.Where("id=?", systemId).Get(msg)
	if !ok || err != nil {
		return nil
	}

	return msg
}

func (m *NotifyModel) UpdateSystemNotifyStatus(userId string, id int64) error {
	sql := fmt.Sprintf("UPDATE `system_message` SET `status`=1 WHERE id <= %d AND receive_id=%s AND send_status=0", id, userId)
	if _, err := m.Engine.Exec(sql); err != nil {
		return err
	}

	return nil
}

// 获取未读系统消息总数
//func (m *NotifyModel) GetUnreadSystemMsgNum(userId string) int64 {
//	count, err := m.Engine.Where("status=0 AND receive_id=? AND send_status=0", userId).Count(&models.SystemMessage{})
//	if err != nil {
//		return 0
//	}
//
//	return count
//}

// 获取未读消息总数
func (m *NotifyModel) GetUnreadMsgNum(userId string, lastReadId int64) int64 {
	log.Log.Infof("notify_trace: userId:%s, lastReadId:%d", userId, lastReadId)
	count, err := m.Engine.Where("id > ? AND send_status=0 AND send_default=1 OR id > ? AND receive_id=? AND send_status=0",
		lastReadId, lastReadId, userId).Count(&models.SystemMessage{})
	if err != nil {
		return 0
	}

	return count
}

// 添加消息通知
func (m *NotifyModel) AddMsgNotify(sendTm, sendType int, userId, content, topic string) (int64, error) {
	notify := new(models.SystemMessage)
	notify.SendTime = sendTm
	notify.ReceiveId = userId
	notify.SystemContent = content
	notify.SystemTopic = topic
	notify.SendId = "app"
	notify.CreateAt = sendTm
	notify.SendType = sendType
	return m.Engine.InsertOne(notify)
}
