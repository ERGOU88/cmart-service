create table amount_detail
(
	id int auto_increment comment 'ID'
		primary key,
	user_id varchar(60) not null comment '影响的用户',
	amount int default 0 not null comment '金额',
	types tinyint(3) default 0 not null comment '0 收益 1 提现',
	record_id int default 0 not null comment '收益/提现 关联的数据表id',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间'
)
charset=utf8;

create table app_version_control
(
	id bigint auto_increment comment '自增ID'
		primary key,
	version_name varchar(128) default '' not null comment '版本名称',
	version varchar(60) default '' not null comment '版本号',
	version_code int(8) default 0 not null comment '版本code',
	size varchar(128) default '' not null comment '包大小',
	is_force tinyint(1) default 0 not null comment '0 不需要强更 1 需要强更',
	status tinyint(1) default 1 not null comment '1 可用 -1 不可用',
	platform tinyint(1) default 0 not null comment '0 android 1 ios',
	upgrade_url varchar(256) default '' not null comment '更新包地址',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	`describe` varchar(500) default '' not null comment '版本说明',
)
comment 'app版本控制';

create index version_code
	on app_version_control (version_code);

create table apple_pay_transcation
(
	id int(10) auto_increment
		primary key,
	order_id varchar(50) default '' not null comment '订单号',
	user_id varchar(60) default '' not null comment '用户id',
	transaction_id varchar(128) default '' not null comment '交易号',
	transaction text null comment '交易密文',
	status tinyint(1) default 0 not null comment '状态 0 未处理，1已处理',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	constraint transaction_id
		unique (transaction_id)
)
comment '苹果内购交易记录';

create table bank_account
(
	id int auto_increment comment 'id'
		primary key,
	user_id varchar(60) not null comment '用户id',
	bank_name varchar(60) default '' not null comment '银行名称',
	bank_logo varchar(128) default '' not null comment '银行logo',
	abbreviation varchar(60) default '' not null comment '银行英文简写 标识 例：ICBC 工商银行',
	province varchar(60) default '' not null comment '银行卡开户省',
	city varchar(60) default '' not null comment '银行卡开户市',
	card_num varchar(45) not null comment '银行卡号',
	open varchar(45) default '' not null comment '开户人',
	mobile_num varchar(60) default '' not null comment '银行预留手机号码',
	status tinyint(2) default 0 not null comment '状态 0 正常 1 停止',
	details varchar(1000) default '' null comment '详细',
	create_at int default 0 null comment '创建时间',
	update_at int default 0 null comment '更新时间',
	constraint bank_card
		unique (bank_name, card_num)
)
comment '商户收款账户信息';

create index user_id
	on bank_account (user_id);

create table banner
(
	id int(10) auto_increment comment '主键'
		primary key,
	title varchar(255) default '' not null comment '标题',
	cover varchar(512) default '' not null comment 'banner封面',
	`explain` varchar(255) default '' not null comment '说明',
	jump_url varchar(512) default '' not null comment '跳转地址',
	share_url varchar(512) default '' not null comment '分享地址',
	type int(1) default 1 not null comment '1 首页banner',
	start_time int default 0 not null comment '上架时间',
	end_time int default 0 not null comment '下架时间',
	sortorder int default 0 not null comment '排序权重',
	status tinyint(1) default 0 not null comment '0待上架 1上架 2 已过期',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	jump_type tinyint(2) default 0 not null comment '0 h5  1 app内跳转主题详情 2 app内跳转商品详情',
	video_addr varchar(512) default '' not null comment '视频地址',
	banner_type tinyint(1) default 0 not null comment '0图片 1视频'
)
comment 'banner配置表';

create table benefit_information
(
	id bigint auto_increment comment '福利资讯id'
		primary key,
	item_id varchar(128) default '' not null comment '关联藏品id 等',
	cover varchar(256) default '' not null comment '封面',
	title mediumtext null comment '标题',
	content mediumtext null comment '内容',
	sortorder int default 0 not null comment '排序权重',
	status tinyint(1) default 0 not null comment '0 正常 1 下架',
	info_type tinyint(2) default 0 not null comment '资讯类型 0 普通资讯 1 空投藏品资讯 2 精选图片资讯',
	jump_type tinyint(2) default 0 not null comment '0 无需跳转 1 app内跳转主题详情 2 app内跳转商品详情 3 app内跳转发售日历 4 h5完整链接 5 精选详情[h5图片]',
	jump_param varchar(512) default '' not null comment 'app内部跳转参数/h5地址',
	is_top tinyint(1) default 0 not null comment '0 不置顶 1 置顶',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	extra varchar(1024) default '' not null comment '扩展字段 暂用于h5图片配置',
	abstract varchar(512) default '' not null comment '摘要'
)
comment '福利资讯';

create index is_top
	on benefit_information (is_top);

create index sortorder
	on benefit_information (sortorder);

create index status
	on benefit_information (status);

create table cash_withdrawal_record
(
	id int auto_increment comment '主键'
		primary key,
	user_id varchar(60) default '' not null comment '用户id/代理id',
	amount int not null comment '提现金额',
	bank_name varchar(60) not null comment '银行名称 招商银行 华夏银行 ...各种银行',
	card_num varchar(45) not null comment '银行卡号',
	open varchar(45) default '' not null comment '开户人',
	status tinyint(2) default 0 not null comment '状态 0 已提交 1 成功 2 失败',
	mobile_num varchar(60) default '' not null comment '银行预留手机号码',
	bank_account_id int not null comment '对应bank_account表id',
	create_at int default 0 null comment '创建时间',
	update_at int default 0 null comment '更新时间',
	date_info varchar(60) default '' not null comment '日期',
	task_id int(8) not null comment '提现id',
	cash_type tinyint(2) default 0 not null comment '0 用户提现 1 代理提现',
	cur_balance int not null comment '当前余额'
)
comment '用户收益提现记录';

create index user_id
	on cash_withdrawal_record (user_id);

create table channel_info
(
	id int(10) auto_increment
		primary key,
	name varchar(255) default '' not null comment '渠道名称',
	channel_id varchar(128) default '' not null comment '渠道ID',
	icon varchar(255) default '' not null comment '图标',
	status tinyint(2) default 1 not null comment '状态 1 正常',
	sort int(10) default 0 not null comment '渠道排序',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	constraint channel_id
		unique (channel_id)
)
comment '渠道信息表';

