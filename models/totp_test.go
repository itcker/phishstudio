package models

import (
	"gopkg.in/check.v1"
)

// TestTOTPRoundtrip 密钥生成 → 计算当前码 → 校验通过；错误码拒绝
func (s *ModelsSuite) TestTOTPRoundtrip(c *check.C) {
	secret, err := GenerateTOTPSecret()
	c.Assert(err, check.Equals, nil)
	code, err := totpCodeAt(secret, uint64(nowUTCSec()/30))
	c.Assert(err, check.Equals, nil)
	c.Assert(VerifyTOTP(secret, code), check.Equals, true)
	c.Assert(VerifyTOTP(secret, "000000"), check.Equals, false)
	c.Assert(VerifyTOTP("", code), check.Equals, false)
}

// TestTOTPAuthURI otpauth 链接包含密钥与签发方
func (s *ModelsSuite) TestTOTPAuthURI(c *check.C) {
	uri := TOTPAuthURI("ABC234", "admin", "PhishStudio")
	c.Assert(indexOf(uri, "otpauth://totp/") == 0, check.Equals, true)
	c.Assert(len(uri) > 30, check.Equals, true)
	c.Assert(indexOf(uri, "secret=ABC234") >= 0, check.Equals, true)
}

func nowUTCSec() int64 { return timeNowUnix() }

func timeNowUnix() int64 { return timeNow().Unix() }

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
