-- +goose Up
-- 定时报告配置：按周期自动生成管理层报告并发送邮件。
CREATE TABLE IF NOT EXISTS "report_schedules" (
    "id" integer primary key autoincrement,
    "user_id" integer NOT NULL,
    "smtp_id" integer NOT NULL,
    "recipients" varchar(1000) NOT NULL DEFAULT '',
    "frequency" varchar(16) NOT NULL DEFAULT 'monthly',
    "enabled" bool NOT NULL DEFAULT 0,
    "last_sent" datetime,
    "modified_date" datetime
);

-- +goose Down
DROP TABLE IF EXISTS "report_schedules";
