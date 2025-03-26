package models

type SystemLog struct {
	Id               int64  `json:"id" xorm:"pk autoincr BIGINT(20)"`
	SysId            int64  `json:"sys_id" xorm:"not null default 0 comment('系统账号ID') BIGINT(20)"`
	SysUser          string `json:"sys_user" xorm:"default '' comment('用户昵称') VARCHAR(255)"`
	SysRole          string `json:"sys_role" xorm:"default '' comment('用户角色') VARCHAR(255)"`
	Source           int    `json:"source" xorm:"not null default 1 comment('来源   1:空投    2.再次空投') TINYINT(1)"`
	LogType          string `json:"log_type" xorm:"default '' comment('记录类型     1：添加   2：修改   3：删除') VARCHAR(200)"`
	LogCont          string `json:"log_cont" xorm:"comment('操作内容') MEDIUMTEXT"`
	LogText          string `json:"log_text" xorm:"comment('备注') MEDIUMTEXT"`
	CreateAt         int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	OpertionUniqueId string `json:"opertion_unique_id" xorm:"not null comment('操作ID') VARCHAR(255)"`
}
