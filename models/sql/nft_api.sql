# ************************************************************
# Sequel Pro SQL dump
# Version 5446
#
# https://www.sequelpro.com/
# https://github.com/sequelpro/sequelpro
#
# Host: 10.1.3.12 (MySQL 5.7.34)
# Database: nft
# Generation Time: 2022-10-10 07:27:09 +0000
# ************************************************************


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8 */;
SET NAMES utf8mb4;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;


# Dump of table app_version_control
# ------------------------------------------------------------

DROP TABLE IF EXISTS `app_version_control`;

CREATE TABLE `app_version_control` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `version_name` varchar(128) NOT NULL DEFAULT '' COMMENT '版本名称',
  `version` varchar(60) NOT NULL DEFAULT '' COMMENT '版本号',
  `version_code` int(8) NOT NULL DEFAULT '0' COMMENT '版本code',
  `size` varchar(128) NOT NULL DEFAULT '' COMMENT '包大小',
  `is_force` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 不需要强更 1 需要强更',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '1 可用 -1 不可用',
  `platform` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 android 1 ios',
  `upgrade_url` varchar(256) NOT NULL DEFAULT '' COMMENT '更新包地址',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `describe` varchar(500) NOT NULL DEFAULT '' COMMENT '版本说明',
  `byte_size` int(11) NOT NULL DEFAULT '0' COMMENT '字节大小',
  PRIMARY KEY (`id`),
  KEY `version_code` (`version_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='app版本控制';



# Dump of table apple_pay_transcation
# ------------------------------------------------------------

DROP TABLE IF EXISTS `apple_pay_transcation`;

CREATE TABLE `apple_pay_transcation` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单号',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `transaction_id` varchar(128) NOT NULL DEFAULT '' COMMENT '交易号',
  `transaction` text COMMENT '交易密文',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态 0 未处理，1已处理',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `transaction_id` (`transaction_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='苹果内购交易记录';



# Dump of table banner
# ------------------------------------------------------------

DROP TABLE IF EXISTS `banner`;

CREATE TABLE `banner` (
  `id` int(10) NOT NULL AUTO_INCREMENT COMMENT '主键',
  `title` varchar(255) NOT NULL DEFAULT '' COMMENT '标题',
  `cover` varchar(512) NOT NULL DEFAULT '' COMMENT 'banner封面',
  `explain` varchar(255) NOT NULL DEFAULT '' COMMENT '说明',
  `jump_url` varchar(512) NOT NULL DEFAULT '' COMMENT '跳转地址',
  `share_url` varchar(512) NOT NULL DEFAULT '' COMMENT '分享地址',
  `type` int(1) NOT NULL DEFAULT '1' COMMENT '1 首页banner',
  `start_time` int(11) NOT NULL DEFAULT '0' COMMENT '上架时间',
  `end_time` int(11) NOT NULL DEFAULT '0' COMMENT '下架时间',
  `sortorder` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0待上架 1上架 2 已过期',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `jump_type` tinyint(2) NOT NULL DEFAULT '0' COMMENT '0 h5  1 app内跳转主题详情 2 app内跳转商品详情',
  `video_addr` varchar(512) NOT NULL DEFAULT '' COMMENT '视频地址',
  `banner_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0图片 1视频',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='banner配置表';



# Dump of table channel_info
# ------------------------------------------------------------

DROP TABLE IF EXISTS `channel_info`;

CREATE TABLE `channel_info` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL DEFAULT '' COMMENT '渠道名称',
  `channel_id` varchar(255) NOT NULL DEFAULT '' COMMENT '渠道ID',
  `icon` varchar(255) NOT NULL DEFAULT '' COMMENT '图标',
  `status` tinyint(2) NOT NULL DEFAULT '1' COMMENT '状态 1 正常',
  `sort` int(10) NOT NULL DEFAULT '0' COMMENT '渠道排序',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channel_id` (`channel_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='渠道信息表';



# Dump of table collection_summary_record
# ------------------------------------------------------------

DROP TABLE IF EXISTS `collection_summary_record`;

CREATE TABLE `collection_summary_record` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `collection_name` varchar(255) NOT NULL DEFAULT '' COMMENT '藏品名称',
  `item_id` varchar(255) NOT NULL DEFAULT '0' COMMENT '藏品ID',
  `user_id` int(10) NOT NULL DEFAULT '0' COMMENT '用户ID',
  `mobile_num` varchar(255) NOT NULL DEFAULT '' COMMENT '手机号',
  `opertion_unique_id` varchar(255) NOT NULL DEFAULT '' COMMENT '操作ID',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态   1：成功   0：失败',
  `type` tinyint(1) NOT NULL DEFAULT '1' COMMENT '类型   1：空投',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `opertion_unique_id` (`opertion_unique_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COMMENT='藏品结果汇总表';



# Dump of table draw_lots_activity
# ------------------------------------------------------------

DROP TABLE IF EXISTS `draw_lots_activity`;

CREATE TABLE `draw_lots_activity` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '抽签活动关联的物品id[藏品等]',
  `title` varchar(512) NOT NULL DEFAULT '' COMMENT '标题',
  `introduction` varchar(512) NOT NULL DEFAULT '' COMMENT '介绍',
  `cover` varchar(512) NOT NULL DEFAULT '' COMMENT '封面图',
  `begin_tm` int(11) NOT NULL DEFAULT '0' COMMENT '抽签活动开始时间',
  `end_tm` int(11) NOT NULL DEFAULT '0' COMMENT '抽签活动结束时间',
  `exec_tm` int(11) NOT NULL DEFAULT '0' COMMENT '执行抽签任务时间',
  `publish_tm` int(11) NOT NULL DEFAULT '0' COMMENT '抽签结果公布时间',
  `activity_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '活动类型 0. 抽签提前购',
  `win_lottery_total` int(11) NOT NULL DEFAULT '0' COMMENT '中签总数',
  `entity_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '实体类型 0. 藏品',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '活动状态（0. 关闭 1. 正常 2. 完成抽签）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `item_id` (`item_id`),
  KEY `activity_type` (`activity_type`),
  KEY `status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='抽签活动表';



# Dump of table draw_result
# ------------------------------------------------------------

DROP TABLE IF EXISTS `draw_result`;

CREATE TABLE `draw_result` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `activity_id` int(11) NOT NULL DEFAULT '0' COMMENT '活动id 关联抽签活动表',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '中签用户id',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '抽签活动关联的物品id',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态（0. 有效 1. 无效）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `extra` mediumtext COMMENT '拓展字段 可记录相关信息',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `uaid` (`activity_id`,`item_id`,`user_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='抽签结果表';



# Dump of table friend_assistance_record
# ------------------------------------------------------------

DROP TABLE IF EXISTS `friend_assistance_record`;

CREATE TABLE `friend_assistance_record` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `activity_id` int(11) NOT NULL DEFAULT '0' COMMENT '活动id 关联抽签活动表',
  `assistance_id` int(11) NOT NULL DEFAULT '0' COMMENT '发起助力id 关联 发起助力记录表',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '抽签活动关联的物品id',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '发起助力的用户id',
  `assist_user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '助力的用户id',
  `begin_tm` int(11) NOT NULL DEFAULT '0' COMMENT '助力开始时间',
  `end_tm` int(11) NOT NULL DEFAULT '0' COMMENT '助力结束时间',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态（0. 有效 1. 无效）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `item_id` (`item_id`),
  KEY `status` (`status`),
  KEY `uaid` (`activity_id`,`assistance_id`,`user_id`,`assist_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='好友助力表';



# Dump of table initiate_assistance_record
# ------------------------------------------------------------

DROP TABLE IF EXISTS `initiate_assistance_record`;

CREATE TABLE `initiate_assistance_record` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `activity_id` int(11) NOT NULL DEFAULT '0' COMMENT '活动id 关联抽签活动表',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '抽签活动关联的物品id',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '发起助力的用户id',
  `assistance_num` int(8) NOT NULL DEFAULT '3' COMMENT '可助力的人数 默认3',
  `assistance_uri` varchar(512) NOT NULL DEFAULT '' COMMENT '助力页面uri',
  `begin_tm` int(11) NOT NULL DEFAULT '0' COMMENT '助力开始时间',
  `end_tm` int(11) NOT NULL DEFAULT '0' COMMENT '助力结束时间',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '助力状态（0. 关闭 1. 正常）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '修改时间',
  `detail` mediumtext COMMENT '发起助力的内容详情',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uaid` (`user_id`,`activity_id`),
  KEY `item_id` (`item_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='用户发起助力记录表';



# Dump of table nft_circulation_record
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_circulation_record`;
CREATE TABLE `nft_circulation_record` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL COMMENT '转赠/发行方用户id',
  `to_user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '被转赠方用户id',
  `status` tinyint(1) DEFAULT '0' COMMENT '0 转赠成功 1 转赠失败',
  `record_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '记录类型 0 发行 1 购买(发放) 2 系统赠送 3 空投 4 用户间转赠',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `transfer_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '流转hash',
  `casting_id` bigint NOT NULL COMMENT '对应铸造结果数据id',
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '用户购买时的订单id',
  `operator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '管理后台操作类型 0 赠送 1 空投',
  `task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '任务id （唯一）',
  PRIMARY KEY (`id`),
  KEY `order_id` (`order_id`),
  KEY `record_type` (`record_type`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='藏品发行/流转记录表';



# Dump of table nft_collection
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_collection`;

CREATE TABLE `nft_collection` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `collection_name` varchar(255) NOT NULL DEFAULT '' COMMENT '藏品名称',
  `collection_image` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品主图路径',
  `background_image` varchar(512) NOT NULL DEFAULT '' COMMENT '背景图',
  `collection_detail` text COMMENT '藏品详情',
  `status` tinyint(2) NOT NULL DEFAULT '1' COMMENT '藏品状态（0. 正常 1. 下架）',
  `is_delete` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `tag_id` int(11) NOT NULL DEFAULT '0' COMMENT '标签id',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `sortorder` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `y_min` int(8) NOT NULL DEFAULT '-180' COMMENT 'y轴旋转下限',
  `y_max` int(8) NOT NULL DEFAULT '180' COMMENT 'y轴旋转上限',
  `sale_num` int(11) NOT NULL DEFAULT '0' COMMENT '销量',
  `cur_price` int(10) NOT NULL DEFAULT '0' COMMENT '商品价格（分）',
  `market_price` int(10) NOT NULL DEFAULT '0' COMMENT '划线价格（分）',
  `is_recommend` tinyint(1) NOT NULL DEFAULT '0' COMMENT '推荐（0：不推荐；1：推荐）',
  `has_cast` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已铸造 0 未铸造 1 铸造中 2 app已完成 3 已取消铸造 4 区块链已完成',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '藏品id',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '置顶（0：不置顶；1：置顶；）',
  `after_service` varchar(1000) DEFAULT '' COMMENT '售后服务',
  `sale_time` int(11) NOT NULL DEFAULT '0' COMMENT '发售时间',
  `creator_id` int(11) NOT NULL DEFAULT '0' COMMENT '创作者id',
  `creator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '创作者类型 0 平台 1 普通用户',
  `series_id` int(11) NOT NULL DEFAULT '0' COMMENT '藏品系列id',
  `display3d` varchar(512) NOT NULL DEFAULT '' COMMENT '3D展示链接',
  `collection_sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '修改时间',
  `media_url` varchar(512) NOT NULL DEFAULT '' COMMENT '3d模型/图片/视频/音频 地址',
  `has_entity` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否有实物定制 1 有 0 没有',
  `media_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 3d 1 图片 2 视频 3 音频',
  `iap_product_id` varchar(256) NOT NULL DEFAULT '' COMMENT '对应苹果的商品id',
  `params3d` varchar(1000) NOT NULL DEFAULT '' COMMENT '3D模型参数',
  `buy_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 需要预约购买 1 无需预约',
  `introduction` varchar(512) NOT NULL DEFAULT '' COMMENT '介绍',
  `dynamic_img` varchar(512) NOT NULL DEFAULT '' COMMENT '动态图片',
  `selling_point` varchar(60) NOT NULL DEFAULT '' COMMENT '卖点',
  `begin_appointment_tm` int(11) NOT NULL DEFAULT '0' COMMENT '开始预约时间',
  `end_appointment_tm` int(11) NOT NULL DEFAULT '0' COMMENT '结束预约时间',
  `is_special` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否开启特殊售卖    0：关闭 ',
  `display_status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄',
  `advance_purchase_tm` int(11) NOT NULL DEFAULT '0' COMMENT '可提前购买的时间戳',
  `has_activity` tinyint(2) NOT NULL DEFAULT '0' COMMENT '是否参与活动 0 未参与 1 参与',
  `activity_id` int(11) NOT NULL DEFAULT '0' COMMENT '活动id',
  PRIMARY KEY (`id`),
  UNIQUE KEY `item_id` (`item_id`),
  KEY `is_delete` (`is_delete`),
  KEY `collection_sort` (`sortorder`),
  KEY `series_id` (`series_id`),
  KEY `status` (`status`),
  KEY `idx_creator_id` (`creator_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='藏品表';



# Dump of table nft_collection_casting
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_collection_casting`;

CREATE TABLE `nft_collection_casting` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `item_id` varchar(128) NOT NULL COMMENT '藏品id',
  `item_no` varchar(256) NOT NULL COMMENT '藏品唯一编号',
  `item_hash` varchar(512) NOT NULL COMMENT '藏品铸造后对应的hash',
  `owner_id` varchar(128) NOT NULL COMMENT '藏品所有者id',
  `owner_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '所有者类型 0 普通用户 1 官方账号 2 发行商',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `receive_at` int NOT NULL DEFAULT '0' COMMENT '获取时间',
  `order_num` int NOT NULL DEFAULT '0' COMMENT '藏品序号',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态 0 未使用 1 已使用 ',
  `tx_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '流转hash',
  `task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '任务id （唯一）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `item_no` (`item_no`),
  KEY `order_num` (`order_num`),
  KEY `item_id` (`item_id`),
  KEY `owner_type` (`owner_type`),
  KEY `owner_id` (`owner_id`),
  KEY `status` (`status`),
  KEY `receive_at` (`receive_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='藏品铸造信息表';



# Dump of table nft_collection_series
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_collection_series`;

CREATE TABLE `nft_collection_series` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '藏品系列id',
  `series_name` varchar(60) NOT NULL DEFAULT '' COMMENT '藏品系列名称',
  `background_image` varchar(512) NOT NULL DEFAULT '' COMMENT '背景图',
  `series_cover` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品系列封面图',
  `series_detail` text COMMENT '藏品系列详情',
  `series_images` varchar(1000) NOT NULL DEFAULT '' COMMENT '藏品系列相册',
  `status` tinyint(2) NOT NULL DEFAULT '1' COMMENT '藏品系列状态（0. 正常 1. 隐藏）',
  `is_delete` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否已经删除',
  `introduction` varchar(500) NOT NULL DEFAULT '' COMMENT '介绍',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `sortorder` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `is_recommend` tinyint(1) NOT NULL DEFAULT '0' COMMENT '推荐（0：不推荐；1：推荐）',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '置顶（0：不置顶；1：置顶；）',
  `creator_id` int(11) NOT NULL DEFAULT '0' COMMENT '创作者id',
  `creator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '创作者类型 0 平台 1 普通用户',
  `series_sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '修改时间',
  `dynamic_img` varchar(512) NOT NULL DEFAULT '' COMMENT '动态图片',
  `display_status` tinyint(2) NOT NULL DEFAULT '0' COMMENT '后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄',
  PRIMARY KEY (`id`),
  KEY `is_delete` (`is_delete`),
  KEY `series_sort` (`sortorder`),
  KEY `status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='藏品系列表';



# Dump of table nft_collection_stock
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_collection_stock`;

CREATE TABLE `nft_collection_stock` (
  `item_id` varchar(128) NOT NULL COMMENT '藏品id',
  `stock` int(11) NOT NULL COMMENT '销售的库存数量',
  `max_buy` int(11) NOT NULL DEFAULT '1' COMMENT '限购 0 表示无限制',
  `min_buy` int(11) NOT NULL DEFAULT '1' COMMENT '起购数',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `purchased_num` int(11) NOT NULL DEFAULT '0' COMMENT '已购买数量 [冻结库存]',
  `total_stock` int(11) NOT NULL COMMENT '总库存',
  `reserve_system` int(11) NOT NULL DEFAULT '0' COMMENT '系统预留库存',
  `reserve_sh` int(11) NOT NULL DEFAULT '1' COMMENT '预留给上海博物馆 最低1份',
  `system_frozen` int(11) NOT NULL DEFAULT '0' COMMENT '系统冻结库存',
  PRIMARY KEY (`item_id`),
  KEY `purchased_num` (`purchased_num`),
  KEY `stock` (`stock`),
  KEY `system_frozen` (`system_frozen`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='藏品库存表';



# Dump of table nft_collection_tag
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_collection_tag`;

CREATE TABLE `nft_collection_tag` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tag_name` varchar(60) NOT NULL DEFAULT '' COMMENT '标签名称',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='藏品标签表';



# Dump of table nft_coupon
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_coupon`;

CREATE TABLE `nft_coupon` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '券ID',
  `batch_id` bigint(20) NOT NULL COMMENT '批次ID 关联nft_coupon主键id',
  `batch_name` varchar(50) NOT NULL DEFAULT '' COMMENT '批次名称',
  `coupon_name` varchar(64) NOT NULL COMMENT '转赠券/电子券标题',
  `coupon_code` varchar(256) NOT NULL DEFAULT '' COMMENT '券码',
  `coupon_reduction` int(11) NOT NULL DEFAULT '0' COMMENT '券减免转赠时长/金额',
  `icon` varchar(256) NOT NULL DEFAULT '' COMMENT '券icon',
  `coupon_type` tinyint(2) NOT NULL DEFAULT '0' COMMENT '0 转赠券 1 电子券',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `received_tm` int(11) NOT NULL DEFAULT '0' COMMENT '领取时间',
  `valid_start_tm` int(11) NOT NULL DEFAULT '0' COMMENT '使用开始时间 0 表示没有限制',
  `circulation_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '藏品流转记录id 关联nft_circulation_record表',
  `casting_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '铸造的藏品id',
  `valid_end_tm` int(11) NOT NULL DEFAULT '0' COMMENT '使用结束时间 0 表示没有限制',
  `used_tm` int(11) NOT NULL DEFAULT '0' COMMENT '使用时间',
  `status` int(1) NOT NULL DEFAULT '0' COMMENT '0-未使用、1-已使用、2-已过期、3-冻结 、4-已强制失效',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `is_mutex` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否互斥 0 false 可以叠加使用 1 互斥 不可叠加使用',
  PRIMARY KEY (`id`),
  KEY `coupon_type` (`coupon_type`),
  KEY `status` (`status`),
  KEY `batch_id` (`batch_id`),
  KEY `user_id` (`user_id`),
  KEY `casting_id` (`casting_id`),
  KEY `circulation_id` (`circulation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='转赠券/电子券表';



# Dump of table nft_coupon_batch
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_coupon_batch`;

CREATE TABLE `nft_coupon_batch` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '批次ID',
  `batch_name` varchar(50) NOT NULL DEFAULT '' COMMENT '批次名称',
  `coupon_name` varchar(64) NOT NULL COMMENT '转赠券/电子券标题',
  `icon` varchar(256) NOT NULL DEFAULT '' COMMENT '图片',
  `coupon_type` tinyint(2) NOT NULL DEFAULT '0' COMMENT '0 转赠券 1 电子券',
  `coupon_reduction` int(11) NOT NULL DEFAULT '0' COMMENT '券减免转赠时长/金额',
  `quota` int(10) NOT NULL DEFAULT '0' COMMENT '配额：发券数量',
  `take_count` int(10) NOT NULL DEFAULT '0' COMMENT '已领取的券数量',
  `used_count` int(10) NOT NULL DEFAULT '0' COMMENT '已使用的券数量',
  `start_time` int(11) NOT NULL DEFAULT '0' COMMENT '发放开始时间',
  `end_time` int(11) NOT NULL DEFAULT '0' COMMENT '发放结束时间 0表示没有限制',
  `valid_type` tinyint(1) NOT NULL DEFAULT '1' COMMENT '时效:0表示没有限制 1相对时效（领取后N天有效） 2绝对时效（领取后XXX-XXX时间段有效）',
  `valid_start_tm` int(11) NOT NULL DEFAULT '0' COMMENT '使用开始时间 0 表示没有限制',
  `valid_end_tm` int(11) NOT NULL DEFAULT '0' COMMENT '使用结束时间 0 表示没有限制',
  `valid_duration` int(11) NOT NULL DEFAULT '0' COMMENT '自领取之日起有效时长 0 表示没有限制',
  `status` int(1) NOT NULL DEFAULT '1' COMMENT '0 生成中 1 生效 2强制失效（之前已领取的自动作废）',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `is_mutex` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否互斥 0 false 可以叠加使用 1 互斥 不可叠加使用',
  PRIMARY KEY (`id`),
  KEY `coupon_type` (`coupon_type`),
  KEY `status` (`status`),
  KEY `take_count` (`take_count`),
  KEY `used_count` (`used_count`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='转赠券/电子券批次模版表';



# Dump of table nft_creator
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_creator`;

CREATE TABLE `nft_creator` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT '创作者id',
  `creator_name` varchar(60) NOT NULL DEFAULT '' COMMENT '创作者名称',
  `creator_avatar` varchar(512) NOT NULL DEFAULT '' COMMENT '创作者头像',
  `creator_cover` varchar(512) NOT NULL DEFAULT '' COMMENT '创作者封面图',
  `creator_detail` text COMMENT '创作者详情',
  `creator_images` varchar(1000) NOT NULL DEFAULT '' COMMENT '创作者相册',
  `status` tinyint(2) NOT NULL DEFAULT '1' COMMENT '藏品状态（0. 正常 1. 隐藏）',
  `is_delete` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否已经删除',
  `introduction` varchar(500) NOT NULL DEFAULT '' COMMENT '介绍',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `sortorder` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `is_recommend` tinyint(1) NOT NULL DEFAULT '0' COMMENT '推荐（0：不推荐；1：推荐）',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '置顶（0：不置顶；1：置顶；）',
  `creator_sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '修改时间',
  `hash_addr` varchar(255) NOT NULL DEFAULT '' COMMENT '区块链hash地址',
  PRIMARY KEY (`id`),
  KEY `is_delete` (`is_delete`),
  KEY `creator_sort` (`sortorder`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='藏品创作者';



# Dump of table nft_order_product
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_order_product`;

CREATE TABLE `nft_order_product` (
  `id` bigint(11) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `collection_name` varchar(255) NOT NULL DEFAULT '' COMMENT '藏品名称',
  `collection_image` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品主图路径',
  `background_image` varchar(512) NOT NULL DEFAULT '' COMMENT '背景图',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `collection_detail` text COMMENT '藏品详情',
  `status` tinyint(2) NOT NULL DEFAULT '0' COMMENT '状态（0. 正常 1 无效）',
  `is_delete` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `tag_name` varchar(60) NOT NULL DEFAULT '' COMMENT '标签名称',
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单编号',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `y_min` int(8) NOT NULL DEFAULT '0' COMMENT 'y轴旋转下限',
  `y_max` int(8) NOT NULL DEFAULT '0' COMMENT 'y轴旋转上限',
  `cur_price` int(10) NOT NULL DEFAULT '0' COMMENT '商品价格（分）',
  `market_price` int(10) NOT NULL DEFAULT '0' COMMENT '划线价格（分）',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '藏品id',
  `after_service` varchar(1000) DEFAULT '' COMMENT '售后服务',
  `sale_time` int(11) NOT NULL DEFAULT '0' COMMENT '发售时间',
  `creator_id` int(11) NOT NULL DEFAULT '0' COMMENT '创作者id',
  `creator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '创作者类型 0 平台 1 普通用户',
  `display3d` varchar(512) NOT NULL DEFAULT '' COMMENT '3D展示链接',
  `collection_sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `collection_create_at` int(11) NOT NULL DEFAULT '0' COMMENT '藏品创建时间',
  `creator_name` varchar(60) NOT NULL DEFAULT '' COMMENT '创作者名称',
  `creator_avatar` varchar(512) NOT NULL DEFAULT '' COMMENT '创作者头像',
  `series_name` varchar(60) NOT NULL DEFAULT '' COMMENT '藏品系列名称',
  `item_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品对应的区块链hash',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `media_url` varchar(512) NOT NULL DEFAULT '' COMMENT '3d模型/图片/视频/音频 地址',
  `transfer_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品交易hash',
  `order_num` int(11) NOT NULL DEFAULT '0' COMMENT '藏品序号',
  `stock` int(11) NOT NULL COMMENT '销售总量',
  `item_no` varchar(256) NOT NULL DEFAULT '' COMMENT '藏品唯一编码',
  `casting_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '对应铸造结果数据id',
  `media_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 3d 1 图片 2 视频 3 音频',
  `iap_product_id` varchar(256) NOT NULL DEFAULT '' COMMENT '苹果商品id',
  `mobile` varchar(60) NOT NULL DEFAULT '' COMMENT '下单手机号',
  `client_ip` varchar(60) NOT NULL DEFAULT '' COMMENT '下单ip',
  `gift_duration_limit` int(11) NOT NULL DEFAULT '0' COMMENT '赠送时长限制',
  PRIMARY KEY (`id`),
  UNIQUE KEY `order_id` (`order_id`),
  KEY `is_delete` (`is_delete`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='用户订单藏品表';



# Dump of table nft_orders
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_orders`;

CREATE TABLE `nft_orders` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单编号',
  `extra` text COMMENT '记录订单相关扩展数据',
  `order_type_name` varchar(50) NOT NULL DEFAULT '' COMMENT '订单类型名称',
  `transaction` varchar(100) NOT NULL DEFAULT '' COMMENT '第三方订单号',
  `pay_status` tinyint(2) NOT NULL DEFAULT '0' COMMENT '支付状态 0 待付款 1 已超时/已取消 2 已付款 3 苹果已上传票据 待校验    4：已退款',
  `pay_channel_id` int(10) NOT NULL DEFAULT '0' COMMENT '关联支付渠道id 1 支付宝 2 微信  3 苹果支付',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '买家uid',
  `product_amount` int(10) NOT NULL DEFAULT '0' COMMENT '商品总金额 (分) ',
  `order_amount` int(10) NOT NULL DEFAULT '0' COMMENT '订单合计金额 (分)',
  `discount_amount` int(10) NOT NULL DEFAULT '0' COMMENT '订单优惠金额 (分)',
  `pay_amount` int(10) NOT NULL DEFAULT '0' COMMENT '应付金额',
  `pay_time` int(11) NOT NULL DEFAULT '0' COMMENT '订单支付时间',
  `finish_time` int(11) NOT NULL DEFAULT '0' COMMENT '订单完成时间',
  `close_time` int(11) NOT NULL DEFAULT '0' COMMENT '订单关闭时间',
  `is_delete` int(11) NOT NULL DEFAULT '0' COMMENT '是否删除 0 未删 1 已删',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `channel_id` int(10) NOT NULL DEFAULT '0' COMMENT '购买渠道，1001 android ; 1002 ios 1003 小程序 1004 h5',
  `count` int(10) NOT NULL COMMENT '购买数量',
  PRIMARY KEY (`id`),
  UNIQUE KEY `order_id` (`order_id`),
  KEY `pay_status_index` (`pay_status`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='订单表';



# Dump of table nft_payment_channel
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_payment_channel`;

CREATE TABLE `nft_payment_channel` (
  `id` int(10) NOT NULL AUTO_INCREMENT,
  `title` varchar(255) DEFAULT NULL COMMENT '名称',
  `icon` varchar(255) DEFAULT NULL COMMENT 'icon',
  `background` varchar(255) DEFAULT NULL,
  `status` tinyint(4) DEFAULT NULL COMMENT '状态 0 可用，1禁用',
  `sort` tinyint(4) DEFAULT NULL COMMENT '排序',
  `desc` varchar(255) DEFAULT NULL,
  `rate` int(255) DEFAULT NULL,
  `app_id` varchar(255) DEFAULT NULL,
  `app_key` varchar(255) DEFAULT NULL,
  `app_secret` varchar(255) DEFAULT NULL,
  `public_key` text,
  `private_key` text,
  `create_at` int(11) DEFAULT NULL,
  `update_at` int(11) DEFAULT NULL,
  `identifier` varchar(255) DEFAULT NULL COMMENT '支付渠道标识',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;



# Dump of table nft_user_appointment_record
# ------------------------------------------------------------

DROP TABLE IF EXISTS `nft_user_appointment_record`;

CREATE TABLE `nft_user_appointment_record` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `item_id` varchar(60) NOT NULL COMMENT '藏品id',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `platform` tinyint(1) NOT NULL DEFAULT '0' COMMENT '1->H5 2->ANDROID 3->IOS',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `item_id` (`item_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户预约藏品记录';



# Dump of table system_log
# ------------------------------------------------------------

DROP TABLE IF EXISTS `system_log`;

CREATE TABLE `system_log` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `sys_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '系统账号ID',
  `sys_user` varchar(255) DEFAULT '' COMMENT '用户昵称',
  `sys_role` varchar(255) DEFAULT '' COMMENT '用户角色',
  `source` tinyint(1) NOT NULL DEFAULT '1' COMMENT '来源   1:空投    2.再次空投',
  `log_type` varchar(200) DEFAULT '' COMMENT '记录类型     1：添加   2：修改   3：删除',
  `log_cont` mediumtext COMMENT '操作内容',
  `log_text` mediumtext COMMENT '备注',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `opertion_unique_id` varchar(255) NOT NULL COMMENT '操作ID',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统记录';



# Dump of table system_menu
# ------------------------------------------------------------

DROP TABLE IF EXISTS `system_menu`;

CREATE TABLE `system_menu` (
  `menu_id` int(11) NOT NULL AUTO_INCREMENT COMMENT '菜单id',
  `menu_name` varchar(128) NOT NULL DEFAULT '' COMMENT '菜单名称 例如 Role',
  `title` varchar(128) NOT NULL DEFAULT '' COMMENT '抬头 例 角色管理',
  `icon` varchar(128) NOT NULL DEFAULT '' COMMENT '图标',
  `path` varchar(128) NOT NULL COMMENT '访问路径',
  `action` varchar(16) NOT NULL DEFAULT '' COMMENT '请求方式: POST/GET/DELETE等',
  `parent_id` int(11) NOT NULL DEFAULT '0' COMMENT '父级id',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序权重',
  `create_by` int(11) NOT NULL DEFAULT '0' COMMENT '创建者id',
  `update_by` int(11) NOT NULL DEFAULT '0' COMMENT '更新者id',
  `create_at` timestamp NULL DEFAULT NULL,
  `update_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`menu_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜单配置表';



# Dump of table system_message
# ------------------------------------------------------------

DROP TABLE IF EXISTS `system_message`;

CREATE TABLE `system_message` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '系统通知ID',
  `send_id` varchar(60) NOT NULL DEFAULT '' COMMENT '发送者ID（后台用户）',
  `receive_id` varchar(60) NOT NULL DEFAULT '' COMMENT '接收者id',
  `cover` varchar(256) NOT NULL DEFAULT '' COMMENT '消息封面',
  `send_default` tinyint(2) NOT NULL DEFAULT '0' COMMENT '1时发送所有用户，0时则不采用',
  `system_topic` mediumtext NOT NULL COMMENT '通知标题',
  `system_content` mediumtext NOT NULL COMMENT '通知内容',
  `send_time` int(11) NOT NULL COMMENT '发送时间',
  `expire_time` int(11) NOT NULL DEFAULT '0' COMMENT '过期时间',
  `send_type` int(6) NOT NULL DEFAULT '0' COMMENT '0.默认为系统通知 ',
  `extra` varchar(1024) NOT NULL DEFAULT ' ' COMMENT '附件内容 例如：奖励',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 未读 1 已读  默认未读',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `android_task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '友盟任务id[android端]',
  `ios_task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '友盟任务id[ios端]',
  `send_platform` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 所有 1 android 2 ios',
  `send_status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 已发送 1 未发送 2 已撤回 3 已删除',
  `jump_type` tinyint(2) NOT NULL DEFAULT '0' COMMENT '0 无需跳转  1 app内跳转主题详情 2 app内跳转商品详情 3 app内跳转发售日历 4 h5',
  `jump_param` varchar(512) NOT NULL DEFAULT '' COMMENT '跳转参数/h5地址',
  `has_timed` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 未设置定时消息 1 设置为定时消息',
  PRIMARY KEY (`id`),
  KEY `receive_id` (`receive_id`),
  KEY `send_type` (`send_type`),
  KEY `status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统消息';



# Dump of table system_role
# ------------------------------------------------------------

DROP TABLE IF EXISTS `system_role`;

CREATE TABLE `system_role` (
  `role_id` int(11) NOT NULL AUTO_INCREMENT COMMENT '角色id',
  `role_name` varchar(128) NOT NULL DEFAULT '' COMMENT '角色名称',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0正常 1禁用',
  `role_key` varchar(128) NOT NULL DEFAULT '' COMMENT '角色标示',
  `role_sort` int(11) NOT NULL DEFAULT '0' COMMENT '权限排序',
  `create_by` int(11) NOT NULL DEFAULT '0' COMMENT '创建者id',
  `update_by` int(11) NOT NULL DEFAULT '0' COMMENT '更新者id',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`role_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理后台角色配置';



# Dump of table system_role_menu
# ------------------------------------------------------------

DROP TABLE IF EXISTS `system_role_menu`;

CREATE TABLE `system_role_menu` (
  `role_id` int(11) NOT NULL COMMENT '角色id',
  `menu_id` int(11) NOT NULL COMMENT '菜单id',
  `role_name` varchar(128) NOT NULL DEFAULT '' COMMENT '角色名称',
  `create_at` timestamp NULL DEFAULT NULL,
  `update_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`role_id`,`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色可查看的菜单配置表';



# Dump of table system_user
# ------------------------------------------------------------

DROP TABLE IF EXISTS `system_user`;

CREATE TABLE `system_user` (
  `user_id` int(11) NOT NULL AUTO_INCREMENT COMMENT '管理员id',
  `nick_name` varchar(128) NOT NULL DEFAULT '' COMMENT '昵称/姓名',
  `phone` varchar(11) NOT NULL DEFAULT '' COMMENT '手机号',
  `role_id` int(11) NOT NULL DEFAULT '0' COMMENT '角色id',
  `salt` varchar(255) NOT NULL DEFAULT '' COMMENT '盐',
  `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '头像',
  `sex` varchar(255) NOT NULL DEFAULT '' COMMENT '性别',
  `email` varchar(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  `dept_id` int(11) NOT NULL DEFAULT '0' COMMENT '部门id 预留',
  `username` varchar(64) NOT NULL COMMENT '账号',
  `password` varchar(128) NOT NULL COMMENT '密码',
  `create_by` int(11) NOT NULL DEFAULT '0' COMMENT '创建者id',
  `update_by` int(11) NOT NULL DEFAULT '0' COMMENT '更新者id',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '1 正常 -1 封禁',
  `create_at` timestamp NULL DEFAULT NULL,
  `update_at` timestamp NULL DEFAULT NULL,
  `account_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 域账号 1 自定义账号',
  PRIMARY KEY (`user_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理员';



# Dump of table user
# ------------------------------------------------------------

DROP TABLE IF EXISTS `user`;

CREATE TABLE `user` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `nick_name` varchar(45) NOT NULL DEFAULT '' COMMENT '昵称',
  `mobile_num` varchar(60) NOT NULL DEFAULT '' COMMENT '手机号码',
  `password` varchar(128) NOT NULL COMMENT '用户密码',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `avatar` varchar(300) NOT NULL DEFAULT '' COMMENT '头像',
  `status` tinyint(1) DEFAULT '1' COMMENT '1 正常 -1 封禁',
  `has_real_auth` tinyint(1) DEFAULT '0' COMMENT '是否已实名认证 0 未实名认证 1 已实名认证',
  `last_login_time` int(11) DEFAULT NULL COMMENT '最后登录时间',
  `signature` varchar(200) NOT NULL DEFAULT '' COMMENT '签名',
  `device_type` tinyint(2) DEFAULT NULL COMMENT '当前设备登录类型 0 android 1 iOS 2 小程序 3 web',
  `channel_id` varchar(255) NOT NULL DEFAULT '' COMMENT '渠道id',
  `background_img` varchar(255) NOT NULL DEFAULT '' COMMENT '背景图',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `user_type` tinyint(2) NOT NULL DEFAULT '0' COMMENT '用户类型 0 手机号 1 微信 2 QQ 3 微博',
  `reg_ip` varchar(30) DEFAULT ' ' COMMENT '注册ip',
  `device_token` varchar(100) NOT NULL DEFAULT '' COMMENT '设备token',
  `account_type` tinyint(2) NOT NULL DEFAULT '0' COMMENT '账号类型 0 普通用户 1 官方账号 2 发行商',
  `user_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '用户对应的区块链hash',
  `cancel_status` tinyint(2) NOT NULL DEFAULT '0' COMMENT '账号注销状态 0 未注销 1 注销中 2 已注销',
  `cancel_tm` int(11) NOT NULL DEFAULT '0' COMMENT '注销时间',
  `user_secret` varchar(512) NOT NULL DEFAULT '' COMMENT '用户用于请求区块链密钥',
  `reg_device_type` tinyint(2) DEFAULT NULL COMMENT '注册时设备来源 0 android 1 iOS 2 小程序 3 web',
  PRIMARY KEY (`id`),
  UNIQUE KEY `user_id` (`user_id`) USING BTREE,
  UNIQUE KEY `mobile_num` (`mobile_num`),
  KEY `user_hash` (`user_hash`),
  KEY `reg_device_type` (`reg_device_type`),
  KEY `account_type` (`account_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';



# Dump of table user_activity_record
# ------------------------------------------------------------

DROP TABLE IF EXISTS `user_activity_record`;

CREATE TABLE `user_activity_record` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  `activity_type` int(6) NOT NULL DEFAULT '0' COMMENT '用户活跃类型',
  `client_ip` varchar(60) NOT NULL DEFAULT '' COMMENT '用户ip',
  `uri` varchar(512) NOT NULL DEFAULT '' COMMENT '接口路由',
  `create_time_index` datetime GENERATED ALWAYS AS (cast(from_unixtime(`create_at`) as date)) VIRTUAL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `index_create_time_idx` (`create_time_index`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户活跃记录表';



# Dump of table user_real_auth
# ------------------------------------------------------------

DROP TABLE IF EXISTS `user_real_auth`;

CREATE TABLE `user_real_auth` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `real_name` varchar(60) NOT NULL COMMENT '用户真实姓名',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `id_card` varchar(60) NOT NULL COMMENT '身份证号',
  `province` varchar(60) NOT NULL DEFAULT '' COMMENT '省份',
  `city` varchar(60) NOT NULL DEFAULT '' COMMENT '城市',
  `district` varchar(60) NOT NULL DEFAULT '' COMMENT '县',
  `area` varchar(128) NOT NULL DEFAULT '' COMMENT '完整地址',
  `sex` varchar(10) NOT NULL DEFAULT '' COMMENT '性别',
  `birthday` varchar(128) NOT NULL DEFAULT '' COMMENT '出生日期',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 有效 1 作废',
  `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `user_id` (`user_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户实名认证表';


DROP TABLE IF EXISTS `bank_account`;
CREATE TABLE `bank_account` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT 'id',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `bank_type` tinyint(3) NOT NULL DEFAULT '0' COMMENT '帐号类型 1 招商银行 2 华夏银行 ...各种银行',
  `bank_name` varchar(60) NOT NULL DEFAULT '' COMMENT '银行名称',
  `bank_logo` varchar(128) NOT NULL DEFAULT '' COMMENT '银行logo',
  `abbreviation` varchar(60) NOT NULL DEFAULT '' COMMENT '银行英文简写 例：ICBC 工商银行',
  `province` varchar(60) NOT NULL DEFAULT '' COMMENT '银行卡开户省',
  `city` varchar(60) NOT NULL DEFAULT '' COMMENT '银行卡开户市',
  `card_num` varchar(45) NOT NULL COMMENT '银行卡号',
  `open` varchar(45) NOT NULL DEFAULT '' COMMENT '开户人',
  `mobile_num` varchar(60) NOT NULL DEFAULT '' COMMENT '银行预留手机号码',
  `status` tinyint(2) NOT NULL DEFAULT '0' COMMENT '状态 0 正常 1 停止',
  `details` varchar(1000) DEFAULT '' COMMENT '详细',
  `create_at` int(11) DEFAULT '0' COMMENT '创建时间',
  `update_at` int(11) DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  UNIQUE KEY `bank_card` (`bank_type`, `card_num`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商户收款账户信息';

/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;
/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
