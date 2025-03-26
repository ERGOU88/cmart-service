package mblindbox

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mdraw"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"time"
)

type BlindBoxSummaryRecord struct {
	Id               int    `json:"id" xorm:"not null pk autoincr INT(10)"`
	BlindBoxName     string `json:"blind_name" xorm:"not null default '' comment('盲盒名称') VARCHAR(255)"`
	ItemId           string `json:"blind_id" xorm:"not null default '0' comment('盲盒ID') VARCHAR(255)"`
	UserId           int    `json:"user_id" xorm:"not null default 0 comment('用户ID') index INT(10)"`
	MobileNum        string `json:"mobile_num" xorm:"comment('手机号') VARCHAR(255)"`
	OpertionUniqueId string `json:"opertion_unique_id" xorm:"not null default '' comment('操作ID') VARCHAR(255)"`
	Status           int    `json:"status" xorm:"not null default 0 comment('状态   1：成功   0：失败') TINYINT(1)"`
	Type             int    `json:"type" xorm:"not null default 1 comment('类型   1：空投') TINYINT(1)"`
	CreateAt         int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	CreateAtStr      string `json:"create_at_str"`
}

// 盲盒主题系列信息
type SeriesInfo struct {
	SeriesName         string `json:"seriesname"`
	Id                 string `json:"seriesid"`
	SeriesCover        string `json:"prvurl"`
	CreatorName        string `json:"developer"`
	CreatorAvatar      string `json:"devurl"`
	SaleTime           int    `json:"releasetime" xorm:"-"` // 发售时间戳
	Soldout            int    `json:"soldout" xorm:"-"`     // 0:系列中有至少一件可以购买的单品，1:所有的单品已售尽
	DynamicImg         string `json:"dynamicImg"`           // 动态图片
	BeginAppointmentTm int    `json:"beginAppointmentTm"`   // 开始预约时间戳
	EndAppointmentTm   int    `json:"endAppointmentTm"`     // 结束预约时间戳
	DisplayStatus      int    `json:"display_status"`       // 展示状态 后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄
	SeriesStatus       int    `json:"series_status"`        // 系列状态 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄
	LabelType          int    `json:"label_type" xorm:"-"`  // 标签类型 0 无 1 空投福利
}

type SeriesDetail struct {
	SeriesName      string `json:"seriesname"`
	Id              string `json:"seriesid"`
	BackgroundImage string `json:"seriesbg"`
	SeriesDetail    string `json:"seriestext"`
	Count           int    `json:"itemcount" xorm:"-"`
	Prvurl          string `json:"prvurl" xorm:"-"`
	Developer       string `json:"developer" xorm:"-"`
	Devurl          string `json:"devurl" xorm:"-"`
	ShareUrl        string `json:"shareUrl" xorm:"-"`

	Goods []*BlindBoxInfo `json:"goods" xorm:"-"`
}

type LevelInfo struct {
	LevelNum  int    `json:"level_num"`
	LevelName string `json:"level_name"`
	IconUrl   string `json:"icon_url"`
}

type BlindBoxInfo struct {
	Sellable       int    `json:"sellable"` // 1可售 0不可售
	BlindBoxName   string `json:"blind_box_name"`
	BlindId        string `json:"blind_id"`
	BlindBoxImage  string `json:"blind_box_image"`
	BlindBoxDetail string `json:"blind_box_detail"`
	CreatorName    string `json:"creator_name"`
	CreatorAvatar  string `json:"creator_avatar"`
	Tag            string `json:"tag"`
	CurPrice       string `json:"price"`
	Stock          int    `json:"quantity"`
	//RemainCount           int    `json:"remaincount"`
	SaleTime int `json:"sale_time"`
	//Release               int    `json:"release,omitempty"`
	MediaType string `json:"media_type"`
	MediaUrl  string `json:"media_url,omitempty"`
	//SoldNum               int    `json:"sold_num"`
	SaleDate           string `json:"sale_date"`
	DynamicImg         string `json:"dynamic_img,omitempty"`
	SellingPoint       string `json:"selling_point"`
	BeginAppointmentTm int    `json:"begin_appointment_tm"`
	EndAppointmentTm   int    `json:"end_appointment_tm"`
	BlindBoxStatus     int    `json:"blind_status"`       // 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄 6 抽签待公布 7 抽签已公布
	RemainDuration     int    `json:"remain_duration"`    // 发售剩余时长
	AppointmentRemain  int    `json:"appointment_remain"` // 预约剩余时长
	//HasActivity           int    `json:"has_activity"`            // 是否有活动
	//AdvancePurchaseTm     int    `json:"advance_purchase_tm"`     // 提前购时间
	//ActivityId            int    `json:"activity_id"`             // 活动id
	//AdvancePurchaseRemain int    `json:"advance_purchase_remain"` // 提前购剩余时长
	Appm         int    `json:"appm"`           // 是否预约 1 已预约 0 未预约
	IapProductId string `json:"iap_product_id"` // 苹果商品id
	//EndAssistRemain        int   `json:"end_assist_remain"`       // 结束助力剩余时长
	//BlindBoxType int `json:"blind_type"` // 盲盒类型 0 用于售卖 1 用于空投

	//LevelInfo *LevelInfo `json:"level_info"`
}

type BlindBoxSimple struct {
	Name         string     `json:"name"`
	BlindId      string     `json:"blindId"`
	MediaUrl     string     `json:"media_url"`
	Details      string     `json:"details"`
	Quantity     int        `json:"quantity"`
	Type         string     `json:"type"`
	Tag          string     `json:"tag"`
	Developer    string     `json:"developer"`
	Devurl       string     `json:"devurl"`
	Roty1        int        `json:"roty1"`
	Roty2        int        `json:"roty2"`
	Realitem     int        `json:"realitem"`
	PrvModel     string     `json:"prvmodel"` // 3d模型
	Prvurl       string     `json:"prvurl"`
	DynamicImg   string     `json:"dynamicImg"`
	SellingPoint string     `json:"sellingPoint"`
	CreateAt     int        `json:"create_at"`
	Params3d     *Params3d  `json:"params3d"`      // 3D模型相关参数
	BlindBoxType int        `json:"blind_type"`    // 盲盒类型 0 售卖型 1 空投型
	ShareContent string     `json:"share_content"` // 盲盒分享内容
	ContractAddr string     `json:"contract_addr"` // 合约地址
	LevelInfo    *LevelInfo `json:"level_info"`
}