create table collection_summary_record
(
	id int(10) auto_increment
		primary key,
	collection_name varchar(255) default '' not null comment '藏品名称',
	item_id varchar(255) default '0' not null comment '藏品ID',
	user_id int(10) default 0 not null comment '用户ID',
	mobile_num varchar(255) default '' not null comment '手机号',
	opertion_unique_id varchar(255) default '' not null comment '操作ID',
	status tinyint(1) default 0 not null comment '状态   1：成功   0：失败',
	type tinyint(1) default 1 not null comment '类型   1：空投',
	create_at int default 0 not null comment '创建时间'
)
comment '藏品结果汇总表' charset=utf8;

create index opertion_unique_id
	on collection_summary_record (opertion_unique_id);

create index user_id
	on collection_summary_record (user_id);

create table coupon_used_record
(
	id bigint auto_increment comment '自增id'
		primary key,
	coupon_name varchar(64) not null comment '电子券名称',
	coupon_code varchar(256) default '' not null comment '券码',
	coupon_type tinyint(2) default 1 not null comment '1 电子券',
	user_id varchar(60) default '' not null comment '用户id',
	casting_id bigint default 0 not null comment '铸造的藏品id',
	used_tm int default 0 not null comment '使用时间',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	constraint casting_id
		unique (casting_id)
)
comment '电子券使用记录表';

create index user_id
	on coupon_used_record (user_id);

create table draw_lots_activity
(
	id int auto_increment comment '自增主键'
		primary key,
	item_id varchar(128) default '' not null comment '抽签活动关联的物品id[藏品等]',
	title varchar(512) default '' not null comment '标题',
	introduction varchar(512) default '' not null comment '介绍',
	cover varchar(512) default '' not null comment '封面图',
	begin_tm int default 0 not null comment '抽签活动开始时间',
	end_tm int default 0 not null comment '抽签活动结束时间',
	exec_tm int default 0 not null comment '执行抽签任务时间',
	publish_tm int default 0 not null comment '抽签结果公布时间',
	activity_type tinyint(1) default 0 not null comment '活动类型 0. 抽签提前购',
	win_lottery_total int default 0 not null comment '中签总数',
	entity_type tinyint(1) default 0 not null comment '实体类型 0. 藏品',
	status tinyint(1) default 0 not null comment '活动状态（0. 关闭 1. 正常 2. 完成抽签）',
	is_delete tinyint(1) default 0 not null comment '是否已经删除 0 未删除 1 已删除',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间'
)
comment '抽签活动表';

create index activity_type
	on draw_lots_activity (activity_type);

create index item_id
	on draw_lots_activity (item_id);

create index status
	on draw_lots_activity (status);

create table draw_result
(
	id int auto_increment comment '自增主键'
		primary key,
	activity_id int default 0 not null comment '活动id 关联抽签活动表',
	user_id varchar(60) default '' not null comment '中签用户id',
	item_id varchar(128) default '' not null comment '抽签活动关联的物品id',
	status tinyint(1) default 0 not null comment '状态（0. 有效 1. 无效）',
	is_delete tinyint(1) default 0 not null comment '是否已经删除 0 未删除 1 已删除',
	extra mediumtext null comment '拓展字段 可记录相关信息',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间'
)
comment '抽签结果表';

create index status
	on draw_result (status);

create index uaid
	on draw_result (activity_id, item_id, user_id);

create table friend_assistance_record
(
	id int auto_increment comment '自增主键'
		primary key,
	activity_id int default 0 not null comment '活动id 关联抽签活动表',
	assistance_id int default 0 not null comment '发起助力id 关联 发起助力记录表',
	item_id varchar(128) default '' not null comment '抽签活动关联的物品id',
	user_id varchar(60) default '' not null comment '发起助力的用户id',
	assist_user_id varchar(60) default '' not null comment '助力的用户id',
	begin_tm int default 0 not null comment '助力开始时间',
	end_tm int default 0 not null comment '助力结束时间',
	status tinyint(1) default 0 not null comment '状态（0. 有效 1. 无效）',
	is_delete tinyint(1) default 0 not null comment '是否已经删除 0 未删除 1 已删除',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间'
)
comment '好友助力表';

create index item_id
	on friend_assistance_record (item_id);

create index status
	on friend_assistance_record (status);

create index uaid
	on friend_assistance_record (activity_id, assistance_id, user_id, assist_user_id);

create table initiate_assistance_record
(
	id int auto_increment comment '自增主键'
		primary key,
	activity_id int default 0 not null comment '活动id 关联抽签活动表',
	item_id varchar(128) default '' not null comment '抽签活动关联的物品id',
	user_id varchar(60) default '' not null comment '发起助力的用户id',
	assistance_num int(8) default 3 not null comment '可助力的人数 默认3',
	assistance_uri varchar(512) default '' not null comment '助力页面uri',
	begin_tm int default 0 not null comment '助力开始时间',
	end_tm int default 0 not null comment '助力结束时间',
	status tinyint(1) default 1 not null comment '助力状态（0. 关闭 1. 正常）',
	is_delete tinyint(1) default 0 not null comment '是否已经删除 0 未删除 1 已删除',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	detail mediumtext null comment '发起助力的内容详情',
	constraint uaid
		unique (user_id, activity_id)
)
comment '用户发起助力记录表';

create index item_id
	on initiate_assistance_record (item_id);

create index status
	on initiate_assistance_record (status);

create table nft_circulation_record
(
	id bigint auto_increment comment '主键id'
		primary key,
	user_id varchar(60) not null comment '转赠/发行方用户id',
	to_user_id varchar(60) default '' not null comment '被转赠方用户id',
	status tinyint(1) default 0 null comment '0 转赠成功 1 转赠失败',
	record_type tinyint(1) default 0 not null comment '记录类型 0 发行 1 购买(发放) 2 系统赠送 3 空投 4 用户间转赠 5 合成 6 销毁',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	transfer_hash varchar(512) default '' not null comment '流转hash',
	casting_id bigint not null comment '对应铸造结果数据id',
	order_id varchar(50) default '' not null comment '用户购买时的订单id',
	operator_type tinyint(1) default 0 not null comment '管理后台操作类型 0 赠送 1 空投',
	task_id varchar(256) default '' not null comment '任务id （唯一）'
)
comment '藏品发行/流转记录表';

create index order_id
	on nft_circulation_record (order_id);

create index record_type
	on nft_circulation_record (record_type);

create index user_id
	on nft_circulation_record (user_id);

