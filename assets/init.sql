CREATE DATABASE IF NOT EXISTS `mall_tenant` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE `mall_tenant`;

CREATE TABLE IF NOT EXISTS `admin` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `username` varchar(50) NOT NULL COMMENT '用户名',
    `password` varchar(255) NOT NULL COMMENT '密码（加密存储）',
    `nickname` varchar(50) DEFAULT NULL COMMENT '昵称',
    `avatar` varchar(255) DEFAULT NULL COMMENT '头像URL',
    `phone` varchar(20) DEFAULT NULL COMMENT '手机号',
    `email` varchar(100) DEFAULT NULL COMMENT '邮箱',
    `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态：0-禁用，1-启用',
    `last_login_at` datetime DEFAULT NULL COMMENT '最后登录时间',
    `last_login_ip` varchar(50) DEFAULT NULL COMMENT '最后登录IP',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='管理员表';

INSERT INTO `admin` (`username`, `password`, `nickname`, `phone`, `email`, `status`) VALUES
('admin', '$2a$10$I1yQg3N1nEX8NGLpYXS7fu2lNUhVEy./s0xFtN/smBknKzdnPvRXW', '超级管理员', '13800138000', 'admin@mall-tenant.com', 1);

CREATE TABLE IF NOT EXISTS `tenant` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `tenant_id` varchar(32) NOT NULL COMMENT '商户唯一ID（系统自动生成）',
    `shop_name` varchar(100) NOT NULL COMMENT '店铺名称',
    `shop_status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '店铺状态：0-禁用，1-启用',
    `valid_from` date NOT NULL COMMENT '有效期开始日期',
    `valid_to` date NOT NULL COMMENT '有效期结束日期',
    `contact_name` varchar(50) NOT NULL COMMENT '联系人姓名',
    `contact_phone` varchar(20) NOT NULL COMMENT '联系人电话',
    `contact_email` varchar(100) DEFAULT NULL COMMENT '联系人邮箱',
    `shop_address` varchar(255) DEFAULT NULL COMMENT '店铺地址',
    `business_license` varchar(50) DEFAULT NULL COMMENT '营业执照编号',
    `shop_logo` varchar(255) DEFAULT NULL COMMENT '店铺Logo URL',
    `description` text COMMENT '店铺描述',
    `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '记录状态：0-删除，1-正常',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_tenant_id` (`tenant_id`),
    KEY `idx_shop_status` (`shop_status`),
    KEY `idx_valid_date` (`valid_from`, `valid_to`),
    KEY `idx_contact_phone` (`contact_phone`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='商户表';

CREATE TABLE IF NOT EXISTS `tenant_id_sequence` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `prefix` varchar(10) NOT NULL DEFAULT 'MT' COMMENT 'ID前缀',
    `sequence` bigint(20) unsigned NOT NULL DEFAULT 1 COMMENT '当前序列号',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_prefix` (`prefix`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='商户ID序列号表';

INSERT INTO `tenant_id_sequence` (`prefix`, `sequence`) VALUES ('MT', 1);
