package emlcheck

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// 完整钓鱼样本：认证三连失败 + 仿冒品牌 + 回复劫持 + IP 直链 +
// 文字链接不符 + 密码框 + 双扩展名附件 + 紧迫话术（正文走 base64）
func phishingEML() string {
	html := `<html><body><p>尊敬的用户：紧急！您的账号将被冻结，请立即验证身份。</p>` +
		`<a href="http://192.168.1.5:8080/verify?id=1">http://mail.qq.com/security/verify</a>` +
		`<form><input type="password" name="pwd"></form></body></html>`
	att := base64.StdEncoding.EncodeToString([]byte("MZ fake exe content"))
	return strings.Join([]string{
		"Return-Path: <bounce@mail.sender-xyz.com>",
		"Authentication-Results: mx.example.com; spf=fail (sender IP is 203.0.113.9)",
		"\tsmtp.mailfrom=sender-xyz.com; dkim=fail (body hash mismatch);",
		"\tdmarc=fail action=quarantine",
		fmt.Sprintf("From: =?UTF-8?B?%s?=<security@qq-verify.example.com>", base64.StdEncoding.EncodeToString([]byte("腾讯企业邮箱"))),
		"Reply-To: recovery@other-domain.net",
		"To: victim@corp.cn",
		fmt.Sprintf("Subject: =?UTF-8?B?%s?=", base64.StdEncoding.EncodeToString([]byte("紧急！您的账号将被冻结"))),
		"Date: Mon, 28 Sep 2026 10:00:00 +0800",
		"Message-ID: <abc@sender-xyz.com>",
		"MIME-Version: 1.0",
		`Content-Type: multipart/mixed; boundary="BOUND"`,
		"",
		"--BOUND",
		"Content-Type: text/html; charset=utf-8",
		"Content-Transfer-Encoding: base64",
		"",
		base64.StdEncoding.EncodeToString([]byte(html)),
		"--BOUND",
		`Content-Type: application/x-msdownload; name="工资条.pdf.exe"`,
		"Content-Transfer-Encoding: base64",
		`Content-Disposition: attachment; filename="工资条.pdf.exe"`,
		"",
		att,
		"--BOUND--",
		"",
	}, "\r\n")
}

func TestAnalyzePhishingSample(t *testing.T) {
	rep, err := Analyze([]byte(phishingEML()), nil)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if rep.FromDomain != "qq-verify.example.com" {
		t.Errorf("FromDomain = %q", rep.FromDomain)
	}
	if rep.Auth.SPF != "fail" || rep.Auth.DKIM != "fail" || rep.Auth.DMARC != "fail" {
		t.Errorf("认证结果 = %+v", rep.Auth)
	}
	if rep.FromDisplay != "腾讯企业邮箱" {
		t.Errorf("显示名解码错误: %q", rep.FromDisplay)
	}
	if !strings.Contains(rep.Subject, "账号将被冻结") {
		t.Errorf("主题解码错误: %q", rep.Subject)
	}
	// base64 正文必须被解开
	if !strings.Contains(rep.HTMLBody, "mail.qq.com") {
		t.Errorf("base64 正文未解码: %q", rep.HTMLBody)
	}
	// 链接打标
	foundIP, foundMismatch, foundPort := false, false, false
	for _, l := range rep.Links {
		for _, f := range l.Flags {
			if f == "IP 直链" {
				foundIP = true
			}
			if f == "文字与链接不符" {
				foundMismatch = true
			}
			if strings.HasPrefix(f, "非常规端口") {
				foundPort = true
			}
		}
	}
	if !foundIP || !foundMismatch || !foundPort {
		t.Errorf("链接标缺失 ip=%v mismatch=%v port=%v links=%+v", foundIP, foundMismatch, foundPort, rep.Links)
	}
	// 附件：高危类型 + 双重扩展名，且 base64 解码后尺寸正确
	if len(rep.Attachments) != 1 {
		t.Fatalf("附件数 = %d", len(rep.Attachments))
	}
	if rep.Attachments[0].Size != int64(len("MZ fake exe content")) {
		t.Errorf("附件尺寸 = %d（base64 未解码计数）", rep.Attachments[0].Size)
	}
	hasDanger, hasDouble := false, false
	for _, f := range rep.Attachments[0].Flags {
		if f == "高危可执行类型" {
			hasDanger = true
		}
		if strings.HasPrefix(f, "双重扩展名") {
			hasDouble = true
		}
	}
	if !hasDanger || !hasDouble {
		t.Errorf("附件标缺失 danger=%v double=%v flags=%v", hasDanger, hasDouble, rep.Attachments[0].Flags)
	}
	if rep.Score < 80 {
		t.Errorf("风险分过低: %d（signals=%+v）", rep.Score, rep.Signals)
	}
	if rep.Level != "严重" {
		t.Errorf("Level = %q, 期望 严重（score=%d）", rep.Level, rep.Score)
	}
	// 评分明细里的关键信号
	labels := ""
	for _, s := range rep.Signals {
		labels += s.Label + ";"
	}
	for _, want := range []string{"SPF 验证失败", "仿冒知名品牌", "Reply-To 与发件域不一致", "链接使用裸 IP", "文字与实际跳转不符", "密码输入框", "高危可执行附件", "双重扩展名"} {
		if !strings.Contains(labels, want) {
			t.Errorf("评分明细缺少信号: %q（实际: %s）", want, labels)
		}
	}
}