create table nft_collection
(
	id int auto_increment comment '自增主键'
		primary key,
	collection_name varchar(255) default '' not null comment '藏品名称',
	collection_image varchar(512) default '' not null comment '藏品主图路径',
	background_image varchar(512) default '' not null comment '背景图',
	collection_detail text null comment '藏品详情',
	status tinyint(2) default 1 not null comment '藏品状态（0. 正常 1. 下架）',
	is_delete tinyint default 0 not null comment '是否已经删除 0 未删除 1 已删除',
	tag_id int default 0 not null comment '标签id',
	keywords varchar(255) default '' not null comment '关键词',
	sortorder int default 0 not null comment '排序',
	y_min int(8) default -180 not null comment 'y轴旋转下限',
	y_max int(8) default 180 not null comment 'y轴旋转上限',
	sale_num int default 0 not null comment '销量',
	cur_price int(10) default 0 not null comment '商品价格（分）',
	market_price int(10) default 0 not null comment '划线价格（分）',
	is_recommend tinyint(1) default 0 not null comment '推荐（0：不推荐；1：推荐）',
	has_cast tinyint(1) default 0 not null comment '是否已铸造 0 未铸造 1 铸造中 2 app已完成 3 已取消铸造 4 区块链已完成',
	item_id varchar(128) default '' not null comment '藏品id',
	is_top tinyint(1) default 0 not null comment '置顶（0：不置顶；1：置顶；）',
	after_service varchar(1000) default '' null comment '售后服务',
	sale_time int default 0 not null comment '发售时间',
	creator_id int default 0 not null comment '创作者id',
	creator_type tinyint(1) default 0 not null comment '创作者类型 0 平台 1 普通用户',
	series_id int default 0 not null comment '藏品系列id',
	display3d varchar(512) default '' not null comment '3D展示链接',
	collection_sort int default 0 not null comment '排序权重 倒序',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	media_url varchar(512) default '' not null comment '3d模型/图片/视频/音频 地址',
	has_entity tinyint(1) default 0 not null comment '是否有实物定制 1 有 0 没有',
	media_type tinyint(1) default 0 not null comment '0 3d 1 图片 2 视频 3 音频',
	iap_product_id varchar(256) default '' not null comment '对应苹果的商品id',
	params3d varchar(1000) default '' not null comment '3D模型参数',
	buy_type tinyint(1) default 0 not null comment '0 需要预约购买 1 无需预约',
	introduction varchar(512) default '' not null comment '介绍',
	dynamic_img varchar(512) default '' not null comment '动态图片',
	selling_point varchar(60) default '' not null comment '卖点',
	begin_appointment_tm int default 0 not null comment '开始预约时间',
	end_appointment_tm int default 0 not null comment '结束预约时间',
	is_special tinyint(1) default 0 not null comment '是否开启特殊售卖    0：关闭 ',
	display_status tinyint(1) default 0 not null comment '后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄',
	advance_purchase_tm int default 0 not null comment '可提前购买的时间戳',
	has_activity tinyint(2) default 0 not null comment '是否参与活动 0 未参与 1 参与',
	activity_id int default 0 not null comment '活动id',
	collection_type tinyint(2) default 0 not null comment '藏品类型 0 售卖藏品 1 空投藏品 2 合成藏品',
	share_content varchar(512) default '' not null comment '藏品分享内容',
	level_num int(4) default 0 not null comment '藏品等级',
	is_review tinyint(2) default 0 not null comment '是否苹果审核 0 不是 1是',
	constraint item_id
		unique (item_id)
)
comment '藏品表';

create index collection_sort
	on nft_collection (sortorder);

create index idx_creator_id
	on nft_collection (creator_id);

create index is_delete
	on nft_collection (is_delete);

create index series_id
	on nft_collection (series_id);

create index status
	on nft_collection (status);

create table nft_collection_casting
(
	id bigint auto_increment comment '主键id'
		primary key,
	item_id varchar(128) not null comment '藏品id',
	item_no varchar(128) not null comment '藏品唯一编号',
	item_hash varchar(512) not null comment '藏品铸造后对应的hash',
	owner_id varchar(128) not null comment '藏品所有者id',
	owner_type tinyint(1) default 0 not null comment '所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户',
	create_at int default 0 not null comment '创建时间',
	receive_at int default 0 not null comment '获取时间',
	order_num int default 0 not null comment '藏品序号',
	status tinyint(1) default 0 not null comment '状态 0 未使用 1 已使用 ',
	tx_hash varchar(512) default '' not null comment '流转hash',
	task_id varchar(256) default '' not null comment '任务id （唯一）',
	is_delete tinyint(1) default 0 not null comment '销毁状态 0 未销毁 1 待销毁 2 销毁中 3 已销毁',
	constraint item_no
		unique (item_no)
)
comment '藏品铸造信息表';

create index item_id
	on nft_collection_casting (item_id);

create index order_num
	on nft_collection_casting (order_num);

create index owner_id
	on nft_collection_casting (owner_id);

create index owner_type
	on nft_collection_casting (owner_type);

create index receive_at
	on nft_collection_casting (receive_at);

create index status
	on nft_collection_casting (status);

create table nft_collection_series
(
	id int auto_increment comment '藏品系列id'
		primary key,
	series_name varchar(60) default '' not null comment '藏品系列名称',
	background_image varchar(512) default '' not null comment '背景图',
	series_cover varchar(512) default '' not null comment '藏品系列封面图',
	series_detail text null comment '藏品系列详情',
	series_images varchar(1000) default '' not null comment '藏品系列相册',
	status tinyint(2) default 1 not null comment '藏品系列状态（0. 正常 1. 隐藏）',
	is_delete tinyint default 0 not null comment '是否已经删除',
	introduction varchar(500) default '' not null comment '介绍',
	keywords varchar(255) default '' not null comment '关键词',
	sortorder int default 0 not null comment '排序',
	is_recommend tinyint(1) default 0 not null comment '推荐（0：不推荐；1：推荐）',
	is_top tinyint(1) default 0 not null comment '置顶（0：不置顶；1：置顶；）',
	creator_id int default 0 not null comment '创作者id',
	creator_type tinyint(1) default 0 not null comment '创作者类型 0 平台 1 普通用户',
	series_sort int default 0 not null comment '排序权重 倒序',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	dynamic_img varchar(512) default '' not null comment '动态图片',
	display_status tinyint(2) default 0 not null comment '后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄',
	is_review tinyint(2) default 0 not null comment '是否苹果审核 0 不是 1是'
)
comment '藏品系列表';

create index is_delete
	on nft_collection_series (is_delete);

create index series_sort
	on nft_collection_series (sortorder);

create index status
	on nft_collection_series (status);

