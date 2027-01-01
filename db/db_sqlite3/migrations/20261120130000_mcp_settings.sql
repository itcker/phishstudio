-- +goose Up
-- MCP 服务治理：专用密钥、单工具开关、速率配额（系统管理页「MCP 服务」配置）。
CREATE TABLE IF NOT EXISTS "mcp_settings" (
    "id" integer primary key autoincrement,
    "user_id" integer NOT NULL DEFAULT 1,
    "api_key" varchar(128) NOT NULL DEFAULT '',
    "tools_enabled" TEXT NOT NULL DEFAULT '{}',
    "rate_per_min" integer NOT NULL DEFAULT 60,
    "enabled" bool NOT NULL DEFAULT 1,
    "modified_date" datetime
);

-- +goose Down
DROP TABLE IF EXISTS "mcp_settings";
