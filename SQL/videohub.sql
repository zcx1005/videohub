/*
 Navicat Premium Data Transfer

 Source Server         : 本地Mysql
 Source Server Type    : MySQL
 Source Server Version : 50726
 Source Host           : localhost:3306
 Source Schema         : videohub

 Target Server Type    : MySQL
 Target Server Version : 50726
 File Encoding         : 65001

 Date: 20/07/2025 15:00:00
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for dashboard
-- ----------------------------
DROP TABLE IF EXISTS `dashboard`;
CREATE TABLE `dashboard` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `re_code` int(11) NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4  COLLATE = utf8mb4_unicode_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of dashboard
-- ----------------------------
INSERT INTO `dashboard` VALUE (1,2);

-- ----------------------------
-- Table structure for login_logs
-- ----------------------------
DROP TABLE IF EXISTS `login_logs`;
CREATE TABLE `login_logs`(
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `uid` int(11) NOT NULL DEFAULT 0,
    `account` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  DEFAULT '0',
    `username` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '0',
    `ip` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '0',
    `isdelete` int(11) NOT NULL DEFAULT 0,
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`) USING BTREE,
    INDEX `uid`(`uid`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '后台登录日志' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of login_logs
-- ----------------------------

-- ----------------------------
-- Table structure for relation
-- ----------------------------
DROP TABLE IF EXISTS `relation`;
CREATE TABLE `relation` (
    `id`       int(11) NOT NULL AUTO_INCREMENT,
    `uid`      int(11) NOT NULL,
    `vid`      int(11) NOT NULL,
    `isdelete` int(11) NULL DEFAULT 0,
    PRIMARY KEY (`id`) USING BTREE,
    INDEX `FK_relation_userdata` (`uid`) USING BTREE,
    INDEX `FK_relation_videodata` (`vid`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of relation
-- ----------------------------

-- ----------------------------
-- Table structure for userdata
-- ----------------------------
DROP TABLE IF EXISTS `userdata`;
CREATE TABLE `userdata`  (
     `uid` int(11) NOT NULL AUTO_INCREMENT COMMENT '用户ID',
     `account` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '账号',
     `username` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '用户名',
     `password` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '密码',
     `salt` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '盐值',
     `avatar` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '头像',
     `isadmin` int(1) NULL DEFAULT 0 COMMENT '是否为管理员',
     `isuploader` int(1) NULL DEFAULT 0 COMMENT '是否为上传者',
     `isdelete` int(1) NULL DEFAULT 0 COMMENT '是否被软删除',
     `create_time` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
     `update_time` datetime NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '变动时间',
     PRIMARY KEY (`uid`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8 COLLATE = utf8_general_ci COMMENT = '存放用户数据' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of userdata
-- ----------------------------
INSERT INTO `userdata` VALUES (1, 'admin', 'Admin', '5dbd7f93041a1fea574ee23667c6e39f', 'fa987e9503434843da8b2e3372e997d2', '', 1, 1, 0, '2022-06-09 16:21:53', '2022-07-16 19:37:15');

-- ----------------------------
-- Table structure for vclass
-- ----------------------------
DROP TABLE IF EXISTS `vclass`;
CREATE TABLE `vclass`  (
   `cid` int(11) NOT NULL AUTO_INCREMENT,
   `classname` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
   `isdelete` int(1) NULL DEFAULT 0,
   `create_time` datetime NULL DEFAULT CURRENT_TIMESTAMP,
   `update_time` datetime NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
   PRIMARY KEY (`cid`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for videodata
-- ----------------------------
DROP TABLE IF EXISTS `videodata`;
CREATE TABLE `videodata`  (
      `vid` int(11) NOT NULL AUTO_INCREMENT,
      `uid` int(11) NULL DEFAULT NULL,
      `detail` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
      `watch` int(11) NULL DEFAULT 0,
      `vtime` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
      `cid` int(11) NULL DEFAULT 0,
      `isdelete` int(1) NULL DEFAULT 0,
      `status` int(1) NULL DEFAULT 0 COMMENT '视频处理状态: 0=上传中, 1=处理中, 2=完成, 3=失败',
      `resolution` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '原始分辨率',
      `create_time` datetime NULL DEFAULT CURRENT_TIMESTAMP,
      `update_time` datetime NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
      PRIMARY KEY (`vid`) USING BTREE,
      INDEX `uid`(`uid`) USING BTREE,
      INDEX `cid`(`cid`) USING BTREE,
      INDEX `status`(`status`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1000 CHARACTER SET = utf8 COLLATE = utf8_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for picturedata
-- ----------------------------
DROP TABLE IF EXISTS `picturedata`;

CREATE TABLE `picturedata` (
   `pid` int(11) NOT NULL AUTO_INCREMENT COMMENT '图片ID',
   `plast` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '图片路径/文件名',
   `isdelete` int(1) NOT NULL DEFAULT 0 COMMENT '是否软删除',
   `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
   `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
   PRIMARY KEY (`pid`) USING BTREE
) ENGINE = InnoDB
  AUTO_INCREMENT = 1
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
    COMMENT = '图片数据表';

-- ----------------------------
-- Table structure for chunk_uploads (分片上传任务表)
-- ----------------------------
DROP TABLE IF EXISTS `chunk_uploads`;
CREATE TABLE `chunk_uploads` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `upload_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '上传任务ID',
    `vid` int(11) NOT NULL COMMENT '关联的视频ID',
    `uid` int(11) NOT NULL COMMENT '上传用户ID',
    `filename` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '原始文件名',
    `file_size` bigint(20) NOT NULL COMMENT '文件总大小',
    `chunk_size` bigint(20) NOT NULL COMMENT '分片大小',
    `chunk_count` int(11) NOT NULL COMMENT '分片总数',
    `uploaded_chunks` varchar(2000) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT '' COMMENT '已上传的分片索引，逗号分隔',
    `status` int(1) NOT NULL DEFAULT 0 COMMENT '状态: 0=上传中, 1=合并中, 2=完成, 3=失败',
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `upload_id`(`upload_id`) USING BTREE,
    INDEX `vid`(`vid`) USING BTREE,
    INDEX `uid`(`uid`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '分片上传任务表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- 如果是已有数据库，执行以下ALTER语句添加新字段
-- ----------------------------
-- ALTER TABLE `videodata` ADD COLUMN `status` int(1) NULL DEFAULT 0 COMMENT '视频处理状态: 0=上传中, 1=处理中, 2=完成, 3=失败' AFTER `isdelete`;
-- ALTER TABLE `videodata` ADD COLUMN `resolution` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '原始分辨率' AFTER `status`;
-- ALTER TABLE `videodata` ADD INDEX `status`(`status`) USING BTREE;

SET FOREIGN_KEY_CHECKS = 1;
