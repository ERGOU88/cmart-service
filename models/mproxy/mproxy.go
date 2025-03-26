package mproxy

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/backend/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/util"

	//"cmart-service/server/global/backend/log"
	"github.com/go-xorm/xorm"
	"time"
	"fmt"
)

type ProxyModel struct {
	Engine        *xorm.Session
}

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
}

type ProxyLoginParam struct {
	Account       string      `json:"account" binding:"required"`
	Password      string      `json:"password" binding:"required"`
	Code         string       `json:"code"`
	Id           string       `json:"id"`
}

type ProxyWithdrawal struct {
	BankName    string     `json:"bank_name" binding:"required"`
	CardNum     string     `json:"card_num" binding:"required"`
	Open        string     `json:"open" binding:"required"`
	MobileNum   string     `json:"mobile_num"`
	Amount      int        `json:"amount" binding:"required"`
	SmsCode     string     `json:"sms_code" binding:"required"`
}

type ChangePwdParam struct {
	OldPwd        string       `json:"old_pwd" binding:"required"`
	NewPwd        string       `json:"new_pwd" binding:"required"`
}

type SetProxyRateParam struct {
	Account       string       `json:"account" binding:"required"`
	Rate          int          `json:"rate" binding:"required"`
}

func NewProxyModel(engine *xorm.Session) *ProxyModel {
	return &ProxyModel{
		Engine: engine,
	}
}

func (m *ProxyModel) AddProxy(proxy *models.Proxy) (int64, error) {
	return m.Engine.InsertOne(proxy)
}

func (m *ProxyModel) UpdateProxyInfo(condition, cols string, proxy *models.Proxy) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(proxy)
}

func (m *ProxyModel) GetProxyInfo(condition string) (*models.Proxy, error) {
	info := &models.Proxy{}
	ok, err := m.Engine.Where(condition).Get(info)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, nil
	}

	return info, nil
}


func (m *ProxyModel) AddProxyBalance(account string, balance, total int) (int64, error) {
	now := int(time.Now().Unix())

	info := &models.ProxyBalance{
		Account: account,
		Balance: int64(balance),
		Total: int64(total),
		CreateAt: now,
		UpdateAt: now,
	}

	return m.Engine.InsertOne(info)
}


const (
	UPDATE_PROXY_BALANCE = "UPDATE `proxy_balance` SET `balance` = `balance` + ?, `total`= `total` + ?, `update_at`=? WHERE `account`=? " +
		"AND `balance` + ? >= 0 AND `total` + ? >=0  LIMIT 1"
)
func (m *ProxyModel) UpdateProxyBalance(profit, amount int, userId string) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_PROXY_BALANCE, profit, amount, time.Now().Unix(), userId, profit, amount)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

func (m *ProxyModel) GetProxyBalance(account string) (*models.ProxyBalance, error) {
	info := &models.ProxyBalance{}

	ok, err := m.Engine.Where("account=?", account).Get(info)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, nil
	}

	return info, nil
}

type PromotionProfitRecord struct {
	Id          int    `json:"id" xorm:"not null pk autoincr comment('ID') INT(11)"`
	Rate        int    `json:"rate" xorm:"not null comment('当前平台推广给予的分成比例 保留两位小数  扩大1w倍') INT(8)"`
	ProfitType  int    `json:"profit_type" xorm:"not null default 0 comment('分润类型 0 全民分润 1 代理分润') TINYINT(2)"`
	Profit      int    `json:"profit" xorm:"not null default 0 comment('获得的利润 扩大100w倍') INT(11)"`
	DivisibleAmount int64  `json:"divisible_amount" xorm:"not null default 0 comment('实际可分润的金额') BIGINT(20)"`
	OrderId     string `json:"order_id" xorm:"not null default '' comment('订单id') VARCHAR(50)"`
	PayAmount   int    `json:"pay_amount" xorm:"not null default 0 comment('订单金额（分）') INT(10)"`
	OrderUserId string `json:"order_user_id" xorm:"not null comment('订单的用户id') VARCHAR(60)"`
	UserId      string `json:"user_id" xorm:"not null comment('分润的用户id/代理id') VARCHAR(60)"`
	CreateAt    int    `json:"create_at" xorm:"comment('创建时间') INT(11)"`
	UpdateAt    int    `json:"update_at" xorm:"comment('更新时间') INT(11)"`
	DivideType  int    `json:"divide_type" xorm:"not null default 0 comment('分成类型  0 自己 1 爸爸 2 爷爷') INT(3)"`
	DateInfo    string `json:"date_info" xorm:"not null default '' comment('日期') VARCHAR(60)"`
	Name        string `json:"name" xorm:"-"`
}

