package models

import (
	"errors"
	"net"
	"testing"
)

func TestReverseIP(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"1.2.3.4", "4.3.2.1"},
		{"192.168.0.1", "1.0.168.192"},
		{"0.0.0.0", "0.0.0.0"},
	}
	for _, c := range cases {
		got := reverseIP(net.ParseIP(c.in))
		if got != c.want {
			t.Fatalf("reverseIP(%s) = %s，期望 %s", c.in, got, c.want)
		}
	}
	// IPv6 半字节展开反转（::1 → 1.0.0...0 共 32 段）
	v6 := reverseIP(net.ParseIP("::1"))
	if v6 != "1.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0" {
		t.Fatalf("IPv6 反转结果异常: %s", v6)
	}
}

func TestSPFAllMechanism(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"v=spf1 include:_spf.example.com -all", "-all"},
		{"v=spf1 include:_spf.example.com ~all", "~all"},
		{"v=spf1 +all", "+all"},
		{"v=spf1 ?all", "?all"},
		{"v=spf1 include:_spf.example.com", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := spfAllMechanism(c.in); got != c.want {
			t.Fatalf("spfAllMechanism(%q) = %q，期望 %q", c.in, got, c.want)
		}
	}
}

func TestDMARCPolicy(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"v=DMARC1; p=reject; rua=mailto:a@b.com", "reject"},
		{"v=DMARC1; p=Quarantine", "quarantine"},
		{"v=DMARC1; p=none", "none"},
		{"v=DMARC1; sp=reject", ""},
	}
	for _, c := range cases {
		if got := dmarcPolicy(c.in); got != c.want {
			t.Fatalf("dmarcPolicy(%q) = %q，期望 %q", c.in, got, c.want)
		}
	}
}

func TestGradeFromScore(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{100, "优"}, {85, "优"}, {84, "良"}, {70, "良"},
		{69, "中"}, {50, "中"}, {49, "差"}, {0, "差"},
	}
	for _, c := range cases {
		if got := gradeFromScore(c.in); got != c.want {
			t.Fatalf("gradeFromScore(%d) = %s，期望 %s", c.in, got, c.want)
		}
	}
}

func TestDNSUnqueryable(t *testing.T) {
	if !dnsUnqueryable(&net.DNSError{Err: "i/o timeout", Name: "a.com", IsTimeout: true}) {
		t.Fatal("查询超时应判为不可查询，不能断言无记录")
	}
	if !dnsUnqueryable(&net.DNSError{Err: "server misbehaving", Name: "a.com"}) {
		t.Fatal("SERVFAIL 应判为不可查询")
	}
	if dnsUnqueryable(&net.DNSError{Err: "no such host", Name: "a.com", IsNotFound: true}) {
		t.Fatal("NXDOMAIN 是可下结论的未命中")
	}
	if dnsUnqueryable(errors.New("lookup a.com: no such host")) {
		t.Fatal("无 DNSError 包装的 no such host 也应视为未命中")
	}
}

func TestCheckSMTPHealthBadFrom(t *testing.T) {
	// 无域名可解析时走快速失败分支，不触网
	report := CheckSMTPHealth("不是一个邮箱地址", "smtp.example.com:25")
	if len(report.Items) != 1 || report.Items[0].Status != "fail" {
		t.Fatalf("畸形发件地址应返回单项失败，实际 %+v", report.Items)
	}
	if report.Score != 0 || report.Grade != "差" {
		t.Fatalf("畸形发件地址评分应为 0/差，实际 %d/%s", report.Score, report.Grade)
	}
}

func TestCheckSMTPHealthLocalDomain(t *testing.T) {
	// .test 域名保留不会命中公网 DNS，各查询返回空 → SPF/DMARC fail，但不 panic、结构完整
	report := CheckSMTPHealth("user@nonexistent-domain-zz.test", "smtp.nonexistent-host-zz.test:25")
	if report.FromDomain != "nonexistent-domain-zz.test" {
		t.Fatalf("发件域名解析错误: %s", report.FromDomain)
	}
	found := map[string]int{}
	for _, item := range report.Items {
		found[item.Status]++
	}
	if found["fail"] < 2 {
		t.Fatalf("不可解析域名应至少 SPF/DMARC/主机解析三项 fail，实际 %+v", report.Items)
	}
	if report.Score < 0 || report.Score > 100 {
		t.Fatalf("评分越界: %d", report.Score)
	}
}