create table nft_collection_stock
(
	item_id varchar(128) not null comment '藏品id'
		primary key,
	stock int not null comment '销售的库存数量',
	max_buy int default 1 not null comment '限购 0 表示无限制',
	min_buy int default 1 not null comment '起购数',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	purchased_num int default 0 not null comment '已购买数量 [冻结库存]',
	total_stock int not null comment '总库存',
	reserve_system int default 0 not null comment '系统预留库存',
	reserve_sh int default 1 not null comment '预留给上海博物馆 最低1份',
	system_frozen int default 0 not null comment '系统冻结库存'
)
comment '藏品库存表';

create index purchased_num
	on nft_collection_stock (purchased_num);

create index stock
	on nft_collection_stock (stock);

create index system_frozen
	on nft_collection_stock (system_frozen);

create table nft_collection_tag
(
	id int auto_increment comment '自增主键'
		primary key,
	tag_name varchar(60) default '' not null comment '标签名称',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间'
)
comment '藏品标签表';

create table nft_coupon
(
	id bigint auto_increment comment '券ID'
		primary key,
	batch_id bigint not null comment '批次ID 关联nft_coupon主键id',
	batch_name varchar(50) default '' not null comment '批次名称',
	coupon_name varchar(64) not null comment '转赠券/电子券标题',
	coupon_code varchar(256) default '' not null comment '券码',
	coupon_reduction int default 0 not null comment '券减免转赠时长/金额',
	icon varchar(256) default '' not null comment '券icon',
	coupon_type tinyint(2) default 0 not null comment '0 转赠券 1 电子券 2 抽奖券 3 抽签券',
	user_id varchar(60) default '' not null comment '用户id',
	received_tm int default 0 not null comment '领取时间',
	valid_start_tm int default 0 not null comment '使用开始时间 0 表示没有限制',
	circulation_id bigint default 0 not null comment '藏品流转记录id 关联nft_circulation_record表',
	casting_id bigint default 0 not null comment '铸造的藏品id',
	valid_end_tm int default 0 not null comment '使用结束时间 0 表示没有限制',
	used_tm int default 0 not null comment '使用时间',
	status int(1) default 0 not null comment '0-未使用、1-已使用、2-已过期、3-冻结 、4-已强制失效',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	is_mutex tinyint(1) default 0 not null comment '是否互斥 0 false 可以叠加使用 1 互斥 不可叠加使用'
)
comment '转赠券/电子券表';

create index batch_id
	on nft_coupon (batch_id);

create index casting_id
	on nft_coupon (casting_id);

create index circulation_id
	on nft_coupon (circulation_id);

create index coupon_type
	on nft_coupon (coupon_type);

create index status
	on nft_coupon (status);

create index user_id
	on nft_coupon (user_id);

create table nft_coupon_batch
(
	id bigint auto_increment comment '批次ID'
		primary key,
	batch_name varchar(50) default '' not null comment '批次名称',
	coupon_name varchar(64) not null comment '转赠券/电子券标题',
	icon varchar(256) default '' not null comment '图片',
	coupon_type tinyint(2) default 0 not null comment '0 转赠券 1 电子券',
	coupon_reduction int default 0 not null comment '券减免转赠时长/金额',
	quota int(10) default 0 not null comment '配额：发券数量',
	take_count int(10) default 0 not null comment '已领取的券数量',
	used_count int(10) default 0 not null comment '已使用的券数量',
	start_time int default 0 not null comment '发放开始时间',
	end_time int default 0 not null comment '发放结束时间 0表示没有限制',
	valid_type tinyint(1) default 1 not null comment '时效:0表示没有限制 1相对时效（领取后N天有效） 2绝对时效（领取后XXX-XXX时间段有效）',
	valid_start_tm int default 0 not null comment '使用开始时间 0 表示没有限制',
	valid_end_tm int default 0 not null comment '使用结束时间 0 表示没有限制',
	valid_duration int default 0 not null comment '自领取之日起有效时长 0 表示没有限制',
	status int(1) default 1 not null comment '0 生成中 1 生效 2强制失效（之前已领取的自动作废）',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	is_mutex tinyint(1) default 0 not null comment '是否互斥 0 false 可以叠加使用 1 互斥 不可叠加使用'
)
comment '转赠券/电子券批次模版表';

create index coupon_type
	on nft_coupon_batch (coupon_type);

create index status
	on nft_coupon_batch (status);

create index take_count
	on nft_coupon_batch (take_count);

create index used_count
	on nft_coupon_batch (used_count);

create table nft_creator
(
	id int auto_increment comment '创作者id'
		primary key,
	creator_name varchar(60) default '' not null comment '创作者名称',
	creator_avatar varchar(512) default '' not null comment '创作者头像',
	creator_cover varchar(512) default '' not null comment '创作者封面图',
	creator_detail text null comment '创作者详情',
	creator_images varchar(1000) default '' not null comment '创作者相册',
	status tinyint(2) default 1 not null comment '藏品状态（0. 正常 1. 隐藏）',
	is_delete tinyint default 0 not null comment '是否已经删除',
	introduction varchar(500) default '' not null comment '介绍',
	keywords varchar(255) default '' not null comment '关键词',
	sortorder int default 0 not null comment '排序',
	is_recommend tinyint(1) default 0 not null comment '推荐（0：不推荐；1：推荐）',
	is_top tinyint(1) default 0 not null comment '置顶（0：不置顶；1：置顶；）',
	creator_sort int default 0 not null comment '排序权重 倒序',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	hash_addr varchar(255) default '' not null comment '区块链hash地址'
)
comment '藏品创作者';

create index creator_sort
	on nft_creator (sortorder);

create index is_delete
	on nft_creator (is_delete);

create table nft_level_config
(
	id int auto_increment comment '主键id'
		primary key,
	level_num int(4) not null comment '等级数 数字越大 级别越高',
	icon_url varchar(256) default '' not null comment '等级icon url',
	level_type tinyint(2) default 0 not null comment '0 藏品 1 盲盒',
	level_name varchar(60) not null comment '等级名称',
	status tinyint(2) default 0 not null comment '0 可用 1 不可用',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	constraint level_info
		unique (level_num, level_type)
)
comment 'nft等级配置表';

