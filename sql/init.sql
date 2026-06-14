-- 设备参数管控平台
CREATE DATABASE IF NOT EXISTS `device_param_hub` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
USE `device_param_hub`;

-- 参数表
CREATE TABLE IF NOT EXISTS `params` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `device_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '设备ID',
    `name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '参数名',
    `label` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '参数标签(中文描述)',
    `value` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '参数值',
    `value_type` VARCHAR(32) NOT NULL DEFAULT 'string' COMMENT '值类型: string/int/float/bool',
    `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (`id`),
    INDEX `idx_device_id` (`device_id`),
    UNIQUE INDEX `uk_device_name` (`device_id`, `name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备参数表';

-- 下发日志表
CREATE TABLE IF NOT EXISTS `send_logs` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `device_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '设备ID',
    `msg_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '消息ID',
    `status` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '状态: success/timeout/rejected',
    `detail` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '详情',
    `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (`id`),
    INDEX `idx_device_id` (`device_id`),
    INDEX `idx_msg_id` (`msg_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='参数下发日志';
