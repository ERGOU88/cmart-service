package mcollection

import (
	"cmart-service/server/dao"
	"cmart-service/server/global/app/log"
	"cmart-service/server/global/rdskey"
	"cmart-service/server/models"
	"cmart-service/server/models/mdraw"
	"cmart-service/server/util"
	"errors"
	"fmt"
	"github.com/go-xorm/xorm"
	"time"
)

type CollectionModel struct {
	Collection    *models.NftCollection
	Series        *models.NftCollectionSeries
	Stock         *models.NftCollectionStock
	Casting       *models.NftCollectionCasting
	SummaryRecord *models.CollectionSummaryRecord
	Engine        *xorm.Session
}

type CollectionSummaryRecord struct {
	Id               int    `json:"id" xorm:"not null pk autoincr INT(10)"`
	CollectionName   string `json:"collection_name" xorm:"not null default '' comment('藏品名称') VARCHAR(255)"`
	ItemId           string `json:"item_id" xorm:"not null default '0' comment('藏品ID') VARCHAR(255)"`
	UserId           int    `json:"user_id" xorm:"not null default 0 comment('用户ID') index INT(10)"`
	MobileNum        string `json:"mobile_num" xorm:"comment('手机号') VARCHAR(255)"`
	OpertionUniqueId string `json:"opertion_unique_id" xorm:"not null default '' comment('操作ID') VARCHAR(255)"`
	Status           int    `json:"status" xorm:"not null default 0 comment('状态   1：成功   0：失败') TINYINT(1)"`
	Type             int    `json:"type" xorm:"not null default 1 comment('类型   1：空投') TINYINT(1)"`
	CreateAt         int    `json:"create_at" xorm:"not null default 0 comment('创建时间') INT(11)"`
	CreateAtStr      string `json:"create_at_str"`
}

// 藏品主题系列信息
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

	Goods []*CollectionInfo `json:"goods" xorm:"-"`
}

type LevelInfo struct {
	LevelNum  int    `json:"level_num"`
	LevelName string `json:"level_name"`
	IconUrl   string `json:"icon_url"`
}

type CollectionInfo struct {
	CollectionName        string `json:"name"`
	ItemId                string `json:"itemid"`
	CollectionImage       string `json:"prvurl"`
	CreatorName           string `json:"developer"`
	CreatorAvatar         string `json:"devurl"`
	Tag                   string `json:"tag"`
	CurPrice              string `json:"price"`
	Stock                 int    `json:"quantity"`
	RemainCount           int    `json:"remaincount"`
	SaleTime              int    `json:"releasetime"`
	Release               int    `json:"release,omitempty"`
	ShowType              string `json:"type"`
	SoldNum               int    `json:"sold_num"`
	Datestring            string `json:"datestring"`
	Timestring            string `json:"timestring"`
	DynamicImg            string `json:"dynamicImg"`
	SellingPoint          string `json:"sellingPoint"`
	BeginAppointmentTm    int    `json:"beginAppointmentTm"`
	EndAppointmentTm      int    `json:"endAppointmentTm"`
	CollectionStatus      int    `json:"collection_status"`       // 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄 6 抽签待公布 7 抽签已公布
	RemainDuration        int    `json:"remainDuration"`          // 发售剩余时长
	AppointmentRemain     int    `json:"appointmentRemain"`       // 预约剩余时长
	HasActivity           int    `json:"has_activity"`            // 是否有活动
	AdvancePurchaseTm     int    `json:"advance_purchase_tm"`     // 提前购时间
	ActivityId            int    `json:"activity_id"`             // 活动id
	AdvancePurchaseRemain int    `json:"advance_purchase_remain"` // 提前购剩余时长
	Appm                  int    `json:"appm"`                    // 是否预约 1 已预约 0 未预约
	IapProductId          string `json:"iapProductId"`            // 苹果商品id
	//EndAssistRemain        int   `json:"end_assist_remain"`       // 结束助力剩余时长
	CollectionType int `json:"collection_type"` // 藏品类型 0 用于售卖 1 用于空投

	LevelInfo *LevelInfo `json:"level_info"`
}

type CollectionSimple struct {
	Name           string     `json:"name"`
	ItemId         string     `json:"itemid"`
	MediaUrl       string     `json:"media_url"`
	Details        string     `json:"details"`
	Quantity       int        `json:"quantity"`
	Type           string     `json:"type"`
	Tag            string     `json:"tag"`
	Developer      string     `json:"developer"`
	Devurl         string     `json:"devurl"`
	Roty1          int        `json:"roty1"`
	Roty2          int        `json:"roty2"`
	Realitem       int        `json:"realitem"`
	PrvModel       string     `json:"prvmodel"` // 3d模型
	Prvurl         string     `json:"prvurl"`
	DynamicImg     string     `json:"dynamicImg"`
	SellingPoint   string     `json:"sellingPoint"`
	CreateAt       int        `json:"create_at"`
	Params3d       *Params3d  `json:"params3d"`        // 3D模型相关参数
	CollectionType int        `json:"collection_type"` // 藏品类型 0 售卖型 1 空投型
	ShareContent   string     `json:"share_content"`   // 藏品分享内容
	ContractAddr   string     `json:"contract_addr"`   // 合约地址
	LevelInfo      *LevelInfo `json:"level_info"`
}