type BlindBoxDetail struct {
	Sellable              int                         `json:"sellable"` // 1可售 0不可售
	Release               int                         `json:"release,omitempty"`
	Name                  string                      `json:"name"`
	ItemId                string                      `json:"itemid"`
	MediaUrl              string                      `json:"media_url"`
	Details               string                      `json:"details"`
	Price                 string                      `json:"price"`
	Quantity              int                         `json:"quantity"`
	Remain                int                         `json:"remain"`
	Type                  string                      `json:"type"`
	Tag                   string                      `json:"tag"`
	Developer             string                      `json:"developer"`
	Devurl                string                      `json:"devurl"`
	Templateid            string                      `json:"templateid"`
	Roty1                 int                         `json:"roty1"`
	Roty2                 int                         `json:"roty2"`
	Realitem              int                         `json:"realitem"`
	Owned                 int                         `json:"owned"`        // 1 已拥有 0 未拥有
	Appm                  int                         `json:"appm"`         // 是否预约 1 已预约 0 未预约
	PrvModel              string                      `json:"prvmodel"`     // 3d模型
	IapProductId          string                      `json:"iapProductId"` // 苹果商品id
	Prvurl                string                      `json:"prvurl"`
	ShareUrl              string                      `json:"shareUrl"`
	DynamicImg            string                      `json:"dynamicImg"`
	SellingPoint          string                      `json:"sellingPoint"`
	CreateAt              int                         `json:"create_at"`
	BuyType               int                         `json:"buy_type"`                // 0 需要预约购买 2 无需预约购买
	BeginAppointmentTm    int                         `json:"beginAppointmentTm"`      // 可以开始预约的时间
	EndAppointmentTm      int                         `json:"endAppointmentTm"`        // 结束预约时间
	CanSend               bool                        `json:"can_send"`                // 是否苹果审核
	RemainDuration        int                         `json:"remainDuration"`          // 发售剩余时长 0表示已开售
	AppointmentRemain     int                         `json:"appointmentRemain"`       // 预约剩余时长 0表示已开启预约
	Params3d              *Params3d                   `json:"params3d"`                // 3D模型相关参数
	BlindBoxStatus        int                         `json:"blind_status"`            // 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄 6 抽签待公布 7 抽签已公布
	HasActivity           int                         `json:"has_activity"`            // 是否有活动
	AdvancePurchaseTm     int                         `json:"advance_purchase_tm"`     // 提前购时间
	ActivityId            int                         `json:"activity_id"`             // 活动id
	AdvancePurchaseRemain int                         `json:"advance_purchase_remain"` // 提前购剩余时长
	HasWinOpenBox         bool                        `json:"has_win_OpenBox"`         // 是否中签
	EndAssistRemain       int                         `json:"end_assist_remain"`       // 结束助力/结束预约 剩余时长
	AssistanceNum         int                         `json:"assistance_num"`          // 可助力人数
	AssistedNum           int                         `json:"assisted_num"`            // 已助力人数
	AssistanceList        []*mdraw.AssistanceUserInfo `json:"assistance_list"`         // 助力用户列表
	BlindBoxType          int                         `json:"blind_type"`              // 盲盒类型 0 售卖型 1 空投型
	ShareContent          string                      `json:"share_content"`           // 盲盒分享内容
	ContractAddr          string                      `json:"contract_addr"`           // 合约地址
	LimitPurchaseCount    int64                       `json:"limitPurchaseCount"`      // 优先购限购数量
	LevelInfo             *LevelInfo                  `json:"level_info"`
	IsLimitPurchase       int                         `json:"is_limit_purchase"`        //是否限购
	LimitPurchaseNum      int                         `json:"limit_purchase_num" "`     //新人购买限制的数量
	NewUseLimitPurchase   int                         `json:"new_use_limit_purchase" "` //是否限制新人购买
	UserDiscountPurchase  bool                        `json:"user_discount_purchase"`   //用户是否用优惠价格购买过
	FirstDiscountPrice    int                         `json:"first_discount_price"`     // 第一次优惠的价格
	IsFirstDiscount       int                         `json:"is_first_discount"`        // 是否有优惠购 0 无 1 有
}

// 转赠结算页数据
type TransferSettlementInfo struct {
	CastingId      int64  `json:"casting_id"`       // 盲盒铸造表id
	Name           string `json:"name"`             // 盲盒名
	Cover          string `json:"cover"`            // 盲盒封面
	ItemHash       string `json:"item_hash"`        // 盲盒hash
	ItemNo         string `json:"blind_no"`         // 盲盒唯一标识
	CollectTm      int    `json:"collect_tm"`       // 时间戳 收藏时间
	LimitDuration  int    `json:"limit_duration"`   // 限制转赠总时长(秒)
	CurDuration    int    `json:"cur_duration"`     // 当前剩余时长(秒)
	RemainDuration int    `json:"remain_duration"`  // 最终剩余时长(秒)
	CouponTotal    int64  `json:"coupon_total"`     // 现有转赠券总数
	CanTransfer    bool   `json:"can_transfer"`     // 是否可进行转赠  false 不可
	HasSomeExpired bool   `json:"has_some_expired"` // 所选的券是否有部分过期/部分已使用
	UserId         string `json:"user_id"`          // 用户id

	DeductionDuration   int                 `json:"deduction_duration"`    // 券抵扣的时长
	DeductionTotal      int                 `json:"deduction_total"`       // 券抵扣总数
	DeductionCouponInfo []*models.NftCoupon `json:"deduction_coupon_info"` // 用于抵扣时长的券列表信息
	DeductionCouponIds  []int64             `json:"deduction_coupon_ids"`  // 用户抵扣时长的券id列表
}

type BlindBoxSimpleInfo struct {
	ItemId       string `json:"blind_id"`
	BlindBoxName string `json:"blind_name"`
	ItemHash     string `json:"item_hash"`
	ItemNo       string `json:"blind_no"`
	Creator      string `json:"creator"`
	UserName     string `json:"user_name"`
	Introduction string `json:"introduction"`
}

type Params3d struct {
	//RotationX int `json:"rotationX"`
	//RotationZ int `json:"rotationZ"`
	//RotationY int `json:"rotationY"`
	//PositionX int `json:"positionX"`
	//PositionY int `json:"positionY"`
	////MultiplyScalar int `json:"multiplay_scalar"`
	//Fov   int       `json:"fov"`
	//Light LightInfo `json:"light"`
	//
	//NotRotation         bool   `json:"notRotation"`
	//Animation           string `json:"animation"`
	//AnimationFull       string `json:"animationFull"`
	//AnimationsTimeScale int    `json:"animationsTimeScale"`
	Nr bool       `json:"nR"`
	Rx int        `json:"rX"`
	Ry int        `json:"rY"`
	Rz int        `json:"rZ"`
	Px int        `json:"pX"`
	Py int        `json:"pY"`
	F  int        `json:"f"`
	A  string     `json:"a"`
	Af string     `json:"af"`
	As int        `json:"as"`
	C  int        `json:"c"`
	E  int        `json:"e"`
	L  *LightInfo `json:"l"`
}

// 灯光配置
type LightInfo struct {
	PointLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
	} `json:"PointLight"`
	AmbientLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
	} `json:"AmbientLight"`
	DirectionalLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
		Position  struct {
			X int `json:"x"`
			Y int `json:"y"`
			Z int `json:"z"`
		} `json:"position"`
	} `json:"DirectionalLight"`
	HemisphereLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
	} `json:"HemisphereLight"`
	SpotLight struct {
		Color     string `json:"color"`
		Intensity int    `json:"intensity"`
		Checked   bool   `json:"checked"`
		Position  struct {
			X int `json:"x"`
			Y int `json:"y"`
			Z int `json:"z"`
		} `json:"position"`
	} `json:"SpotLight"`
}

