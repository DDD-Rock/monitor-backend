-- 超级祈祷模式按账号单独授权，已有账号与新注册账号默认不开通。
ALTER TABLE `users`
    ADD COLUMN `super_prayer_mode_enabled` TINYINT UNSIGNED NOT NULL DEFAULT 0 AFTER `taunt_mode_enabled`;
