alter table nft_orders add is_bulk_purchase tinyint(2) not null default 0 comment '是否批量购买 0否 1是';


alter table nft_order_product add consignment_sale_id bigint(20) not null default 0 comment '寄售id';


alter table nft_order_product add sale_user_id varchar(60) not null default '' comment '卖家id';


alter table nft_order_product add platform_commission int(11) not null default 0 comment '平台佣金';


alter table nft_order_product add account_type tinyint(4) not null default 0 comment '卖家账号类型 0 普通用户 1 官方账号 2 发行商';


alter table nft_coupon_batch add is_permanent_use tinyint(4) not null default 0 comment '是否可以永久使用 0 则为单次消耗 1 为永久使用';


alter table nft_coupon add is_permanent_use tinyint(4) not null default 0 comment '是否可以永久使用 0 则为单次消耗 1 为永久使用';

ALTER TABLE `nft_order_product` DROP INDEX `order_id`, ADD INDEX `order_id` (`order_id`) USING BTREE;

ALTER TABLE nft_order_product add divide_detail VARCHAR(2048) not null default '' comment '分账明细';
ALTER TABLE nft_order_product add divide_status tinyint(2) not null default '0' comment '分账状态 0未开始分账 1结算成功 2发起分账 3分账处理中  4分账成功';
ALTER TABLE nft_order_product add divide_order_id varchar(50) not null default '' comment '分账订单号';