type UserBlindBoxInfo struct {
	Id           int    `json:"oid,omitempty"`
	BlindName    string `json:"name,omitempty"`
	BlindHash    string `json:"hash,omitempty"`
	BlindId      string `json:"blind_id"`
	Quantity     int    `json:"quantity,omitempty" xorm:"-"`
	BlindImage   string `json:"prvurl,omitempty"`
	Developer    string `json:"developer,omitempty" xorm:"-"`
	Devurl       string `json:"devurl,omitempty" xorm:"-"`
	BlindNo      string `json:"displaycode"`
	CreatorId    int    `json:"creatorid,omitempty"`
	TransferHash string `json:"trx_hash,omitempty"` // 流转hash
	OrderNum     int    `json:"order,omitempty"`
	ReceiveAt    int    `json:"gain,omitempty"`     // 获取时间
	CreateAt     int    `json:"create,omitempty"`   // 盲盒发售时间
	Owner        string `json:"owner,omitempty"`    // 拥有者昵称
	OwnerId      string `json:"owner_id,omitempty"` // 拥有者id
	PrvModel     string `json:"prvmodel,omitempty"` // 3d模型
	Details      string `json:"details"`            // 盲盒故事
	RecordType   int    `json:"record_type"`        // 1 购买(发放) 2 系统赠送 3 空投 4 用户间转赠 5 合成 6 销毁 7寄售售卖

	ItemName string `json:"itemname,omitempty"`
	MediaUrl string `json:"imgurl,omitempty"`
	Type     string `json:"type,omitempty"`
	Roty1    int    `json:"roty1"`
	Roty2    int    `json:"roty2"`
	Realitem int    `json:"realitem,omitempty"`
	Appm     int    `json:"appm,omitempty"`   // 是否预约 1 已预约 0 未预约
	Prvimg   string `json:"prvimg,omitempty"` // 物品缩略图链接

	UserId            string    `json:"userId,omitempty"`   // 转赠人uid
	ToUserId          string    `json:"toUserId,omitempty"` // 被转赠人uid
	UserHash          string    `json:"from,omitempty"`     // 转赠人hash
	ToUserHash        string    `json:"to,omitempty"`       // 被转赠人hash
	UpdateAt          int       `json:"time,omitempty"`     // 转赠成功时间
	Status            int       `json:"status,omitempty"`   // 转赠状态 默认成功
	ShareUrl          string    `json:"shareUrl"`           // 分享h5地址
	Params3d          *Params3d `json:"params3d"`           // 3D模型相关参数
	DynamicImg        string    `json:"dynamicImg"`         // 动图链接
	ShareContent      string    `json:"share_content"`      // 分享内容
	OpeningMedia      string    `json:"opening_media"`      // 开盒动画
	OpeningBackground string    `json:"opening_background"` // 开盒背景
	OpenTime          int       `json:"open_time"`          // 可开启盲盒的时间戳 0表示没有限制
	CanOpen           bool      `json:"can_open"`           // true 表示可以开启 false 不可
	//ContractAddr string     `json:"contract_addr"`      // 合约地址
	LevelInfo *LevelInfo `json:"level_info"`

	Consignment *Consignment `json:"consignment"` // 寄售相关
}

type Consignment struct {
	LimitPrice        int `json:"limit_price"`         // 限价 (分)
	IsConsignmentSale int `json:"is_consignment_sale"` // 是否开启寄售 0 未开启 1 开启
	BuyingRate        int `json:"buying_rate"`         // 买入价（分）
	FeeRatio          int `json:"fee_ratio"`           // 手续费比例 （例如5.55% 则该值为555）
	HasConsigned      int `json:"has_consigned"`       // 是否已寄售
}

// SingleAirdropBlindBoxParams  空投盲盒参数
type SingleAirdropBlindBoxParams struct {
	ItemId   string `json:"blind_id" binding:"required"`    //拥有盲盒ID
	ToItemId string `json:"to_blind_id" binding:"required"` //空投盲盒ID
}

type AirdropNewBlindBoxParams struct {
	OpertionUniqueId string `json:"opertion_unique_id" binding:"required"`
	ToItemId         string `json:"to_blind_id" binding:"required"` //空投盲盒ID
}

const (
	GET_SELECTED_SERIES = "SELECT s.display_status, s.series_name, s.id, s.series_cover, s.dynamic_img, c.creator_name, c.creator_avatar FROM " +
		"nft_blind_series AS s LEFT JOIN nft_creator AS c ON s.creator_id=c.id WHERE s.status=0 AND s.is_review=? ORDER BY s.sortorder DESC,s.id DESC LIMIT ?, ?"
)

// 获取精选主题系列
func (m *BlindBoxModel) GetSelectedSeriesByDb(offset, limit, isReview int) ([]*SeriesInfo, error) {
	var list []*SeriesInfo
	if err := m.Engine.SQL(GET_SELECTED_SERIES, isReview, offset, limit).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 从redis获取精选主题列表
//func (m *BlindBoxModel) GetSelectedSeriesByRds(offset, limit, isReview int) ([]*SeriesInfo, error) {
//	rds := dao.NewRedisDao()
//	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_SERIES_LIST, offset, limit))
//	if info == "" || err != nil {
//		return nil, err
//	}
//
//	var list []*SeriesInfo
//	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
//		return nil, err
//	}
//
//	return list, nil
//}
//
//// 精选主题列表设置到redis
//func (m *BlindBoxModel) SetSelectedSeriesToRds(offset, limit, isReview int, list []*SeriesInfo) error {
//	info, err := util.JsonFast.MarshalToString(list)
//	if err != nil {
//		return err
//	}
//
//	rds := dao.NewRedisDao()
//	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_SERIES_LIST, offset, limit, isReview), rdskey.KEY_EXPIRE_MIN*2, info)
//}
//
//func (m *BlindBoxModel) DelSelectedSeriesByRds(offset, limit int) (int, error) {
//	rds := dao.NewRedisDao()
//	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_SERIES_LIST, offset, limit))
//}

const (
	GET_BlindBox_SALE_TMS = "SELECT sale_time, begin_appointment_tm FROM nft_blind WHERE series_id=? AND status=0 ORDER BY " +
		"sale_time ASC LIMIT 1"
)

// 获取主题系列下 正在发售的盲盒时间
func (m *BlindBoxModel) GetBlindBoxTmInfoBySeries(seriesId string) (*models.NftBlind, error) {
	info := &models.NftBlind{}
	ok, err := m.Engine.SQL(GET_BlindBox_SALE_TMS, seriesId).Get(info)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, errors.New("get BlindBox sale tm fail")
	}

	return info, nil
}

const (
	GET_BlindBox_BY_SERIES = "SELECT blind_id, sale_time, begin_appointment_tm, end_appointment_tm, BlindBox_type FROM nft_blind WHERE series_id=? AND status=0"
)

// 获取主题系列下上架盲盒部分信息
func (m *BlindBoxModel) GetBlindBoxInfoBySeries(seriesId string) ([]*models.NftBlind, error) {
	var list []*models.NftBlind
	if err := m.Engine.SQL(GET_BlindBox_BY_SERIES, seriesId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	GET_SALES_INFO = "SELECT count(1) AS count FROM nft_blind AS c LEFT JOIN nft_blind_stock AS s " +
		"ON c.blind_id=s.blind_id WHERE c.series_id=? AND s.stock-c.sale_num>0 AND c.status=0"
)

// 获取主题系列下 盲盒售卖信息 是否全部售罄  = 0 表示该系列下 盲盒已售罄
func (m *BlindBoxModel) GetSalesInfoBySeries(seriesId string) (int64, error) {
	count, err := m.Engine.SQL(GET_SALES_INFO, seriesId).Count()
	if err != nil {
		return 0, err
	}

	return count, nil
}

// 通过id获取主题系列信息
func (m *BlindBoxModel) GetSeriesByDb(seriesId string) (*models.NftBlindSeries, error) {
	series := new(models.NftBlindSeries)
	ok, err := m.Engine.Where("id=?", seriesId).Get(series)
	if err != nil || !ok {
		return nil, err
	}

	return series, nil
}

func (m *BlindBoxModel) GetSeriesById(seriesId string) (*models.NftBlindSeries, error) {
	info, err := m.GetSeriesByRds(seriesId)
	if info != nil && err == nil {
		log.Log.Infof("load in rds cache")
		return info, err
	}

	// redis无 数据库load
	dbInfo, err := m.GetSeriesByDb(seriesId)
	if dbInfo != nil && err == nil {
		// 设置到redis
		m.SetSeriesToRds(seriesId, dbInfo)
	}

	return dbInfo, err
}

// 从redis获取主题详情
func (m *BlindBoxModel) GetSeriesDetailByRds(seriesId string) (*SeriesDetail, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_SERIES_DETAIL, seriesId))
	if err != nil {
		return nil, err
	}

	detail := &SeriesDetail{}
	if err := util.JsonFast.UnmarshalFromString(info, detail); err != nil {
		return nil, err
	}

	return detail, nil
}

