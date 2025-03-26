CREATE TABLE `nft_consignment_partition` (
         `id` int(11) NOT NULL AUTO_INCREMENT,
         `partition_name` varchar(100) NOT NULL COMMENT '分区名称',
         `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
         `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态(0展示，1隐藏)',
         `create_at` int(11) NOT NULL COMMENT '创建时间',
         `update_at` int(11) NOT NULL COMMENT '更新时间',
         PRIMARY KEY (`id`),
         UNIQUE KEY `nft_consignment_partition_UN` (`partition_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寄售分区表';

CREATE TABLE `nft_consignment_sale_partition` (
      `id` int(11) NOT NULL AUTO_INCREMENT,
      `sale_id` int(11) NOT NULL COMMENT '寄售id',
      `item_id` varchar(100) NOT NULL COMMENT '藏品id',
      `partition_id` int(11) NOT NULL COMMENT '分区id',
      `create_at` int(11) NOT NULL COMMENT '创建时间',
      `update_at` int(11) NOT NULL COMMENT '更新时间',
      PRIMARY KEY (`id`),
      UNIQUE KEY `nft_consignment_sale_partition_UN` (`item_id`,`partition_id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4;


ALTER TABLE nft.banner MODIFY COLUMN `type` int(1) DEFAULT 1 NOT NULL COMMENT '1 首页banner，2藏品寄售分区banner';

ALTER TABLE nft.nft_collection_consignment_sale ADD limit_lowest_price int(11) DEFAULT 0 NULL COMMENT '限制的最低价';
ALTER TABLE nft.nft_collection_consignment_sale CHANGE limit_lowest_price limit_lowest_price int(11) DEFAULT 0 NULL COMMENT '限制的最低价' AFTER is_limit_price;
ALTER TABLE nft.banner ADD partition_id int(11) DEFAULT 0 NULL COMMENT '分区id';



