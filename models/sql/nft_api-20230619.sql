alter table nft_circulation_record modify record_type tinyint(1) default 0 not null comment '记录类型 0 发行 1 购买(发放) 2 系统赠送 3 空投 4 用户间转赠 5 合成 6 销毁 7寄售购买';

alter table nft_orders add product_type int default 0 not null comment '商品类型 0一级市场商品类型  1二级市场寄售商品';
alter table nft_orders add consignment_sale_id bigint null comment '寄售id';
alter table nft_orders add platform_commission int default 0 not null comment '二级市场交易平台佣金';

alter table nft_orders add divide_detail varchar(2048) default '' null comment '分账明细';
alter table nft_orders add settle_time int(11) default 0 null comment '结算时间';
alter table nft_orders add platform_fee int(11) default 0 null comment '平台处理的商户手续非';
alter table nft_orders add divide_status tinyint(2) default 0 not null comment '分账状态 0未开始分账 1结算成功 2发起分账 3分账处理中  4分账成功';
alter table nft_orders add divide_order_id varchar(50) default null comment '分账订单号';
update  user set account_type =1  where mobile_num like '19999999%';

alter table nft_collection add is_limit_purchase tinyint(1) default 0 not null comment '是否限购';
alter table nft_collection add limit_purchase_num int(10) default 0 not null comment '单账号购买限制的数量';
alter table nft_collection add is_first_discount tinyint(1) default 0 not null comment '是否有优惠购 0无';
alter table nft_collection add first_discount_price int(10) default 0 not null comment '第一次优惠的价格';
alter table nft_collection add new_use_limit_purchase tinyint(1) default 0 not null comment '是否限制新人购买 0不限制';