// 将主题详情写入redis
func (m *BlindBoxModel) SetSeriesDetailToRds(seriesId string, detail *SeriesDetail) error {
	info, err := util.JsonFast.MarshalToString(detail)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_SERIES_DETAIL, seriesId), rdskey.KEY_EXPIRE_MIN*5, info)
}

func (m *BlindBoxModel) DelSeriesDetailByRds(seriesId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_SERIES_DETAIL, seriesId))
}

// redis获取主题详情
func (m *BlindBoxModel) GetSeriesByRds(seriesId string) (*models.NftBlindSeries, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_SERIES, seriesId))
	if info == "" || err != nil {
		return nil, err
	}

	uInfo := &models.NftBlindSeries{}
	if err := util.JsonFast.UnmarshalFromString(info, uInfo); err != nil {
		return nil, err
	}

	return uInfo, nil
}

// 盲盒主题信息设置到redis
func (m *BlindBoxModel) SetSeriesToRds(seriesId string, info *models.NftBlindSeries) error {
	sInfo, err := util.JsonFast.MarshalToString(info)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_SERIES, seriesId), rdskey.KEY_EXPIRE_MIN*60, sInfo)
}

// 通过条件 获取盲盒列表
func (m *BlindBoxModel) GetBlindBoxListByCondition(condition string, offset, size int) ([]*models.NftBlind, error) {
	var list []*models.NftBlind
	if condition != "" {
		m.Engine.Where(condition)
	}

	if offset >= 0 && size > 0 {
		m.Engine.Limit(size, offset)
	}

	if err := m.Engine.Desc("sortorder", "sale_time").Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 通过创作者id获取创作者信息
func (m *BlindBoxModel) GetCreatorInfoByDb(creatorId string) (*models.NftCreator, error) {
	info := &models.NftCreator{}
	ok, err := m.Engine.Where("id=?", creatorId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取授权方信息
func (m *BlindBoxModel) GetCreatorInfo(creatorId string) (*models.NftCreator, error) {
	// 从redis获取
	rdsInfo, err := m.GetCreatorInfoByRds(creatorId)
	if rdsInfo != nil && err == nil {
		return rdsInfo, nil
	}

	// 数据库获取
	dbInfo, err := m.GetCreatorInfoByDb(creatorId)
	if dbInfo != nil && err == nil {
		m.SetCreatorInfoToRds(dbInfo)
	}

	return dbInfo, err
}

// 从redis删除授权方缓存
func (m *BlindBoxModel) DelCreatorInfoByRds(creatorId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_CREATOR, fmt.Sprint(creatorId)))
}

// 授权方信息设置到redis
func (m *BlindBoxModel) SetCreatorInfoToRds(creator *models.NftCreator) error {
	cInfo, err := util.JsonFast.MarshalToString(creator)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_CREATOR, fmt.Sprint(creator.Id)), rdskey.KEY_EXPIRE_MIN*60, cInfo)
}

// 从redis获取授权方信息
func (m *BlindBoxModel) GetCreatorInfoByRds(creatorId string) (*models.NftCreator, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_CREATOR, creatorId))
	if info == "" || err != nil {
		return nil, err
	}

	creator := &models.NftCreator{}
	if err := util.JsonFast.UnmarshalFromString(info, creator); err != nil {
		return nil, err
	}

	return creator, nil
}

// 获取标签信息
func (m *BlindBoxModel) GetTagInfoByDb(tagId string) (*models.NftCollectionTag, error) {
	info := &models.NftCollectionTag{}
	ok, err := m.Engine.Where("id=?", tagId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取盲盒库存信息
func (m *BlindBoxModel) GetBlindBoxStockInfoByDb(itemId string) (*models.NftBlindBoxStock, error) {
	info := &models.NftBlindBoxStock{}
	ok, err := m.Engine.Where("blind_id=?", itemId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 从redis/mysql 获取库存信息
func (m *BlindBoxModel) GetBlindBoxStockInfo(itemId string) (*models.NftBlindBoxStock, error) {
	info, err := m.GetBlindBoxStockInfoByRds(itemId)
	if info != nil && err == nil {
		log.Log.Infof("load in rds cache")
		return info, err
	}

	// redis无 数据库load
	dbInfo, err := m.GetBlindBoxStockInfoByDb(itemId)
	if dbInfo != nil && err == nil {
		// 设置到redis
		m.SetBlindBoxStockInfoToRds(itemId, dbInfo)
	}

	return dbInfo, nil
}

// redis读取库存信息
func (m *BlindBoxModel) GetBlindBoxStockInfoByRds(itemId string) (*models.NftBlindBoxStock, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_STOCK, itemId))
	if info == "" || err != nil {
		return nil, err
	}

	sInfo := &models.NftBlindBoxStock{}
	if err := util.JsonFast.UnmarshalFromString(info, sInfo); err != nil {
		return nil, err
	}

	return sInfo, nil
}

// 库存信息设置到redis
func (m *BlindBoxModel) SetBlindBoxStockInfoToRds(itemId string, stockInfo *models.NftBlindBoxStock) error {
	info, err := util.JsonFast.MarshalToString(stockInfo)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_STOCK, itemId), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 删除库存缓存
func (m *BlindBoxModel) DelBlindBoxStockInfoByRds(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_STOCK, itemId))
}

// 通过itemId获取盲盒信息
func (m *BlindBoxModel) GetBlindBoxByDb(itemId string) (*models.NftBlind, error) {
	box := new(models.NftBlind)
	ok, err := m.Engine.Where("blind_id=?", itemId).Get(box)
	if !ok || err != nil {
		return nil, err
	}

	return box, nil
}

// 通过流转hash查询流转记录
func (m *BlindBoxModel) GetCirculationRecordByTxHash(txHash string) (*models.NftBlindCirculationRecord, error) {
	info := &models.NftBlindCirculationRecord{}
	ok, err := m.Engine.Where("transfer_hash=?", txHash).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取苹果审核的盲盒
func (m *BlindBoxModel) GetBlindBoxByReview(itemId string) (*models.NftBlind, error) {
	box := new(models.NftBlind)
	ok, err := m.Engine.Where("blind_id=? AND is_review=1", itemId).Get(box)
	if !ok || err != nil {
		return nil, err
	}

	return box, nil
}

func (m *BlindBoxModel) GetBlindBoxByBlindId(blindId string) (*models.NftBlind, error) {
	info, err := m.GetBlindBoxByRds(blindId)
	if info != nil && err == nil {
		log.Log.Infof("load in rds cache")
		return info, err
	}

	// redis无 数据库load
	dbInfo, err := m.GetBlindBoxByDb(blindId)
	if dbInfo != nil && err == nil {
		// 设置到redis
		m.SetBlindBoxToRds(blindId, dbInfo)
	}

	return dbInfo, err
}

func (m *BlindBoxModel) DelBlindBoxByRds(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_INFO, itemId))
}

// 从redis获取盲盒信息
func (m *BlindBoxModel) GetBlindBoxByRds(itemId string) (*models.NftBlind, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_INFO, itemId))
	if info == "" || err != nil {
		return nil, err
	}

	uInfo := &models.NftBlind{}
	if err := util.JsonFast.UnmarshalFromString(info, uInfo); err != nil {
		return nil, err
	}

	return uInfo, nil
}