// 获取代理收益列表
func (m *ProxyModel) GetProxyProfitListByCondition(account, orderUid, orderId, minDate, maxDate, profitType string, offset, size int) ([]*PromotionProfitRecord, error) {
	var list []*PromotionProfitRecord
	engine := m.Engine
	if profitType != "" {
		engine.Where("profit_type=?", profitType)
	}

	if account != "" {
		engine.Where("user_id=?", account)
	}

	if orderUid != "" {
		engine.Where("order_user_id=?", orderUid)
	}

	if orderId != "" {
		engine.Where("order_id=?", orderId)
	}

	if minDate != "" && maxDate != "" {
		engine.Where("date_info >= ? AND date_info <= ?", minDate, maxDate)
	}

	if err := engine.Limit(size, offset).Desc("id").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *ProxyModel) GetProxyProfitTotalByCondition(account, orderUid, orderId, minDate, maxDate, profitType string) (int64, error) {
	engine := m.Engine
	if profitType != "" {
		engine.Where("profit_type=?", profitType)
	}

	if account != "" {
		engine.Where("user_id=?", account)
	}

	if orderUid != "" {
		engine.Where("order_user_id=?", orderUid)
	}

	if orderId != "" {
		engine.Where("order_id=?", orderId)
	}

	if minDate != "" && maxDate != "" {
		engine.Where("date_info >= ? AND date_info <= ?", minDate, maxDate)
	}

	total, err := engine.Count(&models.PromotionProfitRecord{})
	if err != nil {
		log.Log.Errorf("proxy_trace:get profit record total fail, err:%s", err)
	}

	return total, nil
}

type ProxyUserInfo struct {
	InviteeId      string    `json:"invitee_id"`
	CreateAt       int       `json:"create_at"`
	NickName       string    `json:"nick_name"`
	Sales          string    `json:"sales"`
}

