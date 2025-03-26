package mnotify

import (
	"fmt"
	"cmart-service/server/models"
	"cmart-service/server/global/backend/log"
)

// 管理后台获取系统通知
// sendStatus 发送状态 -1 全部 0 已发送 1 未发送
// sendDefault 通知类型 0 指定玩家 1 全部玩家
func (m *NotifyModel) GetSystemNotifyList(offset, size int, sendStatus, sendDefault string) ([]*models.SystemMessage, error) {
	m.Engine.Where("send_type=0")
	if sendStatus != "-1" {
		m.Engine.And( "send_status=?", sendStatus)
	}

	if sendDefault != "-1" {
		m.Engine.And("send_default=?", sendDefault)
	}

	var list []*models.SystemMessage
	if err := m.Engine.Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取系统消息总数
func (m *NotifyModel) GetSystemNotifyTotal(sendStatus, sendDefault string) int64 {
	m.Engine.Where("send_type=0")
	if sendStatus != "-1" {
		m.Engine.And( "send_status=?", sendStatus)
	}

	if sendDefault != "-1" {
		m.Engine.And("send_default=?", sendDefault)
	}

	total, err := m.Engine.Count(&models.SystemMessage{})
	if err != nil {
		log.Log.Errorf("notify_trace: get msg total fail, err:%s", err)
	}

	return total
}

// 添加系统通知
func (m *NotifyModel) AddSystemNotify(msg *models.SystemMessage) (int64, error) {
	return m.Engine.InsertOne(msg)
}

// 添加系统通知（多个）
func (m *NotifyModel) AddMultiSystemNotify(msg []*models.SystemMessage) (int64, error)  {
	return m.Engine.InsertMulti(msg)
}

// 更新系统通知消息发送状态（已发送 0 /已撤回 2）
func (m *NotifyModel) UpdateSendStatus(status, id int64) error {
	sql := fmt.Sprintf("UPDATE `system_message` SET `send_status`=%d WHERE id = %d", status, id)
	if _, err := m.Engine.Exec(sql); err != nil {
		return err
	}

	return nil
}

// 获取所有定时系统通知
func (m *NotifyModel) GetTimedSystemNotify() []*models.SystemMessage {
	sql := "SELECT * FROM system_message WHERE send_type=0 AND has_timed=1 AND send_status=1 ORDER BY id DESC LIMIT 0, 200"
	var list []*models.SystemMessage
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil
	}

	return list

}

// 删除系统通知
func (m *NotifyModel) DelSystemNotify(id int64) (int64, error) {
	return m.Engine.ID(id).Delete(&models.SystemMessage{})
}