create table nft_order_product
(
	id bigint(11) auto_increment comment '自增主键'
		primary key,
	collection_name varchar(255) default '' not null comment '藏品名称',
	collection_image varchar(512) default '' not null comment '藏品主图路径',
	background_image varchar(512) default '' not null comment '背景图',
	user_id varchar(60) default '' not null comment '用户id',
	collection_detail text null comment '藏品详情',
	status tinyint(2) default 0 not null comment '状态（0. 正常 1 无效）',
	is_delete tinyint default 0 not null comment '是否已经删除 0 未删除 1 已删除',
	tag_name varchar(60) default '' not null comment '标签名称',
	order_id varchar(50) default '' not null comment '订单编号',
	keywords varchar(255) default '' not null comment '关键词',
	y_min int(8) default 0 not null comment 'y轴旋转下限',
	y_max int(8) default 0 not null comment 'y轴旋转上限',
	cur_price int(10) default 0 not null comment '商品价格（分）',
	market_price int(10) default 0 not null comment '划线价格（分）',
	item_id varchar(128) default '' not null comment '藏品id',
	after_service varchar(1000) default '' null comment '售后服务',
	sale_time int default 0 not null comment '发售时间',
	creator_id int default 0 not null comment '创作者id',
	creator_type tinyint(1) default 0 not null comment '创作者类型 0 平台 1 普通用户',
	display3d varchar(512) default '' not null comment '3D展示链接',
	collection_sort int default 0 not null comment '排序权重 倒序',
	collection_create_at int default 0 not null comment '藏品创建时间',
	creator_name varchar(60) default '' not null comment '创作者名称',
	creator_avatar varchar(512) default '' not null comment '创作者头像',
	series_name varchar(60) default '' not null comment '藏品系列名称',
	item_hash varchar(512) default '' not null comment '藏品对应的区块链hash',
	create_at int default 0 not null comment '创建时间',
	media_url varchar(512) default '' not null comment '3d模型/图片/视频/音频 地址',
	transfer_hash varchar(512) default '' not null comment '藏品交易hash',
	order_num int default 0 not null comment '藏品序号',
	stock int not null comment '销售总量',
	item_no varchar(256) default '' not null comment '藏品唯一编码',
	casting_id bigint default 0 not null comment '对应铸造结果数据id',
	media_type tinyint(1) default 0 not null comment '0 3d 1 图片 2 视频 3 音频',
	iap_product_id varchar(256) default '' not null comment '苹果商品id',
	mobile varchar(60) default '' not null comment '下单手机号',
	client_ip varchar(60) default '' not null comment '下单ip',
	gift_duration_limit int default 0 not null comment '赠送时长限制',
	constraint order_id
		unique (order_id)
)
comment '用户订单藏品表';

create index is_delete
	on nft_order_product (is_delete);

create table nft_orders
(
	id int auto_increment
		primary key,
	order_id varchar(50) default '' not null comment '订单编号',
	extra text null comment '记录订单相关扩展数据',
	order_type_name varchar(50) default '' not null comment '订单类型名称',
	transaction varchar(100) default '' not null comment '第三方订单号',
	pay_status tinyint(2) default 0 not null comment '支付状态 0 待付款 1 已超时/已取消 2 已付款 3 苹果已上传票据 待校验    4：已退款',
	pay_channel_id int(10) default 0 not null comment '关联支付渠道id 1 支付宝 2 微信  3 苹果支付',
	user_id varchar(60) default '' not null comment '买家uid',
	product_amount int(10) default 0 not null comment '商品总金额 (分) ',
	order_amount int(10) default 0 not null comment '订单合计金额 (分)',
	discount_amount int(10) default 0 not null comment '订单优惠金额 (分)',
	pay_amount int(10) default 0 not null comment '应付金额',
	pay_time int default 0 not null comment '订单支付时间',
	finish_time int default 0 not null comment '订单完成时间',
	close_time int default 0 not null comment '订单关闭时间',
	is_delete int default 0 not null comment '是否删除 0 未删 1 已删',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	channel_id int(10) default 0 not null comment '购买渠道，1001 android ; 1002 ios 1003 小程序 1004 h5',
	count int(10) not null comment '购买数量',
	constraint order_id
		unique (order_id)
)
comment '订单表';

create index pay_status_index
	on nft_orders (pay_status);

create index user_id
	on nft_orders (user_id);

create table nft_payment_channel
(
	id int(10) auto_increment
		primary key,
	title varchar(255) null comment '名称',
	icon varchar(255) null comment 'icon',
	background varchar(255) null,
	status tinyint null comment '状态 0 可用，1禁用',
	sort tinyint null comment '排序',
	`desc` varchar(255) null,
	rate int(8) null,
	app_id varchar(255) null,
	app_key varchar(255) null,
	app_secret varchar(255) null,
	public_key text null,
	private_key text null,
	create_at int null,
	update_at int null,
	identifier varchar(255) null comment '支付渠道标识'
);

create table nft_user_appointment_record
(
	id bigint auto_increment comment '主键id'
		primary key,
	user_id varchar(60) not null comment '用户id',
	item_id varchar(60) not null comment '藏品id',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	platform tinyint(1) default 0 not null comment '1->H5 2->ANDROID 3->IOS'
)
comment '用户预约藏品记录';

create index item_id
	on nft_user_appointment_record (item_id);

create index user_id
	on nft_user_appointment_record (user_id);

create table prize_config
(
	id int auto_increment comment '自增主键'
		primary key,
	prize_img varchar(512) default '' not null comment '奖品图',
	price int default 0 not null comment '单价（分）',
	prize_type tinyint(2) default 0 not null comment '奖品类型 -1 表示无奖励 未中奖 0 藏品 1 转赠券 2 实物类 3 抽奖券',
	relate_id varchar(60) default '0' not null comment '关联藏品/转赠券id',
	prize_name varchar(128) default '' not null comment '奖品名称',
	min_num int(8) not null comment '区间最小数',
	max_num int(8) not null comment '区间最大数',
	count int(10) default 0 not null comment '数量限制 0表示无限制',
	rate int(8) default 0 not null comment '中奖概率 例如50% 则值为 5000',
	status tinyint(1) default 1 not null comment '状态 0. 无效 1. 正常',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	title varchar(128) default '' not null comment '标题',
	prize_level int(10) default 100 not null comment '奖品等级 100表示未中奖',
	lottery_type tinyint(1) default 0 not null comment '奖品所属类型 0 抽奖 1 抽签'
)
comment '奖品配置信息';

create index status
	on prize_config (status);

create table promotion_profit_rate
(
	id int auto_increment comment 'ID'
		primary key,
	rate int(8) not null comment '平台推广给予的分成比例 保留两位小数',
	min_amount int(8) default 0 not null comment '最低提现金额',
	max_amount int(8) default 0 not null comment '最高提现金额',
	create_at int null comment '创建时间',
	update_at int null comment '更新时间'
)
comment '平台推广分润比例' charset=utf8;