// 盲盒信息设置到redis
func (m *BlindBoxModel) SetBlindBoxToRds(itemId string, info *models.NftBlind) error {
	cInfo, err := util.JsonFast.MarshalToString(info)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_INFO, itemId), rdskey.KEY_EXPIRE_MIN*10, cInfo)
}

// 通过苹果内购商品id获取盲盒信息
func (m *BlindBoxModel) GetBlindBoxByIapProductId(iapProductId string) (*models.NftBlind, error) {
	box := &models.NftBlind{}
	ok, err := m.Engine.Where("iap_product_id=?", iapProductId).Get(box)
	if !ok || err != nil {
		return nil, err
	}

	return box, nil
}

const (
	UPDATE_BlindBox_SALE_NUM = "UPDATE `nft_blind` SET sale_num = sale_num + 1 WHERE id=?"
)

func (m *BlindBoxModel) UpdateBlindBoxSaleNum(id int) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_BlindBox_SALE_NUM, id)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

// redis记录盲盒销量
func (m *BlindBoxModel) IncrBlindBoxSaleNumByRds(itemId string, num int64) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.BLINDBOX_INCR_SALE_NUM, itemId), num)
}

// 获取redis记录的盲盒销量
func (m *BlindBoxModel) GetBlindBoxSaleNumByRds(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.BLINDBOX_INCR_SALE_NUM, itemId))
}

// 更新盲盒销量
//func (m *BlindBoxModel) UpdateBlindBoxSaleNum(condition, cols string, info *models.NftBlind) (int64, error) {
//	return m.Engine.Where(condition).Cols(cols).Update(info)
//}

// 通过userId 盲盒id 获取用户是否预约
func (m *BlindBoxModel) GetUserAppointmentInfo(userId, itemId string) (*models.NftUserAppointmentRecord, error) {
	info := &models.NftUserAppointmentRecord{}
	ok, err := m.Engine.Where("user_id=? AND blind_id=?", userId, itemId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 添加用户预约记录
func (m *BlindBoxModel) AddUserAppointmentInfo(info *models.NftUserAppointmentRecord) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 获取预约的用户列表
func (m *BlindBoxModel) GetAppointmentListByItemId(itemId string) ([]string, error) {
	var list []string
	if err := m.Engine.Cols("user_id").Where("blind_id=?", itemId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取预约的用户们
func (m *BlindBoxModel) GetAppointmentUsers(itemId string) ([]string, error) {
	// 从redis获取所有预约用户
	users, err := m.GetAppointmentUserByRds(itemId)
	if users != nil && err == nil {
		return users, nil
	}

	// redis无 取db
	users, err = m.GetAppointmentListByItemId(itemId)
	if err != nil {
		log.Log.Errorf("draw_trace: get appointment list by itemId fail, itemId:%s, err:%s", itemId, err)
		return nil, err
	}

	return users, nil
}

// redis记录预约的用户
func (m *BlindBoxModel) SAddAppointmentUserByRds(userId, itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.BLINDBOX_APPOINTMENT_USER, itemId), userId)
}

// 从redis获取预约的总人数
func (m *BlindBoxModel) GetAppointmentTotalByRds(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SCARD(rdskey.MakeKey(rdskey.BLINDBOX_APPOINTMENT_USER, itemId))
}

// 从redis查看用户是否已预约
func (m *BlindBoxModel) HasAppointmentByRds(itemId, userId string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SISMEMBER(rdskey.MakeKey(rdskey.BLINDBOX_APPOINTMENT_USER, itemId), userId)
}

// 从redis获取预约用户
func (m *BlindBoxModel) GetAppointmentUserByRds(itemId string) ([]string, error) {
	rds := dao.NewRedisDao()
	return rds.SMEMBERS(rdskey.MakeKey(rdskey.BLINDBOX_APPOINTMENT_USER, itemId))
}

// 从redis pop出预约盲盒的用户
func (m *BlindBoxModel) SPopAppointmentUser(itemId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.SPOPStr(rdskey.MakeKey(rdskey.BLINDBOX_APPOINTMENT_USER, itemId))
}

// 获取最新上线的盲盒列表[售卖类型] 发售时间正序
func (m *BlindBoxModel) GetLatestLaunchList(offset, size int, condition string) ([]*models.NftBlind, error) {
	var list []*models.NftBlind
	if err := m.Engine.Where(condition).
		Asc("sale_time").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 最新上线盲盒列表 设置到redis
func (m *BlindBoxModel) SetLatestLaunchListToRds(offset, size int, list []*BlindBoxInfo) error {
	info, err := util.JsonFast.MarshalToString(list)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_LATEST_LAUNCH, offset, size), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 从redis获取最新上线盲盒列表 发售时间正序
func (m *BlindBoxModel) GetLatestLaunchListByRds(offset, size int) ([]*BlindBoxInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_LATEST_LAUNCH, offset, size))
	if info == "" || err != nil {
		return nil, err
	}

	var list []*BlindBoxInfo
	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *BlindBoxModel) DelLatestLaunchListByRds(offset, size int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_LATEST_LAUNCH, offset, size))
}

// const (
//
//	GET_BlindBox_INFO = "SELECT ncc.id, ncc.blind_id, ncc.blind_no, ncc.item_hash, ncc.order_num, nc.blind_image, " +
//		"nc.blind_name,nc.creator_id FROM nft_blind_casting AS ncc LEFT JOIN nft_blind AS nc " +
//		"ON ncc.blind_id=nc.blind_id WHERE owner_id=? AND owner_type=? AND nc.sale_time < ? ORDER BY ncc.receive_at DESC LIMIT ?,?"
//
// )
const (
	GET_BlindBox_INFO = "SELECT ncc.id, ncc.blind_id, ncc.blind_no, ncc.item_hash, ncc.order_num, nc.blind_image, " +
		"nc.blind_name,nc.creator_id, nc.dynamic_img FROM nft_blind_casting AS ncc LEFT JOIN nft_blind AS nc " +
		"ON ncc.blind_id=nc.blind_id WHERE owner_id=? AND owner_type=? AND ncc.is_delete=0 ORDER BY ncc.receive_at DESC, ncc.id DESC LIMIT ?,?"
)

