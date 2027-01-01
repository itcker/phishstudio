package api

import (
	"strings"
	"testing"

	"github.com/gophish/gophish/models"
)

func TestAuditSource(t *testing.T) {
	cases := []struct {
		ua   string
		want string
	}{
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120", "Web"},
		{"Go-http-client/1.1", "API"},
		{"curl/8.0", "API"},
		{"", "API"},
	}
	for _, c := range cases {
		if got := auditSource(c.ua); got != c.want {
			t.Fatalf("auditSource(%q) = %q，期望 %q", c.ua, got, c.want)
		}
	}
}

func TestTruncateRunes(t *testing.T) {
	long := strings.Repeat("测", 300)
	got := truncateRunes(long, 250)
	if got != strings.Repeat("测", 250)+"…" {
		t.Fatalf("截断中文应按字符数，得到长度 %d", len([]rune(got)))
	}
	if got := truncateRunes("短文本", 250); got != "短文本" {
		t.Fatalf("短文本不应截断: %q", got)
	}
}

func TestTranslateAuditCampaignStatus(t *testing.T) {
	if translateAuditCampaignStatus(models.CampaignCreated) != "草稿（未发信）" {
		t.Fatal("草稿状态翻译缺失")
	}
	if translateAuditCampaignStatus("别的") != "别的" {
		t.Fatal("未知状态应原样返回")
	}
}
