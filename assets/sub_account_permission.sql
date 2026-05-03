-- 多商户商品SaaS平台 - 角色权限子账号管理表
-- 数据库: mall_tenant

USE `mall_tenant`;

-- ============================================
-- 1. 权限表 (permission)
-- 存储系统所有的菜单和接口权限
-- ============================================
CREATE TABLE IF NOT EXISTS `permission` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `permission_name` varchar(100) NOT NULL COMMENT '权限名称',
    `permission_code` varchar(100) NOT NULL COMMENT '权限代码（唯一标识）',
    `permission_type` tinyint(1) NOT NULL DEFAULT '1' COMMENT '权限类型：1-菜单，2-接口',
    `parent_id` bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT '父级权限ID，0表示顶级',
    `path` varchar(255) DEFAULT NULL COMMENT '路由路径（菜单类型使用）',
    `component` varchar(255) DEFAULT NULL COMMENT '组件路径（菜单类型使用）',
    `icon` varchar(100) DEFAULT NULL COMMENT '图标（菜单类型使用）',
    `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
    `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态：0-禁用，1-启用',
    `deleted` tinyint(1) NOT NULL DEFAULT '0' COMMENT '删除标记：0-未删除，1-已删除',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_permission_code` (`permission_code`),
    KEY `idx_parent_id` (`parent_id`),
    KEY `idx_permission_type` (`permission_type`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='权限表';

-- 初始化系统权限数据
-- 商户管理权限
INSERT INTO `permission` (`permission_name`, `permission_code`, `permission_type`, `parent_id`, `path`, `component`, `icon`, `sort`, `status`) VALUES
('商户管理', 'tenant:manage', 1, 0, '/tenant', 'Layout', 'shop', 1, 1),
('商户列表', 'tenant:list', 1, 1, '/tenant/list', 'tenant/TenantList', 'list', 1, 1),
('查看商户', 'tenant:view', 2, 2, NULL, NULL, NULL, 1, 1),
('新增商户', 'tenant:create', 2, 2, NULL, NULL, NULL, 2, 1),
('编辑商户', 'tenant:update', 2, 2, NULL, NULL, NULL, 3, 1),
('删除商户', 'tenant:delete', 2, 2, NULL, NULL, NULL, 4, 1),
('启用/禁用商户', 'tenant:status', 2, 2, NULL, NULL, NULL, 5, 1);

-- 子账号管理权限
INSERT INTO `permission` (`permission_name`, `permission_code`, `permission_type`, `parent_id`, `path`, `component`, `icon`, `sort`, `status`) VALUES
('账号管理', 'account:manage', 1, 0, '/account', 'Layout', 'user', 2, 1),
('子账号列表', 'account:list', 1, 8, '/account/sub-account', 'account/SubAccountList', 'team', 1, 1),
('查看子账号', 'account:view', 2, 9, NULL, NULL, NULL, 1, 1),
('新增子账号', 'account:create', 2, 9, NULL, NULL, NULL, 2, 1),
('编辑子账号', 'account:update', 2, 9, NULL, NULL, NULL, 3, 1),
('删除子账号', 'account:delete', 2, 9, NULL, NULL, NULL, 4, 1),
('启用/禁用子账号', 'account:status', 2, 9, NULL, NULL, NULL, 5, 1),
('分配角色', 'account:assign-role', 2, 9, NULL, NULL, NULL, 6, 1);

-- 角色管理权限
INSERT INTO `permission` (`permission_name`, `permission_code`, `permission_type`, `parent_id`, `path`, `component`, `icon`, `sort`, `status`) VALUES
('角色列表', 'role:list', 1, 8, '/account/role', 'account/RoleList', 'solution', 2, 1),
('查看角色', 'role:view', 2, 17, NULL, NULL, NULL, 1, 1),
('新增角色', 'role:create', 2, 17, NULL, NULL, NULL, 2, 1),
('编辑角色', 'role:update', 2, 17, NULL, NULL, NULL, 3, 1),
('删除角色', 'role:delete', 2, 17, NULL, NULL, NULL, 4, 1),
('分配权限', 'role:assign-permission', 2, 17, NULL, NULL, NULL, 5, 1);

-- 商品管理权限
INSERT INTO `permission` (`permission_name`, `permission_code`, `permission_type`, `parent_id`, `path`, `component`, `icon`, `sort`, `status`) VALUES
('商品管理', 'product:manage', 1, 0, '/product', 'Layout', 'shopping', 3, 1),
('商品列表', 'product:list', 1, 23, '/product/list', 'product/ProductList', 'unordered-list', 1, 1),
('查看商品', 'product:view', 2, 24, NULL, NULL, NULL, 1, 1),
('新增商品', 'product:create', 2, 24, NULL, NULL, NULL, 2, 1),
('编辑商品', 'product:update', 2, 24, NULL, NULL, NULL, 3, 1),
('删除商品', 'product:delete', 2, 24, NULL, NULL, NULL, 4, 1),
('上下架商品', 'product:status', 2, 24, NULL, NULL, NULL, 5, 1);

-- 库存管理权限
INSERT INTO `permission` (`permission_name`, `permission_code`, `permission_type`, `parent_id`, `path`, `component`, `icon`, `sort`, `status`) VALUES
('库存管理', 'inventory:manage', 1, 0, '/inventory', 'Layout', 'inbox', 4, 1),
('库存列表', 'inventory:list', 1, 30, '/inventory/list', 'inventory/InventoryList', 'database', 1, 1),
('查看库存', 'inventory:view', 2, 31, NULL, NULL, NULL, 1, 1),
('编辑库存', 'inventory:update', 2, 31, NULL, NULL, NULL, 2, 1),
('库存盘点', 'inventory:check', 2, 31, NULL, NULL, NULL, 3, 1);

-- 个人中心权限
INSERT INTO `permission` (`permission_name`, `permission_code`, `permission_type`, `parent_id`, `path`, `component`, `icon`, `sort`, `status`) VALUES
('个人中心', 'profile:manage', 1, 0, '/profile', 'Layout', 'user', 5, 1),
('个人信息', 'profile:info', 1, 36, '/profile/info', 'profile/ProfileInfo', 'info-circle', 1, 1),
('修改密码', 'profile:password', 1, 36, '/profile/password', 'profile/UpdatePassword', 'key', 2, 1),
('查看个人信息', 'profile:view', 2, 37, NULL, NULL, NULL, 1, 1),
('编辑个人信息', 'profile:update', 2, 37, NULL, NULL, NULL, 2, 1),
('修改密码', 'profile:update-password', 2, 38, NULL, NULL, NULL, 1, 1);

-- ============================================
-- 2. 角色表 (role)
-- 存储商户自定义的角色，每个商户可以创建自己的角色
-- ============================================
CREATE TABLE IF NOT EXISTS `role` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `tenant_id` varchar(32) NOT NULL COMMENT '商户ID，平台角色为空字符串',
    `role_name` varchar(100) NOT NULL COMMENT '角色名称',
    `role_code` varchar(100) NOT NULL COMMENT '角色代码（商户内唯一）',
    `description` varchar(255) DEFAULT NULL COMMENT '角色描述',
    `is_system` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否系统内置角色：0-否，1-是（系统内置角色不可删除）',
    `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态：0-禁用，1-启用',
    `deleted` tinyint(1) NOT NULL DEFAULT '0' COMMENT '删除标记：0-未删除，1-已删除',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_tenant_id` (`tenant_id`),
    KEY `idx_role_code` (`role_code`),
    KEY `idx_status` (`status`),
    KEY `idx_is_system` (`is_system`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色表';

-- 初始化平台管理员角色（tenant_id 为空表示平台角色）
INSERT INTO `role` (`tenant_id`, `role_name`, `role_code`, `description`, `is_system`, `status`) VALUES
('', '平台超级管理员', 'PLATFORM_SUPER_ADMIN', '平台超级管理员，拥有所有权限', 1, 1);

-- ============================================
-- 3. 角色权限关联表 (role_permission)
-- 角色与权限的多对多关系
-- ============================================
CREATE TABLE IF NOT EXISTS `role_permission` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `role_id` bigint(20) unsigned NOT NULL COMMENT '角色ID',
    `permission_id` bigint(20) unsigned NOT NULL COMMENT '权限ID',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_role_permission` (`role_id`, `permission_id`),
    KEY `idx_role_id` (`role_id`),
    KEY `idx_permission_id` (`permission_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色权限关联表';

-- 为平台超级管理员分配所有权限
INSERT INTO `role_permission` (`role_id`, `permission_id`)
SELECT 1, `id` FROM `permission` WHERE `deleted` = 0;

-- ============================================
-- 4. 子账号表 (sub_account)
-- 存储商户的子账号，每个子账号属于一个商户
-- ============================================
CREATE TABLE IF NOT EXISTS `sub_account` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `tenant_id` varchar(32) NOT NULL COMMENT '商户ID',
    `username` varchar(50) NOT NULL COMMENT '用户名（商户内唯一）',
    `password` varchar(255) NOT NULL COMMENT '密码（加密存储）',
    `nickname` varchar(50) DEFAULT NULL COMMENT '昵称',
    `avatar` varchar(255) DEFAULT NULL COMMENT '头像URL',
    `phone` varchar(20) DEFAULT NULL COMMENT '手机号',
    `email` varchar(100) DEFAULT NULL COMMENT '邮箱',
    `role_id` bigint(20) unsigned DEFAULT NULL COMMENT '角色ID',
    `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态：0-禁用，1-启用',
    `last_login_at` datetime DEFAULT NULL COMMENT '最后登录时间',
    `last_login_ip` varchar(50) DEFAULT NULL COMMENT '最后登录IP',
    `deleted` tinyint(1) NOT NULL DEFAULT '0' COMMENT '删除标记：0-未删除，1-已删除',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_tenant_username` (`tenant_id`, `username`),
    KEY `idx_tenant_id` (`tenant_id`),
    KEY `idx_role_id` (`role_id`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='子账号表';

-- ============================================
-- 修改原有 admin 表，添加 role_id 字段
-- ============================================
ALTER TABLE `admin` ADD COLUMN `role_id` bigint(20) unsigned DEFAULT NULL COMMENT '角色ID' AFTER `email`;
ALTER TABLE `admin` ADD KEY `idx_role_id` (`role_id`);

-- 更新平台管理员的角色
UPDATE `admin` SET `role_id` = 1 WHERE `username` = 'admin';

-- ============================================
-- 商户登录入口配置表 (tenant_login_config)
-- 用于存储商户独立登录入口的配置
-- ============================================
CREATE TABLE IF NOT EXISTS `tenant_login_config` (
    `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `tenant_id` varchar(32) NOT NULL COMMENT '商户ID',
    `login_domain` varchar(255) DEFAULT NULL COMMENT '独立登录域名',
    `login_logo` varchar(255) DEFAULT NULL COMMENT '登录页Logo',
    `login_background` varchar(255) DEFAULT NULL COMMENT '登录页背景图',
    `shop_name_display` varchar(100) DEFAULT NULL COMMENT '登录页显示的店铺名称',
    `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态：0-禁用，1-启用',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_tenant_id` (`tenant_id`),
    UNIQUE KEY `uk_login_domain` (`login_domain`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='商户登录入口配置表';