// 获取馆藏/用户 拥有的盲盒列表 [账号拥有的盲盒 盲盒正式售卖后方可展示]  owner_type 0 普通用户 1 官方账号
func (m *BlindBoxModel) GetUserBlindBoxList(ownerId string, now int64, ownerType, offset, size int) ([]*UserBlindBoxInfo, error) {
	var list []*UserBlindBoxInfo
	if err := m.Engine.SQL(GET_BlindBox_INFO, ownerId, ownerType, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

type UserBlindBoxV2Info struct {
	Id           int    `json:"oid,omitempty"`
	BlindId      string `json:"blind_id"`
	BlindNo      string `json:"blind_no"`
	OrderNum     int    `json:"order_num"`
	BlindImage   string `json:"blind_image"`
	BlindName    string `json:"blind_name"`
	BlindType    int    `json:"blind_type"`
	CreatorId    int    `json:"creator_id"`
	DynamicImg   string `json:"dynamic_img"`
	Count        int    `json:"count"`
	ShareUrl     string `json:"share_url" xorm:"-"`
	Developer    string `json:"developer,omitempty" xorm:"-"`
	Devurl       string `json:"devurl,omitempty" xorm:"-"`
	Quantity     int    `json:"quantity,omitempty" xorm:"-"`
	Price        int    `json:"price"`
	HasConsigned int    `json:"has_consigned" xorm:"-"` // 0 未寄售 1 已寄售

}

const (
	GET_BlindBox_LIST_V2 = "SELECT ncc.blind_id as blind_id, any_value(ncc.blind_no) as blind_no, any_value(ncc.order_num) " +
		"as order_num, nc.blind_image as blind_image,nc.blind_name as blind_name,nc.creator_id as creator_id, " +
		"nc.dynamic_img as dynamic_img,count(1) AS count FROM nft_blind_casting AS ncc LEFT JOIN nft_blind AS nc " +
		"ON ncc.blind_id=nc.blind_id WHERE owner_id=? AND owner_type=? AND ncc.status=1 AND ncc.is_delete=0 GROUP BY ncc.blind_id " +
		"ORDER BY any_value(ncc.create_at) DESC LIMIT ?, ?"
)

// TODO: 加上是否销毁字段 sql语句需要判断
func (m *BlindBoxModel) GetUserBlindBoxListV2(ownerId string, now int64, ownerType, offset, size int) ([]*UserBlindBoxV2Info, error) {
	var list []*UserBlindBoxV2Info
	if err := m.Engine.SQL(GET_BlindBox_LIST_V2, ownerId, ownerType, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	GET_BlindBox_LIST_BY_blind_id = "SELECT ncc.id as id,ncc.blind_id as blind_id, any_value(ncc.blind_no) as blind_no, ncc.price as price, " +
		"any_value(ncc.order_num) as order_num, nc.blind_image as blind_image,nc.blind_name as blind_name," +
		"nc.creator_id as creator_id, nc.dynamic_img as dynamic_img, nc.blind_type as blind_type FROM nft_blind_casting AS ncc " +
		"LEFT JOIN nft_blind AS nc ON ncc.blind_id=nc.blind_id WHERE owner_id=? AND owner_type=? AND ncc.status=1 AND ncc.is_delete=0 " +
		"AND ncc.blind_id=? ORDER BY any_value(ncc.receive_at) DESC LIMIT ?, ?"
)

// TODO: 加上是否销毁字段 sql语句需要判断
func (m *BlindBoxModel) GetUserBlindBoxListByBlindId(ownerId, itemId string, ownerType, offset, size int) ([]*UserBlindBoxV2Info, error) {
	var list []*UserBlindBoxV2Info
	if err := m.Engine.SQL(GET_BlindBox_LIST_BY_blind_id, ownerId, ownerType, itemId, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 馆藏/用户 拥有的盲盒列表 设置到redis
func (m *BlindBoxModel) SetUserBlindBoxListToRds(ownerId string, ownerType, offset, size int, list []*UserBlindBoxInfo) error {
	rds := dao.NewRedisDao()
	info, err := util.JsonFast.MarshalToString(list)
	if err != nil {
		return err
	}

	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_USER_LIST, ownerId, ownerType, offset, size), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 从redis获取馆藏/用户 拥有的盲盒列表
func (m *BlindBoxModel) GetUserBlindBoxListByRds(ownerId string, ownerType, offset, size int) ([]*UserBlindBoxInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_USER_LIST, ownerId, ownerType, offset, size))
	if info == "" || err != nil {
		return nil, err
	}

	var list []*UserBlindBoxInfo
	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// const (
//
//	GET_USER_BlindBox_TOTAL = "SELECT count(1) AS count FROM nft_blind_casting AS ncc LEFT JOIN nft_blind AS nc ON ncc.blind_id=nc.blind_id WHERE owner_id=? AND owner_type=? AND nc.sale_time < ?"
//
// )
const (
	GET_USER_BlindBox_TOTAL = "SELECT count(1) AS count FROM nft_blind_casting AS ncc LEFT JOIN nft_blind AS nc ON ncc.blind_id=nc.blind_id WHERE owner_id=? AND ncc.is_delete=0 AND owner_type=?"
)

// 获取馆藏/用户 拥有的盲盒总数 todo: 判断是否销毁
func (m *BlindBoxModel) GetUserBlindBoxTotal(ownerId string, ownerType int) (int64, error) {
	count, err := m.Engine.SQL(GET_USER_BlindBox_TOTAL, ownerId, ownerType).Count()
	if err != nil {
		return 0, err
	}

	return count, nil
}

const (
	GET_USER_BlindBox_DETAIL = "SELECT ncc.`create_at`, ncc.`id`, ncc.`blind_hash`, ncr.`transfer_hash`, ncc.receive_at, " +
		"ncr.transfer_hash, ncc.owner_id, ncc.blind_id, ncc.order_num, ncc.blind_no FROM nft_blind_circulation_record AS ncr " +
		"LEFT JOIN nft_blind_casting AS ncc ON ncr.`casting_id` = ncc.id WHERE ncc.id=? AND owner_id=? AND to_user_id=?"
)

// 获取用户拥有的盲盒详情
func (m *BlindBoxModel) GetUserBlindBoxDetail(id, userId string) (*UserBlindBoxInfo, error) {
	info := &UserBlindBoxInfo{}
	ok, err := m.Engine.SQL(GET_USER_BlindBox_DETAIL, id, userId, userId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 从redis获取用户拥有的盲盒详情
func (m *BlindBoxModel) GetUserBlindBoxDetailByRds(id, userId string) (*UserBlindBoxInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_USER_DETAIL, id, userId))
	if info == "" || err != nil {
		return nil, err
	}

	detail := &UserBlindBoxInfo{}
	if err := util.JsonFast.UnmarshalFromString(info, detail); err != nil {
		return nil, err
	}

	return detail, nil
}

// 用户拥有的盲盒详情设置到redis
func (m *BlindBoxModel) SetUserBlindBoxDetailToRds(id, userId string, detail *UserBlindBoxInfo) error {
	info, err := util.JsonFast.MarshalToString(detail)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_USER_DETAIL, id, userId), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 通过id获取盲盒的铸造信息
func (m *BlindBoxModel) GetCastingInfoById(id string) (*models.NftBlindCasting, error) {
	casting := &models.NftBlindCasting{}
	ok, err := m.Engine.ID(id).Get(casting)
	if !ok || err != nil {
		return nil, err
	}

	return casting, nil
}

// 通过盲盒序号 盲盒id 获取铸造信息
func (m *BlindBoxModel) GetCastingInfoByOrderNum(itemId string, orderNum int) (*models.NftBlindCasting, error) {
	info := &models.NftBlindCasting{}
	ok, err := m.Engine.Where("blind_id=? AND order_num=?", itemId, orderNum).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *BlindBoxModel) GetCastingInfoByItemHash(itemHash string) (*models.NftBlindCasting, error) {
	info := &models.NftBlindCasting{}
	ok, err := m.Engine.Where("item_hash=?", itemHash).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *BlindBoxModel) GetCastingInfoByTxHash(txHash string) (*models.NftBlindCasting, error) {
	info := &models.NftBlindCasting{}
	ok, err := m.Engine.Where("tx_hash=?", txHash).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 盲盒排行榜
type BlindBoxRankList struct {
	No       int                 `json:"no"` // 排名
	NickName string              `json:"nickname"`
	Avatar   string              `json:"avatar"`
	UserId   string              `json:"uid"`
	Total    int                 `json:"nftcount"`
	Nfts     []*UserBlindBoxInfo `json:"nfts"`
}

const (
	BlindBox_RANK_LIST = "SELECT u.nick_name, u.user_id, u.avatar, total FROM user AS u " +
		"LEFT JOIN (SELECT nc.owner_id, count(1) as total FROM nft_blind_casting AS nc WHERE nc.is_delete=0 " +
		"GROUP BY nc.owner_id) AS nc ON u.user_id=nc.owner_id WHERE total>0 AND u.account_type !=2 " +
		"AND u.status = 1 ORDER BY total DESC LIMIT ?, ?"
)

// 盲盒排行榜 todo: redis zset
func (m *BlindBoxModel) GetBlindBoxRankList(offset, size int) ([]*BlindBoxRankList, error) {
	var list []*BlindBoxRankList
	if err := m.Engine.SQL(BlindBox_RANK_LIST, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	USER_AVATAR_LIST = "SELECT ncc.blind_id, ncc.blind_no, ncc.order_num, nc.blind_image FROM nft_blind_casting " +
		"AS ncc LEFT JOIN nft_blind AS nc ON ncc.blind_id=nc.blind_id WHERE owner_id=? AND owner_type=? " +
		"AND nc.sale_time < ? ORDER BY ncc.receive_at DESC"
)

// 现在拥有的盲盒的主图 可作为头像使用
func (m *BlindBoxModel) GetUserBlindBox(ownerId, itemId string, ownerType, offset, size int) ([]*UserBlindBoxInfo, error) {
	sql := "SELECT ncc.blind_id, ncc.blind_no, ncc.order_num, nc.blind_image FROM nft_blind_casting " +
		"AS ncc LEFT JOIN nft_blind AS nc ON ncc.blind_id=nc.blind_id WHERE owner_id=? AND ncc.is_delete=0 "
	//"AND nc.sale_time < ? "

	if itemId != "" {
		sql += fmt.Sprintf("AND nc.blind_id='%s' ", itemId)
	}

	sql += "ORDER BY ncc.receive_at DESC"
	if size > 0 {
		sql += fmt.Sprintf(" LIMIT %d, %d", offset, size)
	}

	var list []*UserBlindBoxInfo
	if err := m.Engine.SQL(sql, ownerId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	GET_TRANSFER_RECORD_LIST = "SELECT ncc.`item_hash`, ncr.`transfer_hash`, ncc.receive_at, ncr.transfer_hash, " +
		"ncc.blind_id, ncc.order_num, ncc.blind_no, ncr.user_id, ncr.to_user_id, ncr.`update_at` FROM " +
		"nft_circulation_record AS ncr LEFT JOIN nft_blind_casting AS ncc ON ncr.`casting_id` = ncc.id " +
		"WHERE (user_id=? OR to_user_id=?) AND `record_type`=? ORDER BY ncr.id DESC LIMIT ?, ?"
)

// 获取转赠记录列表
func (m *BlindBoxModel) GetTransferRecordList(userId, toUserId string, recordType, offset, size int) ([]*UserBlindBoxInfo, error) {
	var list []*UserBlindBoxInfo
	if err := m.Engine.SQL(GET_TRANSFER_RECORD_LIST, userId, toUserId, recordType, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	GET_BlindBox_RECORD_LIST = "SELECT ncc.`item_hash`, ncr.`record_type`, ncr.`transfer_hash`, ncc.receive_at, ncr.transfer_hash, " +
		"ncc.blind_id, ncc.order_num, ncc.blind_no, ncr.user_id, ncr.to_user_id, ncr.`update_at`, ncr.transfer_hash FROM " +
		"nft_circulation_record AS ncr LEFT JOIN nft_blind_casting AS ncc ON ncr.`casting_id` = ncc.id " +
		"WHERE (user_id=? OR to_user_id=?) AND record_type in(1,2,3,4,5,7,8) ORDER BY ncr.id DESC LIMIT ?, ?"
)

// todo: 加上 5,7
// 获取用户盲盒记录列表[包含 1 购买(发放)、2 系统赠送、3 系统空投、4 用户间转赠 5 合成 6 销毁 7 二级市场购买 8 置换]
func (m *BlindBoxModel) GetBlindBoxRecordList(userId, toUserId string, offset, size int) ([]*UserBlindBoxInfo, error) {
	var list []*UserBlindBoxInfo
	if err := m.Engine.SQL(GET_BlindBox_RECORD_LIST, userId, toUserId, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 添加发行/发放/转赠记录
func (m *BlindBoxModel) AddTransferRecord(info *models.NftBlindCirculationRecord) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 添加盲盒铸造记录
func (m *BlindBoxModel) AddCastingRecord(info *models.NftBlindCasting) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 添加铸造售卖盲盒的序号
func (m *BlindBoxModel) SAddCastingOrderNum(itemId string, orderNum int64) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM, itemId), orderNum)
}

// 获取盲盒剩余售卖数量
func (m *BlindBoxModel) SCardCastingOrderNum(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SCARD(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM, itemId))
}

// 更新盲盒销售库存
const (
	UPDATE_BlindBox_STOCK = "UPDATE `nft_blind_stock` SET `purchased_num`= `purchased_num`+ ? WHERE blind_id=? AND " +
		"`stock` >= `purchased_num`+ ? AND `purchased_num` + ? >= 0 LIMIT 1"
)

func (m *BlindBoxModel) UpdateBlindBoxStock(itemId string, count int) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_BlindBox_STOCK, count, itemId, count, count)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

// 随机弹出一个售卖盲盒序号
func (m *BlindBoxModel) SPopCastingOrderNum(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SPOP(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM, itemId))
}

// 添加铸造预留给系统的盲盒序号
func (m *BlindBoxModel) SAddSysCastingOrderNum(itemId string, orderNum int64) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM_SYS, itemId), orderNum)
}

// 随机弹出一个预留给系统的盲盒序号
func (m *BlindBoxModel) SPopSysCastingOrderNum(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SPOP(rdskey.MakeKey(rdskey.BLINDBOX_ORDER_NUM_SYS, itemId))
}

// 添加盲盒tag
func (m *BlindBoxModel) AddBlindBoxTag(tag *models.NftCollectionTag) (int64, error) {
	return m.Engine.InsertOne(tag)
}

// tag信息存储到redis
func (m *BlindBoxModel) AddTagToRds(tag *models.NftCollectionTag) error {
	info, err := util.JsonFast.MarshalToString(tag)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_TAG, fmt.Sprint(tag.Id)), 60*rdskey.KEY_EXPIRE_MIN, info)
}

