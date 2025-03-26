-- nft.huifu_account_events definition

CREATE TABLE `huifu_account_events` (
        `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '主键',
        `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
        `event` mediumtext COMMENT '事件内容（json字符串）',
        `create_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
        `event_type` varchar(128) NOT NULL DEFAULT '' COMMENT 'EGISTER_ACCOUNT 注册开户 BIND_BANK_CARD 绑定银行卡 SET_PASSWORD 设置密码 CHANGE_PASSWORD 修改密码 SIGN_PROTOCOL 协议签约 FILE_UPLOAD 附件上传 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约 RESETING_USER_PHONE_NUMBER 重置会员手机号 QUICK_BIND_REGISTER_ACCOUNT 快捷绑卡开户 CLOSE_ACCOUNT 销户 FACE_VERIFICATION 人脸验证 WALLET_PAY_NOTIFY 支付回调',
        PRIMARY KEY (`id`),
        KEY `user_id` (`user_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=19 DEFAULT CHARSET=utf8mb4 COMMENT='汇付云账户结果异步回调';