type CollectionDetail struct {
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
	CollectionStatus      int                         `json:"collection_status"`       // 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄 6 抽签待公布 7 抽签已公布
	HasActivity           int                         `json:"has_activity"`            // 是否有活动
	AdvancePurchaseTm     int                         `json:"advance_purchase_tm"`     // 提前购时间
	ActivityId            int                         `json:"activity_id"`             // 活动id
	AdvancePurchaseRemain int                         `json:"advance_purchase_remain"` // 提前购剩余时长
	HasWinLottery         bool                        `json:"has_win_lottery"`         // 是否中签
	EndAssistRemain       int                         `json:"end_assist_remain"`       // 结束助力/结束预约 剩余时长
	AssistanceNum         int                         `json:"assistance_num"`          // 可助力人数
	AssistedNum           int                         `json:"assisted_num"`            // 已助力人数
	AssistanceList        []*mdraw.AssistanceUserInfo `json:"assistance_list"`         // 助力用户列表
	CollectionType        int                         `json:"collection_type"`         // 藏品类型 0 售卖型 1 空投型
	ShareContent          string                      `json:"share_content"`           // 藏品分享内容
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
	CastingId      int64  `json:"casting_id"`       // 藏品铸造表id
	Name           string `json:"name"`             // 藏品名
	Cover          string `json:"cover"`            // 藏品封面
	ItemHash       string `json:"item_hash"`        // 藏品hash
	ItemNo         string `json:"item_no"`          // 藏品唯一标识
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

type CollectionSimpleInfo struct {
	ItemId         string `json:"item_id"`
	CollectionName string `json:"collection_name"`
	ItemHash       string `json:"item_hash"`
	ItemNo         string `json:"item_no"`
	Creator        string `json:"creator"`
	UserName       string `json:"user_name"`
	Introduction   string `json:"introduction"`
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

type UserCollectionInfo struct {
	Id              int    `json:"oid,omitempty"`
	CollectionName  string `json:"name,omitempty"`
	ItemHash        string `json:"hash,omitempty"`
	ItemId          string `json:"itemid"`
	Quantity        int    `json:"quantity,omitempty" xorm:"-"`
	CollectionImage string `json:"prvurl,omitempty"`
	Developer       string `json:"developer,omitempty" xorm:"-"`
	Devurl          string `json:"devurl,omitempty" xorm:"-"`
	ItemNo          string `json:"displaycode"`
	CreatorId       int    `json:"creatorid,omitempty"`
	TransferHash    string `json:"trx_hash,omitempty"` // 流转hash
	OrderNum        int    `json:"order,omitempty"`
	ReceiveAt       int    `json:"gain,omitempty"`     // 获取时间
	CreateAt        int    `json:"create,omitempty"`   // 藏品发售时间
	Owner           string `json:"owner,omitempty"`    // 拥有者昵称
	OwnerId         string `json:"owner_id,omitempty"` // 拥有者id
	PrvModel        string `json:"prvmodel,omitempty"` // 3d模型
	Details         string `json:"details"`            // 藏品故事
	RecordType      int    `json:"record_type"`        // 1 购买(发放) 2 系统赠送 3 空投 4 用户间转赠 5 合成 6 销毁 7寄售售卖

	ItemName string `json:"itemname,omitempty"`
	MediaUrl string `json:"imgurl,omitempty"`
	Type     string `json:"type,omitempty"`
	Roty1    int    `json:"roty1"`
	Roty2    int    `json:"roty2"`
	Realitem int    `json:"realitem,omitempty"`
	Appm     int    `json:"appm,omitempty"`   // 是否预约 1 已预约 0 未预约
	Prvimg   string `json:"prvimg,omitempty"` // 物品缩略图链接

	UserId       string     `json:"userId,omitempty"`   // 转赠人uid
	ToUserId     string     `json:"toUserId,omitempty"` // 被转赠人uid
	UserHash     string     `json:"from,omitempty"`     // 转赠人hash
	ToUserHash   string     `json:"to,omitempty"`       // 被转赠人hash
	UpdateAt     int        `json:"time,omitempty"`     // 转赠成功时间
	Status       int        `json:"status,omitempty"`   // 转赠状态 默认成功
	ShareUrl     string     `json:"shareUrl"`           // 分享h5地址
	Params3d     *Params3d  `json:"params3d"`           // 3D模型相关参数
	DynamicImg   string     `json:"dynamicImg"`         // 动图链接
	ShareContent string     `json:"share_content"`      // 分享内容
	ContractAddr string     `json:"contract_addr"`      // 合约地址
	LevelInfo    *LevelInfo `json:"level_info"`

	Consignment *Consignment `json:"consignment"` // 寄售相关
}

type Consignment struct {
	LimitPrice        int `json:"limit_price"`         // 限价 (分)
	LimitLowestPrice  int `json:"limitLowestPrice"`    // 最低限价 (分)
	IsConsignmentSale int `json:"is_consignment_sale"` // 是否开启寄售 0 未开启 1 开启
	BuyingRate        int `json:"buying_rate"`         // 买入价（分）
	FeeRatio          int `json:"fee_ratio"`           // 手续费比例 （例如5.55% 则该值为555）
	HasConsigned      int `json:"has_consigned"`       // 是否已寄售
}

func NewCollectionModel(engine *xorm.Session) *CollectionModel {
	return &CollectionModel{
		Collection:    new(models.NftCollection),
		Series:        new(models.NftCollectionSeries),
		Stock:         new(models.NftCollectionStock),
		Casting:       new(models.NftCollectionCasting),
		SummaryRecord: new(models.CollectionSummaryRecord),
		Engine:        engine,
	}
}

// SingleAirdropCollectionParams  空投藏品参数
type SingleAirdropCollectionParams struct {
	ItemId   string `json:"item_id" binding:"required"`    //拥有藏品ID
	ToItemId string `json:"to_item_id" binding:"required"` //空投藏品ID
}

type AirdropNewCollectionParams struct {
	OpertionUniqueId string `json:"opertion_unique_id" binding:"required"`
	ToItemId         string `json:"to_item_id" binding:"required"` //空投藏品ID
}

type DestructionCollectionParams struct {
	ItemId string `json:"item_id" binding:"required"`
}

const (
	GET_SELECTED_SERIES = "SELECT s.display_status, s.series_name, s.id, s.series_cover, s.dynamic_img, c.creator_name, c.creator_avatar FROM " +
		"nft_collection_series AS s LEFT JOIN nft_creator AS c ON s.creator_id=c.id WHERE s.status=0 AND s.is_review=? ORDER BY s.sortorder DESC,s.id DESC LIMIT ?, ?"
)

// 获取精选主题系列
func (m *CollectionModel) GetSelectedSeriesByDb(offset, limit, isReview int) ([]*SeriesInfo, error) {
	var list []*SeriesInfo
	if err := m.Engine.SQL(GET_SELECTED_SERIES, isReview, offset, limit).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 从redis获取精选主题列表
func (m *CollectionModel) GetSelectedSeriesByRds(offset, limit, isReview int) ([]*SeriesInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_SERIES_LIST, offset, limit))
	if info == "" || err != nil {
		return nil, err
	}

	var list []*SeriesInfo
	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// 精选主题列表设置到redis
func (m *CollectionModel) SetSelectedSeriesToRds(offset, limit, isReview int, list []*SeriesInfo) error {
	info, err := util.JsonFast.MarshalToString(list)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_SERIES_LIST, offset, limit, isReview), rdskey.KEY_EXPIRE_MIN*2, info)
}

func (m *CollectionModel) DelSelectedSeriesByRds(offset, limit int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_SERIES_LIST, offset, limit))
}

const (
	GET_COLLECTION_SALE_TMS = "SELECT sale_time, begin_appointment_tm FROM nft_collection WHERE series_id=? AND status=0 ORDER BY " +
		"sale_time ASC LIMIT 1"
)

