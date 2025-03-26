create table displace_activity
(
    id int auto_increment comment '主键id'
        primary key,
    title varchar(256) default '' not null comment '标题',
    introduction varchar(512) default '' not null comment '介绍',
    cover varchar(256) default '' not null comment '封面图',
    quota int default 0 not null comment '活动配额',
    begin_tm int default 0 not null comment '开始时间',
    end_tm int default 0 not null comment '结束时间',
    status tinyint(2) default 0 not null comment '状态 0 关闭 1 开启',
    create_at int default 0 null comment '创建时间',
    update_at int default 0 null comment '更新时间'
) comment '置换活动表';

create index status
    on displace_activity (status);


create table displace_conditions
(
    id int auto_increment comment '主键id'
        primary key,
    activity_id int not null comment '关联置换活动表id',
    item_id varchar(128) default '' not null comment '置换所需的藏品id',
    count int not null comment '置换所需的藏品数量',
    status tinyint(2) default 0 not null comment '状态 0 正常 1 废弃',
    create_at int default 0 null comment '创建时间',
    update_at int default 0 null comment '更新时间'
) comment '置换活动条件表'

create index activity_id
    on displace_conditions (activity_id);


create table displace_result_config
(
    id int auto_increment comment '自增主键'
        primary key,
    activity_id int not null comment '关联活动id',
    result_img varchar(512) default '' not null comment '置换结果图',
    result_type tinyint(2) default 0 not null comment '结果类型  0 置换成功',
    relate_id varchar(60) default '0' not null comment '关联藏品id/抽奖券id/抽签券id',
    relate_type tinyint(2) default 0 not null comment '关联类型 0 藏品 1 抽奖券 2 抽签券',
    result_name varchar(128) default '' not null comment '名称',
    count int(10) default 0 not null comment '置换数量限制',
    available_quantity int(8) not null comment '置换可得藏品/抽奖券/抽签券数量',
    status tinyint(1) default 1 not null comment '状态 0. 无效 1. 正常',
    create_at int default 0 not null comment '创建时间',
    update_at int default 0 not null comment '修改时间',
    title varchar(128) default '' not null comment '标题'
) comment '置换结果配置信息';

create index activity_id
    on displace_result_config (activity_id);

create index status
    on displace_result_config (status);


create table displace_result_record
(
    id int auto_increment comment '自增主键'
        primary key,
    result_id int default 0 not null comment '置换结果配置id',
    result_img varchar(512) default '' not null comment '置换结果图',
    user_id varchar(60) default '' not null comment '用户id',
    result_name varchar(128) default '' not null comment '置换结果名称 例： 置换成功',
    result_type tinyint(2) default 0 not null comment '置换结果类型  0 置换成功',
    relate_id varchar(60) default '0' not null comment '关联置换的藏品itemid/抽奖券批次id/抽签券批次id',
    relate_type tinyint(2) default 0 not null comment '关联类型 0 藏品 1 抽奖券 2 抽签券',
    destruction_ids varchar(256) default '' not null comment '关联需销毁藏品的id 铸造表id（多个)',
    entity_id varchar(256) default '' not null comment '关联藏品铸造表id/抽奖券实体id/抽签券实体id',
    status tinyint(1) default 0 not null comment '状态（0. 待发放 1. 已发放）',
    is_delete tinyint(1) default 0 not null comment '是否已经删除 0 未删除 1 已删除',
    extra mediumtext null comment '拓展字段 可记录相关信息',
    create_at int default 0 not null comment '创建时间',
    update_at int default 0 not null comment '修改时间',
    has_success tinyint(1) default 0 not null comment '是否置换成功 1 默认成功',
    displace_name varchar(128) default '' not null comment '置换的藏品名称/抽奖券名称',
    available_quantity int(8) default 0 not null comment '置换可得藏品/抽奖券/抽签券数量'
) comment '置换结果记录表';

ALTER TABLE displace_result_record ADD COLUMN  available_quantity int(8) default 0 not null comment '置换可得藏品/抽奖券/抽签券数量';

create index result_id
    on displace_result_record (result_id);

create index status
    on displace_result_record (status);

create index user_id
    on displace_result_record (user_id);