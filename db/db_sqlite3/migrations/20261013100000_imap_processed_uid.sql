-- +goose Up
-- IMAP 监控的已处理水位：记录监控文件夹内已处理到的最大邮件 UID。
-- 原逻辑只搜未读邮件，用户"先打开再举报"（最常见行为）的已读邮件
-- 永远漏记；改为按 UID 增量拉取全量邮件后，需要持久化水位防止
-- 跨轮询/重启重复处理。
ALTER TABLE "imap" ADD COLUMN "processed_uid" integer NOT NULL DEFAULT 0;

-- +goose Down
-- SQLite 3.35 之前不支持 DROP COLUMN，回滚需重建整表，代价大于收益
SELECT 1;
