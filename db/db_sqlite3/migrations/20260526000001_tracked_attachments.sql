
-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
CREATE TABLE IF NOT EXISTS "tracked_attachments" (
    "id" integer primary key autoincrement,
    "campaign_id" integer,
    "rid" varchar(16),
    "token" varchar(64) unique,
    "file_name" varchar(255),
    "content" text,
    "mime_type" varchar(100),
    "created_at" datetime
);

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE IF EXISTS "tracked_attachments";
