-- 更新管理员密码为 admin123
-- 如果数据库中的密码哈希无效，请执行此脚本

USE `mall_tenant`;

UPDATE `admin` 
SET `password` = '$2a$10$I1yQg3N1nEX8NGLpYXS7fu2lNUhVEy./s0xFtN/smBknKzdnPvRXW'
WHERE `username` = 'admin';

SELECT '密码已更新为: admin123' AS message;
