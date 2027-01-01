package models

import (
	"testing"
)

// TestPasswordStrength 验证四档强度口径的代表样例。
func TestPasswordStrength(t *testing.T) {
	cases := []struct {
		password string
		want     int
	}{
		{"123456", 0},       // 常见弱密码
		{"1qaz2wsx", 0},     // 键盘序列
		{"13800138000", 1},  // 纯数字 11 位：不判弱（仅 ≤8 位判弱），单一类别 → 一般
		{"13800138", 0},     // 纯数字且 8 位 → 弱
		{"abc", 0},          // 过短
		{"abcde7fgh2", 1},   // 两类 10 位、无键盘窗口 → 一般
		{"Abc7dEf9g", 2},    // 三类 9 位 → 良好
		{"Xk9#mf2Pq7Lz", 3}, // 四类 12 位、无序列 → 强
		{"Abcdefg12345", 0}, // 含顺序数字段 1234 → 键盘序列判弱
		{"", 0},
	}
	for _, c := range cases {
		if got := PasswordStrength(c.password); got != c.want {
			t.Errorf("PasswordStrength(%q) = %d, want %d", c.password, got, c.want)
		}
	}
}

// TestDetectPatterns 验证各风险模式的识别。
func TestDetectPatterns(t *testing.T) {
	if p := DetectPatterns("13800138000", "", ""); !contains(p, "numeric_only") {
		t.Errorf("纯数字未识别: %v", p)
	}
	if p := DetectPatterns("123456", "", ""); !contains(p, "common_weak") {
		t.Errorf("常见弱密码未识别: %v", p)
	}
	if p := DetectPatterns("1qaz2wsx", "", ""); !contains(p, "keyboard_seq") {
		t.Errorf("键盘序列未识别: %v", p)
	}
	if p := DetectPatterns("zhangwei2026", "", "zhang.wei@corp-demo.cn"); !contains(p, "name_related") {
		t.Errorf("含姓名拼音未识别: %v", p)
	}
	if p := DetectPatterns("zhang.wei@corp-demo.cn", "zhang.wei@corp-demo.cn", "zhang.wei@corp-demo.cn"); !contains(p, "same_as_user") {
		t.Errorf("与账号相同未识别: %v", p)
	}
	if p := DetectPatterns("Xk9#mf2Pq", "", ""); len(p) != 0 {
		t.Errorf("强密码不应有风险模式: %v", p)
	}
}

// TestParseSubmitPayload 兼容原版（值为数组）与本平台（值为字符串）两种 payload 形态。
func TestParseSubmitPayload(t *testing.T) {
	legacy := `{"payload":{"password":["cccccc"],"rid":["htUvrWo"],"username":["cccccc"]},"browser":{"address":"203.0.113.10"}}`
	user, pass, ip := parseSubmitPayload(legacy)
	if user != "cccccc" || pass != "cccccc" || ip != "203.0.113.10" {
		t.Errorf("原版数组形态解析错误: user=%q pass=%q ip=%q", user, pass, ip)
	}

	modern := `{"payload":{"username":"gaoxiang@corp-demo.cn","password":"P@ssw0rd2026"},"browser":{"name":"Chrome"}}`
	user, pass, ip = parseSubmitPayload(modern)
	if user != "gaoxiang@corp-demo.cn" || pass != "P@ssw0rd2026" || ip != "" {
		t.Errorf("平台字符串形态解析错误: user=%q pass=%q ip=%q", user, pass, ip)
	}

	// 非凭据提交（无账号密码字段）应返回空
	none := `{"payload":{"rid":["abc"]},"browser":{}}`
	if user, pass, _ = parseSubmitPayload(none); user != "" || pass != "" {
		t.Errorf("无凭据 payload 应返回空: user=%q pass=%q", user, pass)
	}
}

func contains(list []string, key string) bool {
	for _, item := range list {
		if item == key {
			return true
		}
	}
	return false
}