// 代理拉新列表
func (m *ProxyModel) GetProxyUserList(accountIds, uid, minDate, maxDate, inviteType string, offset, size int) ([]*ProxyUserInfo, int64, error) {
	var list []*ProxyUserInfo
	sql := "SELECT invitee_id,create_at FROM user_invite_record WHERE status=1 "
	totalSql := "SELECT count(1) FROM user_invite_record WHERE status=1 "
	if accountIds != "" {
		sql += fmt.Sprintf(" AND inviter_id in(%s) AND invite_type=%s", accountIds, inviteType)
		totalSql += fmt.Sprintf(" AND inviter_id in(%s) AND invite_type=%s", accountIds, inviteType)
	}

	if uid != "" {
		sql += fmt.Sprintf(" AND invitee_id=%s ", uid)
		totalSql += fmt.Sprintf(" AND invitee_id=%s ", uid)
	}

	if minDate != "" && maxDate != "" {
		sql += fmt.Sprintf(" AND date_info>='%s' AND date_info<='%s' ", minDate, maxDate)
		totalSql += fmt.Sprintf(" AND date_info>='%s' AND date_info<='%s' ", minDate, maxDate)
	}

	log.Log.Infof("totalSql:%s", sql)
	total, _ := m.Engine.SQL(totalSql).Count(&models.UserInviteRecord{})

	sql += fmt.Sprintf(" ORDER BY id DESC LIMIT %d, %d", offset, size)
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

type ProxyDetail struct {
	Id            int    `json:"id"`
	Account       string `json:"account" xorm:"not null comment('账户') unique VARCHAR(45)"`
	Name          string `json:"name" xorm:"default '' comment('代理名称') VARCHAR(45)"`
	RealName      string `json:"real_name" xorm:"default '' comment('真实姓名') VARCHAR(45)"`
	ParentAccount string `json:"parent_account" xorm:"comment('上一级代理account') index VARCHAR(45)"`
	Status        int    `json:"status" xorm:"default 0 comment('状态 0 正常 1 冻结') TINYINT(3)"`
	ShareCode     string `json:"share_code" xorm:"not null comment('邀请码') unique VARCHAR(45)"`
	Level         int    `json:"level" xorm:"not null comment('用户等级，总代为1') TINYINT(1)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	Rate          int    `json:"rate" xorm:"not null comment('分成 例如1.05% 则 记录为105') INT(8)"`
	TopAccount    string `json:"top_account" xorm:"comment('顶级代理账号') VARCHAR(45)"`
	MobileNum     string `json:"mobile_num"`
	DailySales    int64  `json:"daily_sales"`      // 当日销售额
	DailyNetSales int64  `json:"daily_net_sales"`  // 当日净销售额
	DailyNewUsers int64  `json:"daily_new_users"`  // 当日新增用户
	DailyProfit   int64  `json:"daily_profit"`     // 当日收益
	TotalSales    int64  `json:"total_sales"`
	TotalNetSales int64  `json:"total_net_sales"`
	TotalProfit   int64  `json:"total_profit"`
	TotalNewUsers int64  `json:"total_new_users"`
}


type ProxyStat struct {
	Id            int    `json:"id"`
	Account       string `json:"account" xorm:"not null comment('账户') unique VARCHAR(45)"`
	Name          string `json:"name" xorm:"default '' comment('代理名称') VARCHAR(45)"`
	RealName      string `json:"real_name" xorm:"default '' comment('真实姓名') VARCHAR(45)"`
	ParentAccount string `json:"parent_account" xorm:"comment('上一级代理account') index VARCHAR(45)"`
	Status        int    `json:"status" xorm:"default 0 comment('状态 0 正常 1 冻结') TINYINT(3)"`
	ShareCode     string `json:"share_code" xorm:"not null comment('邀请码') unique VARCHAR(45)"`
	Level         int    `json:"level" xorm:"not null comment('用户等级，总代为1') TINYINT(1)"`
	CreateAt      int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	Rate          int    `json:"rate" xorm:"not null comment('分成 例如1.05% 则 记录为105') INT(8)"`
	TopAccount    string `json:"top_account" xorm:"comment('顶级代理账号') VARCHAR(45)"`
	Balance       int    `json:"balance"`          // 余额
	Total         int    `json:"total"`            // 总收益
	DailySales    int64  `json:"daily_sales"`      // 当日销售额
	DailyNetSales int64  `json:"daily_net_sales"`  // 当日净销售额
	DailyNewUsers int64  `json:"daily_new_users"`  // 当日新增用户
	DailyProfit   int64  `json:"daily_profit"`     // 当日收益

	TotalSales    int64  `json:"total_sales"`
	TotalNetSales int64  `json:"total_net_sales"`
	TotalNewUsers int64  `json:"total_new_users"`
	TotalProfit   int64  `json:"total_profit"`     // 流水统计的总收益
	Date          string `json:"date"`
}

// 后台首页统计数据
type ProxyHomePageInfo struct {
	NewUserList    interface{}                 `json:"new_user_list"`    // 新增用户数据
	ProfitList     interface{}                 `json:"profit_list"`      // 佣金数据
	SalesList      interface{}                 `json:"sales_list"`       // 销售额数据
}

// 分页获取代理列表
func (m *ProxyModel) GetProxyList(condition string, offset, size int) ([]*models.Proxy, error) {
	var list []*models.Proxy
	if err := m.Engine.Where(condition).Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取代理总数
func (m *ProxyModel) GetProxyTotal(condition string) (int64, error) {
	return m.Engine.Where(condition).Count(&models.Proxy{})
}

// 获取某代理名下所有子代帐号
func (m *ProxyModel) GetAllProxyAccountByCondition(condition string) ([]string, error) {
	var list []string
	if err := m.Engine.Table(&models.Proxy{}).Select("account").Where(condition).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}


// 获取代理总收益、总销售额[包含名下所有子代的收益及销售额] 可通过指定日期查询
//func (m *ProxyModel) GetSalesByProxy(accounts []string, minDate, maxDate, groupBy string) ([]int64, error) {
//	engine := m.Engine.Table(&models.PromotionProfitRecord{})
//	engine.Where("profit_type=1").In("user_id", accounts)
//
//	if minDate != "" && maxDate != "" {
//		engine.Where("date_info>=? AND date_info<=?", minDate, maxDate)
//	}
//
//	if groupBy != "" {
//		engine.GroupBy("date_info")
//	}
//
//	return engine.SumsInt(&models.PromotionProfitRecord{}, "pay_amount", "profit")
//}

type ProfitAndSalesInfo struct {
	PayAmount    int64    `json:"pay_amount"`
	Profit       int64    `json:"profit"`
	DateInfo     string   `json:"date_info"`
}

//// 获取代理总收益、总销售额[包含名下所有子代的收益及销售额] 可通过指定日期查询
//func (m *ProxyModel) GetSalesByProxy(accounts, minDate, maxDate string) ([]*Stat, error) {
//	sql := fmt.Sprintf("SELECT sum(pay_amount) as sum, date_info as dt FROM promotion_profit_record WHERE profit_type=1 AND user_id in(%s)", accounts)
//
//	if minDate != "" && maxDate != "" {
//		sql += fmt.Sprintf(" AND date_info>='%s' AND date_info <='%s' GROUP BY date_info", minDate, maxDate)
//	}
//
//	var list []*Stat
//	if err := m.Engine.SQL(sql).Find(&list); err != nil {
//		return nil, err
//	}
//
//	return list, nil
//}

// 获取代理总收益、总销售额[包含名下所有子代的收益及销售额] 可通过指定日期查询
func (m *ProxyModel) GetSalesByProxy(accounts, minDate, maxDate string) ([]*Stat, error) {
	sql := fmt.Sprintf("SELECT sum(pay_amount) as sum, sum(divisible_amount) as sum_net_sales, any_value(date_info) as dt FROM promotion_profit_record WHERE profit_type=1 AND divide_type=0 AND user_id in(%s)", accounts)

	if minDate != "" && maxDate != "" {
		sql += fmt.Sprintf(" AND date_info>='%s' AND date_info <='%s' GROUP BY date_info", minDate, maxDate)
	}

	var list []*Stat
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 销售额（全民代理\
func (m *ProxyModel) GetSalesByUser(userId string) (*Stat, error) {
	sql := fmt.Sprintf("SELECT sum(pay_amount) as sum FROM promotion_profit_record WHERE profit_type=0 AND divide_type=0 AND user_id ='%s'", userId)

	stat := &Stat{}
	ok, err := m.Engine.SQL(sql).Get(stat)
	if !ok || err != nil {
		return nil, err
	}

	return stat, nil
}

// 获取用户拉取的新用户总数[全民代理]
func (m *ProxyModel) GetNewUserByUser(userId string) (*Stat, error) {
	sql := fmt.Sprintf("SELECT count(1) AS count FROM user_invite_record WHERE inviter_id='%s' AND invite_type=0 ", userId)
	stat := &Stat{}
	ok, err := m.Engine.SQL(sql).Get(stat)
	if !ok || err != nil {
		return nil, err
	}

	return stat, nil
}

// 获取用户拉取的新用户[全民代理]
func (m *ProxyModel) GetNewUserListByUser(userId string) ([]string, error) {
	sql := fmt.Sprintf("SELECT invitee_id FROM user_invite_record WHERE inviter_id='%s' AND invite_type=0 ", userId)
	var list []string
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}
	
	return list, nil
}

// 获取代理收益
func (m *ProxyModel) GetProfitByProxy(account, minDate, maxDate string) ([]*Stat, error) {
	sql := fmt.Sprintf("SELECT sum(profit) as profit, any_value(date_info) as dt FROM promotion_profit_record WHERE profit_type=1 AND user_id='%s'", account)
	if minDate != "" && maxDate != "" {
		sql += fmt.Sprintf(" AND date_info>='%s' AND date_info <='%s' GROUP BY date_info", minDate, maxDate)
	}

	var list []*Stat
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取全民代理总收益
func (m *ProxyModel) GetTotalProfitByUser(userId, profitType, minDate, maxDate string) (*Stat, error) {
	sql := fmt.Sprint("SELECT sum(profit) as profit, count(1) AS count FROM promotion_profit_record WHERE 1=1 ")
	if profitType != "" {
		sql += fmt.Sprintf(" AND profit_type=%s ", profitType)
	}

	if minDate != "" && maxDate != "" {
		sql += fmt.Sprintf(" AND date_info>='%s' AND date_info <='%s' ", minDate, maxDate)
	}

	if userId != "" {
		sql += fmt.Sprintf(" AND user_id='%s' ", userId)
	}

	log.Log.Infof("sql:%s", sql)
	stat := &Stat{}
	ok, err := m.Engine.SQL(sql).Get(stat)
	if !ok || err != nil {
		return nil, err
	}

	return stat, nil
}

type Stat struct {
	Sum           int64   `json:"sum"`
	SumNetSales   int64   `json:"sum_net_sales"`
	Profit        int64   `json:"profit"`
	Count         int64   `json:"count"`
	Avg           int64   `json:"avg"`
	Dt            string  `json:"dt,omitempty"`
	Id            int64   `json:"id,omitempty"`
	Name          string  `json:"name,omitempty"`
	Rate          string  `json:"rate,omitempty"`
}

// 获取代理名下新增用户数[包含名下所有子代] 可通过指定日期查询
func (m *ProxyModel) GetNewUserByProxy(accountIds, minDate, maxDate string) ([]*Stat, error) {
	sql := fmt.Sprintf("SELECT count(1) AS count, any_value(date_info) AS dt FROM user_invite_record WHERE inviter_id in (%s) AND invite_type=1 ", accountIds)
	if minDate != "" && maxDate != "" {
		sql += fmt.Sprintf(" AND date_info>='%s' AND date_info<='%s' GROUP BY date_info", minDate, maxDate)
	}
	//engine := m.Engine.Table(&models.UserInviteRecord{})
	//engine.Where("invite_type=1").In("inviter_id", accounts)
	//
	//if minDate != "" && maxDate != "" {
	//	engine.Where("date_info>=? AND date_info<=?", minDate, maxDate)
	//}
	//
	//
	//return engine.Count(&models.UserInviteRecord{})
	var list []*Stat
	if err := m.Engine.SQL(sql).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取代理邀请码
func (m *ProxyModel) GetProxyShareCode() string {
	shareCode := fmt.Sprint(util.GetXID())
	//if len(uid) == 8 {
	//	return uid
	//}
	rds := dao.NewRedisDao()
	ok, err := rds.EXISTS(rdskey.INVITE_CODE_INCR)
	if err != nil {
		log.Log.Errorf("proxy_trace: uid incr err:%s", err)
		return shareCode
	}

	if !ok {
		rds.Set(rdskey.INVITE_CODE_INCR,  300000)
	}

	num := util.GenerateRandnum(1, 10)
	incr, err := rds.INCRBY(rdskey.INVITE_CODE_INCR, int64(num))
	if err != nil {
		log.Log.Errorf("proxy_trace: uid incr err:%s", err)
	}

	return fmt.Sprint(incr)
}

// 获取未设置收益点数的三级代列表
func (m *ProxyModel) GetWithoutRateProxyList(topAccount string, offset, size int) ([]*models.Proxy, error) {
	var list []*models.Proxy
	if err := m.Engine.Where("top_account=? AND rate=0", topAccount).Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取未设置收益点数的三级代总数
func (m *ProxyModel) GetTotalWithoutRateProxy(topAccount string) (int64, error) {
	return m.Engine.Where("top_account=? AND rate=0", topAccount).Count(&models.Proxy{})
}
