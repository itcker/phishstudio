-- +goose Up
-- 性能索引：此前除审计表外全库无二级索引，下列高频查询列全部依赖全表扫描，
-- 且 events/results/mail_logs 随活动规模持续增长。
-- - results.campaign_id：活动列表/统计/结果页的 COUNT 与 FIND（每活动 7-8 条 SQL）
-- - results.r_id：钓鱼链接跟踪与每封外发邮件的查询（语义唯一，高频点查）
-- - results.email：IMAP 退信按地址匹配已发送记录
-- - events.campaign_id：结果页时间线、统计、培训过滤
-- - events.time：仪表盘「最近事件」每 30 秒 ORDER BY time DESC 轮询
-- - mail_logs(send_date, processing)：worker 每分钟扫描到期待发邮件
-- - group_targets.group_id：组列表展开目标、组成员计数
CREATE INDEX IF NOT EXISTS "idx_results_campaign_id" ON "results" (campaign_id);
CREATE INDEX IF NOT EXISTS "idx_results_r_id" ON "results" (r_id);
CREATE INDEX IF NOT EXISTS "idx_results_email" ON "results" (email);
CREATE INDEX IF NOT EXISTS "idx_events_campaign_id" ON "events" (campaign_id);
CREATE INDEX IF NOT EXISTS "idx_events_time" ON "events" (time);
CREATE INDEX IF NOT EXISTS "idx_mail_logs_send_date_processing" ON "mail_logs" (send_date, processing);
CREATE INDEX IF NOT EXISTS "idx_group_targets_group_id" ON "group_targets" (group_id);

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP INDEX IF EXISTS "idx_results_campaign_id";
DROP INDEX IF EXISTS "idx_results_r_id";
DROP INDEX IF EXISTS "idx_results_email";
DROP INDEX IF EXISTS "idx_events_campaign_id";
DROP INDEX IF EXISTS "idx_events_time";
DROP INDEX IF EXISTS "idx_mail_logs_send_date_processing";
DROP INDEX IF EXISTS "idx_group_targets_group_id";
