package job

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/models/mnotify"
	"time"
)

// 检测定时推送 是否已发送（每2分钟）
func CheckTimedNotify() {
	ticker := time.NewTicker(time.Minute * 2)
	defer ticker.Stop()

	for {
		select {
		case <- ticker.C:
			// 检测定时推送 是否已发送
			checkTimedNotify()
		}
	}

}

// 执行检测任务 检测定时广播推送 是否已发送 修改消息发送状态
func checkTimedNotify() {
	session := dao.AppEngine.NewSession()
	defer session.Close()
	nmodel := mnotify.NewNotifyModel(session)
	list := nmodel.GetTimedSystemNotify()
	if list == nil {
		return
	}

	now := int(time.Now().Unix())
	for _, notify := range list {
		// 发送时间 > 当前时间 或 状态不是未发送
		if notify.SendTime > now || notify.SendStatus != 1 {
			continue
		}

		// 发送时间 <= 当前时间 表示已发送
		if notify.SendTime <= now {
			notify.SendStatus = 0
		}

		if err := nmodel.UpdateSendStatus(0, notify.Id); err != nil {
			log.Log.Errorf("notify_trace: update msg send status fail, msg:%+v, err:%s", notify, err)
		}
	}
}