ALTER TABLE `nft`.`user` ADD COLUMN `deal_pass` char(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NULL COMMENT '交易密码' AFTER `invite_code`


create unique index nft_orders_divide_order_id_uindex on nft_orders (divide_order_id);



create table nft_collection_consignment_sale
(
    id bigint auto_increment comment '主键id'
        primary key,
    item_id varchar(128) not null comment '藏品id',
    turn_weight int default 0 null comment '流通量调整权重(+/-)',
    is_limit_price tinyint(1) default 0 not null comment '是否限价',
    limit_price int default 0 not null comment '限制的最高价格',
    is_consignment_sale tinyint(1) default 0 not null comment '是否开启售卖',
    consignment_sale_begin bigint default 0 not null comment '售卖开始时间',
    consignment_sale_end bigint default 0 not null comment '售卖结束时间',
    create_at int default 0 not null comment '创建时间',
    update_at int default 0 not null comment '更新时间',
    constraint item_id
        unique (item_id)

) comment '藏品寄售表';



create table nft_collection_consignment_sale_product
(
	id bigint auto_increment comment '主键id'
		primary key,
	item_id varchar(128) not null comment '藏品id',
	item_no varchar(128) not null comment '藏品唯一编号',
	item_hash varchar(512) not null comment '藏品铸造后对应的hash',
	owner_id varchar(128) not null comment '藏品所有者id',
	owner_type tinyint(1) default 0 not null comment '所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户',
	sale_out tinyint(1) default 0 not null comment '是否售出 0正在售卖  1已售出',
	create_at bigint default 0 not null comment '创建时间',
	order_num int default 0 not null comment '藏品序号',
	sale_price  int default 0 not null comment '售卖价格',
	is_lock tinyint(1) default 0 not null comment '是否锁定，锁定则其他用户无法下单',
    casting_id bigint default 0 not null comment '铸造表的主键',
    sale_record_id bigint default 0 not null comment '绑定售卖记录的ID',

    constraint casting_owner_id
        unique (casting_id,owner_id)
)
comment '藏品寄售商品表';


create index item_id
    on nft_collection_consignment_sale_product (item_id);

create index owner_id
    on nft_collection_consignment_sale_product (owner_id);

alter table nft_collection_consignment_sale_product
    add sale_out_at bigint default 0 null comment '售卖时间';

alter table nft_collection_consignment_sale_product
    add wallet_ids varchar(128) not null comment '卖家选择的收款钱包id';

alter table nft_collection_casting add     sale_record_id bigint default 0 not null comment '绑定售卖记录的ID';


create table nft_announcement
(
	id bigint auto_increment comment '主键id'
		primary key,
	typ tinyint(1) default 0 not null comment '1运营 2活动 3限价 4藏品',
	item_id varchar(128) not null comment '藏品id',
	is_top tinyint(1) default 0 not null comment '是否置顶',
	is_pub tinyint(1) default 0 not null comment '是否上架',
	cover varchar(128) not null comment '封面地址',
	title varchar(128) not null comment '标题 eg：<${{title}}>寄售限价修改为 ${{limit_price}}元',
	content varchar(128) not null comment '内容 内容和title同理',
	create_at bigint default 0 not null comment '创建时间',
	update_at bigint default 0 not null comment '更新时间'
)
comment '公告表';


create table yop_account_events
(
	id bigint auto_increment comment '主键'
		primary key,
	user_id varchar(60) default '' not null comment '用户id',
	event mediumtext null comment '事件内容（json字符串）',
	create_at int default 0 not null comment '创建时间',
	event_type varchar(128) default '' not null comment 'EGISTER_ACCOUNT 注册开户 BIND_BANK_CARD 绑定银行卡 SET_PASSWORD 设置密码 CHANGE_PASSWORD 修改密码 SIGN_PROTOCOL 协议签约 FILE_UPLOAD 附件上传 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约 RESETING_USER_PHONE_NUMBER 重置会员手机号 QUICK_BIND_REGISTER_ACCOUNT 快捷绑卡开户 CLOSE_ACCOUNT 销户 FACE_VERIFICATION 人脸验证 WALLET_PAY_NOTIFY 支付回调'
)
comment '易宝云账户结果异步回调';
-- todo 原逻辑需要判断藏品是否属于售卖状态，如再售卖状态，则不能进行销毁、合成、赠送 等操作

create index user_id
    on yop_account_events (user_id);

create table nft_platform_sale_record
(
    id bigint auto_increment comment '主键id'
        primary key,
    item_id varchar(128) not null comment '藏品id',
    owner_id varchar(128) not null comment '藏品所有者id',
    mobile_num varchar(60) NOT NULL DEFAULT '' COMMENT '手机号码',
    sale_price  int default 0 not null comment '售卖价格',
    Total  int default 0 not null comment '寄售数量',
    collection_name varchar(255) NOT NULL DEFAULT '' COMMENT '藏品名称',
    is_cancel tinyint(1) default 0 not null comment '是否撤单',
    create_at bigint default 0 not null comment '创建时间',
    update_at bigint default 0 not null comment '更新时间'
)
    comment '平台用户售卖记录';

create index owner_id
    on nft_platform_sale_record (owner_id);
create index item_id
    on nft_platform_sale_record (item_id);

alter table nft_collection_casting
    add price bigint null comment '实际价格';


--  更新casting 价格
update nft_collection_casting left join nft_collection nc on nft_collection_casting.item_id = nc.item_id set nft_collection_casting.price = nc.cur_price where 1=1;

-- tofo 更新casting  ownertype  平台用户
update user left join nft_collection_casting ncc on user.user_id = ncc.owner_id set ncc.owner_type=1 where user.account_type=1;


alter table nft_orders
    add item_id varchar(128) null comment 'item_id';
alter table nft_orders
    add item_no varchar(128) null comment '藏品唯一标识';



alter table nft_announcement modify typ tinyint(1) default 0 not null comment '1运营 2活动 3限价 4藏品 5限价公告生成出的公告';

alter table nft_announcement
    add template_id bigint null comment '关联主键id，用于生成洗的公告记录的关联id';

alter table draw_lots_activity
    add limit_purchase int(8) not null default 0 comment '抽签优先购限制购买数量 0表示无限制';

alter table user
    add deal_pass char(45) default '' comment('交易密码');

alter table nft_collection_consignment_sale_product
    add cost_price bigint not null default 0 comment '成本价';