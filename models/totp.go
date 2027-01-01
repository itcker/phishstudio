package models

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"time"
)

// TOTP 双因素认证（RFC 6238，纯标准库实现，无外部依赖）：
// 30 秒窗口、6 位数字、±1 窗口容差，兼容 Google/Microsoft Authenticator 等。

// ErrTOTPCodeInvalid 动态口令错误
var ErrTOTPCodeInvalid = errors.New("动态口令错误或已过期")

// GenerateTOTPSecret 生成 20 字节随机密钥（base32 编码，无填充）。
func GenerateTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

// TOTPAuthURI 生成验证器可识别的 otpauth:// 链接。
func TOTPAuthURI(secret, account, issuer string) string {
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30",
		url.PathEscape(issuer), url.PathEscape(account), secret, url.PathEscape(issuer))
}

// totpCodeAt 计算 counter 时点的 6 位码。
func totpCodeAt(secret string, counter uint64) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha1.New, key)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0F
	code := (binary.BigEndian.Uint32(sum[off:off+4]) & 0x7FFFFFFF) % 1000000
	return fmt.Sprintf("%06d", code), nil
}

// VerifyTOTP 校验动态口令（当前窗口 ±1）。
func VerifyTOTP(secret, code string) bool {
	if len(code) != 6 || secret == "" {
		return false
	}
	now := uint64(time.Now().Unix()) / 30
	for _, w := range []uint64{now, now - 1, now + 1} {
		want, err := totpCodeAt(secret, w)
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

// SetUserTOTPSecret 保存（未启用的）TOTP 密钥。
func SetUserTOTPSecret(id int64, secret string) error {
	return db.Model(&User{}).Where("id=?", id).
		Updates(map[string]interface{}{"totp_secret": secret, "totp_enabled": false}).Error
}

// EnableUserTOTP 验证首个动态口令并启用。
func EnableUserTOTP(id int64, code string) error {
	u, err := GetUser(id)
	if err != nil {
		return err
	}
	if u.TOTPSecret == "" {
		return errors.New("请先生成动态口令密钥")
	}
	if !VerifyTOTP(u.TOTPSecret, code) {
		return ErrTOTPCodeInvalid
	}
	return db.Model(&User{}).Where("id=?", id).
		Update("totp_enabled", true).Error
}

// DisableUserTOTP 关闭双因素（需校验一个有效动态口令）。
func DisableUserTOTP(id int64, code string) error {
	u, err := GetUser(id)
	if err != nil {
		return err
	}
	if !u.TOTPEnabled {
		return nil
	}
	if !VerifyTOTP(u.TOTPSecret, code) {
		return ErrTOTPCodeInvalid
	}
	return db.Model(&User{}).Where("id=?", id).
		Updates(map[string]interface{}{"totp_enabled": false, "totp_secret": ""}).Error
}
