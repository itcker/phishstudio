-- +goose Up
-- 弱口令整改跟踪：按目标邮箱维度记录凭据报表中弱口令的处置进度。
-- 状态机：pending（默认未处理）→ notified（已通知本人/部门）→ fixed（已整改复验）。
CREATE TABLE IF NOT EXISTS "credential_remediation" (
    "id" integer primary key autoincrement,
    "email" varchar(255) NOT NULL,
    "status" varchar(16) NOT NULL DEFAULT 'pending',
    "note" varchar(500) NOT NULL DEFAULT '',
    "updated_by" varchar(128) NOT NULL DEFAULT '',
    "updated_date" datetime
);
CREATE UNIQUE INDEX IF NOT EXISTS "idx_credential_remediation_email" ON "credential_remediation"("email");

-- +goose Down
DROP TABLE IF EXISTS "credential_remediation";