create table promotion_profit_record
(
	id int auto_increment comment 'ID'
		primary key,
	rate int(8) not null comment '当前平台推广给予的分成比例 保留两位小数  扩大1w倍',
	profit_type tinyint(2) default 0 not null comment '分润类型 0 全民分润 1 代理分润',
	profit bigint default 0 not null comment '获得的利润 扩大100w倍',
	order_id varchar(50) default '' not null comment '订单id',
	pay_amount int(10) default 0 not null comment '订单金额（分）',
	order_user_id varchar(60) not null comment '订单的用户id',
	user_id varchar(60) not null comment '分润的用户id/代理id',
	create_at int null comment '创建时间',
	update_at int null comment '更新时间',
	divide_type int(3) default 0 not null comment '分成类型  0 自己 1 爸爸 2 爷爷',
	date_info varchar(60) default '' not null comment '日期',
	divisible_amount bigint default 0 not null comment '实际可分润的金额(净销售额)',
	channel_type int(8) default 0 not null comment '下单通道',
	channel_rate int(8) default 0 not null comment '通道费率'
)
comment '推广分润流水表' charset=utf8;

create table proxy
(
	id int auto_increment comment 'ID'
		primary key,
	account varchar(45) not null comment '账户',
	password varchar(45) not null comment '密码(加密)',
	name varchar(45) default '' null comment '代理名称',
	real_name varchar(45) default '' null comment '真实姓名',
	mobile_num varchar(30) default '' not null comment '手机号',
	parent_account varchar(45) null comment '上一级代理account',
	status tinyint(3) default 0 null comment '状态 0 正常 1 冻结',
	share_code varchar(45) not null comment '邀请码',
	level tinyint(1) not null comment '用户等级，总代为1',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	rate int(8) not null comment '分成 例如1.05% 则 记录为105',
	ratio varchar(50) default '' not null comment '分成比率 例如 [1000:9000]',
	top_account varchar(45) null comment '顶级代理账号',
	constraint account_UNIQUE
		unique (account),
	constraint share_code_UNIQUE
		unique (share_code)
)
comment '代理表' charset=utf8;

create index parent_account
	on proxy (parent_account);

create table proxy_balance
(
	id bigint auto_increment comment '主键'
		primary key,
	account varchar(45) not null comment '代理账户',
	balance bigint default 0 not null comment '余额',
	total bigint default 0 not null comment '总收益',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	constraint account
		unique (account)
)
comment '代理余额表';

create index balance
	on proxy_balance (balance);

create table proxy_profit
(
	id int auto_increment comment 'ID'
		primary key,
	account varchar(45) not null comment '影响的代理用户',
	rate varchar(50) not null comment '当前状态的分成比例 收款代理和平台的比例／爷爷和儿子的比例',
	amount int(10) not null comment '分入金额',
	order_id varchar(128) not null comment '订单id',
	divide_type int(3) not null comment '分成类型  1 自己  2 爸爸 3爷爷',
	team_id varchar(50) default '0' not null comment '组id',
	status tinyint(3) default 0 not null comment '状态 0 有效 1 无效',
	create_at int null comment '创建时间',
	update_at int null comment '更新时间'
)
comment '代理分润表' charset=utf8;

create table sande_account_events
(
	id bigint auto_increment comment '主键'
		primary key,
	user_id varchar(60) default '' not null comment '用户id',
	event mediumtext null comment '事件内容（json字符串）',
	create_at int default 0 not null comment '创建时间',
	event_type varchar(128) default '' not null comment 'EGISTER_ACCOUNT 注册开户 BIND_BANK_CARD 绑定银行卡 SET_PASSWORD 设置密码 CHANGE_PASSWORD 修改密码 SIGN_PROTOCOL 协议签约 FILE_UPLOAD 附件上传 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约 RESETING_USER_PHONE_NUMBER 重置会员手机号 QUICK_BIND_REGISTER_ACCOUNT 快捷绑卡开户 CLOSE_ACCOUNT 销户 FACE_VERIFICATION 人脸验证 WALLET_PAY_NOTIFY 支付回调'
)
comment '杉德云账户结果异步回调';

create table synthesis_activity
(
	id int auto_increment comment '主键id'
		primary key,
	title varchar(256) default '' not null comment '标题',
	item_id varchar(128) default '' not null comment '可合成的藏品id',
	introduction varchar(512) default '' not null comment '介绍',
	cover varchar(256) default '' not null comment '封面图',
	quota int default 0 not null comment '活动配额',
	begin_tm int default 0 not null comment '开始时间',
	end_tm int default 0 not null comment '结束时间',
	synthesis_type tinyint(2) default 0 not null comment '合成类型 0 藏品',
	status tinyint(2) default 0 not null comment '状态 0 关闭 1 开启',
	create_at int default 0 null comment '创建时间',
	update_at int default 0 null comment '更新时间'
)
comment '合成活动表';

create index status
	on synthesis_activity (status);

create table synthesis_conditions
(
	id int auto_increment comment '主键id'
		primary key,
	activity_id int not null comment '关联合成活动表id',
	item_id varchar(128) default '' not null comment '合成所需的藏品id',
	count int not null comment '合成所需的藏品数量',
	status tinyint(2) default 0 not null comment '状态 0 正常 1 废弃',
	create_at int default 0 null comment '创建时间',
	update_at int default 0 null comment '更新时间'
)
comment '合成活动条件表';

create index activity_id
	on synthesis_conditions (activity_id);

create table synthesis_result_config
(
	id int auto_increment comment '自增主键'
		primary key,
	activity_id int not null comment '关联活动id',
	result_img varchar(512) default '' not null comment '合成结果图',
	result_type tinyint(2) default 0 not null comment '结果类型  0 合成失败 1 合成中止(不销毁合成材料) 2 合成成功 3 合成变异',
	relate_id varchar(60) default '0' not null comment '关联藏品id',
	result_name varchar(128) default '' not null comment '名称',
	min_num int(8) not null comment '区间最小数',
	max_num int(8) not null comment '区间最大数',
	count int(10) default 0 not null comment '数量限制',
	rate int(8) default 0 not null comment '中奖概率 例如50% 则值为 5000',
	status tinyint(1) default 1 not null comment '状态 0. 无效 1. 正常',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	title varchar(128) default '' not null comment '标题'
)
comment '合成结果配置信息';

create index activity_id
	on synthesis_result_config (activity_id);

create index status
	on synthesis_result_config (status);