// 获取主题系列下 正在发售的藏品时间
func (m *CollectionModel) GetCollectionTmInfoBySeries(seriesId string) (*models.NftCollection, error) {
	ok, err := m.Engine.SQL(GET_COLLECTION_SALE_TMS, seriesId).Get(m.Collection)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, errors.New("get collection sale tm fail")
	}

	return m.Collection, nil
}

const (
	GET_COLLECTION_BY_SERIES = "SELECT item_id, sale_time, begin_appointment_tm, end_appointment_tm, collection_type FROM nft_collection WHERE series_id=? AND status=0"
)

// 获取主题系列下上架藏品部分信息
func (m *CollectionModel) GetCollectionInfoBySeries(seriesId string) ([]*models.NftCollection, error) {
	var list []*models.NftCollection
	if err := m.Engine.SQL(GET_COLLECTION_BY_SERIES, seriesId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	GET_SALES_INFO = "SELECT count(1) AS count FROM nft_collection AS c LEFT JOIN nft_collection_stock AS s " +
		"ON c.item_id=s.item_id WHERE c.series_id=? AND s.stock-c.sale_num>0 AND c.status=0"
)

// 获取主题系列下 藏品售卖信息 是否全部售罄  = 0 表示该系列下 藏品已售罄
func (m *CollectionModel) GetSalesInfoBySeries(seriesId string) (int64, error) {
	count, err := m.Engine.SQL(GET_SALES_INFO, seriesId).Count()
	if err != nil {
		return 0, err
	}

	return count, nil
}

// 通过id获取主题系列信息
func (m *CollectionModel) GetSeriesByDb(seriesId string) (*models.NftCollectionSeries, error) {
	m.Series = new(models.NftCollectionSeries)
	ok, err := m.Engine.Where("id=?", seriesId).Get(m.Series)
	if err != nil || !ok {
		return nil, err
	}

	return m.Series, nil
}

func (m *CollectionModel) GetSeriesById(seriesId string) (*models.NftCollectionSeries, error) {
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
func (m *CollectionModel) GetSeriesDetailByRds(seriesId string) (*SeriesDetail, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_SERIES_DETAIL, seriesId))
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
func (m *CollectionModel) SetSeriesDetailToRds(seriesId string, detail *SeriesDetail) error {
	info, err := util.JsonFast.MarshalToString(detail)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_SERIES_DETAIL, seriesId), rdskey.KEY_EXPIRE_MIN*5, info)
}

func (m *CollectionModel) DelSeriesDetailByRds(seriesId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_SERIES_DETAIL, seriesId))
}

// redis获取主题详情
func (m *CollectionModel) GetSeriesByRds(seriesId string) (*models.NftCollectionSeries, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_SERIES, seriesId))
	if info == "" || err != nil {
		return nil, err
	}

	uInfo := &models.NftCollectionSeries{}
	if err := util.JsonFast.UnmarshalFromString(info, uInfo); err != nil {
		return nil, err
	}

	return uInfo, nil
}

// 藏品主题信息设置到redis
func (m *CollectionModel) SetSeriesToRds(seriesId string, info *models.NftCollectionSeries) error {
	sInfo, err := util.JsonFast.MarshalToString(info)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_SERIES, seriesId), rdskey.KEY_EXPIRE_MIN*60, sInfo)
}

// 通过条件 获取藏品列表
func (m *CollectionModel) GetCollectionListByCondition(condition string, offset, size int) ([]*models.NftCollection, error) {
	var list []*models.NftCollection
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
func (m *CollectionModel) GetCreatorInfoByDb(creatorId string) (*models.NftCreator, error) {
	info := &models.NftCreator{}
	ok, err := m.Engine.Where("id=?", creatorId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取授权方信息
func (m *CollectionModel) GetCreatorInfo(creatorId string) (*models.NftCreator, error) {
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
func (m *CollectionModel) DelCreatorInfoByRds(creatorId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_CREATOR, fmt.Sprint(creatorId)))
}

// 授权方信息设置到redis
func (m *CollectionModel) SetCreatorInfoToRds(creator *models.NftCreator) error {
	cInfo, err := util.JsonFast.MarshalToString(creator)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_CREATOR, fmt.Sprint(creator.Id)), rdskey.KEY_EXPIRE_MIN*60, cInfo)
}

// 从redis获取授权方信息
func (m *CollectionModel) GetCreatorInfoByRds(creatorId string) (*models.NftCreator, error) {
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
func (m *CollectionModel) GetTagInfoByDb(tagId string) (*models.NftCollectionTag, error) {
	info := &models.NftCollectionTag{}
	ok, err := m.Engine.Where("id=?", tagId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取藏品库存信息
func (m *CollectionModel) GetCollectionStockInfoByDb(itemId string) (*models.NftCollectionStock, error) {
	info := &models.NftCollectionStock{}
	ok, err := m.Engine.Where("item_id=?", itemId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 从redis/mysql 获取库存信息
func (m *CollectionModel) GetCollectionStockInfo(itemId string) (*models.NftCollectionStock, error) {
	info, err := m.GetCollectionStockInfoByRds(itemId)
	if info != nil && err == nil {
		log.Log.Infof("load in rds cache")
		return info, err
	}

	// redis无 数据库load
	dbInfo, err := m.GetCollectionStockInfoByDb(itemId)
	if dbInfo != nil && err == nil {
		// 设置到redis
		m.SetCollectionStockInfoToRds(itemId, dbInfo)
	}

	return dbInfo, nil
}

// redis读取库存信息
func (m *CollectionModel) GetCollectionStockInfoByRds(itemId string) (*models.NftCollectionStock, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_STOCK, itemId))
	if info == "" || err != nil {
		return nil, err
	}

	sInfo := &models.NftCollectionStock{}
	if err := util.JsonFast.UnmarshalFromString(info, sInfo); err != nil {
		return nil, err
	}

	return sInfo, nil
}

// 库存信息设置到redis
func (m *CollectionModel) SetCollectionStockInfoToRds(itemId string, stockInfo *models.NftCollectionStock) error {
	info, err := util.JsonFast.MarshalToString(stockInfo)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_STOCK, itemId), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 删除库存缓存
func (m *CollectionModel) DelCollectionStockInfoByRds(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_STOCK, itemId))
}

// 通过itemId获取藏品信息
func (m *CollectionModel) GetCollectionByDb(itemId string) (*models.NftCollection, error) {
	m.Collection = new(models.NftCollection)
	ok, err := m.Engine.Where("item_id=?", itemId).Get(m.Collection)
	if !ok || err != nil {
		return nil, err
	}

	return m.Collection, nil
}

// 通过流转hash查询流转记录
func (m *CollectionModel) GetCirculationRecordByTxHash(txHash string) (*models.NftCirculationRecord, error) {
	info := &models.NftCirculationRecord{}
	ok, err := m.Engine.Where("transfer_hash=?", txHash).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 获取苹果审核的藏品
func (m *CollectionModel) GetCollectionByReview(itemId string) (*models.NftCollection, error) {
	m.Collection = new(models.NftCollection)
	ok, err := m.Engine.Where("item_id=? AND is_review=1", itemId).Get(m.Collection)
	if !ok || err != nil {
		return nil, err
	}

	return m.Collection, nil
}

func (m *CollectionModel) GetCollectionByItemId(itemId string) (*models.NftCollection, error) {
	info, err := m.GetCollectionByRds(itemId)
	if info != nil && err == nil {
		log.Log.Infof("load in rds cache")
		return info, err
	}

	// redis无 数据库load
	dbInfo, err := m.GetCollectionByDb(itemId)
	if dbInfo != nil && err == nil {
		// 设置到redis
		m.SetCollectionToRds(itemId, dbInfo)
	}

	return dbInfo, err
}

func (m *CollectionModel) DelCollectionByRds(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_INFO, itemId))
}

