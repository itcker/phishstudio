-- +goose Up
-- TOTP 双因素认证：管理端登录支持动态口令（Google/Microsoft Authenticator 等）。
ALTER TABLE "users" ADD COLUMN "totp_secret" varchar(128) NOT NULL DEFAULT '';
ALTER TABLE "users" ADD COLUMN "totp_enabled" bool NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE "users" DROP COLUMN "totp_secret";
ALTER TABLE "users" DROP COLUMN "totp_enabled";
