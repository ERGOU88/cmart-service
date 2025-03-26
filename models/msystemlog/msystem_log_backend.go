package msystemlog

import (
	"fmt"
	"github.com/go-xorm/xorm"
	"cmart-service/server/models"
)

type SystemLog struct {
	Id               int64  `json:"id" xorm:"pk autoincr BIGINT(20)"`
	SysId            int64  `json:"sys_id" xorm:"not null default 0 comment('系统账号ID') BIGINT(20)"`
	SysUser          string `json:"sys_user" xorm:"default '' comment('用户昵称') VARCHAR(255)"`
	SysRole          string `json:"sys_role" xorm:"default '' comment('用户角色') VARCHAR(255)"`
	Source           int    `json:"source" xorm:"not null default 1 comment('来源   1:空投') TINYINT(1)"`
	LogType          string `json:"log_type" xorm:"default '' comment('记录类型     1：添加   2：修改   3：删除') VARCHAR(200)"`
	LogCont          string `json:"log_cont" xorm:"comment('操作内容') MEDIUMTEXT"`
	LogText          string `json:"log_text" xorm:"comment('备注') MEDIUMTEXT"`
	CreateAt         int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	OpertionUniqueId string `json:"opertion_unique_id" xorm:"not null comment('操作ID') VARCHAR(255)"`
	CreateAtStr      string `json:"create_at_str"`
}

type SystemLogModel struct {
	SystemLog *models.SystemLog
	Engine    *xorm.Session
}

// 实例
func NewSystemLogModel(engine *xorm.Session) *SystemLogModel {
	return &SystemLogModel{
		Engine: engine,
	}
}

// AddSystemLog 添加系统日志
func (m *SystemLogModel) AddSystemLog(info *models.SystemLog) (int64, error) {
	return m.Engine.InsertOne(info)
}

// AddSystemLog 添加系统日志
func (m *SystemLogModel) UpdateSystemLogByOpertionUniqueId(OpertionUniqueId string, info *models.SystemLog) (int64, error) {
	return m.Engine.Where("opertion_unique_id=?", OpertionUniqueId).Update(info)
}

func (m *SystemLogModel) SysemLogInfoBackendByOpertionUniqueId(OpertionUniqueId string) (*models.SystemLog, error) {
	info := &models.SystemLog{}
	ok, err := m.Engine.Where("opertion_unique_id=?", OpertionUniqueId).Get(info)

	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *SystemLogModel) SysemLogListBackend(offset, size int, searchType string, keyword string, logType string, startUnixTime string, endUnixTime string) ([]*SystemLog, error) {
	sql := "SELECT"
	sql += " * "
	sql += " FROM"
	sql += " system_log "
	sql += " WHERE"
	sql += " 1=1"
	if keyword != "" {
		sql += " and " + searchType + " LIKE '%" + keyword + "%'"
	}

	if logType != "" {
		sql += fmt.Sprintf(" and log_type in(%s)", logType)
	}
	//时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `create_at` >= %s", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `create_at` between %s and %s ", startUnixTime, endUnixTime)
		}
	}

	//排序
	sql += " ORDER BY id DESC LIMIT ?, ?"

	var list []*SystemLog
	if err := m.Engine.SQL(sql, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil

}

func (m *SystemLogModel) SysemLogListBackendTotal(searchType string, keyword string, logType string, startUnixTime string, endUnixTime string) (int64, error) {
	sql := "SELECT"
	sql += " count(*) "
	sql += " FROM"
	sql += " system_log "
	sql += " WHERE"
	sql += " 1=1"
	if keyword != "" {
		sql += " and " + searchType + " LIKE '%" + keyword + "%'"
	}

	if logType != "" {
		sql += fmt.Sprintf(" and log_type in(%s)", logType)
	}
	//时间查询
	if startUnixTime != "" && startUnixTime != "0" {
		if startUnixTime > endUnixTime {
			sql += fmt.Sprintf(" and `create_at` >= %s", startUnixTime)
		} else if startUnixTime <= endUnixTime {
			sql += fmt.Sprintf(" and `create_at` between %s and %s ", startUnixTime, endUnixTime)
		}
	}

	return m.Engine.SQL(sql).Count()
}