// 从redis获取藏品信息
func (m *CollectionModel) GetCollectionByRds(itemId string) (*models.NftCollection, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_INFO, itemId))
	if info == "" || err != nil {
		return nil, err
	}

	uInfo := &models.NftCollection{}
	if err := util.JsonFast.UnmarshalFromString(info, uInfo); err != nil {
		return nil, err
	}

	return uInfo, nil
}

// 藏品信息设置到redis
func (m *CollectionModel) SetCollectionToRds(itemId string, info *models.NftCollection) error {
	cInfo, err := util.JsonFast.MarshalToString(info)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_INFO, itemId), rdskey.KEY_EXPIRE_MIN*10, cInfo)
}

// 通过苹果内购商品id获取藏品信息
func (m *CollectionModel) GetCollectionByIapProductId(iapProductId string) (*models.NftCollection, error) {
	ok, err := m.Engine.Where("iap_product_id=?", iapProductId).Get(m.Collection)
	if !ok || err != nil {
		return nil, err
	}

	return m.Collection, nil
}

const (
	UPDATE_COLLECTION_SALE_NUM = "UPDATE `nft_collection` SET sale_num = sale_num + 1 WHERE id=?"
)

func (m *CollectionModel) UpdateCollectionSaleNum(id int) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_COLLECTION_SALE_NUM, id)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

// redis记录藏品销量
func (m *CollectionModel) IncrCollectionSaleNumByRds(itemId string, num int64) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.COLLECTION_INCR_SALE_NUM, itemId), num)
}

// 获取redis记录的藏品销量
func (m *CollectionModel) GetCollectionSaleNumByRds(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.COLLECTION_INCR_SALE_NUM, itemId))
}

// 更新藏品销量
//func (m *CollectionModel) UpdateCollectionSaleNum(condition, cols string, info *models.NftCollection) (int64, error) {
//	return m.Engine.Where(condition).Cols(cols).Update(info)
//}

// 通过userId 藏品id 获取用户是否预约
func (m *CollectionModel) GetUserAppointmentInfo(userId, itemId string) (*models.NftUserAppointmentRecord, error) {
	info := &models.NftUserAppointmentRecord{}
	ok, err := m.Engine.Where("user_id=? AND item_id=?", userId, itemId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 添加用户预约记录
func (m *CollectionModel) AddUserAppointmentInfo(info *models.NftUserAppointmentRecord) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 获取预约的用户列表
func (m *CollectionModel) GetAppointmentListByItemId(itemId string) ([]string, error) {
	var list []string
	if err := m.Engine.Cols("user_id").Where("item_id=?", itemId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取预约的用户们
func (m *CollectionModel) GetAppointmentUsers(itemId string) ([]string, error) {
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
func (m *CollectionModel) SAddAppointmentUserByRds(userId, itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.COLLECTION_APPOINTMENT_USER, itemId), userId)
}

// 从redis获取预约的总人数
func (m *CollectionModel) GetAppointmentTotalByRds(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SCARD(rdskey.MakeKey(rdskey.COLLECTION_APPOINTMENT_USER, itemId))
}

// 从redis查看用户是否已预约
func (m *CollectionModel) HasAppointmentByRds(itemId, userId string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SISMEMBER(rdskey.MakeKey(rdskey.COLLECTION_APPOINTMENT_USER, itemId), userId)
}

// 从redis获取预约用户
func (m *CollectionModel) GetAppointmentUserByRds(itemId string) ([]string, error) {
	rds := dao.NewRedisDao()
	return rds.SMEMBERS(rdskey.MakeKey(rdskey.COLLECTION_APPOINTMENT_USER, itemId))
}

// 从redis pop出预约藏品的用户
func (m *CollectionModel) SPopAppointmentUser(itemId string) (string, error) {
	rds := dao.NewRedisDao()
	return rds.SPOPStr(rdskey.MakeKey(rdskey.COLLECTION_APPOINTMENT_USER, itemId))
}

// 获取最新上线的藏品列表[售卖类型] 发售时间正序
func (m *CollectionModel) GetLatestLaunchList(offset, size int, condition string) ([]*models.NftCollection, error) {
	var list []*models.NftCollection
	if err := m.Engine.Where(condition).
		Asc("sale_time").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 最新上线藏品列表 设置到redis
func (m *CollectionModel) SetLatestLaunchListToRds(offset, size int, list []*CollectionInfo) error {
	info, err := util.JsonFast.MarshalToString(list)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_LATEST_LAUNCH, offset, size), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 从redis获取最新上线藏品列表 发售时间正序
func (m *CollectionModel) GetLatestLaunchListByRds(offset, size int) ([]*CollectionInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_LATEST_LAUNCH, offset, size))
	if info == "" || err != nil {
		return nil, err
	}

	var list []*CollectionInfo
	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
		return nil, err
	}

	return list, nil
}

func (m *CollectionModel) DelLatestLaunchListByRds(offset, size int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_LATEST_LAUNCH, offset, size))
}

// const (
//
//	GET_COLLECTION_INFO = "SELECT ncc.id, ncc.item_id, ncc.item_no, ncc.item_hash, ncc.order_num, nc.collection_image, " +
//		"nc.collection_name,nc.creator_id FROM nft_collection_casting AS ncc LEFT JOIN nft_collection AS nc " +
//		"ON ncc.item_id=nc.item_id WHERE owner_id=? AND owner_type=? AND nc.sale_time < ? ORDER BY ncc.receive_at DESC LIMIT ?,?"
//
// )
const (
	GET_COLLECTION_INFO = "SELECT ncc.id, ncc.item_id, ncc.item_no, ncc.item_hash, ncc.order_num, nc.collection_image, " +
		"nc.collection_name,nc.creator_id, nc.dynamic_img FROM nft_collection_casting AS ncc LEFT JOIN nft_collection AS nc " +
		"ON ncc.item_id=nc.item_id WHERE owner_id=? AND owner_type=? AND ncc.is_delete=0 ORDER BY ncc.receive_at DESC, ncc.id DESC LIMIT ?,?"
)