// 获取tag信息
func (m *BlindBoxModel) GetTagInfo(tagId string) (*models.NftCollectionTag, error) {
	// 从redis获取
	rdsTag, err := m.GetTagByRds(tagId)
	if rdsTag != nil && err == nil {
		return rdsTag, nil
	}

	// 数据库获取
	dbTag, err := m.GetTagInfoByDb(tagId)
	if dbTag != nil && err == nil {
		m.AddTagToRds(dbTag)
	}

	return dbTag, err
}

// redis获取tag信息
func (m *BlindBoxModel) GetTagByRds(tagId string) (*models.NftCollectionTag, error) {
	rds := dao.NewRedisDao()
	tag, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_TAG, tagId))
	if tag == "" || err != nil {
		return nil, err
	}

	info := &models.NftCollectionTag{}
	if err := util.JsonFast.UnmarshalFromString(tag, info); err != nil {
		return nil, err
	}

	return info, nil
}

// 添加创作者
func (m *BlindBoxModel) AddCreator(creator *models.NftCreator) (int64, error) {
	return m.Engine.InsertOne(creator)
}

// 更新创作者
func (m *BlindBoxModel) UpdateCreator(id int, mp map[string]interface{}) (int64, error) {
	return m.Engine.Table(&models.NftCreator{}).Where("id=?", id).Update(mp)
}

// 添加盲盒主题
func (m *BlindBoxModel) AddBlindBoxSeries(series *models.NftBlindSeries) (int64, error) {
	return m.Engine.InsertOne(series)
}

// 更新盲盒主题
func (m *BlindBoxModel) UpdateBlindBoxSeries(id int, mp map[string]interface{}) (int64, error) {
	return m.Engine.Table(&models.NftBlindSeries{}).Where("id=?", id).Update(mp)
}

