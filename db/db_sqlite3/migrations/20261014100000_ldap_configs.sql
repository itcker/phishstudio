-- +goose Up
-- LDAP/AD 通讯录对接配置：每用户一行（照 imap 表模式）。
-- 用于从企业目录服务同步员工到目标组（按部门自动建组）。
CREATE TABLE IF NOT EXISTS "ldap_configs" (
    "id" integer primary key autoincrement,
    "user_id" integer NOT NULL,
    "host" varchar(255) NOT NULL DEFAULT '',
    "port" integer NOT NULL DEFAULT 389,
    "encryption" varchar(16) NOT NULL DEFAULT 'starttls',
    "skip_verify" bool NOT NULL DEFAULT 0,
    "bind_dn" varchar(255) NOT NULL DEFAULT '',
    "bind_pass" varchar(255) NOT NULL DEFAULT '',
    "base_dn" varchar(255) NOT NULL DEFAULT '',
    "filter" varchar(255) NOT NULL DEFAULT '(objectClass=person)',
    "attr_email" varchar(64) NOT NULL DEFAULT 'mail',
    "attr_name" varchar(64) NOT NULL DEFAULT 'displayName',
    "attr_dept" varchar(64) NOT NULL DEFAULT 'department',
    "attr_title" varchar(64) NOT NULL DEFAULT 'title',
    "group_prefix" varchar(64) NOT NULL DEFAULT 'AD',
    "last_sync_time" datetime,
    "last_sync_count" integer NOT NULL DEFAULT 0,
    "modified_date" datetime
);

-- +goose Down
-- SQL in section 'Down' is executed when this migration is rolled back
DROP TABLE IF EXISTS "ldap_configs";