create table synthesis_result_record
(
	id int auto_increment comment '自增主键'
		primary key,
	result_id int default 0 not null comment '合成结果配置id',
	result_img varchar(512) default '' not null comment '合成结果图',
	user_id varchar(60) default '' not null comment '用户id',
	result_name varchar(128) default '' not null comment '合成结果名称',
	result_type tinyint(2) default 0 not null comment '合成结果类型  0 合成失败 1 合成中止(不销毁合成材料) 2 合成成功 3 合成变异',
	relate_id varchar(60) default '0' not null comment '关联合成藏品的itemid',
	destruction_ids varchar(256) default '' not null comment '关联需销毁藏品的id 铸造表id（多个)',
	entity_id int default 0 not null comment '关联藏品铸造表id',
	status tinyint(1) default 0 not null comment '状态（0. 待发放 1. 已发放）',
	is_delete tinyint(1) default 0 not null comment '是否已经删除 0 未删除 1 已删除',
	extra mediumtext null comment '拓展字段 可记录相关信息',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	has_success tinyint(1) default 0 not null comment '是否合成成功 0 失败 1 成功',
	synthesis_name varchar(128) default '' not null comment '合成的藏品名称'
)
comment '合成结果记录表';

create index result_type
	on synthesis_result_record (result_type);

create index status
	on synthesis_result_record (status);

create index user_id
	on synthesis_result_record (user_id);

create table system_log
(
	id bigint auto_increment
		primary key,
	sys_id bigint default 0 not null comment '系统账号ID',
	sys_user varchar(255) default '' null comment '用户昵称',
	sys_role varchar(255) default '' null comment '用户角色',
	source tinyint(1) default 1 not null comment '来源   1:空投    2.再次空投',
	log_type varchar(200) default '' null comment '记录类型     1：添加   2：修改   3：删除',
	log_cont mediumtext null comment '操作内容',
	log_text mediumtext null comment '备注',
	create_at int default 0 not null comment '创建时间',
	opertion_unique_id varchar(255) not null comment '操作ID'
)
comment '系统记录';

create table system_menu
(
	menu_id int auto_increment comment '菜单id'
		primary key,
	menu_name varchar(128) default '' not null comment '菜单名称 例如 Role',
	title varchar(128) default '' not null comment '抬头 例 角色管理',
	icon varchar(128) default '' not null comment '图标',
	path varchar(128) not null comment '访问路径',
	action varchar(16) default '' not null comment '请求方式: POST/GET/DELETE等',
	parent_id int default 0 not null comment '父级id',
	sort int default 0 not null comment '排序权重',
	create_by int default 0 not null comment '创建者id',
	update_by int default 0 not null comment '更新者id',
	create_at timestamp null,
	update_at timestamp null
)
comment '菜单配置表';

create table system_message
(
	id bigint auto_increment comment '系统通知ID'
		primary key,
	send_id varchar(60) default '' not null comment '发送者ID（后台用户）',
	receive_id varchar(60) default '' not null comment '接收者id',
	cover varchar(256) default '' not null comment '消息封面',
	send_default tinyint(2) default 0 not null comment '1时发送所有用户，0时则不采用',
	system_topic mediumtext not null comment '通知标题',
	system_content mediumtext not null comment '通知内容',
	send_time int not null comment '发送时间',
	expire_time int default 0 not null comment '过期时间',
	send_type int(6) default 0 not null comment '0.默认为系统通知 ',
	extra varchar(1024) default ' ' not null comment '附件内容 例如：奖励',
	status tinyint(1) default 0 not null comment '0 未读 1 已读  默认未读',
	create_at int default 0 not null comment '创建时间',
	android_task_id varchar(256) default '' not null comment '友盟任务id[android端]',
	ios_task_id varchar(256) default '' not null comment '友盟任务id[ios端]',
	send_platform tinyint(1) default 0 not null comment '0 所有 1 android 2 ios',
	send_status tinyint(1) default 0 not null comment '0 已发送 1 未发送 2 已撤回 3 已删除',
	jump_type tinyint(2) default 0 not null comment '0 无需跳转  1 app内跳转主题详情 2 app内跳转商品详情 3 app内跳转发售日历 4 h5',
	jump_param varchar(512) default '' not null comment '跳转参数/h5地址',
	has_timed tinyint(1) default 0 not null comment '0 未设置定时消息 1 设置为定时消息'
)
comment '系统消息';

create index receive_id
	on system_message (receive_id);

create index send_type
	on system_message (send_type);

create index status
	on system_message (status);

create table system_role
(
	role_id int auto_increment comment '角色id'
		primary key,
	role_name varchar(128) default '' not null comment '角色名称',
	status tinyint(1) default 0 not null comment '0正常 1禁用',
	role_key varchar(128) default '' not null comment '角色标示',
	role_sort int default 0 not null comment '权限排序',
	create_by int default 0 not null comment '创建者id',
	update_by int default 0 not null comment '更新者id',
	remark varchar(255) default '' not null comment '备注',
	created_at timestamp null,
	updated_at timestamp null
)
comment '管理后台角色配置';

create table system_role_menu
(
	role_id int not null comment '角色id',
	menu_id int not null comment '菜单id',
	role_name varchar(128) default '' not null comment '角色名称',
	create_at timestamp null,
	update_at timestamp null,
	primary key (role_id, menu_id)
)
comment '角色可查看的菜单配置表';

create table system_user
(
	user_id int auto_increment comment '管理员id'
		primary key,
	nick_name varchar(128) default '' not null comment '昵称/姓名',
	phone varchar(11) default '' not null comment '手机号',
	role_id int default 0 not null comment '角色id',
	salt varchar(255) default '' not null comment '盐',
	avatar varchar(255) default '' not null comment '头像',
	sex varchar(255) default '' not null comment '性别',
	email varchar(128) default '' not null comment '邮箱',
	dept_id int default 0 not null comment '部门id 预留',
	username varchar(64) not null comment '账号',
	password varchar(128) not null comment '密码',
	create_by int default 0 not null comment '创建者id',
	update_by int default 0 not null comment '更新者id',
	remark varchar(255) default '' not null comment '备注',
	status tinyint(1) default 1 not null comment '1 正常 -1 封禁',
	create_at timestamp null,
	update_at timestamp null,
	account_type tinyint(1) default 0 not null comment '0 域账号 1 自定义账号'
)
comment '管理员';