func TestAnalyzeCleanSample(t *testing.T) {
	eml := strings.Join([]string{
		"From: 张三 <zhangsan@example.com>",
		"To: lisi@example.com",
		"Subject: 会议纪要",
		"Date: Mon, 28 Sep 2026 09:00:00 +0800",
		"Message-ID: <clean@example.com>",
		"Content-Type: text/plain; charset=utf-8",
		"",
		"你好，以下是本周例会纪要，请查收。",
	}, "\r\n")
	rep, err := Analyze([]byte(eml), nil)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if rep.Score >= 25 {
		t.Errorf("干净邮件风险分过高: %d（signals=%+v）", rep.Score, rep.Signals)
	}
	if rep.Level != "低危" {
		t.Errorf("Level = %q", rep.Level)
	}
	if len(rep.Links) != 0 || len(rep.Attachments) != 0 {
		t.Errorf("不应有链接/附件: %+v %+v", rep.Links, rep.Attachments)
	}
	if !strings.Contains(rep.TextBody, "例会纪要") {
		t.Errorf("纯文本正文缺失: %q", rep.TextBody)
	}
}

func TestPlatformMatchAndRID(t *testing.T) {
	html := `<a href="http://phish.local/?rid=abc123">点击查看</a> <a href="http://phish.local/reset?x=1">重置</a>`
	eml := strings.Join([]string{
		"From: test@example.com",
		"Subject: test",
		"Content-Type: text/html; charset=utf-8",
		"",
		html,
	}, "\r\n")
	camps := []CampaignRef{{Name: "演练A", URL: "http://phish.local/"}, {Name: "演练B", URL: "https://other.example.com/"}}
	rep, err := Analyze([]byte(eml), camps)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(rep.PlatformMatches) != 1 || rep.PlatformMatches[0] != "演练A" {
		t.Errorf("平台匹配 = %v", rep.PlatformMatches)
	}
	if len(rep.RIDs) != 1 || rep.RIDs[0] != "abc123" {
		t.Errorf("RID 提取 = %v", rep.RIDs)
	}
}

func TestReceivedHops(t *testing.T) {
	eml := strings.Join([]string{
		"From: a@b.c",
		"Subject: t",
		"Received: from mx1.sender.com (mx1.sender.com [203.0.113.4]) by mx.corp.cn with ESMTP id X1; Mon, 28 Sep 2026 10:00:01 +0800",
		"Received: from gw.internal (unknown [10.0.0.1]) by mx1.sender.com with SMTP id X0; Mon, 28 Sep 2026 09:59:58 +0800",
		"Content-Type: text/plain",
		"",
		"hi",
	}, "\r\n")
	rep, err := Analyze([]byte(eml), nil)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(rep.Hops) != 2 {
		t.Fatalf("中继跳数 = %d", len(rep.Hops))
	}
	h0 := rep.Hops[0]
	if h0.From != "mx1.sender.com" || h0.By != "mx.corp.cn" || h0.With != "ESMTP" {
		t.Errorf("第一跳解析错误: %+v", h0)
	}
	if !strings.Contains(h0.Date, "28 Sep 2026 10:00:01") {
		t.Errorf("时间解析错误: %q", h0.Date)
	}
	if rep.Hops[1].By != "mx1.sender.com" {
		t.Errorf("第二跳解析错误: %+v", rep.Hops[1])
	}
}

func TestDecodeChineseSubject(t *testing.T) {
	gb, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("会议通知"))
	eml := strings.Join([]string{
		"From: a@b.c",
		"Subject: =?gb2312?B?" + base64.StdEncoding.EncodeToString(gb) + "?=",
		"Content-Type: text/plain",
		"",
		"hi",
	}, "\r\n")
	rep, err := Analyze([]byte(eml), nil)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if rep.Subject != "会议通知" {
		t.Errorf("GB2312 主题解码错误: %q", rep.Subject)
	}
}

func TestQuotedPrintableBody(t *testing.T) {
	eml := strings.Join([]string{
		"From: a@b.c",
		"Subject: t",
		"Content-Type: text/plain; charset=utf-8",
		"Content-Transfer-Encoding: quoted-printable",
		"",
		"=E4=BC=9A=E8=AE=AE=E5=86=85=E5=AE=B9",
	}, "\r\n")
	rep, err := Analyze([]byte(eml), nil)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if rep.TextBody != "会议内容" {
		t.Errorf("QP 正文解码错误: %q", rep.TextBody)
	}
}

func TestMalformedEML(t *testing.T) {
	if _, err := Analyze([]byte("这根本不是一封邮件"), nil); err == nil {
		t.Error("畸形内容应返回错误（无头部分隔）")
	}
}
