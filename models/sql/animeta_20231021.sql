-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `amount_detail`
--

DROP TABLE IF EXISTS `amount_detail`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `amount_detail` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `user_id` varchar(60) NOT NULL COMMENT '影响的用户',
  `amount` int NOT NULL DEFAULT '0' COMMENT '金额',
  `types` tinyint NOT NULL DEFAULT '0' COMMENT '0 收益 1 提现',
  `record_id` int NOT NULL DEFAULT '0' COMMENT '收益/提现 关联的数据表id',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:26
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `app_version_control`
--

DROP TABLE IF EXISTS `app_version_control`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `app_version_control` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `version_name` varchar(128) NOT NULL DEFAULT '' COMMENT '版本名称',
  `version` varchar(60) NOT NULL DEFAULT '' COMMENT '版本号',
  `version_code` int NOT NULL DEFAULT '0' COMMENT '版本code',
  `size` varchar(128) NOT NULL DEFAULT '' COMMENT '包大小',
  `is_force` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 不需要强更 1 需要强更',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '1 可用 -1 不可用',
  `platform` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 android 1 ios',
  `upgrade_url` varchar(256) NOT NULL DEFAULT '' COMMENT '更新包地址',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `describe` varchar(500) NOT NULL DEFAULT '' COMMENT '版本说明',
  `byte_size` int NOT NULL DEFAULT '0' COMMENT '字节大小',
  PRIMARY KEY (`id`),
  KEY `version_code` (`version_code`)
) ENGINE=InnoDB AUTO_INCREMENT=72 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='app版本控制';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:27
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `apple_pay_transcation`
--

DROP TABLE IF EXISTS `apple_pay_transcation`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `apple_pay_transcation` (
  `id` int NOT NULL AUTO_INCREMENT,
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单号',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `transaction_id` varchar(128) NOT NULL DEFAULT '' COMMENT '交易号',
  `transaction` text COMMENT '交易密文',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态 0 未处理，1已处理',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `transaction_id` (`transaction_id`)
) ENGINE=InnoDB AUTO_INCREMENT=3432 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='苹果内购交易记录';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:29
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `bank_account`
--

