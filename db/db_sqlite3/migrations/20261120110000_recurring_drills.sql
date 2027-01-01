-- +goose Up
-- 周期演练自动备稿：到期自动创建 Created 草稿活动（不发送——发送永远需要
-- 管理员在活动列表人工 ▶ 启动，守住对外发信的人工闸门）。
CREATE TABLE IF NOT EXISTS "recurring_drills" (
    "id" integer primary key autoincrement,
    "user_id" integer NOT NULL DEFAULT 1,
    "name" varchar(255) NOT NULL DEFAULT '',
    "group_id" integer NOT NULL,
    "template_id" integer NOT NULL,
    "page_id" integer NOT NULL,
    "smtp_id" integer NOT NULL,
    "launch_url" varchar(500) NOT NULL DEFAULT '',
    "interval_days" integer NOT NULL DEFAULT 90,
    "next_run" datetime,
    "last_run" datetime,
    "enabled" bool NOT NULL DEFAULT 1,
    "created_date" datetime
);

-- +goose Down
DROP TABLE IF EXISTS "recurring_drills";
