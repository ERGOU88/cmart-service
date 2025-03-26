package models

type Proxy struct {
	Id            int    `json:"id" xorm:"not null pk autoincr comment('ID') INT(11)"`
	Account       string `json:"account" xorm:"not null comment('账户') unique VARCHAR(45)"`
	Password      string `json:"password" xorm:"not null comment('密码(加密)') VARCHAR(45)"`
	Name          string `json:"name" xorm:"default '' comment('代理名称') VARCHAR(45)"`
	RealName      string `json:"real_name" xorm:"default '' comment('真实姓名') VARCHAR(45)"`
	MobileNum     string `json:"mobile_num" xorm:"not null default '' comment('手机号') VARCHAR(30)"`
	ParentAccount string `json:"parent_account" xorm:"comment('上一级代理account') index VARCHAR(45)"`
	Status        int    `json:"status" xorm:"default 0 comment('状态 0 正常 1 冻结') TINYINT(3)"`
	ShareCode     string `json:"share_code" xorm:"not null comment('邀请码') unique VARCHAR(45)"`
	Level         int    `json:"level" xorm:"not null comment('用户等级，总代为1') TINYINT(1)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt      int    `json:"update_at" xorm:"not null default 0 comment('更新时间') INT(11)"`
	Rate          int    `json:"rate" xorm:"not null comment('分成 例如1.05% 则 记录为105') INT(8)"`
	Ratio         string `json:"ratio" xorm:"not null default '' comment('分成比率 例如 [1000:9000]') VARCHAR(50)"`
	TopAccount    string `json:"top_account" xorm:"comment('顶级代理账号') VARCHAR(45)"`
}