DROP TABLE IF EXISTS `bank_account`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `bank_account` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT 'id',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `bank_name` varchar(60) NOT NULL DEFAULT '' COMMENT '银行名称',
  `bank_logo` varchar(128) NOT NULL DEFAULT '' COMMENT '银行logo',
  `abbreviation` varchar(60) NOT NULL DEFAULT '' COMMENT '银行英文简写 标识 例：ICBC 工商银行',
  `province` varchar(60) NOT NULL DEFAULT '' COMMENT '银行卡开户省',
  `city` varchar(60) NOT NULL DEFAULT '' COMMENT '银行卡开户市',
  `card_num` varchar(45) NOT NULL COMMENT '银行卡号',
  `open` varchar(45) NOT NULL DEFAULT '' COMMENT '开户人',
  `mobile_num` varchar(60) NOT NULL DEFAULT '' COMMENT '银行预留手机号码',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 正常 1 停止',
  `details` varchar(1000) DEFAULT '' COMMENT '详细',
  `create_at` int DEFAULT '0' COMMENT '创建时间',
  `update_at` int DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `bank_card` (`bank_name`,`card_num`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=156 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商户收款账户信息';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:30
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `banner`
--

DROP TABLE IF EXISTS `banner`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `banner` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键',
  `title` varchar(255) NOT NULL DEFAULT '' COMMENT '标题',
  `cover` varchar(512) NOT NULL DEFAULT '' COMMENT 'banner封面',
  `explain` varchar(255) NOT NULL DEFAULT '' COMMENT '说明',
  `jump_url` varchar(512) NOT NULL DEFAULT '' COMMENT '跳转地址',
  `share_url` varchar(512) NOT NULL DEFAULT '' COMMENT '分享地址',
  `type` int NOT NULL DEFAULT '1' COMMENT '1 首页banner',
  `start_time` int NOT NULL DEFAULT '0' COMMENT '上架时间',
  `end_time` int NOT NULL DEFAULT '0' COMMENT '下架时间',
  `sortorder` int NOT NULL DEFAULT '0' COMMENT '排序权重',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0待上架 1上架 2 已过期',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `jump_type` tinyint NOT NULL DEFAULT '0' COMMENT '0 h5  1 app内跳转主题详情 2 app内跳转商品详情',
  `video_addr` varchar(512) NOT NULL DEFAULT '' COMMENT '视频地址',
  `banner_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0图片 1视频',
  `partition_id` int DEFAULT '0' COMMENT '分区id',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=23 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='banner配置表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:31
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `benefit_information`
--

DROP TABLE IF EXISTS `benefit_information`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `benefit_information` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '福利资讯id',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '关联藏品id 等',
  `cover` varchar(256) NOT NULL DEFAULT '' COMMENT '封面',
  `title` mediumtext COMMENT '标题',
  `content` mediumtext COMMENT '内容',
  `sortorder` int NOT NULL DEFAULT '0' COMMENT '排序权重',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 正常 1 下架',
  `info_type` tinyint NOT NULL DEFAULT '0' COMMENT '资讯类型 0 普通资讯 1 空投藏品资讯 2 精选图片资讯',
  `jump_type` tinyint NOT NULL DEFAULT '0' COMMENT '0 无需跳转 1 app内跳转主题详情 2 app内跳转商品详情 3 app内跳转发售日历 4 h5完整链接 5 精选详情[h5图片]',
  `jump_param` varchar(512) NOT NULL DEFAULT '' COMMENT 'app内部跳转参数/h5地址',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 不置顶 1 置顶',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `extra` varchar(1024) NOT NULL DEFAULT '' COMMENT '扩展字段 暂用于h5图片配置',
  `abstract` varchar(512) NOT NULL DEFAULT '' COMMENT '摘要',
  PRIMARY KEY (`id`),
  KEY `status` (`status`),
  KEY `sortorder` (`sortorder`),
  KEY `is_top` (`is_top`)
) ENGINE=InnoDB AUTO_INCREMENT=18 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='福利资讯';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:33
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `cash_withdrawal_record`
--

DROP TABLE IF EXISTS `cash_withdrawal_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `cash_withdrawal_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id/代理id',
  `amount` int NOT NULL COMMENT '提现金额',
  `bank_name` varchar(60) NOT NULL COMMENT '银行名称 招商银行 华夏银行 ...各种银行',
  `card_num` varchar(45) NOT NULL COMMENT '银行卡号',
  `open` varchar(45) NOT NULL DEFAULT '' COMMENT '开户人',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 已提交 1 成功 2 失败',
  `mobile_num` varchar(60) NOT NULL DEFAULT '' COMMENT '银行预留手机号码',
  `bank_account_id` int NOT NULL COMMENT '对应bank_account表id',
  `create_at` int DEFAULT '0' COMMENT '创建时间',
  `update_at` int DEFAULT '0' COMMENT '更新时间',
  `date_info` varchar(60) NOT NULL DEFAULT '' COMMENT '日期',
  `task_id` int NOT NULL COMMENT '提现id',
  `cash_type` tinyint NOT NULL DEFAULT '0' COMMENT '0 用户提现 1 代理提现',
  `cur_balance` int NOT NULL COMMENT '当前余额',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=53 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户收益提现记录';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:34
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `channel_info`
--

DROP TABLE IF EXISTS `channel_info`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `channel_info` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL DEFAULT '' COMMENT '渠道名称',
  `channel_id` varchar(128) NOT NULL DEFAULT '' COMMENT '渠道ID',
  `icon` varchar(255) NOT NULL DEFAULT '' COMMENT '图标',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态 1 正常',
  `sort` int NOT NULL DEFAULT '0' COMMENT '渠道排序',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `channel_id` (`channel_id`)
) ENGINE=InnoDB AUTO_INCREMENT=19 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='渠道信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:36
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `collection_summary_record`
--

DROP TABLE IF EXISTS `collection_summary_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `collection_summary_record` (
  `id` int NOT NULL AUTO_INCREMENT,
  `collection_name` varchar(255) NOT NULL DEFAULT '' COMMENT '藏品名称',
  `item_id` varchar(255) NOT NULL DEFAULT '0' COMMENT '藏品ID',
  `user_id` int NOT NULL DEFAULT '0' COMMENT '用户ID',
  `mobile_num` varchar(255) NOT NULL DEFAULT '' COMMENT '手机号',
  `opertion_unique_id` varchar(255) NOT NULL DEFAULT '' COMMENT '操作ID',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态   1：成功   0：失败',
  `type` tinyint(1) NOT NULL DEFAULT '1' COMMENT '类型   1：空投',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `item_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '类型（0藏品，1盲盒）',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `opertion_unique_id` (`opertion_unique_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=41614 DEFAULT CHARSET=utf8mb3 COMMENT='藏品结果汇总表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:37
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `coupon_used_record`
--

DROP TABLE IF EXISTS `coupon_used_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `coupon_used_record` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `coupon_name` varchar(64) NOT NULL COMMENT '电子券名称',
  `coupon_code` varchar(256) NOT NULL DEFAULT '' COMMENT '券码',
  `coupon_type` tinyint NOT NULL DEFAULT '1' COMMENT '1 电子券',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `casting_id` bigint NOT NULL DEFAULT '0' COMMENT '铸造的藏品id',
  `used_tm` int NOT NULL DEFAULT '0' COMMENT '使用时间',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `casting_id` (`casting_id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='电子券使用记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:39
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `displace_activity`
--

DROP TABLE IF EXISTS `displace_activity`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `displace_activity` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `title` varchar(256) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '标题',
  `introduction` varchar(512) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '介绍',
  `cover` varchar(256) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '封面图',
  `quota` int NOT NULL DEFAULT '0' COMMENT '活动配额',
  `begin_tm` int NOT NULL DEFAULT '0' COMMENT '开始时间',
  `end_tm` int NOT NULL DEFAULT '0' COMMENT '结束时间',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 关闭 1 开启',
  `create_at` int DEFAULT '0' COMMENT '创建时间',
  `update_at` int DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=76 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='置换活动表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:40
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `displace_conditions`
--

DROP TABLE IF EXISTS `displace_conditions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `displace_conditions` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `activity_id` int NOT NULL COMMENT '关联置换活动表id',
  `item_id` varchar(128) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '置换所需的藏品id',
  `count` int NOT NULL COMMENT '置换所需的藏品数量',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 正常 1 废弃',
  `create_at` int DEFAULT '0' COMMENT '创建时间',
  `update_at` int DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `activity_id` (`activity_id`)
) ENGINE=InnoDB AUTO_INCREMENT=80 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='置换活动条件表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:42
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `displace_result_config`
--

DROP TABLE IF EXISTS `displace_result_config`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `displace_result_config` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `activity_id` int NOT NULL COMMENT '关联活动id',
  `result_img` varchar(512) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '置换结果图',
  `result_type` tinyint NOT NULL DEFAULT '0' COMMENT '结果类型  0 置换成功',
  `relate_id` varchar(60) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '0' COMMENT '关联藏品id/抽奖券id/抽签券id',
  `relate_type` tinyint NOT NULL DEFAULT '0' COMMENT '关联类型 0 藏品 1 抽奖券 2 抽签券',
  `result_name` varchar(128) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '名称',
  `count` int NOT NULL DEFAULT '0' COMMENT '置换数量限制',
  `available_quantity` int NOT NULL COMMENT '置换可得藏品/抽奖券/抽签券数量',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态 0. 无效 1. 正常',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `title` varchar(128) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '标题',
  PRIMARY KEY (`id`),
  KEY `activity_id` (`activity_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=80 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='置换结果配置信息';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:43
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `displace_result_record`
--

DROP TABLE IF EXISTS `displace_result_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `displace_result_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `result_id` int NOT NULL DEFAULT '0' COMMENT '置换结果配置id',
  `result_img` varchar(512) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '置换结果图',
  `user_id` varchar(60) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '用户id',
  `result_name` varchar(128) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '置换结果名称 例： 置换成功',
  `result_type` tinyint NOT NULL DEFAULT '0' COMMENT '置换结果类型  0 置换成功',
  `relate_id` varchar(60) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '0' COMMENT '关联置换的藏品itemid/抽奖券批次id/抽签券批次id',
  `relate_type` tinyint NOT NULL DEFAULT '0' COMMENT '关联类型 0 藏品 1 抽奖券 2 抽签券',
  `destruction_ids` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '关联需销毁藏品的id 铸造表id（多个)',
  `entity_id` varchar(256) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '关联藏品铸造表id/抽奖券实体id/抽签券实体id',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态（0. 待发放 1. 已发放）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `extra` mediumtext COLLATE utf8mb4_general_ci COMMENT '拓展字段 可记录相关信息',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `has_success` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否置换成功 1 默认成功',
  `displace_name` varchar(128) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '置换的藏品名称/抽奖券名称',
  `available_quantity` int NOT NULL DEFAULT '0' COMMENT '置换可得藏品/抽奖券/抽签券数量',
  PRIMARY KEY (`id`),
  KEY `result_id` (`result_id`),
  KEY `status` (`status`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=46484 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='置换结果记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:44
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `draw_lots_activity`
--

DROP TABLE IF EXISTS `draw_lots_activity`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `draw_lots_activity` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '抽签活动关联的物品id[藏品等]',
  `title` varchar(512) NOT NULL DEFAULT '' COMMENT '标题',
  `introduction` varchar(512) NOT NULL DEFAULT '' COMMENT '介绍',
  `cover` varchar(512) NOT NULL DEFAULT '' COMMENT '封面图',
  `begin_tm` int NOT NULL DEFAULT '0' COMMENT '抽签活动开始时间',
  `end_tm` int NOT NULL DEFAULT '0' COMMENT '抽签活动结束时间',
  `exec_tm` int NOT NULL DEFAULT '0' COMMENT '执行抽签任务时间',
  `publish_tm` int NOT NULL DEFAULT '0' COMMENT '抽签结果公布时间',
  `activity_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '活动类型 0. 抽签提前购',
  `win_lottery_total` int NOT NULL DEFAULT '0' COMMENT '中签总数',
  `entity_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '实体类型 0. 藏品',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '活动状态（0. 关闭 1. 正常 2. 完成抽签）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `limit_purchase` int NOT NULL DEFAULT '0' COMMENT '抽签优先购限制购买数量 0表示无限制',
  PRIMARY KEY (`id`),
  KEY `item_id` (`item_id`),
  KEY `activity_type` (`activity_type`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='抽签活动表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:46
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `draw_result`
--

DROP TABLE IF EXISTS `draw_result`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `draw_result` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `activity_id` int NOT NULL DEFAULT '0' COMMENT '活动id 关联抽签活动表',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '中签用户id',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '抽签活动关联的物品id',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态（0. 有效 1. 无效）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `extra` mediumtext COMMENT '拓展字段 可记录相关信息',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `uaid` (`activity_id`,`item_id`,`user_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=9169 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='抽签结果表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:47
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `friend_assistance_record`
--

DROP TABLE IF EXISTS `friend_assistance_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `friend_assistance_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `activity_id` int NOT NULL DEFAULT '0' COMMENT '活动id 关联抽签活动表',
  `assistance_id` int NOT NULL DEFAULT '0' COMMENT '发起助力id 关联 发起助力记录表',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '抽签活动关联的物品id',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '发起助力的用户id',
  `assist_user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '助力的用户id',
  `begin_tm` int NOT NULL DEFAULT '0' COMMENT '助力开始时间',
  `end_tm` int NOT NULL DEFAULT '0' COMMENT '助力结束时间',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态（0. 有效 1. 无效）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `item_id` (`item_id`),
  KEY `status` (`status`),
  KEY `uaid` (`activity_id`,`assistance_id`,`user_id`,`assist_user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=6906 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='好友助力表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:48
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `huifu_account_events`
--

DROP TABLE IF EXISTS `huifu_account_events`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `huifu_account_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `event` mediumtext COMMENT '事件内容（json字符串）',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `event_type` varchar(128) NOT NULL DEFAULT '' COMMENT 'EGISTER_ACCOUNT 注册开户 BIND_BANK_CARD 绑定银行卡 SET_PASSWORD 设置密码 CHANGE_PASSWORD 修改密码 SIGN_PROTOCOL 协议签约 FILE_UPLOAD 附件上传 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约 RESETING_USER_PHONE_NUMBER 重置会员手机号 QUICK_BIND_REGISTER_ACCOUNT 快捷绑卡开户 CLOSE_ACCOUNT 销户 FACE_VERIFICATION 人脸验证 WALLET_PAY_NOTIFY 支付回调',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=417 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='汇付云账户结果异步回调';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:49
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `initiate_assistance_record`
--

DROP TABLE IF EXISTS `initiate_assistance_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `initiate_assistance_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `activity_id` int NOT NULL DEFAULT '0' COMMENT '活动id 关联抽签活动表',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '抽签活动关联的物品id',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '发起助力的用户id',
  `assistance_num` int NOT NULL DEFAULT '3' COMMENT '可助力的人数 默认3',
  `assistance_uri` varchar(512) NOT NULL DEFAULT '' COMMENT '助力页面uri',
  `begin_tm` int NOT NULL DEFAULT '0' COMMENT '助力开始时间',
  `end_tm` int NOT NULL DEFAULT '0' COMMENT '助力结束时间',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '助力状态（0. 关闭 1. 正常）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `detail` mediumtext COMMENT '发起助力的内容详情',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uaid` (`user_id`,`activity_id`),
  KEY `item_id` (`item_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=6405 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='用户发起助力记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:51
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `lock_order`
--

DROP TABLE IF EXISTS `lock_order`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `lock_order` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `item_id` varchar(32) NOT NULL COMMENT '藏品编号',
  `lock_quantity` int NOT NULL COMMENT '锁单数量',
  `status` int NOT NULL DEFAULT '0' COMMENT '状态(0进行中，1锁单完成，2已取消，3释放完成)',
  `completed_quantity` int NOT NULL DEFAULT '0' COMMENT '已完成数量',
  `release_quantity` int NOT NULL DEFAULT '0' COMMENT '已释放数量',
  `create_at` bigint NOT NULL COMMENT '创建时间',
  `update_at` bigint NOT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `lock_order_status_IDX` (`status`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=426 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='锁单配置表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:52
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `lock_order_detail`
--

DROP TABLE IF EXISTS `lock_order_detail`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `lock_order_detail` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `lock_order_id` bigint NOT NULL COMMENT '锁单表id',
  `order_id` varchar(64) NOT NULL COMMENT '订单编号',
  `user_id` varchar(100) NOT NULL COMMENT '子账号id',
  `user_mobile` varchar(32) NOT NULL COMMENT '子账号手机号',
  `status` int NOT NULL DEFAULT '0' COMMENT '状态(0已锁定，1已释放,2已取消)',
  `create_at` bigint NOT NULL COMMENT '锁单时间',
  `update_at` bigint NOT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `lock_order_detail_lock_order_id_IDX` (`lock_order_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=41381 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='锁单明细表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:54
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_announcement`
--

DROP TABLE IF EXISTS `nft_announcement`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_announcement` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `typ` tinyint(1) NOT NULL DEFAULT '0' COMMENT '1运营 2活动 3限价 4藏品 5限价公告生成出的公告',
  `item_id` varchar(128) COLLATE utf8mb4_general_ci NOT NULL COMMENT '藏品id',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否置顶',
  `is_pub` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否上架',
  `cover` varchar(128) COLLATE utf8mb4_general_ci NOT NULL COMMENT '封面地址',
  `title` varchar(128) COLLATE utf8mb4_general_ci NOT NULL COMMENT '标题 eg：<${{title}}>寄售限价修改为 ${{limit_price}}元',
  `content` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '内容 内容和title同理',
  `create_at` bigint NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` bigint NOT NULL DEFAULT '0' COMMENT '更新时间',
  `template_id` bigint DEFAULT NULL COMMENT '关联主键id，用于生成洗的公告记录的关联id',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=672 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='公告表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:55
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind`
--

DROP TABLE IF EXISTS `nft_blind`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `blind_name` varchar(255) NOT NULL DEFAULT '' COMMENT '盲盒名称',
  `blind_image` varchar(512) NOT NULL DEFAULT '' COMMENT '盲盒主图路径',
  `background_image` varchar(512) NOT NULL DEFAULT '' COMMENT '背景图',
  `blind_detail` text COMMENT '盲盒详情',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '盲盒状态（0. 正常 1. 下架）',
  `is_delete` tinyint NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `tag_id` int NOT NULL DEFAULT '0' COMMENT '标签id',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `sortorder` int NOT NULL DEFAULT '0' COMMENT '排序',
  `y_min` int NOT NULL DEFAULT '-180' COMMENT 'y轴旋转下限',
  `y_max` int NOT NULL DEFAULT '180' COMMENT 'y轴旋转上限',
  `sale_num` int NOT NULL DEFAULT '0' COMMENT '销量',
  `cur_price` int NOT NULL DEFAULT '0' COMMENT '盲盒价格（分）',
  `market_price` int NOT NULL DEFAULT '0' COMMENT '划线价格（分）',
  `is_recommend` tinyint(1) NOT NULL DEFAULT '0' COMMENT '推荐（0：不推荐；1：推荐）',
  `has_cast` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已铸造 0 未铸造 1 铸造中 2 app已完成 3 已取消铸造 4 区块链已完成',
  `blind_id` varchar(128) NOT NULL DEFAULT '' COMMENT '盲盒id',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '置顶（0：不置顶；1：置顶；）',
  `after_service` varchar(1000) DEFAULT '' COMMENT '售后服务',
  `sale_time` int NOT NULL DEFAULT '0' COMMENT '发售时间',
  `creator_id` int NOT NULL DEFAULT '0' COMMENT '创作者id',
  `creator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '创作者类型 0 平台 1 普通用户',
  `series_id` int NOT NULL DEFAULT '0' COMMENT '藏品系列id',
  `display3d` varchar(512) NOT NULL DEFAULT '' COMMENT '3D展示链接',
  `blind_sort` int NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `media_url` varchar(512) NOT NULL DEFAULT '' COMMENT '3d模型/图片/视频/音频 地址',
  `has_entity` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否有实物定制 1 有 0 没有',
  `media_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 3d 1 图片 2 视频 3 音频',
  `params3d` varchar(1000) NOT NULL DEFAULT '' COMMENT '3D模型参数',
  `buy_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 需要预约购买 1 无需预约',
  `introduction` varchar(512) NOT NULL DEFAULT '' COMMENT '介绍',
  `dynamic_img` varchar(512) NOT NULL DEFAULT '' COMMENT '动态图片',
  `selling_point` varchar(60) NOT NULL DEFAULT '' COMMENT '卖点',
  `begin_appointment_tm` int NOT NULL DEFAULT '0' COMMENT '开始预约时间',
  `end_appointment_tm` int NOT NULL DEFAULT '0' COMMENT '结束预约时间',
  `is_special` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否开启特殊售卖    0：关闭 ',
  `display_status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄',
  `advance_purchase_tm` int NOT NULL DEFAULT '0' COMMENT '可提前购买的时间戳',
  `has_activity` tinyint NOT NULL DEFAULT '0' COMMENT '是否参与活动 0 未参与 1 参与',
  `activity_id` int NOT NULL DEFAULT '0' COMMENT '活动id',
  `blind_type` tinyint NOT NULL DEFAULT '0' COMMENT '盲盒类型 0 售卖 1 空投 2 合成',
  `share_content` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品分享内容',
  `level_num` int NOT NULL DEFAULT '0' COMMENT '藏品等级',
  `is_limit_purchase` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否限购',
  `limit_purchase_num` int NOT NULL DEFAULT '0' COMMENT '单账号购买限制的数量',
  `is_first_discount` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否限制新人优惠购',
  `first_discount_price` int NOT NULL DEFAULT '0' COMMENT '第一次优惠的价格',
  `new_use_limit_purchase` tinyint(1) NOT NULL DEFAULT '0' COMMENT '限制新人购买',
  `iap_product_id` varchar(255) DEFAULT NULL COMMENT '对应苹果的商品id',
  `last_action` varchar(100) NOT NULL COMMENT '上次操作管理员名称',
  `opening_media` int DEFAULT NULL COMMENT '盲盒开启动画（对应common_media的id）',
  `open_background` int DEFAULT NULL COMMENT '开启背景图id（对应common_media的id）',
  `open_time` int NOT NULL DEFAULT '0' COMMENT '开启时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `item_id` (`blind_id`),
  KEY `is_delete` (`is_delete`),
  KEY `sort` (`sortorder`),
  KEY `series_id` (`series_id`),
  KEY `status` (`status`),
  KEY `idx_creator_id` (`creator_id`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='盲盒表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:56
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind_box_prize`
--

DROP TABLE IF EXISTS `nft_blind_box_prize`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind_box_prize` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `blind_id` varchar(32) NOT NULL COMMENT '关联盲盒id',
  `prize_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '奖品类型(0藏品，1奖券)',
  `prize_id` varchar(128) NOT NULL DEFAULT '' COMMENT '奖品id',
  `opening_img` varchar(512) NOT NULL DEFAULT '' COMMENT '开启结果图',
  `opening_title` varchar(128) NOT NULL DEFAULT '' COMMENT '开启文案',
  `count` int NOT NULL COMMENT '奖品数量',
  `rate` int NOT NULL COMMENT '中奖比例',
  `min_num` int NOT NULL COMMENT '区间最小数',
  `max_num` int NOT NULL COMMENT '区间最大数',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 正常 1 废弃',
  `extend` varchar(255) NOT NULL DEFAULT '' COMMENT '扩展字段',
  `create_at` int DEFAULT '0' COMMENT '创建时间',
  `update_at` int DEFAULT '0' COMMENT '更新时间',
  `prize_level` int NOT NULL DEFAULT '100' COMMENT '奖品等级 100表示未中奖',
  `is_protect` tinyint NOT NULL DEFAULT '0' COMMENT '保底奖品(0无，1保底奖品)',
  `prize_name` varchar(100) NOT NULL COMMENT '奖品名称',
  `prize_image` varchar(100) NOT NULL COMMENT '奖品主图',
  PRIMARY KEY (`id`),
  KEY `blind_id` (`blind_id`)
) ENGINE=InnoDB AUTO_INCREMENT=24 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='盲盒奖品表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:57
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind_box_stock`
--

DROP TABLE IF EXISTS `nft_blind_box_stock`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind_box_stock` (
  `blind_id` varchar(128) NOT NULL COMMENT '盲盒id',
  `stock` int NOT NULL COMMENT '销售的库存数量',
  `max_buy` int NOT NULL DEFAULT '1' COMMENT '限购 0 表示无限制',
  `min_buy` int NOT NULL DEFAULT '1' COMMENT '起购数',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `purchased_num` int NOT NULL DEFAULT '0' COMMENT '已购买数量 [冻结库存]',
  `total_stock` int NOT NULL COMMENT '总库存',
  `reserve_system` int NOT NULL DEFAULT '0' COMMENT '系统预留库存',
  `system_frozen` int NOT NULL DEFAULT '0' COMMENT '系统冻结库存',
  PRIMARY KEY (`blind_id`),
  KEY `purchased_num` (`purchased_num`),
  KEY `stock` (`stock`),
  KEY `system_frozen` (`system_frozen`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='盲盒库存表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:01:59
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind_casting`
--

DROP TABLE IF EXISTS `nft_blind_casting`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind_casting` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `blind_id` varchar(128) NOT NULL COMMENT '盲盒id',
  `blind_no` varchar(128) NOT NULL COMMENT '盲盒唯一编号',
  `blind_hash` varchar(512) NOT NULL COMMENT '盲盒铸造后对应的hash',
  `owner_id` varchar(128) NOT NULL COMMENT '盲盒所有者id',
  `owner_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `receive_at` int NOT NULL DEFAULT '0' COMMENT '获取时间',
  `order_num` int NOT NULL DEFAULT '0' COMMENT '盲盒序号',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态 0 未使用 1 已使用 ',
  `tx_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '流转hash',
  `task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '任务id （唯一）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '销毁状态 0 未销毁 1 待销毁 2 销毁中 3 已销毁',
  `is_open` tinyint(1) NOT NULL DEFAULT '0' COMMENT '开启状态 0 未开启 1 已开启',
  `sale_record_id` bigint DEFAULT '0' COMMENT '绑定售卖记录的ID',
  `price` bigint DEFAULT NULL COMMENT '实际价格',
  PRIMARY KEY (`id`),
  UNIQUE KEY `blind_no` (`blind_no`),
  KEY `order_num` (`order_num`),
  KEY `blind_id` (`blind_id`),
  KEY `owner_type` (`owner_type`),
  KEY `owner_id` (`owner_id`),
  KEY `status` (`status`),
  KEY `receive_at` (`receive_at`)
) ENGINE=InnoDB AUTO_INCREMENT=18471 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='盲盒铸造信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:00
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind_circulation_record`
--

DROP TABLE IF EXISTS `nft_blind_circulation_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind_circulation_record` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL COMMENT '转赠/发行方用户id',
  `to_user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '被转赠方用户id',
  `status` tinyint(1) DEFAULT '0' COMMENT '0 转赠成功 1 转赠失败',
  `record_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '记录类型 0 发行 1 购买(发放) 2 系统赠送 3 空投 4 用户间转赠 5 合成 6 销毁 7寄售售卖',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `transfer_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '流转hash',
  `casting_id` bigint NOT NULL COMMENT '对应铸造结果数据id',
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '用户购买时的订单id',
  `operator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '管理后台操作类型 0 赠送 1 空投',
  `task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '任务id （唯一）',
  `blind_id` varchar(32) NOT NULL COMMENT '盲盒id',
  PRIMARY KEY (`id`),
  KEY `order_id` (`order_id`),
  KEY `record_type` (`record_type`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=7269 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='盲盒发行/流转记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:02
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind_consignment_sale`
--

DROP TABLE IF EXISTS `nft_blind_consignment_sale`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind_consignment_sale` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `blind_id` varchar(128) NOT NULL COMMENT '盲盒id',
  `turn_weight` int DEFAULT '0' COMMENT '流通量调整权重(+/-)',
  `is_limit_price` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否限价',
  `limit_price` int NOT NULL DEFAULT '0' COMMENT '限制的最高价格',
  `is_consignment_sale` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否开启售卖',
  `consignment_sale_begin` bigint NOT NULL DEFAULT '0' COMMENT '售卖开始时间',
  `consignment_sale_end` bigint NOT NULL DEFAULT '0' COMMENT '售卖结束时间',
  `create_at` bigint NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` bigint NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `blind_id` (`blind_id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='盲盒寄售配置表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:04
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind_consignment_sale_product`
--

DROP TABLE IF EXISTS `nft_blind_consignment_sale_product`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind_consignment_sale_product` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `blind_id` varchar(128) NOT NULL COMMENT '盲盒id',
  `blind_no` varchar(128) NOT NULL COMMENT '盲盒唯一编号',
  `blind_hash` varchar(512) NOT NULL COMMENT '盲盒铸造后对应的hash',
  `owner_id` varchar(128) NOT NULL COMMENT '盲盒所有者id',
  `owner_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户',
  `sale_out` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否售出 0正在售卖  1已售出',
  `create_at` bigint NOT NULL DEFAULT '0' COMMENT '创建时间',
  `order_num` int NOT NULL DEFAULT '0' COMMENT '盲盒序号',
  `sale_price` int NOT NULL DEFAULT '0' COMMENT '售卖价格',
  `is_lock` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否锁定，锁定则其他用户无法下单',
  `casting_id` bigint NOT NULL DEFAULT '0' COMMENT '铸造表的主键',
  `sale_out_at` bigint DEFAULT '0' COMMENT '售卖时间',
  `sale_record_id` bigint DEFAULT '0' COMMENT '绑定售卖记录的ID',
  `wallet_ids` varchar(128) NOT NULL COMMENT '盲盒唯一编号',
  `cost_price` bigint NOT NULL DEFAULT '0' COMMENT '成本价',
  PRIMARY KEY (`id`),
  UNIQUE KEY `casting_owner_id` (`casting_id`,`owner_id`,`create_at`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=509 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='盲盒寄售商品表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:05
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind_open_record`
--

DROP TABLE IF EXISTS `nft_blind_open_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind_open_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `blind_id` varchar(32) NOT NULL DEFAULT '0' COMMENT '盲盒id',
  `blind_no` varchar(512) NOT NULL DEFAULT '' COMMENT '盲盒唯一编号',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '盲盒开启者用户id',
  `prize_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '奖品类型(1藏品，2奖券)',
  `prize_id` varchar(128) NOT NULL DEFAULT '' COMMENT '奖品id',
  `prize_name` varchar(128) NOT NULL DEFAULT '' COMMENT '奖品名称',
  `prize_img` varchar(256) NOT NULL DEFAULT '' COMMENT '奖品主图',
  `entity_id` int NOT NULL DEFAULT '0' COMMENT '关联奖品铸造表id（如盲盒铸造）',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态（0. 未开启 1. 已开启）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `has_success` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否开启成功 0 失败 1 成功',
  `extra` mediumtext COMMENT '拓展字段 可记录相关信息',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `blind_entity_id` int DEFAULT NULL COMMENT '关联盲盒铸造id',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `prize_type` (`prize_type`),
  KEY `blind_id` (`blind_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=3457 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='盲盒开启结果记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:06
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_blind_series`
--

DROP TABLE IF EXISTS `nft_blind_series`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_blind_series` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '盲盒系列id',
  `series_name` varchar(60) NOT NULL DEFAULT '' COMMENT '盲盒系列名称',
  `background_image` varchar(512) NOT NULL DEFAULT '' COMMENT '背景图',
  `series_cover` varchar(512) NOT NULL DEFAULT '' COMMENT '盲盒系列封面图',
  `series_detail` text COMMENT '盲盒系列详情',
  `series_images` varchar(1000) NOT NULL DEFAULT '' COMMENT '盲盒系列相册',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '盲盒系列状态（0. 正常 1. 隐藏）',
  `is_delete` tinyint NOT NULL DEFAULT '0' COMMENT '是否已经删除',
  `introduction` varchar(500) NOT NULL DEFAULT '' COMMENT '介绍',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `sortorder` int NOT NULL DEFAULT '0' COMMENT '排序',
  `is_recommend` tinyint(1) NOT NULL DEFAULT '0' COMMENT '推荐（0：不推荐；1：推荐）',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '置顶（0：不置顶；1：置顶；）',
  `creator_id` int NOT NULL DEFAULT '0' COMMENT '创作者id',
  `creator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '创作者类型 0 平台 1 普通用户',
  `series_sort` int NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `dynamic_img` varchar(512) NOT NULL DEFAULT '' COMMENT '动态图片',
  `display_status` tinyint NOT NULL DEFAULT '0' COMMENT '后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄',
  `is_review` tinyint NOT NULL DEFAULT '0' COMMENT '是否苹果审核 0 不是 1是',
  PRIMARY KEY (`id`),
  KEY `is_delete` (`is_delete`),
  KEY `series_sort` (`sortorder`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='盲盒系列表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:07
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_circulation_record`
--

DROP TABLE IF EXISTS `nft_circulation_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_circulation_record` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL COMMENT '转赠/发行方用户id',
  `to_user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '被转赠方用户id',
  `status` tinyint(1) DEFAULT '0' COMMENT '0 转赠成功 1 转赠失败',
  `record_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '记录类型 0 发行 1 购买(发放) 2 系统赠送 3 空投 4 用户间转赠 5 合成 6 销毁 7寄售购买',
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
  KEY `user_id` (`user_id`),
  KEY `index_1` (`casting_id`,`record_type`),
  KEY `index_0` (`transfer_hash`,`task_id`)
) ENGINE=InnoDB AUTO_INCREMENT=1048381 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='藏品发行/流转记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:09
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_collection`
--

DROP TABLE IF EXISTS `nft_collection`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_collection` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `collection_name` varchar(255) NOT NULL DEFAULT '' COMMENT '藏品名称',
  `collection_image` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品主图路径',
  `background_image` varchar(512) NOT NULL DEFAULT '' COMMENT '背景图',
  `collection_detail` text COMMENT '藏品详情',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '藏品状态（0. 正常 1. 下架）',
  `is_delete` tinyint NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `tag_id` int NOT NULL DEFAULT '0' COMMENT '标签id',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `sortorder` int NOT NULL DEFAULT '0' COMMENT '排序',
  `y_min` int NOT NULL DEFAULT '-180' COMMENT 'y轴旋转下限',
  `y_max` int NOT NULL DEFAULT '180' COMMENT 'y轴旋转上限',
  `sale_num` int NOT NULL DEFAULT '0' COMMENT '销量',
  `cur_price` int NOT NULL DEFAULT '0' COMMENT '商品价格（分）',
  `market_price` int NOT NULL DEFAULT '0' COMMENT '划线价格（分）',
  `is_recommend` tinyint(1) NOT NULL DEFAULT '0' COMMENT '推荐（0：不推荐；1：推荐）',
  `has_cast` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已铸造 0 未铸造 1 铸造中 2 app已完成 3 已取消铸造 4 区块链已完成',
  `item_id` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '藏品id',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '置顶（0：不置顶；1：置顶；）',
  `after_service` varchar(1000) DEFAULT '' COMMENT '售后服务',
  `sale_time` int NOT NULL DEFAULT '0' COMMENT '发售时间',
  `creator_id` int NOT NULL DEFAULT '0' COMMENT '创作者id',
  `creator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '创作者类型 0 平台 1 普通用户',
  `series_id` int NOT NULL DEFAULT '0' COMMENT '藏品系列id',
  `display3d` varchar(512) NOT NULL DEFAULT '' COMMENT '3D展示链接',
  `collection_sort` int NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `media_url` varchar(512) NOT NULL DEFAULT '' COMMENT '3d模型/图片/视频/音频 地址',
  `has_entity` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否有实物定制 1 有 0 没有',
  `media_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 3d 1 图片 2 视频 3 音频',
  `iap_product_id` varchar(256) NOT NULL DEFAULT '' COMMENT '对应苹果的商品id',
  `params3d` varchar(1000) NOT NULL DEFAULT '' COMMENT '3D模型参数',
  `buy_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 需要预约购买 1 无需预约',
  `introduction` varchar(512) NOT NULL DEFAULT '' COMMENT '介绍',
  `dynamic_img` varchar(512) NOT NULL DEFAULT '' COMMENT '动态图片',
  `selling_point` varchar(60) NOT NULL DEFAULT '' COMMENT '卖点',
  `begin_appointment_tm` int NOT NULL DEFAULT '0' COMMENT '开始预约时间',
  `end_appointment_tm` int NOT NULL DEFAULT '0' COMMENT '结束预约时间',
  `is_special` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否开启特殊售卖    0：关闭 ',
  `display_status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄',
  `advance_purchase_tm` int NOT NULL DEFAULT '0' COMMENT '可提前购买的时间戳',
  `has_activity` tinyint NOT NULL DEFAULT '0' COMMENT '是否参与活动 0 未参与 1 参与',
  `activity_id` int NOT NULL DEFAULT '0' COMMENT '活动id',
  `collection_type` tinyint NOT NULL DEFAULT '0' COMMENT '藏品类型 0 售卖藏品 1 空投藏品',
  `share_content` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品分享内容',
  `level_num` int NOT NULL DEFAULT '0' COMMENT '藏品等级',
  `is_review` tinyint NOT NULL DEFAULT '0' COMMENT '是否苹果审核 0 不是 1是',
  `is_limit_purchase` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否限购',
  `limit_purchase_num` int NOT NULL DEFAULT '0' COMMENT '单账号购买限制的数量',
  `is_first_discount` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否有优惠购 0无',
  `first_discount_price` int NOT NULL DEFAULT '0' COMMENT '第一次优惠的价格',
  `new_use_limit_purchase` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否限制新人购买 0不限制',
  PRIMARY KEY (`id`),
  UNIQUE KEY `item_id` (`item_id`),
  KEY `is_delete` (`is_delete`),
  KEY `collection_sort` (`sortorder`),
  KEY `series_id` (`series_id`),
  KEY `status` (`status`),
  KEY `idx_creator_id` (`creator_id`)
) ENGINE=InnoDB AUTO_INCREMENT=273 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='藏品表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:10
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_collection_casting`
--

DROP TABLE IF EXISTS `nft_collection_casting`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_collection_casting` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `item_id` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '藏品id',
  `item_no` varchar(128) NOT NULL COMMENT '藏品唯一编号',
  `item_hash` varchar(512) NOT NULL COMMENT '藏品铸造后对应的hash',
  `owner_id` varchar(128) NOT NULL COMMENT '藏品所有者id',
  `owner_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `receive_at` int NOT NULL DEFAULT '0' COMMENT '获取时间',
  `order_num` int NOT NULL DEFAULT '0' COMMENT '藏品序号',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态 0 未使用 1 已使用 ',
  `tx_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '流转hash',
  `task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '任务id （唯一）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '销毁状态 0 未销毁 1 待销毁 2 销毁中 3 已销毁',
  `price` bigint DEFAULT NULL COMMENT '实际价格',
  `sale_record_id` bigint NOT NULL DEFAULT '0' COMMENT '绑定售卖记录的ID',
  PRIMARY KEY (`id`),
  UNIQUE KEY `item_no` (`item_no`),
  KEY `order_num` (`order_num`),
  KEY `item_id` (`item_id`),
  KEY `owner_type` (`owner_type`),
  KEY `owner_id` (`owner_id`),
  KEY `status` (`status`),
  KEY `receive_at` (`receive_at`),
  KEY `task_id` (`task_id`),
  KEY `is_delete` (`is_delete`),
  KEY `index_0` (`item_id`,`is_delete`),
  KEY `index_1` (`item_id`,`owner_type`),
  KEY `index_2` (`is_delete`,`item_hash`)
) ENGINE=InnoDB AUTO_INCREMENT=1477336 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='藏品铸造信息表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:12
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_collection_consignment_sale`
--

DROP TABLE IF EXISTS `nft_collection_consignment_sale`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_collection_consignment_sale` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `item_id` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '藏品id',
  `turn_weight` int DEFAULT '0' COMMENT '流通量调整权重(+/-)',
  `is_limit_price` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否限价',
  `limit_lowest_price` int DEFAULT '0' COMMENT '限制的最低价',
  `limit_price` int NOT NULL DEFAULT '0' COMMENT '限制的最高价格',
  `is_consignment_sale` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否开启售卖',
  `consignment_sale_begin` bigint NOT NULL DEFAULT '0' COMMENT '售卖开始时间',
  `consignment_sale_end` bigint NOT NULL DEFAULT '0' COMMENT '售卖结束时间',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `item_id` (`item_id`)
) ENGINE=InnoDB AUTO_INCREMENT=105 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='藏品寄售表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:13
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_collection_consignment_sale_product`
--

DROP TABLE IF EXISTS `nft_collection_consignment_sale_product`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_collection_consignment_sale_product` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `item_id` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT NULL COMMENT '藏品id',
  `item_no` varchar(128) COLLATE utf8mb4_general_ci NOT NULL COMMENT '藏品唯一编号',
  `item_hash` varchar(512) COLLATE utf8mb4_general_ci NOT NULL COMMENT '藏品铸造后对应的hash',
  `owner_id` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '藏品所有者id',
  `owner_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '所有者类型 0 普通用户 1 官方账号 2 发行商 3 官方用户',
  `sale_out` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否售出 0正在售卖  1已售出',
  `create_at` bigint NOT NULL DEFAULT '0' COMMENT '创建时间',
  `order_num` int NOT NULL DEFAULT '0' COMMENT '藏品序号',
  `sale_price` int NOT NULL DEFAULT '0' COMMENT '售卖价格',
  `is_lock` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否锁定，锁定则其他用户无法下单',
  `casting_id` bigint NOT NULL DEFAULT '0' COMMENT '铸造表的主键',
  `sale_record_id` bigint NOT NULL DEFAULT '0' COMMENT '绑定售卖记录的ID',
  `sale_out_at` bigint DEFAULT '0' COMMENT '售卖时间',
  `wallet_ids` varchar(128) COLLATE utf8mb4_general_ci NOT NULL COMMENT '卖家选择的收款钱包id',
  `cost_price` bigint NOT NULL DEFAULT '0' COMMENT '成本价',
  PRIMARY KEY (`id`),
  KEY `item_id` (`item_id`),
  KEY `owner_id` (`owner_id`),
  KEY `casting_owner_id` (`casting_id`,`owner_id`) USING BTREE,
  KEY `index_0` (`item_id`,`sale_out`,`is_lock`,`owner_id`)
) ENGINE=InnoDB AUTO_INCREMENT=171515 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='藏品寄售商品表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:14
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_collection_series`
--

DROP TABLE IF EXISTS `nft_collection_series`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_collection_series` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '藏品系列id',
  `series_name` varchar(60) NOT NULL DEFAULT '' COMMENT '藏品系列名称',
  `background_image` varchar(512) NOT NULL DEFAULT '' COMMENT '背景图',
  `series_cover` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品系列封面图',
  `series_detail` text COMMENT '藏品系列详情',
  `series_images` varchar(1000) NOT NULL DEFAULT '' COMMENT '藏品系列相册',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '藏品系列状态（0. 正常 1. 隐藏）',
  `is_delete` tinyint NOT NULL DEFAULT '0' COMMENT '是否已经删除',
  `introduction` varchar(500) NOT NULL DEFAULT '' COMMENT '介绍',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `sortorder` int NOT NULL DEFAULT '0' COMMENT '排序',
  `is_recommend` tinyint(1) NOT NULL DEFAULT '0' COMMENT '推荐（0：不推荐；1：推荐）',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '置顶（0：不置顶；1：置顶；）',
  `creator_id` int NOT NULL DEFAULT '0' COMMENT '创作者id',
  `creator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '创作者类型 0 平台 1 普通用户',
  `series_sort` int NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `dynamic_img` varchar(512) NOT NULL DEFAULT '' COMMENT '动态图片',
  `display_status` tinyint NOT NULL DEFAULT '0' COMMENT '后台设置客户端展示状态  0 未设置 1 发售中 2 即将发售 3 火热预约中 4 待预约 5 已售罄',
  `is_review` tinyint NOT NULL DEFAULT '0' COMMENT '是否苹果审核 0 不是 1是',
  PRIMARY KEY (`id`),
  KEY `is_delete` (`is_delete`),
  KEY `series_sort` (`sortorder`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=15 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='藏品系列表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:15
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_collection_stock`
--

DROP TABLE IF EXISTS `nft_collection_stock`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_collection_stock` (
  `item_id` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '藏品id',
  `stock` int NOT NULL COMMENT '销售的库存数量',
  `max_buy` int NOT NULL DEFAULT '1' COMMENT '限购 0 表示无限制',
  `min_buy` int NOT NULL DEFAULT '1' COMMENT '起购数',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `purchased_num` int NOT NULL DEFAULT '0' COMMENT '已购买数量 [冻结库存]',
  `total_stock` int NOT NULL COMMENT '总库存',
  `reserve_system` int NOT NULL DEFAULT '0' COMMENT '系统预留库存',
  `reserve_sh` int NOT NULL DEFAULT '1' COMMENT '预留给上海博物馆 最低1份',
  `system_frozen` int NOT NULL DEFAULT '0' COMMENT '系统冻结库存',
  PRIMARY KEY (`item_id`),
  KEY `purchased_num` (`purchased_num`),
  KEY `stock` (`stock`),
  KEY `system_frozen` (`system_frozen`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='藏品库存表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:17
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_collection_tag`
--

DROP TABLE IF EXISTS `nft_collection_tag`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_collection_tag` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tag_name` varchar(60) NOT NULL DEFAULT '' COMMENT '标签名称',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=25 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='藏品标签表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:18
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_common_media`
--

DROP TABLE IF EXISTS `nft_common_media`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_common_media` (
  `id` int NOT NULL AUTO_INCREMENT,
  `media_name` varchar(100) DEFAULT NULL COMMENT '资源名称',
  `media_url` varchar(255) NOT NULL COMMENT '资源地址',
  `media_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0图片，1动图，2视频文件，3音频文件',
  `applicable_scene` tinyint(1) NOT NULL DEFAULT '0' COMMENT '适用场景(0盲盒开启动画)',
  `create_at` bigint NOT NULL,
  `update_at` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `nft_common_media_UN` (`media_url`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:20
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_consignment_partition`
--

DROP TABLE IF EXISTS `nft_consignment_partition`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_consignment_partition` (
  `id` int NOT NULL AUTO_INCREMENT,
  `partition_name` varchar(100) NOT NULL COMMENT '分区名称',
  `sort` int NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态(0展示，1隐藏)',
  `create_at` int NOT NULL COMMENT '创建时间',
  `update_at` int NOT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `nft_consignment_partition_UN` (`partition_name`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='寄售分区表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:22
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_consignment_sale_partition`
--

DROP TABLE IF EXISTS `nft_consignment_sale_partition`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_consignment_sale_partition` (
  `id` int NOT NULL AUTO_INCREMENT,
  `sale_id` int NOT NULL COMMENT '寄售id',
  `item_id` varchar(100) NOT NULL COMMENT '藏品id',
  `partition_id` int NOT NULL COMMENT '分区id',
  `create_at` int NOT NULL COMMENT '创建时间',
  `update_at` int NOT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `nft_consignment_sale_partition_UN` (`item_id`,`partition_id`)
) ENGINE=InnoDB AUTO_INCREMENT=85 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:24
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_coupon`
--

DROP TABLE IF EXISTS `nft_coupon`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_coupon` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '券ID',
  `batch_id` bigint NOT NULL COMMENT '批次ID 关联nft_coupon主键id',
  `batch_name` varchar(50) NOT NULL DEFAULT '' COMMENT '批次名称',
  `coupon_name` varchar(64) NOT NULL COMMENT '转赠券/电子券标题',
  `coupon_code` varchar(256) NOT NULL DEFAULT '' COMMENT '券码',
  `coupon_reduction` int NOT NULL DEFAULT '0' COMMENT '券减免转赠时长/金额',
  `icon` varchar(256) NOT NULL DEFAULT '' COMMENT '券icon',
  `coupon_type` tinyint NOT NULL DEFAULT '0' COMMENT '0 转赠券 1 电子券',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `received_tm` int NOT NULL DEFAULT '0' COMMENT '领取时间',
  `valid_start_tm` int NOT NULL DEFAULT '0' COMMENT '使用开始时间 0 表示没有限制',
  `circulation_id` bigint NOT NULL DEFAULT '0' COMMENT '藏品流转记录id 关联nft_circulation_record表',
  `casting_id` bigint NOT NULL DEFAULT '0' COMMENT '铸造的藏品id',
  `valid_end_tm` int NOT NULL DEFAULT '0' COMMENT '使用结束时间 0 表示没有限制',
  `used_tm` int NOT NULL DEFAULT '0' COMMENT '使用时间',
  `status` int NOT NULL DEFAULT '0' COMMENT '0-未使用、1-已使用、2-已过期、3-冻结 、4-已强制失效',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `is_mutex` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否互斥 0 false 可以叠加使用 1 互斥 不可叠加使用',
  `is_permanent_use` tinyint NOT NULL DEFAULT '0' COMMENT '是否可以永久使用 0 则为单次消耗 1 为永久使用',
  PRIMARY KEY (`id`),
  KEY `coupon_type` (`coupon_type`),
  KEY `status` (`status`),
  KEY `batch_id` (`batch_id`),
  KEY `user_id` (`user_id`),
  KEY `casting_id` (`casting_id`),
  KEY `circulation_id` (`circulation_id`)
) ENGINE=InnoDB AUTO_INCREMENT=207364 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='转赠券/电子券表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:25
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_coupon_batch`
--

DROP TABLE IF EXISTS `nft_coupon_batch`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_coupon_batch` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '批次ID',
  `batch_name` varchar(50) NOT NULL DEFAULT '' COMMENT '批次名称',
  `coupon_name` varchar(64) NOT NULL COMMENT '转赠券/电子券标题',
  `icon` varchar(256) NOT NULL DEFAULT '' COMMENT '图片',
  `coupon_type` tinyint NOT NULL DEFAULT '0' COMMENT '0 转赠券 1 电子券',
  `coupon_reduction` int NOT NULL DEFAULT '0' COMMENT '券减免转赠时长/金额',
  `quota` int NOT NULL DEFAULT '0' COMMENT '配额：发券数量',
  `take_count` int NOT NULL DEFAULT '0' COMMENT '已领取的券数量',
  `used_count` int NOT NULL DEFAULT '0' COMMENT '已使用的券数量',
  `start_time` int NOT NULL DEFAULT '0' COMMENT '发放开始时间',
  `end_time` int NOT NULL DEFAULT '0' COMMENT '发放结束时间 0表示没有限制',
  `valid_type` tinyint(1) NOT NULL DEFAULT '1' COMMENT '时效:0表示没有限制 1相对时效（领取后N天有效） 2绝对时效（领取后XXX-XXX时间段有效）',
  `valid_start_tm` int NOT NULL DEFAULT '0' COMMENT '使用开始时间 0 表示没有限制',
  `valid_end_tm` int NOT NULL DEFAULT '0' COMMENT '使用结束时间 0 表示没有限制',
  `valid_duration` int NOT NULL DEFAULT '0' COMMENT '自领取之日起有效时长 0 表示没有限制',
  `status` int NOT NULL DEFAULT '1' COMMENT '0 生成中 1 生效 2强制失效（之前已领取的自动作废）',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `is_mutex` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否互斥 0 false 可以叠加使用 1 互斥 不可叠加使用',
  `is_permanent_use` tinyint NOT NULL DEFAULT '0' COMMENT '是否可以永久使用 0 则为单次消耗 1 为永久使用',
  PRIMARY KEY (`id`),
  KEY `coupon_type` (`coupon_type`),
  KEY `status` (`status`),
  KEY `take_count` (`take_count`),
  KEY `used_count` (`used_count`)
) ENGINE=InnoDB AUTO_INCREMENT=22 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='转赠券/电子券批次模版表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:26
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_creator`
--

DROP TABLE IF EXISTS `nft_creator`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_creator` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '创作者id',
  `creator_name` varchar(60) NOT NULL DEFAULT '' COMMENT '创作者名称',
  `creator_avatar` varchar(512) NOT NULL DEFAULT '' COMMENT '创作者头像',
  `creator_cover` varchar(512) NOT NULL DEFAULT '' COMMENT '创作者封面图',
  `creator_detail` text COMMENT '创作者详情',
  `creator_images` varchar(1000) NOT NULL DEFAULT '' COMMENT '创作者相册',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '藏品状态（0. 正常 1. 隐藏）',
  `is_delete` tinyint NOT NULL DEFAULT '0' COMMENT '是否已经删除',
  `introduction` varchar(500) NOT NULL DEFAULT '' COMMENT '介绍',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `sortorder` int NOT NULL DEFAULT '0' COMMENT '排序',
  `is_recommend` tinyint(1) NOT NULL DEFAULT '0' COMMENT '推荐（0：不推荐；1：推荐）',
  `is_top` tinyint(1) NOT NULL DEFAULT '0' COMMENT '置顶（0：不置顶；1：置顶；）',
  `creator_sort` int NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `hash_addr` varchar(255) NOT NULL DEFAULT '' COMMENT '区块链hash地址',
  PRIMARY KEY (`id`),
  KEY `is_delete` (`is_delete`),
  KEY `creator_sort` (`sortorder`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='藏品创作者';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:27
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_level_config`
--

DROP TABLE IF EXISTS `nft_level_config`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_level_config` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `level_num` int NOT NULL COMMENT '等级数 数字越大 级别越高',
  `icon_url` varchar(256) NOT NULL DEFAULT '' COMMENT '等级icon url',
  `level_type` tinyint NOT NULL DEFAULT '0' COMMENT '0 藏品 1 盲盒',
  `level_name` varchar(60) NOT NULL COMMENT '等级名称',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '0 可用 1 不可用',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `level_info` (`level_num`,`level_type`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='nft等级配置表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:29
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_order_product`
--

DROP TABLE IF EXISTS `nft_order_product`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_order_product` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `collection_name` varchar(255) NOT NULL DEFAULT '' COMMENT '藏品名称',
  `collection_image` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品主图路径',
  `background_image` varchar(512) NOT NULL DEFAULT '' COMMENT '背景图',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `collection_detail` text COMMENT '藏品详情',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态（0. 正常 1 无效）',
  `is_delete` tinyint NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `tag_name` varchar(60) NOT NULL DEFAULT '' COMMENT '标签名称',
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单编号',
  `keywords` varchar(255) NOT NULL DEFAULT '' COMMENT '关键词',
  `y_min` int NOT NULL DEFAULT '0' COMMENT 'y轴旋转下限',
  `y_max` int NOT NULL DEFAULT '0' COMMENT 'y轴旋转上限',
  `cur_price` int NOT NULL DEFAULT '0' COMMENT '商品价格（分）',
  `market_price` int NOT NULL DEFAULT '0' COMMENT '划线价格（分）',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '藏品id',
  `after_service` varchar(1000) DEFAULT '' COMMENT '售后服务',
  `sale_time` int NOT NULL DEFAULT '0' COMMENT '发售时间',
  `creator_id` int NOT NULL DEFAULT '0' COMMENT '创作者id',
  `creator_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '创作者类型 0 平台 1 普通用户',
  `display3d` varchar(512) NOT NULL DEFAULT '' COMMENT '3D展示链接',
  `collection_sort` int NOT NULL DEFAULT '0' COMMENT '排序权重 倒序',
  `collection_create_at` int NOT NULL DEFAULT '0' COMMENT '藏品创建时间',
  `creator_name` varchar(60) NOT NULL DEFAULT '' COMMENT '创作者名称',
  `creator_avatar` varchar(512) NOT NULL DEFAULT '' COMMENT '创作者头像',
  `series_name` varchar(60) NOT NULL DEFAULT '' COMMENT '藏品系列名称',
  `item_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品对应的区块链hash',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `media_url` varchar(512) NOT NULL DEFAULT '' COMMENT '3d模型/图片/视频/音频 地址',
  `transfer_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '藏品交易hash',
  `order_num` int NOT NULL DEFAULT '0' COMMENT '藏品序号',
  `stock` int NOT NULL COMMENT '销售总量',
  `item_no` varchar(256) NOT NULL DEFAULT '' COMMENT '藏品唯一编码',
  `casting_id` bigint NOT NULL DEFAULT '0' COMMENT '对应铸造结果数据id',
  `media_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 3d 1 图片 2 视频 3 音频',
  `iap_product_id` varchar(256) NOT NULL DEFAULT '' COMMENT '苹果商品id',
  `mobile` varchar(60) NOT NULL DEFAULT '' COMMENT '下单手机号',
  `client_ip` varchar(60) NOT NULL DEFAULT '' COMMENT '下单ip',
  `gift_duration_limit` int NOT NULL DEFAULT '0' COMMENT '赠送时长限制',
  `consignment_sale_id` bigint NOT NULL DEFAULT '0' COMMENT '寄售id',
  `sale_user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '卖家id',
  `platform_commission` int NOT NULL DEFAULT '0' COMMENT '平台佣金',
  `account_type` tinyint NOT NULL DEFAULT '0' COMMENT '卖家账号类型 0 普通用户 1 官方账号 2 发行商',
  `divide_detail` varchar(2048) NOT NULL DEFAULT '' COMMENT '分账明细',
  `divide_status` tinyint NOT NULL DEFAULT '0' COMMENT '分账状态 0未开始分账 1结算成功 2发起分账 3分账处理中  4分账成功',
  `divide_order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '分账订单号',
  PRIMARY KEY (`id`),
  KEY `is_delete` (`is_delete`),
  KEY `order_id` (`order_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=275081 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='用户订单藏品表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:30
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_orders`
--

DROP TABLE IF EXISTS `nft_orders`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_orders` (
  `id` int NOT NULL AUTO_INCREMENT,
  `order_id` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '订单编号',
  `extra` text CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci COMMENT '记录订单相关扩展数据',
  `order_type_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '订单类型名称',
  `transaction` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '第三方订单号',
  `pay_status` tinyint NOT NULL DEFAULT '0' COMMENT '支付状态 0 待付款 1 已超时/已取消 2 已付款 3 苹果已上传票据 待校验    4：已退款',
  `pay_channel_id` int NOT NULL DEFAULT '0' COMMENT '关联支付渠道id 1 支付宝 2 微信  3 苹果支付',
  `user_id` varchar(60) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '买家uid',
  `product_amount` int NOT NULL DEFAULT '0' COMMENT '商品总金额 (分) ',
  `order_amount` int NOT NULL DEFAULT '0' COMMENT '订单合计金额 (分)',
  `discount_amount` int NOT NULL DEFAULT '0' COMMENT '订单优惠金额 (分)',
  `pay_amount` int NOT NULL DEFAULT '0' COMMENT '应付金额',
  `pay_time` int NOT NULL DEFAULT '0' COMMENT '订单支付时间',
  `finish_time` int NOT NULL DEFAULT '0' COMMENT '订单完成时间',
  `close_time` int NOT NULL DEFAULT '0' COMMENT '订单关闭时间',
  `is_delete` int NOT NULL DEFAULT '0' COMMENT '是否删除 0 未删 1 已删',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `channel_id` int NOT NULL DEFAULT '0' COMMENT '购买渠道，1001 android ; 1002 ios 1003 小程序 1004 h5',
  `count` int NOT NULL COMMENT '购买数量',
  `product_type` int NOT NULL DEFAULT '0' COMMENT '商品类型 0一级市场商品类型  1二级市场寄售商品',
  `consignment_sale_id` bigint DEFAULT NULL COMMENT '寄售id',
  `platform_commission` int NOT NULL DEFAULT '0' COMMENT '二级市场交易平台佣金',
  `divide_detail` varchar(2048) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT '' COMMENT '分账明细',
  `settle_time` int DEFAULT '0' COMMENT '结算时间',
  `platform_fee` int DEFAULT '0' COMMENT '平台处理的商户手续非',
  `divide_status` tinyint NOT NULL DEFAULT '0' COMMENT '分账状态 0未开始分账 1结算成功 2发起分账 3分账处理中  4分账成功',
  `divide_order_id` varchar(256) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '分账订单号',
  `item_id` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT NULL COMMENT 'item_id',
  `item_no` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT NULL COMMENT '藏品唯一标识',
  `is_discount_price` int DEFAULT '0' COMMENT '是否使用优惠购',
  `order_type` tinyint(1) DEFAULT '0' COMMENT '订单类型(0藏品订单，1盲盒订单)',
  `is_bulk_purchase` tinyint NOT NULL DEFAULT '0' COMMENT '是否批量购买 0否 1是',
  `merchant_divide_status` int NOT NULL DEFAULT '0' COMMENT '手续费是否分账给商户 0 无 1 已分',
  PRIMARY KEY (`id`),
  UNIQUE KEY `order_id` (`order_id`),
  UNIQUE KEY `nft_orders_divide_order_id_uindex` (`divide_order_id`),
  KEY `pay_status_index` (`pay_status`),
  KEY `user_id` (`user_id`),
  KEY `product_type` (`product_type`),
  KEY `consignment_sale_id` (`consignment_sale_id`),
  KEY `create_at` (`create_at`),
  KEY `pay_time` (`pay_time`),
  KEY `index_0` (`pay_channel_id`,`product_type`,`pay_status`,`is_bulk_purchase`)
) ENGINE=InnoDB AUTO_INCREMENT=262641 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci ROW_FORMAT=DYNAMIC COMMENT='订单表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:32
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_payment_channel`
--

DROP TABLE IF EXISTS `nft_payment_channel`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_payment_channel` (
  `id` int NOT NULL AUTO_INCREMENT,
  `title` varchar(255) DEFAULT NULL COMMENT '名称',
  `icon` varchar(255) DEFAULT NULL COMMENT 'icon',
  `background` varchar(255) DEFAULT NULL,
  `status` tinyint DEFAULT NULL COMMENT '状态 0 可用，1禁用',
  `sort` tinyint DEFAULT NULL COMMENT '排序',
  `desc` varchar(255) DEFAULT NULL,
  `rate` int DEFAULT NULL,
  `app_id` varchar(255) DEFAULT NULL,
  `app_key` varchar(255) DEFAULT NULL,
  `app_secret` varchar(255) DEFAULT NULL,
  `public_key` text,
  `private_key` text,
  `create_at` int DEFAULT NULL,
  `update_at` int DEFAULT NULL,
  `identifier` varchar(255) DEFAULT NULL COMMENT '支付渠道标识',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=1003 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:33
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_platform_sale_record`
--

DROP TABLE IF EXISTS `nft_platform_sale_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_platform_sale_record` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `item_id` varchar(128) COLLATE utf8mb4_general_ci NOT NULL COMMENT '藏品id',
  `owner_id` varchar(128) COLLATE utf8mb4_general_ci NOT NULL COMMENT '藏品所有者id',
  `mobile_num` varchar(60) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '手机号码',
  `sale_price` int NOT NULL DEFAULT '0' COMMENT '售卖价格',
  `Total` int NOT NULL DEFAULT '0' COMMENT '寄售数量',
  `collection_name` varchar(255) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '藏品名称',
  `is_cancel` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否撤单',
  `create_at` bigint NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` bigint NOT NULL DEFAULT '0' COMMENT '更新时间',
  `item_type` tinyint(1) DEFAULT '0' COMMENT '类型(0藏品，1盲盒)',
  PRIMARY KEY (`id`),
  KEY `owner_id` (`owner_id`),
  KEY `item_id` (`item_id`)
) ENGINE=InnoDB AUTO_INCREMENT=778 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='平台用户售卖记录';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:34
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `nft_user_appointment_record`
--

DROP TABLE IF EXISTS `nft_user_appointment_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `nft_user_appointment_record` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `item_id` varchar(60) NOT NULL COMMENT '藏品id',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `platform` tinyint(1) NOT NULL DEFAULT '0' COMMENT '1->H5 2->ANDROID 3->IOS',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `item_id` (`item_id`)
) ENGINE=InnoDB AUTO_INCREMENT=46477 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户预约藏品记录';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:36
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `prize_config`
--

DROP TABLE IF EXISTS `prize_config`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `prize_config` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `prize_img` varchar(512) NOT NULL DEFAULT '' COMMENT '奖品图',
  `price` int NOT NULL DEFAULT '0' COMMENT '单价（分）',
  `prize_type` tinyint NOT NULL DEFAULT '0' COMMENT '奖品类型 -1 表示无奖励 未中奖 0 藏品 1 转赠券 2 实物类 3 抽奖券',
  `relate_id` varchar(60) NOT NULL DEFAULT '0' COMMENT '关联藏品/转赠券id',
  `prize_name` varchar(128) NOT NULL DEFAULT '' COMMENT '奖品名称',
  `min_num` int NOT NULL COMMENT '区间最小数',
  `max_num` int NOT NULL COMMENT '区间最大数',
  `count` int NOT NULL DEFAULT '0' COMMENT '数量限制 0表示无限制',
  `rate` int NOT NULL DEFAULT '0' COMMENT '中奖概率 例如50% 则值为 5000',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态 0. 无效 1. 正常',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `title` varchar(128) NOT NULL DEFAULT '' COMMENT '标题',
  `prize_level` int NOT NULL DEFAULT '100' COMMENT '奖品等级 100表示未中奖',
  `lottery_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '奖品所属类型 0 抽奖 1 抽签',
  `available_quantity` int NOT NULL DEFAULT '1' COMMENT '奖品可得藏品/抽奖券/抽签券数量',
  PRIMARY KEY (`id`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=771 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='奖品配置信息';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:37
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `promotion_profit_rate`
--

DROP TABLE IF EXISTS `promotion_profit_rate`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `promotion_profit_rate` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `rate` int NOT NULL COMMENT '平台推广给予的分成比例 保留两位小数',
  `min_amount` int NOT NULL DEFAULT '0' COMMENT '最低提现金额',
  `max_amount` int NOT NULL DEFAULT '0' COMMENT '最高提现金额',
  `create_at` int DEFAULT NULL COMMENT '创建时间',
  `update_at` int DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb3 COMMENT='平台推广分润比例';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:38
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `promotion_profit_record`
--

DROP TABLE IF EXISTS `promotion_profit_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `promotion_profit_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `rate` int NOT NULL COMMENT '当前平台推广给予的分成比例 保留两位小数  扩大1w倍',
  `profit_type` tinyint NOT NULL DEFAULT '0' COMMENT '分润类型 0 全民分润 1 代理分润',
  `profit` bigint NOT NULL DEFAULT '0' COMMENT '获得的利润 扩大100w倍',
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单id',
  `pay_amount` int NOT NULL DEFAULT '0' COMMENT '订单金额（分）',
  `order_user_id` varchar(60) NOT NULL COMMENT '订单的用户id',
  `user_id` varchar(60) NOT NULL COMMENT '分润的用户id/代理id',
  `create_at` int DEFAULT NULL COMMENT '创建时间',
  `update_at` int DEFAULT NULL COMMENT '更新时间',
  `divide_type` int NOT NULL DEFAULT '0' COMMENT '分成类型  0 自己 1 爸爸 2 爷爷',
  `date_info` varchar(60) NOT NULL DEFAULT '' COMMENT '日期',
  `divisible_amount` bigint NOT NULL DEFAULT '0' COMMENT '实际可分润的金额(净销售额)',
  `channel_type` int NOT NULL DEFAULT '0' COMMENT '下单通道',
  `channel_rate` int NOT NULL DEFAULT '0' COMMENT '通道费率',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=60598 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='推广分润流水表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:40
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `proxy`
--

DROP TABLE IF EXISTS `proxy`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `proxy` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `account` varchar(45) NOT NULL COMMENT '账户',
  `password` varchar(45) NOT NULL COMMENT '密码(加密)',
  `name` varchar(45) DEFAULT '' COMMENT '代理名称',
  `real_name` varchar(45) DEFAULT '' COMMENT '真实姓名',
  `mobile_num` varchar(30) NOT NULL DEFAULT '' COMMENT '手机号',
  `parent_account` varchar(45) DEFAULT NULL COMMENT '上一级代理account',
  `status` tinyint DEFAULT '0' COMMENT '状态 0 正常 1 冻结',
  `share_code` varchar(45) NOT NULL COMMENT '邀请码',
  `level` tinyint(1) NOT NULL COMMENT '用户等级，总代为1',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `rate` int NOT NULL COMMENT '分成 例如1.05% 则 记录为105',
  `ratio` varchar(50) NOT NULL DEFAULT '' COMMENT '分成比率 例如 [1000:9000]',
  `top_account` varchar(45) DEFAULT NULL COMMENT '顶级代理账号',
  PRIMARY KEY (`id`),
  UNIQUE KEY `share_code_UNIQUE` (`share_code`),
  UNIQUE KEY `account_UNIQUE` (`account`),
  KEY `parent_account` (`parent_account`)
) ENGINE=InnoDB AUTO_INCREMENT=81 DEFAULT CHARSET=utf8mb3 COMMENT='代理表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:41
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `proxy_balance`
--

DROP TABLE IF EXISTS `proxy_balance`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `proxy_balance` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `account` varchar(45) NOT NULL COMMENT '代理账户',
  `balance` bigint NOT NULL DEFAULT '0' COMMENT '余额',
  `total` bigint NOT NULL DEFAULT '0' COMMENT '总收益',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `account` (`account`),
  KEY `balance` (`balance`)
) ENGINE=InnoDB AUTO_INCREMENT=80 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='代理余额表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:42
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `proxy_profit`
--

DROP TABLE IF EXISTS `proxy_profit`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `proxy_profit` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `account` varchar(45) NOT NULL COMMENT '影响的代理用户',
  `rate` varchar(50) NOT NULL COMMENT '当前状态的分成比例 收款代理和平台的比例／爷爷和儿子的比例',
  `amount` int NOT NULL COMMENT '分入金额',
  `order_id` varchar(128) NOT NULL COMMENT '订单id',
  `divide_type` int NOT NULL COMMENT '分成类型  1 自己  2 爸爸 3爷爷',
  `team_id` varchar(50) NOT NULL DEFAULT '0' COMMENT '组id',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 有效 1 无效',
  `create_at` int DEFAULT NULL COMMENT '创建时间',
  `update_at` int DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb3 COMMENT='代理分润表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:44
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `sande_account_events`
--

DROP TABLE IF EXISTS `sande_account_events`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `sande_account_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `event` mediumtext COMMENT '事件内容（json字符串）',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `event_type` varchar(128) NOT NULL DEFAULT '' COMMENT 'EGISTER_ACCOUNT 注册开户 BIND_BANK_CARD 绑定银行卡 SET_PASSWORD 设置密码 CHANGE_PASSWORD 修改密码 SIGN_PROTOCOL 协议签约 FILE_UPLOAD 附件上传 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约 RESETING_USER_PHONE_NUMBER 重置会员手机号 QUICK_BIND_REGISTER_ACCOUNT 快捷绑卡开户 CLOSE_ACCOUNT 销户 FACE_VERIFICATION 人脸验证 WALLET_PAY_NOTIFY 支付回调',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=25745 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='杉德云账户结果异步回调';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:45
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `synthesis_activity`
--

DROP TABLE IF EXISTS `synthesis_activity`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `synthesis_activity` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `title` varchar(256) NOT NULL DEFAULT '' COMMENT '标题',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '可合成的藏品id',
  `introduction` varchar(512) NOT NULL DEFAULT '' COMMENT '介绍',
  `cover` varchar(256) NOT NULL DEFAULT '' COMMENT '封面图',
  `quota` int NOT NULL DEFAULT '0' COMMENT '活动配额',
  `begin_tm` int NOT NULL DEFAULT '0' COMMENT '开始时间',
  `end_tm` int NOT NULL DEFAULT '0' COMMENT '结束时间',
  `synthesis_type` tinyint NOT NULL DEFAULT '0' COMMENT '合成类型 0 藏品',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 关闭 1 开启',
  `create_at` int DEFAULT '0' COMMENT '创建时间',
  `update_at` int DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=89 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='合成活动表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:47
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `synthesis_conditions`
--

DROP TABLE IF EXISTS `synthesis_conditions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `synthesis_conditions` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `activity_id` int NOT NULL COMMENT '关联合成活动表id',
  `item_id` varchar(128) NOT NULL DEFAULT '' COMMENT '合成所需的藏品id',
  `count` int NOT NULL COMMENT '合成所需的藏品数量',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 正常 1 废弃',
  `create_at` int DEFAULT '0' COMMENT '创建时间',
  `update_at` int DEFAULT '0' COMMENT '更新时间',
  `need_destruction` int NOT NULL DEFAULT '0' COMMENT '合成中止时 是否需要销毁 0 无需销毁 1 需要消耗',
  PRIMARY KEY (`id`),
  KEY `activity_id` (`activity_id`)
) ENGINE=InnoDB AUTO_INCREMENT=641 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='合成活动条件表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:48
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `synthesis_result_config`
--

DROP TABLE IF EXISTS `synthesis_result_config`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `synthesis_result_config` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `activity_id` int NOT NULL COMMENT '关联活动id',
  `result_img` varchar(512) NOT NULL DEFAULT '' COMMENT '合成结果图',
  `result_type` tinyint NOT NULL DEFAULT '0' COMMENT '结果类型  0 合成失败 1 合成中止(不销毁合成材料) 2 合成成功 3 合成变异',
  `relate_id` varchar(60) NOT NULL DEFAULT '0' COMMENT '关联藏品id',
  `result_name` varchar(128) NOT NULL DEFAULT '' COMMENT '名称',
  `min_num` int NOT NULL COMMENT '区间最小数',
  `max_num` int NOT NULL COMMENT '区间最大数',
  `count` int NOT NULL DEFAULT '0' COMMENT '数量限制',
  `rate` int NOT NULL DEFAULT '0' COMMENT '中奖概率 例如50% 则值为 5000',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态 0. 无效 1. 正常',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `title` varchar(128) NOT NULL DEFAULT '' COMMENT '标题',
  PRIMARY KEY (`id`),
  KEY `status` (`status`),
  KEY `activity_id` (`activity_id`)
) ENGINE=InnoDB AUTO_INCREMENT=226 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='合成结果配置信息';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:49
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `synthesis_result_record`
--

DROP TABLE IF EXISTS `synthesis_result_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `synthesis_result_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `result_id` int NOT NULL DEFAULT '0' COMMENT '合成结果配置id',
  `result_img` varchar(512) NOT NULL DEFAULT '' COMMENT '合成结果图',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `result_name` varchar(128) NOT NULL DEFAULT '' COMMENT '合成结果名称',
  `result_type` tinyint NOT NULL DEFAULT '0' COMMENT '合成结果类型  0 合成失败 1 合成中止(不销毁合成材料) 2 合成成功 3 合成变异',
  `relate_id` varchar(60) NOT NULL DEFAULT '0' COMMENT '关联合成藏品的itemid',
  `destruction_ids` varchar(1024) NOT NULL DEFAULT '' COMMENT '关联需销毁藏品的id 铸造表id（多个)',
  `entity_id` int NOT NULL DEFAULT '0' COMMENT '关联藏品铸造表id',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态（0. 待发放 1. 已发放）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `extra` mediumtext COMMENT '拓展字段 可记录相关信息',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `has_success` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否合成成功 0 失败 1 成功',
  `synthesis_name` varchar(128) NOT NULL DEFAULT '' COMMENT '合成的藏品名称',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `result_type` (`result_type`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=16709 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='合成结果记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:51
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `system_log`
--

DROP TABLE IF EXISTS `system_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `system_log` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `sys_id` bigint NOT NULL DEFAULT '0' COMMENT '系统账号ID',
  `sys_user` varchar(255) DEFAULT '' COMMENT '用户昵称',
  `sys_role` varchar(255) DEFAULT '' COMMENT '用户角色',
  `source` tinyint(1) NOT NULL DEFAULT '1' COMMENT '来源   1:空投    2.再次空投',
  `log_type` varchar(200) DEFAULT '' COMMENT '记录类型     1：添加   2：修改   3：删除',
  `log_cont` mediumtext COMMENT '操作内容',
  `log_text` mediumtext COMMENT '备注',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `opertion_unique_id` varchar(255) NOT NULL COMMENT '操作ID',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5187 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统记录';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:52
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `system_menu`
--

DROP TABLE IF EXISTS `system_menu`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `system_menu` (
  `menu_id` int NOT NULL AUTO_INCREMENT COMMENT '菜单id',
  `menu_name` varchar(128) NOT NULL DEFAULT '' COMMENT '菜单名称 例如 Role',
  `title` varchar(128) NOT NULL DEFAULT '' COMMENT '抬头 例 角色管理',
  `icon` varchar(128) NOT NULL DEFAULT '' COMMENT '图标',
  `path` varchar(128) NOT NULL COMMENT '访问路径',
  `action` varchar(16) NOT NULL DEFAULT '' COMMENT '请求方式: POST/GET/DELETE等',
  `parent_id` int NOT NULL DEFAULT '0' COMMENT '父级id',
  `sort` int NOT NULL DEFAULT '0' COMMENT '排序权重',
  `create_by` int NOT NULL DEFAULT '0' COMMENT '创建者id',
  `update_by` int NOT NULL DEFAULT '0' COMMENT '更新者id',
  `create_at` timestamp NULL DEFAULT NULL,
  `update_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`menu_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='菜单配置表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:54
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `system_message`
--

DROP TABLE IF EXISTS `system_message`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `system_message` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '系统通知ID',
  `send_id` varchar(60) NOT NULL DEFAULT '' COMMENT '发送者ID（后台用户）',
  `receive_id` varchar(60) NOT NULL DEFAULT '' COMMENT '接收者id',
  `cover` varchar(256) NOT NULL DEFAULT '' COMMENT '消息封面',
  `send_default` tinyint NOT NULL DEFAULT '0' COMMENT '1时发送所有用户，0时则不采用',
  `system_topic` mediumtext NOT NULL COMMENT '通知标题',
  `system_content` mediumtext NOT NULL COMMENT '通知内容',
  `send_time` int NOT NULL COMMENT '发送时间',
  `expire_time` int NOT NULL DEFAULT '0' COMMENT '过期时间',
  `send_type` int NOT NULL DEFAULT '0' COMMENT '0.默认为系统通知 ',
  `extra` varchar(1024) NOT NULL DEFAULT ' ' COMMENT '附件内容 例如：奖励',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 未读 1 已读  默认未读',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `android_task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '友盟任务id[android端]',
  `ios_task_id` varchar(256) NOT NULL DEFAULT '' COMMENT '友盟任务id[ios端]',
  `send_platform` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 所有 1 android 2 ios',
  `send_status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 已发送 1 未发送 2 已撤回 3 已删除',
  `jump_type` tinyint NOT NULL DEFAULT '0' COMMENT '0 无需跳转  1 app内跳转主题详情 2 app内跳转商品详情 3 app内跳转发售日历 4 h5',
  `jump_param` varchar(512) NOT NULL DEFAULT '' COMMENT '跳转参数/h5地址',
  `has_timed` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 未设置定时消息 1 设置为定时消息',
  PRIMARY KEY (`id`),
  KEY `receive_id` (`receive_id`),
  KEY `send_type` (`send_type`),
  KEY `status` (`status`),
  KEY `index_0` (`send_default`)
) ENGINE=InnoDB AUTO_INCREMENT=594874 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统消息';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:56
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `system_role`
--

DROP TABLE IF EXISTS `system_role`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `system_role` (
  `role_id` int NOT NULL AUTO_INCREMENT COMMENT '角色id',
  `role_name` varchar(128) NOT NULL DEFAULT '' COMMENT '角色名称',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0正常 1禁用',
  `role_key` varchar(128) NOT NULL DEFAULT '' COMMENT '角色标示',
  `role_sort` int NOT NULL DEFAULT '0' COMMENT '权限排序',
  `create_by` int NOT NULL DEFAULT '0' COMMENT '创建者id',
  `update_by` int NOT NULL DEFAULT '0' COMMENT '更新者id',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`role_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='管理后台角色配置';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:57
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `system_role_menu`
--

DROP TABLE IF EXISTS `system_role_menu`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `system_role_menu` (
  `role_id` int NOT NULL COMMENT '角色id',
  `menu_id` int NOT NULL COMMENT '菜单id',
  `role_name` varchar(128) NOT NULL DEFAULT '' COMMENT '角色名称',
  `create_at` timestamp NULL DEFAULT NULL,
  `update_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`role_id`,`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='角色可查看的菜单配置表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:02:59
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `system_user`
--

DROP TABLE IF EXISTS `system_user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `system_user` (
  `user_id` int NOT NULL AUTO_INCREMENT COMMENT '管理员id',
  `nick_name` varchar(128) NOT NULL DEFAULT '' COMMENT '昵称/姓名',
  `phone` varchar(11) NOT NULL DEFAULT '' COMMENT '手机号',
  `role_id` int NOT NULL DEFAULT '0' COMMENT '角色id',
  `salt` varchar(255) NOT NULL DEFAULT '' COMMENT '盐',
  `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '头像',
  `sex` varchar(255) NOT NULL DEFAULT '' COMMENT '性别',
  `email` varchar(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  `dept_id` int NOT NULL DEFAULT '0' COMMENT '部门id 预留',
  `username` varchar(64) NOT NULL COMMENT '账号',
  `password` varchar(128) NOT NULL COMMENT '密码',
  `create_by` int NOT NULL DEFAULT '0' COMMENT '创建者id',
  `update_by` int NOT NULL DEFAULT '0' COMMENT '更新者id',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '1 正常 -1 封禁',
  `create_at` timestamp NULL DEFAULT NULL,
  `update_at` timestamp NULL DEFAULT NULL,
  `account_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '0 域账号 1 自定义账号',
  PRIMARY KEY (`user_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=28 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='管理员';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:00
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `user`
--

DROP TABLE IF EXISTS `user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `nick_name` varchar(45) NOT NULL DEFAULT '' COMMENT '昵称',
  `mobile_num` varchar(60) NOT NULL DEFAULT '' COMMENT '手机号码',
  `password` varchar(128) NOT NULL COMMENT '用户密码',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `avatar` varchar(300) NOT NULL DEFAULT '' COMMENT '头像',
  `status` tinyint(1) DEFAULT '1' COMMENT '1 正常 -1 封禁',
  `has_real_auth` tinyint(1) DEFAULT '0' COMMENT '是否已实名认证 0 未实名认证 1 已实名认证',
  `last_login_time` int DEFAULT NULL COMMENT '最后登录时间',
  `signature` varchar(200) NOT NULL DEFAULT '' COMMENT '签名',
  `device_type` tinyint DEFAULT NULL COMMENT '当前设备登录类型 0 android 1 iOS 2 小程序 3 web',
  `channel_id` varchar(255) NOT NULL DEFAULT '' COMMENT '渠道id',
  `background_img` varchar(255) NOT NULL DEFAULT '' COMMENT '背景图',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `user_type` tinyint NOT NULL DEFAULT '0' COMMENT '用户类型 0 手机号 1 微信 2 QQ 3 微博',
  `reg_ip` varchar(30) DEFAULT ' ' COMMENT '注册ip',
  `device_token` varchar(100) NOT NULL DEFAULT '' COMMENT '设备token',
  `account_type` tinyint NOT NULL DEFAULT '0' COMMENT '账号类型 0 普通用户 1 官方账号 2 发行商',
  `user_hash` varchar(512) NOT NULL DEFAULT '' COMMENT '用户对应的区块链hash',
  `cancel_status` tinyint NOT NULL DEFAULT '0' COMMENT '账号注销状态 0 未注销 1 注销中 2 已注销',
  `cancel_tm` int NOT NULL DEFAULT '0' COMMENT '注销时间',
  `user_secret` varchar(512) NOT NULL DEFAULT '' COMMENT '用户用于请求区块链密钥',
  `reg_device_type` tinyint DEFAULT NULL COMMENT '注册时设备来源 0 android 1 iOS 2 小程序 3 web',
  `invite_code` varchar(60) NOT NULL DEFAULT '' COMMENT '邀请码',
  `deal_pass` char(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL COMMENT '交易密码',
  PRIMARY KEY (`id`),
  UNIQUE KEY `user_id` (`user_id`) USING BTREE,
  UNIQUE KEY `mobile_num` (`mobile_num`),
  KEY `user_hash` (`user_hash`(191)),
  KEY `reg_device_type` (`reg_device_type`),
  KEY `account_type` (`account_type`)
) ENGINE=InnoDB AUTO_INCREMENT=47290 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:02
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `user_activity_record`
--

DROP TABLE IF EXISTS `user_activity_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_activity_record` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `activity_type` int NOT NULL DEFAULT '0' COMMENT '用户活跃类型',
  `client_ip` varchar(60) NOT NULL DEFAULT '' COMMENT '用户ip',
  `uri` varchar(512) NOT NULL DEFAULT '' COMMENT '接口路由',
  `date_info` varchar(50) NOT NULL DEFAULT '' COMMENT '日期',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `date_info` (`date_info`)
) ENGINE=InnoDB AUTO_INCREMENT=35263342 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户活跃记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:03
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `user_balance`
--

DROP TABLE IF EXISTS `user_balance`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_balance` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` varchar(60) NOT NULL COMMENT '用户id',
  `balance` bigint NOT NULL DEFAULT '0' COMMENT '余额',
  `total` bigint NOT NULL DEFAULT '0' COMMENT '总收益',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `user_id` (`user_id`),
  KEY `balance` (`balance`)
) ENGINE=InnoDB AUTO_INCREMENT=47289 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户余额表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:04
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `user_bind_wallet`
--

DROP TABLE IF EXISTS `user_bind_wallet`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_bind_wallet` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `biz_user_no` varchar(60) NOT NULL DEFAULT '' COMMENT '传给三方的用户id',
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单id',
  `order_no` varchar(50) NOT NULL DEFAULT '' COMMENT '传给三方的用户id',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 开通中 1 已开通 2 禁用',
  `sort` tinyint NOT NULL DEFAULT '0' COMMENT '排序',
  `wallet_id` int NOT NULL COMMENT '钱包id 对应wallet_detail表id',
  `master_account` varchar(128) NOT NULL DEFAULT '' COMMENT '用户云账户id',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `identifier` varchar(255) DEFAULT NULL COMMENT '钱包标识',
  PRIMARY KEY (`id`),
  KEY `master_account` (`master_account`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=41044 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户绑定的钱包';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:06
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `user_bind_wallet_bak`
--

DROP TABLE IF EXISTS `user_bind_wallet_bak`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_bind_wallet_bak` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `biz_user_no` varchar(60) NOT NULL DEFAULT '' COMMENT '传给三方的用户id',
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单id',
  `order_no` varchar(50) NOT NULL DEFAULT '' COMMENT '传给三方的用户id',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 开通中 1 已开通 2 禁用',
  `sort` tinyint NOT NULL DEFAULT '0' COMMENT '排序',
  `wallet_id` int NOT NULL COMMENT '钱包id 对应wallet_detail表id',
  `master_account` varchar(128) NOT NULL DEFAULT '' COMMENT '用户云账户id',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `identifier` varchar(255) DEFAULT NULL COMMENT '钱包标识',
  PRIMARY KEY (`id`),
  KEY `master_account` (`master_account`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=13476 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户绑定的钱包';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:08
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `user_bind_wallet_bak_07150115`
--

DROP TABLE IF EXISTS `user_bind_wallet_bak_07150115`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_bind_wallet_bak_07150115` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `biz_user_no` varchar(60) NOT NULL DEFAULT '' COMMENT '传给三方的用户id',
  `order_id` varchar(50) NOT NULL DEFAULT '' COMMENT '订单id',
  `order_no` varchar(50) NOT NULL DEFAULT '' COMMENT '传给三方的用户id',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 开通中 1 已开通 2 禁用',
  `sort` tinyint NOT NULL DEFAULT '0' COMMENT '排序',
  `wallet_id` int NOT NULL COMMENT '钱包id 对应wallet_detail表id',
  `master_account` varchar(128) NOT NULL DEFAULT '' COMMENT '用户云账户id',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `identifier` varchar(255) DEFAULT NULL COMMENT '钱包标识',
  PRIMARY KEY (`id`),
  KEY `master_account` (`master_account`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=14313 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户绑定的钱包';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:09
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `user_invite_record`
--

DROP TABLE IF EXISTS `user_invite_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_invite_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `inviter_id` varchar(60) NOT NULL DEFAULT '' COMMENT '邀请人id',
  `invitee_id` varchar(60) NOT NULL DEFAULT '' COMMENT '被邀请人id',
  `invite_code` varchar(60) NOT NULL DEFAULT '' COMMENT '邀请码',
  `date_info` varchar(60) NOT NULL DEFAULT '' COMMENT '日期',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态（0. 无效 1. 正常）',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `invite_type` tinyint NOT NULL DEFAULT '0' COMMENT '0 用户拉新  1 代理拉新',
  PRIMARY KEY (`id`),
  UNIQUE KEY `invitee_id` (`invitee_id`),
  KEY `inviter_id` (`inviter_id`)
) ENGINE=InnoDB AUTO_INCREMENT=23216 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='用户邀请记录表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:11
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `user_real_auth`
--

DROP TABLE IF EXISTS `user_real_auth`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `user_real_auth` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键id',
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
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `user_id` (`user_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=35873 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户实名认证表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:12
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `wallet_detail`
--

DROP TABLE IF EXISTS `wallet_detail`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wallet_detail` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `title` varchar(255) NOT NULL DEFAULT '' COMMENT '名称',
  `icon` varchar(255) NOT NULL DEFAULT '' COMMENT 'icon',
  `background` varchar(255) NOT NULL DEFAULT '' COMMENT '背景',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 0 可用，1禁用',
  `sort` tinyint NOT NULL DEFAULT '0' COMMENT '排序',
  `desc` varchar(255) NOT NULL DEFAULT '' COMMENT '描述',
  `rate` int NOT NULL DEFAULT '0' COMMENT '费率',
  `mid` varchar(255) NOT NULL DEFAULT '' COMMENT '商户id',
  `app_key` varchar(255) DEFAULT NULL,
  `app_secret` varchar(255) DEFAULT NULL,
  `public_key` text,
  `private_key` text,
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '更新时间',
  `identifier` varchar(255) DEFAULT NULL COMMENT '钱包标识',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:13
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `winning_result`
--

DROP TABLE IF EXISTS `winning_result`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `winning_result` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `prize_id` int NOT NULL DEFAULT '0' COMMENT '奖品配置id',
  `prize_img` varchar(512) NOT NULL DEFAULT '' COMMENT '奖品图',
  `user_id` varchar(60) NOT NULL DEFAULT '' COMMENT '用户id',
  `prize_name` varchar(128) NOT NULL DEFAULT '' COMMENT '奖品名称',
  `prize_type` tinyint NOT NULL DEFAULT '0' COMMENT '奖品类型 0 藏品 1 转赠券 2 实物类',
  `relate_id` varchar(60) NOT NULL DEFAULT '0' COMMENT '关联藏品/转赠券id',
  `entity_id` varchar(256) NOT NULL DEFAULT '' COMMENT '关联藏品铸造表id/抽奖券实体id/抽签券实体id',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态（0. 待兑奖 1. 已兑奖）',
  `is_delete` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否已经删除 0 未删除 1 已删除',
  `extra` mediumtext COMMENT '拓展字段 可记录相关信息',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_at` int NOT NULL DEFAULT '0' COMMENT '修改时间',
  `has_win` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否中奖 0 未中奖 1 中奖',
  `prize_level` int NOT NULL DEFAULT '0' COMMENT '奖品等级 0 表示未中奖',
  `lottery_type` tinyint(1) NOT NULL DEFAULT '0' COMMENT '所属类型 0 抽奖 1 抽签',
  `available_quantity` int NOT NULL DEFAULT '1' COMMENT '奖品可得藏品/抽奖券/抽签券数量',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB AUTO_INCREMENT=62785 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='中奖结果表';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:14
-- ************************************************************
--
-- close fk
--
-- skip


-- MySQL dump 10.13  Distrib 8.0.25, for Linux (x86_64)
--
-- Host: 30.46.228.10    Database: animeta
-- ------------------------------------------------------
-- Server version	8.0.30-txsql

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `yop_account_events`
--

DROP TABLE IF EXISTS `yop_account_events`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `yop_account_events` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` varchar(60) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '用户id',
  `event` mediumtext COLLATE utf8mb4_general_ci COMMENT '事件内容（json字符串）',
  `create_at` int NOT NULL DEFAULT '0' COMMENT '创建时间',
  `event_type` varchar(128) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'EGISTER_ACCOUNT 注册开户 BIND_BANK_CARD 绑定银行卡 SET_PASSWORD 设置密码 CHANGE_PASSWORD 修改密码 SIGN_PROTOCOL 协议签约 FILE_UPLOAD 附件上传 ONE_STOP_REGISTER_ACCOUNT 一键开户 CANCEL_PROTOCOL 协议解约 RESETING_USER_PHONE_NUMBER 重置会员手机号 QUICK_BIND_REGISTER_ACCOUNT 快捷绑卡开户 CLOSE_ACCOUNT 销户 FACE_VERIFICATION 人脸验证 WALLET_PAY_NOTIFY 支付回调',
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=224967 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='易宝云账户结果异步回调';
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2023-10-21 16:03:16
