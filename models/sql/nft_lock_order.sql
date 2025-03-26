-- nft.lock_order definition

CREATE TABLE `lock_order` (
                              `id` bigint(20) NOT NULL AUTO_INCREMENT,
                              `item_id` varchar(32) NOT NULL COMMENT '藏品编号',
                              `lock_quantity` int(11) NOT NULL COMMENT '锁单数量',
                              `status` int(11) NOT NULL DEFAULT '0' COMMENT '状态(0进行中，1锁单完成，2已取消，3释放完成)',
                              `completed_quantity` int(11) NOT NULL DEFAULT '0' COMMENT '已完成数量',
                              `release_quantity` int(11) NOT NULL DEFAULT '0' COMMENT '已释放数量',
                              `create_at` bigint(20) NOT NULL COMMENT '创建时间',
                              `update_at` bigint(20) NOT NULL COMMENT '更新时间',
                              PRIMARY KEY (`id`),
                              KEY `lock_order_status_IDX` (`status`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=21 DEFAULT CHARSET=utf8mb4 COMMENT='锁单配置表';



-- nft.lock_order_detail definition

CREATE TABLE `lock_order_detail` (
                                     `id` bigint(20) NOT NULL AUTO_INCREMENT,
                                     `lock_order_id` bigint(20) NOT NULL COMMENT '锁单表id',
                                     `order_id` varchar(64) NOT NULL COMMENT '订单编号',
                                     `user_id` varchar(100) NOT NULL COMMENT '子账号id',
                                     `user_mobile` varchar(32) NOT NULL COMMENT '子账号手机号',
                                     `status` int(11) NOT NULL DEFAULT '0' COMMENT '状态(0已锁定，1已释放,2已取消)',
                                     `create_at` bigint(20) NOT NULL COMMENT '锁单时间',
                                     `update_at` bigint(20) NOT NULL COMMENT '更新时间',
                                     PRIMARY KEY (`id`),
                                     KEY `lock_order_detail_lock_order_id_IDX` (`lock_order_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=21 DEFAULT CHARSET=utf8mb4 COMMENT='锁单明细表';