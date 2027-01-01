
-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
CREATE TABLE IF NOT EXISTS "training_pages" (
    "id" integer primary key autoincrement,
    "user_id" integer,
    "name" varchar(255),
    "html" text,
    "quiz_json" text,
    "modified_date" datetime
);

ALTER TABLE pages ADD COLUMN training_page_id integer default 0;

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE IF EXISTS "training_pages";