// 更改盲盒所有人 或 修改未售卖盲盒状态 订单超时/取消订单 修改为可用
func (m *BlindBoxModel) UpdateBlindBoxCastingInfo(cols, condition string, info *models.NftBlindCasting) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(info)
}

// 获取未售卖的盲盒 ownerType=2 表示盲盒已发行 未售卖 status=0 表示未使用
func (m *BlindBoxModel) GetUnsoldBlindBox(itemId string) (*models.NftBlindCasting, error) {
	info := &models.NftBlindCasting{}
	ok, err := m.Engine.Where("owner_type=2 AND blind_id=? AND status=0", itemId).Desc("order_num").Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 意外情况下 将所有未售的盲盒load到redis
func (m *BlindBoxModel) GetAllUnsoldBlindBox(itemId string) ([]*models.NftBlindCasting, error) {
	var list []*models.NftBlindCasting
	if err := m.Engine.Cols("order_num").Where("owner_type=2 AND blind_id=? AND status=0", itemId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

//const (
//	GET_SHANGHAI_MUSEUM = "SELECT ncc.item_hash, ncc.id, nc.has_cast FROM nft_blind_casting AS ncc LEFT JOIN nft_blind AS nc ON " +
//		"ncc.blind_id=nc.blind_id WHERE nc.status=0 AND order_num=1 AND owner_type=2 AND nc.sale_time <= ? AND ncc.status=0 AND nc.has_cast=4 LIMIT 1"
//)

const (
	GET_SHANGHAI_MUSEUM = "SELECT ncc.item_hash, ncc.id, nc.has_cast FROM nft_blind_casting AS ncc LEFT JOIN " +
		"nft_blind AS nc ON ncc.blind_id=nc.blind_id LEFT JOIN nft_blind_stock AS ncs ON ncc.blind_id=ncs.blind_id " +
		"WHERE nc.status=0 AND order_num=1 AND owner_type=2 AND nc.sale_time <= ? AND ncc.status=0 " +
		"AND nc.has_cast=4 AND ncs.reserve_sh=1 LIMIT 1"
)

type CastingInfo struct {
	Id       int64  `json:"id"`
	ItemHash string `json:"item_hash"`
	HasCast  int    `json:"has_cast"`
}

// 获取赠送给馆藏的盲盒 所有1号盲盒 [已发售才可赠送]
func (m *BlindBoxModel) GetGiveShMuseumBlindBox() (*CastingInfo, error) {
	info := &CastingInfo{}
	ok, err := m.Engine.SQL(GET_SHANGHAI_MUSEUM, time.Now().Unix()).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *BlindBoxModel) GetAllBlindBoxList() ([]*models.NftBlind, error) {
	var list []*models.NftBlind
	if err := m.Engine.Find(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// AddSummaryLog 添加系统日志
//func (m *BlindBoxModel) AddSummaryLog(info *models.BlindBoxSummaryRecord) (int64, error) {
//	return m.Engine.InsertOne(info)
//}
//
//func (m *BlindBoxModel) GetSummaryLogByUniqueId(uniqueId string) ([]*models.BlindBoxSummaryRecord, error) {
//	var list []*models.BlindBoxSummaryRecord
//	if err := m.Engine.Where("opertion_unique_id=?", uniqueId).Find(&list); err != nil {
//		return nil, err
//	}
//	return list, nil
//}

//func (m *BlindBoxModel) GetSummaryLogCountByUniqueId(uniqueId string) (int64, error) {
//	count, err := m.Engine.Table("nft_collection_summary_record").Where("opertion_unique_id=?", uniqueId).Count()
//	fmt.Println(m.Engine.LastSQL())
//	if err != nil {
//		return 0, err
//	}
//
//	return count, nil
//}

// 从redis获取缓存的盲盒列表信息
func (m *BlindBoxModel) GetBlindBoxListByRds(offset, limit int) ([]*BlindBoxInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.BLINDBOX_LIST_INFO, offset, limit))
	if err != nil {
		return nil, err
	}

	var list []*BlindBoxInfo
	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取苹果审核盲盒列表
func (m *BlindBoxModel) GetAppleReviewList(offset, limit int) {

}

// 盲盒列表信息设置到redis
func (m *BlindBoxModel) SetBlindBoxListToRds(offset, limit int, list []*BlindBoxInfo) error {
	info, err := util.JsonFast.MarshalToString(list)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.BLINDBOX_LIST_INFO, offset, limit), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 删除盲盒列表缓存
func (m *BlindBoxModel) DelBlindBoxListCache(offset, limit int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.BLINDBOX_LIST_INFO, offset, limit))
}

// 查询未铸造完成的盲盒
func (m *BlindBoxModel) FindUnfinishedBlindBox(offset, size int) ([]*models.NftBlindCasting, error) {
	var list []*models.NftBlindCasting
	if err := m.Engine.Where("owner_type=2 AND item_hash = '' AND task_id != ''").Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 查询未销毁完成的盲盒 is_delete = 1
func (m *BlindBoxModel) FindUnDestructionBlindBox(offset, size int) ([]*models.NftBlindCasting, error) {
	var list []*models.NftBlindCasting
	if err := m.Engine.Where("is_delete=1").Asc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 查询未完成的盲盒流转/盲盒销毁
func (m *BlindBoxModel) FindUnfinishedCirculation(offset, size int) ([]*models.NftBlindCirculationRecord, error) {
	var list []*models.NftBlindCirculationRecord
	if err := m.Engine.Where("task_id != '' AND transfer_hash=''").Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 添加盲盒成功铸造数量
func (m *BlindBoxModel) IncrCastNum(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.BLINDBOX_CAST_NUM, itemId), 1)
}

// 获取盲盒成功铸造数量
func (m *BlindBoxModel) GetCastNum(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.BLINDBOX_CAST_NUM, itemId))
}

func (m *BlindBoxModel) UpdateCirculationInfo(cols, condition string, info *models.NftBlindCirculationRecord) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(info)
}

func (m *BlindBoxModel) GetCastingByIds(itemId, userId string, ids []string) ([]*models.NftBlindCasting, error) {
	var list []*models.NftBlindCasting
	if err := m.Engine.Where("blind_id=? AND is_delete=0 AND owner_id=?", itemId, userId).In("id", ids).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// const (
//
//	DESTRUCTION_CASTION = "UPDATE nft_blind_casting SET is_delete=? WHERE owner_id=?"
//
// )
// 销毁盲盒 isDelete 1为销毁中 2 为销毁成功
func (m *BlindBoxModel) DestructionCasting(userId string, ids []string, isDelete int) (int64, error) {
	return m.Engine.Where("owner_id=? AND is_delete=0", userId).In("id", ids).Update(&models.NftBlindCasting{
		IsDelete: isDelete,
	})
}

const (
	GET_COST_PRICE_BY_USER = "select avg(price) as cost_price from nft_blind_casting where owner_id='%s' and blind_id='%s' and is_delete=0"
)

type UserCostPrice struct {
	CostPrice float64 `json:"cost_price"`
}

// 用户某个盲盒的均价
func (m *BlindBoxModel) GetCostPriceByUser(itemId, userId string) (float64, error) {
	info := &UserCostPrice{}
	ok, err := m.Engine.SQL(fmt.Sprintf(GET_COST_PRICE_BY_USER, userId, itemId)).Get(info)
	if !ok || err != nil {
		return 0, err
	}

	return info.CostPrice, nil
}

// 获取盲盒1级发售列表
func (m *BlindBoxModel) GetBlindBoxSaleList(offset, size int) ([]*models.NftBlind, error) {
	var list []*models.NftBlind
	if err := m.Engine.Where("status=1").Desc("sortorder", "sale_time").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}
