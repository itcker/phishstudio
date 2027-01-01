
-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
ALTER TABLE webhooks ADD COLUMN type varchar(50) default 'generic';
ALTER TABLE webhooks ADD COLUMN extra_config text;

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