create table user
(
	id bigint auto_increment comment '主键id'
		primary key,
	nick_name varchar(45) default '' not null comment '昵称',
	mobile_num varchar(60) default '' not null comment '手机号码',
	password varchar(128) not null comment '用户密码',
	user_id varchar(60) not null comment '用户id',
	avatar varchar(300) default '' not null comment '头像',
	status tinyint(1) default 1 null comment '1 正常 -1 封禁',
	has_real_auth tinyint(1) default 0 null comment '是否已实名认证 0 未实名认证 1 已实名认证',
	last_login_time int null comment '最后登录时间',
	signature varchar(200) default '' not null comment '签名',
	device_type tinyint null comment '当前设备登录类型 0 android 1 iOS 2 小程序 3 web',
	channel_id varchar(255) default '' not null comment '渠道id',
	background_img varchar(255) default '' not null comment '背景图',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	user_type tinyint default 0 not null comment '用户类型 0 手机号 1 微信 2 QQ 3 微博',
	reg_ip varchar(30) default ' ' null comment '注册ip',
	device_token varchar(100) default '' not null comment '设备token',
	account_type tinyint default 0 not null comment '账号类型 0 普通用户 1 官方账号 2 发行商',
	user_hash varchar(512) default '' not null comment '用户对应的区块链hash',
	cancel_status tinyint default 0 not null comment '账号注销状态 0 未注销 1 注销中 2 已注销',
	cancel_tm int default 0 not null comment '注销时间',
	user_secret varchar(512) default '' not null comment '用户用于请求区块链密钥',
	reg_device_type tinyint null comment '注册时设备来源 0 android 1 iOS 2 小程序 3 web',
	invite_code varchar(60) default '' not null comment '邀请码',
	constraint mobile_num
		unique (mobile_num),
	constraint user_id
		unique (user_id)
)
comment '用户表';

create index account_type
	on user (account_type);

create index reg_device_type
	on user (reg_device_type);

create index user_hash
	on user (user_hash);

create table user_activity_record
(
	id bigint auto_increment comment '主键id'
		primary key,
	user_id varchar(60) not null comment '用户id',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	activity_type int default 0 not null comment '用户活跃类型',
	client_ip varchar(60) default '' not null comment '用户ip',
	uri varchar(512) default '' not null comment '接口路由',
	date_info varchar(50) default '' not null comment '日期'
)
comment '用户活跃记录表';

create index date_info
	on user_activity_record (date_info);

create index user_id
	on user_activity_record (user_id);

create table user_balance
(
	id bigint auto_increment comment '主键'
		primary key,
	user_id varchar(60) not null comment '用户id',
	balance bigint default 0 not null comment '余额',
	total bigint default 0 not null comment '总收益',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	constraint user_id
		unique (user_id)
)
comment '用户余额表';

create index balance
	on user_balance (balance);

create table user_bind_wallet
(
	id bigint auto_increment comment '主键id'
		primary key,
	user_id varchar(60) default '' not null comment '用户id',
	biz_user_no varchar(60) default '' not null comment '传给三方的用户id',
	order_id varchar(50) default '' not null comment '订单id',
	order_no varchar(50) default '' not null comment '传给三方的用户id',
	status tinyint default 0 not null comment '状态 0 开通中 1 已开通 2 禁用',
	sort tinyint default 0 not null comment '排序',
	wallet_id int(10) not null comment '钱包id 对应wallet_detail表id',
	master_account varchar(128) default '' not null comment '用户云账户id',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	identifier varchar(255) null comment '钱包标识'
)
comment '用户绑定的钱包';

create index master_account
	on user_bind_wallet (master_account);

create index user_id
	on user_bind_wallet (user_id);

create table user_invite_record
(
	id int auto_increment comment '自增主键'
		primary key,
	inviter_id varchar(60) default '' not null comment '邀请人id',
	invitee_id varchar(60) default '' not null comment '被邀请人id',
	invite_code varchar(60) default '' not null comment '邀请码',
	date_info varchar(60) default '' not null comment '日期',
	status tinyint(1) default 1 not null comment '状态（0. 无效 1. 正常）',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	invite_type tinyint(2) default 0 not null comment '0 用户拉新  1 代理拉新',
	constraint invitee_id
		unique (invitee_id)
)
comment '用户邀请记录表';

create index inviter_id
	on user_invite_record (inviter_id);

create table user_real_auth
(
	id bigint auto_increment comment '主键id'
		primary key,
	real_name varchar(60) not null comment '用户真实姓名',
	user_id varchar(60) not null comment '用户id',
	id_card varchar(60) not null comment '身份证号',
	province varchar(60) default '' not null comment '省份',
	city varchar(60) default '' not null comment '城市',
	district varchar(60) default '' not null comment '县',
	area varchar(128) default '' not null comment '完整地址',
	sex varchar(10) default '' not null comment '性别',
	birthday varchar(128) default '' not null comment '出生日期',
	status tinyint(1) default 0 not null comment '0 有效 1 作废',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	constraint user_id
		unique (user_id)
)
comment '用户实名认证表';

create table wallet_detail
(
	id int(10) auto_increment comment '主键id'
		primary key,
	title varchar(255) default '' not null comment '名称',
	icon varchar(255) default '' not null comment 'icon',
	background varchar(255) default '' not null comment '背景',
	status tinyint default 0 not null comment '状态 0 可用，1禁用',
	sort tinyint default 0 not null comment '排序',
	`desc` varchar(255) default '' not null comment '描述',
	rate int(8) default 0 not null comment '费率',
	mid varchar(255) default '' not null comment '商户id',
	app_key varchar(255) null,
	app_secret varchar(255) null,
	public_key text null,
	private_key text null,
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '更新时间',
	identifier varchar(255) null comment '钱包标识'
);

create table winning_result
(
	id int auto_increment comment '自增主键'
		primary key,
	prize_id int default 0 not null comment '奖品配置id',
	prize_img varchar(512) default '' not null comment '奖品图',
	user_id varchar(60) default '' not null comment '用户id',
	prize_name varchar(128) default '' not null comment '奖品名称',
	prize_type tinyint(2) default 0 not null comment '奖品类型 0 藏品 1 转赠券 2 实物类',
	relate_id varchar(60) default '0' not null comment '关联藏品/转赠券id',
	entity_id int default 0 not null comment '关联藏品铸造表id/转赠券实体id',
	status tinyint(1) default 0 not null comment '状态（0. 待兑奖 1. 已兑奖）',
	is_delete tinyint(1) default 0 not null comment '是否已经删除 0 未删除 1 已删除',
	extra mediumtext null comment '拓展字段 可记录相关信息',
	create_at int default 0 not null comment '创建时间',
	update_at int default 0 not null comment '修改时间',
	has_win tinyint(1) default 0 not null comment '是否中奖 0 未中奖 1 中奖',
	prize_level int(10) default 0 not null comment '奖品等级 0 表示未中奖',
	lottery_type tinyint(1) default 0 not null comment '所属类型 0 抽奖 1 抽签'
)
comment '中奖结果表';

create index status
	on winning_result (status);

create index user_id
	on winning_result (user_id);

