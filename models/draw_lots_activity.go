package models

type DrawLotsActivity struct {
	Id              int    `json:"id" xorm:"not null pk autoincr comment('自增主键') INT(11)"`
	ItemId          string `json:"item_id" xorm:"not null default '' comment('抽签活动关联的物品id[藏品等]') index VARCHAR(128)"`
	Title           string `json:"title" xorm:"not null default '' comment('标题') VARCHAR(512)"`
	Introduction    string `json:"introduction" xorm:"not null default '' comment('介绍') VARCHAR(512)"`
	Cover           string `json:"cover" xorm:"not null default '' comment('封面图') VARCHAR(512)"`
	BeginTm         int    `json:"begin_tm" xorm:"not null default 0 comment('抽签活动开始时间') INT(11)"`
	EndTm           int    `json:"end_tm" xorm:"not null default 0 comment('抽签活动结束时间') INT(11)"`
	ExecTm          int    `json:"exec_tm" xorm:"not null default 0 comment('执行抽签任务时间') INT(11)"`
	PublishTm       int    `json:"publish_tm" xorm:"not null default 0 comment('抽签结果公布时间') INT(11)"`
	ActivityType    int    `json:"activity_type" xorm:"not null default 0 comment('活动类型 0. 抽签提前购') index TINYINT(1)"`
	WinLotteryTotal int    `json:"win_lottery_total" xorm:"not null default 0 comment('中签总数') INT(11)"`
	EntityType      int    `json:"entity_type" xorm:"not null default 0 comment('实体类型 0. 藏品') TINYINT(1)"`
	Status          int    `json:"status" xorm:"not null default 0 comment('活动状态（0. 关闭 1. 正常 2. 完成抽签）') index TINYINT(1)"`
	IsDelete        int    `json:"is_delete" xorm:"not null default 0 comment('是否已经删除 0 未删除 1 已删除') TINYINT(1)"`
	CreateAt        int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	UpdateAt        int    `json:"update_at" xorm:"not null default 0 comment('修改时间') INT(11)"`
	LimitPurchase   int    `json:"limit_purchase" xorm:"not null default 0 comment('抽签优先购限制购买数量 0表示无限制') INT(8)"`
}
