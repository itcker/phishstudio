-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
CREATE TABLE IF NOT EXISTS "audit_entries" (
    "id" integer primary key autoincrement,
    "created_date" datetime,
    "username" varchar(255),
    "source" varchar(32),
    "action" varchar(64),
    "target_type" varchar(64),
    "target_name" varchar(255),
    "detail" text,
    "ip_address" varchar(64),
    "user_agent" varchar(512)
);
CREATE INDEX IF NOT EXISTS "idx_audit_entries_created_date" ON "audit_entries" (created_date);

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE IF EXISTS "audit_entries";