// 获取馆藏/用户 拥有的藏品列表 [账号拥有的藏品 藏品正式售卖后方可展示]  owner_type 0 普通用户 1 官方账号
func (m *CollectionModel) GetUserCollectionList(ownerId string, now int64, ownerType, offset, size int) ([]*UserCollectionInfo, error) {
	var list []*UserCollectionInfo
	if err := m.Engine.SQL(GET_COLLECTION_INFO, ownerId, ownerType, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

type UserCollectionV2Info struct {
	Id              int    `json:"oid,omitempty"`
	ItemId          string `json:"item_id"`
	ItemNo          string `json:"item_no"`
	OrderNum        int    `json:"order_num"`
	CollectionImage string `json:"collection_image"`
	CollectionName  string `json:"collection_name"`
	CollectionType  int    `json:"collection_type"`
	CreatorId       int    `json:"creator_id"`
	DynamicImg      string `json:"dynamic_img"`
	Count           int    `json:"count"`
	ShareUrl        string `json:"share_url" xorm:"-"`
	Developer       string `json:"developer,omitempty" xorm:"-"`
	Devurl          string `json:"devurl,omitempty" xorm:"-"`
	Quantity        int    `json:"quantity,omitempty" xorm:"-"`
	Price           int    `json:"price"`
	HasConsigned    int    `json:"has_consigned" xorm:"-"` // 0 未寄售 1 已寄售

}

const (
	GET_COLLECTION_LIST_V2 = "SELECT ncc.item_id as item_id, any_value(ncc.item_no) as item_no, any_value(ncc.order_num) " +
		"as order_num, nc.collection_image as collection_image,nc.collection_name as collection_name,nc.creator_id as creator_id, " +
		"nc.dynamic_img as dynamic_img,count(1) AS count FROM nft_collection_casting AS ncc LEFT JOIN nft_collection AS nc " +
		"ON ncc.item_id=nc.item_id WHERE owner_id=? AND owner_type=? AND ncc.status=1 AND ncc.is_delete=0 GROUP BY ncc.item_id " +
		"ORDER BY any_value(ncc.create_at) DESC LIMIT ?, ?"
)

// TODO: 加上是否销毁字段 sql语句需要判断
func (m *CollectionModel) GetUserCollectionListV2(ownerId string, now int64, ownerType, offset, size int) ([]*UserCollectionV2Info, error) {
	var list []*UserCollectionV2Info
	if err := m.Engine.SQL(GET_COLLECTION_LIST_V2, ownerId, ownerType, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	GET_COLLECTION_LIST_BY_ITEM_ID = "SELECT ncc.id as id,ncc.item_id as item_id, any_value(ncc.item_no) as item_no, ncc.price as price, " +
		"any_value(ncc.order_num) as order_num, nc.collection_image as collection_image,nc.collection_name as collection_name," +
		"nc.creator_id as creator_id, nc.dynamic_img as dynamic_img, nc.collection_type as collection_type FROM nft_collection_casting AS ncc " +
		"LEFT JOIN nft_collection AS nc ON ncc.item_id=nc.item_id WHERE owner_id=? AND owner_type=? AND ncc.status=1 AND ncc.is_delete=0 " +
		"AND ncc.item_id=? ORDER BY ncc.id DESC LIMIT ?, ?"
)

// TODO: 加上是否销毁字段 sql语句需要判断
func (m *CollectionModel) GetUserCollectionListByItemId(ownerId, itemId string, ownerType, offset, size int) ([]*UserCollectionV2Info, error) {
	var list []*UserCollectionV2Info
	if err := m.Engine.SQL(GET_COLLECTION_LIST_BY_ITEM_ID, ownerId, ownerType, itemId, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取合成/置换 自动填充材料
func (m *CollectionModel) GetAutoListByItemId(ownerId, itemId, ids string, ownerType, offset, size int) ([]string, error) {
	var id []string
	sql := "SELECT id FROM nft_collection_casting WHERE owner_id=? AND owner_type=? AND item_id=? AND is_delete=0"
	if ids != "" {
		sql += fmt.Sprintf(" AND id not in(%s)", ids)
	}

	sql += " ORDER BY id DESC LIMIT ?,?"

	log.Log.Infof("synthesis_trace: sql:%s", sql)
	if err := m.Engine.SQL(sql, ownerId, ownerType, itemId, offset, size).Find(&id); err != nil {
		return nil, err
	}

	return id, nil
}

// 馆藏/用户 拥有的藏品列表 设置到redis
func (m *CollectionModel) SetUserCollectionListToRds(ownerId string, ownerType, offset, size int, list []*UserCollectionInfo) error {
	rds := dao.NewRedisDao()
	info, err := util.JsonFast.MarshalToString(list)
	if err != nil {
		return err
	}

	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_USER_LIST, ownerId, ownerType, offset, size), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 从redis获取馆藏/用户 拥有的藏品列表
func (m *CollectionModel) GetUserCollectionListByRds(ownerId string, ownerType, offset, size int) ([]*UserCollectionInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_USER_LIST, ownerId, ownerType, offset, size))
	if info == "" || err != nil {
		return nil, err
	}

	var list []*UserCollectionInfo
	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// const (
//
//	GET_USER_COLLECTION_TOTAL = "SELECT count(1) AS count FROM nft_collection_casting AS ncc LEFT JOIN nft_collection AS nc ON ncc.item_id=nc.item_id WHERE owner_id=? AND owner_type=? AND nc.sale_time < ?"
//
// )
const (
	GET_USER_COLLECTION_TOTAL = "SELECT count(1) AS count FROM nft_collection_casting AS ncc LEFT JOIN nft_collection AS nc ON ncc.item_id=nc.item_id WHERE owner_id=? AND ncc.is_delete=0 AND owner_type=?"
)

// 获取馆藏/用户 拥有的藏品总数 todo: 判断是否销毁
func (m *CollectionModel) GetUserCollectionTotal(ownerId string, ownerType int) (int64, error) {
	count, err := m.Engine.SQL(GET_USER_COLLECTION_TOTAL, ownerId, ownerType).Count()
	if err != nil {
		return 0, err
	}

	return count, nil
}

const (
	GET_USER_COLLECTION_DETAIL = "SELECT ncc.`create_at`, ncc.`id`, ncc.`item_hash`, ncr.`transfer_hash`, ncc.receive_at, " +
		"ncr.transfer_hash, ncc.owner_id, ncc.item_id, ncc.order_num, ncc.item_no FROM nft_circulation_record AS ncr " +
		"LEFT JOIN nft_collection_casting AS ncc ON ncr.`casting_id` = ncc.id WHERE ncc.id=? AND owner_id=? AND to_user_id=?"
)

// 获取用户拥有的藏品详情
func (m *CollectionModel) GetUserCollectionDetail(id, userId string) (*UserCollectionInfo, error) {
	info := &UserCollectionInfo{}
	ok, err := m.Engine.SQL(GET_USER_COLLECTION_DETAIL, id, userId, userId).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 从redis获取用户拥有的藏品详情
func (m *CollectionModel) GetUserCollectionDetailByRds(id, userId string) (*UserCollectionInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_USER_DETAIL, id, userId))
	if info == "" || err != nil {
		return nil, err
	}

	detail := &UserCollectionInfo{}
	if err := util.JsonFast.UnmarshalFromString(info, detail); err != nil {
		return nil, err
	}

	return detail, nil
}

// 用户拥有的藏品详情设置到redis
func (m *CollectionModel) SetUserCollectionDetailToRds(id, userId string, detail *UserCollectionInfo) error {
	info, err := util.JsonFast.MarshalToString(detail)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_USER_DETAIL, id, userId), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 通过id获取藏品的铸造信息
func (m *CollectionModel) GetCastingInfoById(id string) (*models.NftCollectionCasting, error) {
	m.Casting = &models.NftCollectionCasting{}
	ok, err := m.Engine.ID(id).Get(m.Casting)
	if !ok || err != nil {
		return nil, err
	}

	return m.Casting, nil
}

// 通过藏品序号 藏品id 获取铸造信息
func (m *CollectionModel) GetCastingInfoByOrderNum(itemId string, orderNum int) (*models.NftCollectionCasting, error) {
	info := &models.NftCollectionCasting{}
	ok, err := m.Engine.Where("item_id=? AND order_num=?", itemId, orderNum).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *CollectionModel) GetCastingInfoByItemHash(itemHash string) (*models.NftCollectionCasting, error) {
	info := &models.NftCollectionCasting{}
	ok, err := m.Engine.Where("item_hash=?", itemHash).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *CollectionModel) GetCastingInfoByTxHash(txHash string) (*models.NftCollectionCasting, error) {
	info := &models.NftCollectionCasting{}
	ok, err := m.Engine.Where("tx_hash=?", txHash).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 藏品排行榜
type CollectionRankList struct {
	No       int                   `json:"no"` // 排名
	NickName string                `json:"nickname"`
	Avatar   string                `json:"avatar"`
	UserId   string                `json:"uid"`
	Total    int                   `json:"nftcount"`
	Nfts     []*UserCollectionInfo `json:"nfts"`
}

const (
	COLLECTION_RANK_LIST = "SELECT u.nick_name, u.user_id, u.avatar, total FROM user AS u " +
		"LEFT JOIN (SELECT nc.owner_id, count(1) as total FROM nft_collection_casting AS nc WHERE nc.is_delete=0 " +
		"GROUP BY nc.owner_id) AS nc ON u.user_id=nc.owner_id WHERE total>0 AND u.account_type !=2 " +
		"AND u.status = 1 ORDER BY total DESC LIMIT ?, ?"
)

// 藏品排行榜 todo: redis zset
func (m *CollectionModel) GetCollectionRankList(offset, size int) ([]*CollectionRankList, error) {
	var list []*CollectionRankList
	if err := m.Engine.SQL(COLLECTION_RANK_LIST, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	USER_AVATAR_LIST = "SELECT ncc.item_id, ncc.item_no, ncc.order_num, nc.collection_image FROM nft_collection_casting " +
		"AS ncc LEFT JOIN nft_collection AS nc ON ncc.item_id=nc.item_id WHERE owner_id=? AND owner_type=? " +
		"AND nc.sale_time < ? ORDER BY ncc.receive_at DESC"
)

// 现在拥有的藏品的主图 可作为头像使用
func (m *CollectionModel) GetUserCollection(ownerId, itemId string, ownerType, offset, size int) ([]*UserCollectionInfo, error) {
	sql := "SELECT ncc.item_id, ncc.item_no, ncc.order_num, nc.collection_image FROM nft_collection_casting " +
		"AS ncc LEFT JOIN nft_collection AS nc ON ncc.item_id=nc.item_id WHERE owner_id=? AND ncc.is_delete=0 "
	//"AND nc.sale_time < ? "

	if itemId != "" {
		sql += fmt.Sprintf("AND nc.item_id='%s' ", itemId)
	}

	sql += "ORDER BY ncc.receive_at DESC"
	if size > 0 {
		sql += fmt.Sprintf(" LIMIT %d, %d", offset, size)
	}

	var list []*UserCollectionInfo
	if err := m.Engine.SQL(sql, ownerId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	GET_TRANSFER_RECORD_LIST = "SELECT ncc.`item_hash`, ncr.`transfer_hash`, ncc.receive_at, ncr.transfer_hash, " +
		"ncc.item_id, ncc.order_num, ncc.item_no, ncr.user_id, ncr.to_user_id, ncr.`update_at` FROM " +
		"nft_circulation_record AS ncr LEFT JOIN nft_collection_casting AS ncc ON ncr.`casting_id` = ncc.id " +
		"WHERE (user_id=? OR to_user_id=?) AND `record_type`=? ORDER BY ncr.id DESC LIMIT ?, ?"
)

// 获取转赠记录列表
func (m *CollectionModel) GetTransferRecordList(userId, toUserId string, recordType, offset, size int) ([]*UserCollectionInfo, error) {
	var list []*UserCollectionInfo
	if err := m.Engine.SQL(GET_TRANSFER_RECORD_LIST, userId, toUserId, recordType, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

const (
	GET_COLLECTION_RECORD_LIST = "SELECT ncc.`item_hash`, ncr.`record_type`, ncr.`transfer_hash`, ncc.receive_at, ncr.transfer_hash, " +
		"ncc.item_id, ncc.order_num, ncc.item_no, ncr.user_id, ncr.to_user_id, ncr.`update_at`, ncr.transfer_hash FROM " +
		"nft_circulation_record AS ncr LEFT JOIN nft_collection_casting AS ncc ON ncr.`casting_id` = ncc.id " +
		"WHERE (user_id=? OR to_user_id=?) AND record_type in(1,2,3,4,5,7,8) ORDER BY ncr.id DESC LIMIT ?, ?"
)

// todo: 加上 5,7
// 获取用户藏品记录列表[包含 1 购买(发放)、2 系统赠送、3 系统空投、4 用户间转赠 5 合成 6 销毁 7 二级市场购买 8 置换]
func (m *CollectionModel) GetCollectionRecordList(userId, toUserId string, offset, size int) ([]*UserCollectionInfo, error) {
	var list []*UserCollectionInfo
	if err := m.Engine.SQL(GET_COLLECTION_RECORD_LIST, userId, toUserId, offset, size).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 添加发行/发放/转赠记录
func (m *CollectionModel) AddTransferRecord(info *models.NftCirculationRecord) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 添加藏品铸造记录
func (m *CollectionModel) AddCastingRecord(info *models.NftCollectionCasting) (int64, error) {
	return m.Engine.InsertOne(info)
}

// 添加铸造售卖藏品的序号
func (m *CollectionModel) SAddCastingOrderNum(itemId string, orderNum int64) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.COLLECTION_ORDER_NUM, itemId), orderNum)
}

// 获取藏品剩余售卖数量
func (m *CollectionModel) SCardCastingOrderNum(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SCARD(rdskey.MakeKey(rdskey.COLLECTION_ORDER_NUM, itemId))
}

// 更新藏品销售库存
const (
	UPDATE_COLLECTION_STOCK = "UPDATE `nft_collection_stock` SET `purchased_num`= `purchased_num`+ ? WHERE item_id=? AND " +
		"`stock` >= `purchased_num`+ ? AND `purchased_num` + ? >= 0 LIMIT 1"
)

func (m *CollectionModel) UpdateCollectionStock(itemId string, count int) (int64, error) {
	res, err := m.Engine.Exec(UPDATE_COLLECTION_STOCK, count, itemId, count, count)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return affected, nil
}

// 随机弹出一个售卖藏品序号
func (m *CollectionModel) SPopCastingOrderNum(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SPOP(rdskey.MakeKey(rdskey.COLLECTION_ORDER_NUM, itemId))
}

// 添加铸造预留给系统的藏品序号
func (m *CollectionModel) SAddSysCastingOrderNum(itemId string, orderNum int64) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.MakeKey(rdskey.COLLECTION_ORDER_NUM_SYS, itemId), orderNum)
}

// 随机弹出一个预留给系统的藏品序号
func (m *CollectionModel) SPopSysCastingOrderNum(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SPOP(rdskey.MakeKey(rdskey.COLLECTION_ORDER_NUM_SYS, itemId))
}

// 添加藏品tag
func (m *CollectionModel) AddCollectionTag(tag *models.NftCollectionTag) (int64, error) {
	return m.Engine.InsertOne(tag)
}

// tag信息存储到redis
func (m *CollectionModel) AddTagToRds(tag *models.NftCollectionTag) error {
	info, err := util.JsonFast.MarshalToString(tag)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_TAG, fmt.Sprint(tag.Id)), 60*rdskey.KEY_EXPIRE_MIN, info)
}

// 获取tag信息
func (m *CollectionModel) GetTagInfo(tagId string) (*models.NftCollectionTag, error) {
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
func (m *CollectionModel) GetTagByRds(tagId string) (*models.NftCollectionTag, error) {
	rds := dao.NewRedisDao()
	tag, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_TAG, tagId))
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
func (m *CollectionModel) AddCreator(creator *models.NftCreator) (int64, error) {
	return m.Engine.InsertOne(creator)
}

// 更新创作者
func (m *CollectionModel) UpdateCreator(id int, mp map[string]interface{}) (int64, error) {
	return m.Engine.Table(&models.NftCreator{}).Where("id=?", id).Update(mp)
}

// 添加藏品主题
func (m *CollectionModel) AddCollectionSeries(series *models.NftCollectionSeries) (int64, error) {
	return m.Engine.InsertOne(series)
}

// 更新藏品主题
func (m *CollectionModel) UpdateCollectionSeries(id int, mp map[string]interface{}) (int64, error) {
	return m.Engine.Table(&models.NftCollectionSeries{}).Where("id=?", id).Update(mp)
}

// 更改藏品所有人 或 修改未售卖藏品状态 订单超时/取消订单 修改为可用
func (m *CollectionModel) UpdateCollectionCastingInfo(cols, condition string, info *models.NftCollectionCasting) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(info)
}

// 获取未售卖的藏品 ownerType=2 表示藏品已发行 未售卖 status=0 表示未使用
func (m *CollectionModel) GetUnsoldCollection(itemId string) (*models.NftCollectionCasting, error) {
	info := &models.NftCollectionCasting{}
	ok, err := m.Engine.Where("owner_type=2 AND item_id=? AND status=0", itemId).Desc("order_num").Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

// 意外情况下 将所有未售的藏品load到redis
func (m *CollectionModel) GetAllUnsoldCollection(itemId string) ([]*models.NftCollectionCasting, error) {
	var list []*models.NftCollectionCasting
	if err := m.Engine.Cols("order_num").Where("owner_type=2 AND item_id=? AND status=0", itemId).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

//const (
//	GET_SHANGHAI_MUSEUM = "SELECT ncc.item_hash, ncc.id, nc.has_cast FROM nft_collection_casting AS ncc LEFT JOIN nft_collection AS nc ON " +
//		"ncc.item_id=nc.item_id WHERE nc.status=0 AND order_num=1 AND owner_type=2 AND nc.sale_time <= ? AND ncc.status=0 AND nc.has_cast=4 LIMIT 1"
//)

const (
	GET_SHANGHAI_MUSEUM = "SELECT ncc.item_hash, ncc.id, nc.has_cast FROM nft_collection_casting AS ncc LEFT JOIN " +
		"nft_collection AS nc ON ncc.item_id=nc.item_id LEFT JOIN nft_collection_stock AS ncs ON ncc.item_id=ncs.item_id " +
		"WHERE nc.status=0 AND order_num=1 AND owner_type=2 AND nc.sale_time <= ? AND ncc.status=0 " +
		"AND nc.has_cast=4 AND ncs.reserve_sh=1 LIMIT 1"
)

type CastingInfo struct {
	Id       int64  `json:"id"`
	ItemHash string `json:"item_hash"`
	HasCast  int    `json:"has_cast"`
}

// 获取赠送给馆藏的藏品 所有1号藏品 [已发售才可赠送]
func (m *CollectionModel) GetGiveShMuseumCollection() (*CastingInfo, error) {
	info := &CastingInfo{}
	ok, err := m.Engine.SQL(GET_SHANGHAI_MUSEUM, time.Now().Unix()).Get(info)
	if !ok || err != nil {
		return nil, err
	}

	return info, nil
}

func (m *CollectionModel) GetAllCollectionList() ([]*models.NftCollection, error) {
	var list []*models.NftCollection
	if err := m.Engine.Find(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// AddSummaryLog 添加系统日志
func (m *CollectionModel) AddSummaryLog(info *models.CollectionSummaryRecord) (int64, error) {
	return m.Engine.InsertOne(info)
}

func (m *CollectionModel) GetSummaryLogByUniqueId(uniqueId string) ([]*models.CollectionSummaryRecord, error) {
	var list []*models.CollectionSummaryRecord
	if err := m.Engine.Where("opertion_unique_id=?", uniqueId).Find(&list); err != nil {
		return nil, err
	}
	return list, nil
}

func (m *CollectionModel) GetSummaryLogCountByUniqueId(uniqueId string) (int64, error) {
	count, err := m.Engine.Table("collection_summary_record").Where("opertion_unique_id=?", uniqueId).Count()
	fmt.Println(m.Engine.LastSQL())
	if err != nil {
		return 0, err
	}

	return count, nil
}

// 从redis获取缓存的藏品列表信息
func (m *CollectionModel) GetCollectionListByRds(offset, limit int) ([]*CollectionInfo, error) {
	rds := dao.NewRedisDao()
	info, err := rds.Get(rdskey.MakeKey(rdskey.COLLECTION_LIST_INFO, offset, limit))
	if err != nil {
		return nil, err
	}

	var list []*CollectionInfo
	if err := util.JsonFast.UnmarshalFromString(info, &list); err != nil {
		return nil, err
	}

	return list, nil
}

// 获取苹果审核藏品列表
func (m *CollectionModel) GetAppleReviewList(offset, limit int) {

}

// 藏品列表信息设置到redis
func (m *CollectionModel) SetCollectionListToRds(offset, limit int, list []*CollectionInfo) error {
	info, err := util.JsonFast.MarshalToString(list)
	if err != nil {
		return err
	}

	rds := dao.NewRedisDao()
	return rds.SETEX(rdskey.MakeKey(rdskey.COLLECTION_LIST_INFO, offset, limit), rdskey.KEY_EXPIRE_MIN*5, info)
}

// 删除藏品列表缓存
func (m *CollectionModel) DelCollectionListCache(offset, limit int) (int, error) {
	rds := dao.NewRedisDao()
	return rds.Del(rdskey.MakeKey(rdskey.COLLECTION_LIST_INFO, offset, limit))
}

// 查询未铸造完成的藏品
func (m *CollectionModel) FindUnfinishedCollection(offset, size int) ([]*models.NftCollectionCasting, error) {
	var list []*models.NftCollectionCasting
	if err := m.Engine.Where("owner_type=2 AND item_hash = '' AND task_id != ''").Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 查询未销毁完成的藏品 is_delete = 1
func (m *CollectionModel) FindUnDestructionCollection(offset, size int) ([]*models.NftCollectionCasting, error) {
	var list []*models.NftCollectionCasting
	if err := m.Engine.Where("is_delete=1 AND item_hash != ''").Asc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 查询未完成的藏品流转/藏品销毁
func (m *CollectionModel) FindUnfinishedCirculation(offset, size int) ([]*models.NftCirculationRecord, error) {
	var list []*models.NftCirculationRecord
	if err := m.Engine.Where("task_id != '' AND transfer_hash=''").Desc("id").Limit(size, offset).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// 添加藏品成功铸造数量
func (m *CollectionModel) IncrCastNum(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.INCRBY(rdskey.MakeKey(rdskey.COLLECTION_CAST_NUM, itemId), 1)
}

// 获取藏品成功铸造数量
func (m *CollectionModel) GetCastNum(itemId string) (int64, error) {
	rds := dao.NewRedisDao()
	return rds.GetInt64(rdskey.MakeKey(rdskey.COLLECTION_CAST_NUM, itemId))
}

func (m *CollectionModel) UpdateCirculationInfo(cols, condition string, info *models.NftCirculationRecord) (int64, error) {
	return m.Engine.Where(condition).Cols(cols).Update(info)
}

func (m *CollectionModel) GetCastingByIds(itemId, userId string, ids []string) ([]*models.NftCollectionCasting, error) {
	var list []*models.NftCollectionCasting
	if err := m.Engine.Where("item_id=? AND is_delete=0 AND owner_id=?", itemId, userId).In("id", ids).Find(&list); err != nil {
		return nil, err
	}

	return list, nil
}

// const (
//
//	DESTRUCTION_CASTION = "UPDATE nft_collection_casting SET is_delete=? WHERE owner_id=?"
//
// )
// 销毁藏品 isDelete 1为销毁中 2 为销毁成功
func (m *CollectionModel) DestructionCasting(userId string, ids []string, isDelete int) (int64, error) {
	return m.Engine.Where("owner_id=? AND is_delete=0", userId).In("id", ids).Update(&models.NftCollectionCasting{
		IsDelete: isDelete,
	})
}

const (
	GET_COST_PRICE_BY_USER = "select avg(price) as cost_price from nft_collection_casting where owner_id='%s' and item_id='%s' and is_delete=0"
)

type UserCostPrice struct {
	CostPrice float64 `json:"cost_price"`
}

// 用户某个藏品的均价
func (m *CollectionModel) GetCostPriceByUser(itemId, userId string) (float64, error) {
	info := &UserCostPrice{}
	ok, err := m.Engine.SQL(fmt.Sprintf(GET_COST_PRICE_BY_USER, userId, itemId)).Get(info)
	if !ok || err != nil {
		return 0, err
	}

	return info.CostPrice, nil
}

// 不请求区块链的藏品
func (m *CollectionModel) SADDCanNotReqBlockchainItem(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SADD(rdskey.COLLECTION_NOT_REQ_BLOCKCHAIN, itemId)
}

func (m *CollectionModel) DelNotReqBlockchainItem(itemId string) (int, error) {
	rds := dao.NewRedisDao()
	return rds.SREM(rdskey.COLLECTION_NOT_REQ_BLOCKCHAIN, itemId)
}

func (m *CollectionModel) GetNotReqBlockchainItem() ([]string, error) {
	rds := dao.NewRedisDao()
	return rds.SMEMBERS(rdskey.COLLECTION_NOT_REQ_BLOCKCHAIN)
}

func (m *CollectionModel) SISMemberNotReqBlockchainItem(itemId string) (bool, error) {
	rds := dao.NewRedisDao()
	return rds.SISMEMBER(rdskey.COLLECTION_NOT_REQ_BLOCKCHAIN, itemId)
}
