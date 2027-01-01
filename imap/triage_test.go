package imap

import (
	"strings"
	"testing"
	"time"

	"github.com/gophish/gophish/emlcheck"
	"github.com/jordan-wright/email"
)

func newReportedEmail(subject, from, msgID string) *email.Email {
	em := email.NewEmail()
	em.Subject = subject
	em.From = from
	em.To = []string{"employee@corp.cn"}
	em.Text = []byte("请点击 http://evil.example.com/verify 验证账号")
	if msgID != "" {
		em.Headers.Set("Message-Id", msgID)
	}
	return em
}

// 节流：同一封邮件窗口期内只告警一次，过期后恢复
func TestShouldTriageAlertThrottle(t *testing.T) {
	now := time.Now()
	if !shouldTriageAlert("k1", now) {
		t.Error("首次出现应放行")
	}
	if shouldTriageAlert("k1", now.Add(time.Minute)) {
		t.Error("窗口期内重复出现应拦截")
	}
	if !shouldTriageAlert("k2", now) {
		t.Error("不同邮件互不影响")
	}
	if !shouldTriageAlert("k1", now.Add(triageAlertWindow+time.Second)) {
		t.Error("超过窗口期应恢复告警")
	}
}

// triageKey：优先 Message-ID，缺失时退化为 发件人+主题
func TestTriageKey(t *testing.T) {
	a := newReportedEmail("攻击", "boss@evil.com", "<abc@evil.com>")
	b := newReportedEmail("攻击", "boss@evil.com", "<abc@evil.com>")
	if triageKey(a) != triageKey(b) {
		t.Error("同 Message-ID 应同 key")
	}
	c := newReportedEmail("攻击", "boss@evil.com", "")
	if triageKey(c) != triageKey(newReportedEmail("攻击", "boss@evil.com", "")) {
		t.Error("无 Message-ID 时 发件人+主题 应同 key")
	}
	if triageKey(c) == triageKey(newReportedEmail("攻击2", "boss@evil.com", "")) {
		t.Error("不同主题应不同 key")
	}
}

// 告警文案：核心要素齐全，低分邮件要提示可能误报
func TestFormatTriageAlert(t *testing.T) {
	em := newReportedEmail("紧急！账号将被冻结", "security@qq-verify.example.com", "<x@y>")
	rep := &emlcheck.Report{
		Score: 82,
		Level: "严重",
		Signals: []emlcheck.Signal{
			{Label: "SPF 验证失败（发件 IP 未授权）", Points: 25},
			{Label: "仿冒知名品牌「腾讯/QQ 邮箱」", Points: 12},
		},
		Links: []emlcheck.Link{{URL: "http://192.168.1.5:8080/verify"}},
	}
	title, content := formatTriageAlert(em, rep)
	if !strings.Contains(title, "疑似真实钓鱼") {
		t.Errorf("标题缺少告警字样: %q", title)
	}
	for _, want := range []string{
		"紧急！账号将被冻结", "security@qq-verify.example.com",
		"82 分", "SPF 验证失败", "http://192.168.1.5:8080/verify",
		"邮件分析",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("告警文案缺少要素 %q:\n%s", want, content)
		}
	}

	// 低分邮件：提示可能误报，不带处置强语气
	repLow := &emlcheck.Report{Score: 10, Level: "低危"}
	_, low := formatTriageAlert(em, repLow)
	if !strings.Contains(low, "误报") {
		t.Errorf("低分告警应包含误报提示:\n%s", low)
	}
}
