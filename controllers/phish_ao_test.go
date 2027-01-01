package controllers

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gophish/gophish/models"
)

// --- 纯函数：HTML 附件判定 ---

func TestIsHTMLAttachment(t *testing.T) {
	cases := []struct {
		name, mime string
		want       bool
	}{
		{"a.html", "text/html", true},
		{"a.HTML", "application/octet-stream", true},
		{"b.htm", "", true},
		{"", "text/html; charset=utf-8", true},
		{"c.txt", "text/plain", false},
		{"d.pdf", "application/pdf", false},
		{"evil.html.exe", "application/octet-stream", false},
	}
	for _, tc := range cases {
		if got := isHTMLAttachment(tc.name, tc.mime); got != tc.want {
			t.Errorf("isHTMLAttachment(%q, %q) = %v, want %v", tc.name, tc.mime, got, tc.want)
		}
	}
}

// --- 纯函数：执行信标注入 ---

func TestInjectAttachmentBeacon(t *testing.T) {
	beacon := "http://phish.local/ao/tok123"
	in := "<html><body>hello</body></html>"
	out := injectAttachmentBeacon(in, beacon)
	if !strings.Contains(out, "src='"+beacon+"'") {
		t.Fatal("beacon img missing")
	}
	if strings.Index(out, "<img") > strings.Index(out, "</body>") {
		t.Fatal("beacon should be injected before </body>")
	}
	if strings.Count(out, "<body>") != 1 || strings.Count(out, "</body>") != 1 {
		t.Fatal("body tags must remain intact")
	}
	// 无 </body> 的片段：追加到末尾
	out2 := injectAttachmentBeacon("plain fragment", beacon)
	if !strings.HasSuffix(out2, "<img alt='' style='display: none' src='"+beacon+"'>") {
		t.Fatalf("beacon should be appended, got: %s", out2)
	}
}

// --- 纯函数：请求协议判定（TLS / 反代场景下信标 URL 的 scheme） ---

func TestRequestScheme(t *testing.T) {
	r := httptest.NewRequest("GET", "http://phish.local/x", nil)
	if s := requestScheme(r); s != "http" {
		t.Errorf("plain http request: got %s", s)
	}
	r.Header.Set("X-Forwarded-Proto", "https")
	if s := requestScheme(r); s != "https" {
		t.Errorf("X-Forwarded-Proto should win: got %s", s)
	}
	r.Header.Del("X-Forwarded-Proto")
	r.TLS = &tls.ConnectionState{}
	if s := requestScheme(r); s != "https" {
		t.Errorf("TLS request should be https: got %s", s)
	}
}

// --- 端到端：/attachment/{token} 注入信标 + /ao/{token} 记录执行事件 ---

func TestAttachmentExecutionFlow(t *testing.T) {
	ctx := setupTest(t)
	defer tearDown(t, ctx)

	campaign := getFirstCampaign(t)
	r := campaign.Results[0]
	html := base64.StdEncoding.EncodeToString([]byte("<html><body>秘密文档</body></html>"))
	ta, err := models.CreateTrackedAttachment(campaign.Id, r.RId, "payroll.html", html, "text/html")
	if err != nil {
		t.Fatalf("error creating tracked attachment: %v", err)
	}

	// 1. 下载附件：响应应为注入了执行信标的 HTML
	resp, err := http.Get(fmt.Sprintf("%s/attachment/%s", ctx.phishServer.URL, ta.Token))
	if err != nil {
		t.Fatalf("error downloading attachment: %v", err)
	}
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	expectBeacon := fmt.Sprintf("/ao/%s", ta.Token)
	if !strings.Contains(string(body), expectBeacon) {
		t.Fatalf("served HTML attachment should contain execution beacon %s, got: %s", expectBeacon, body)
	}

	// 2. 触发执行信标：应返回追踪像素
	resp, err = http.Get(fmt.Sprintf("%s%s", ctx.phishServer.URL, expectBeacon))
	if err != nil {
		t.Fatalf("error hitting execution beacon: %v", err)
	}
	pixel, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()
	expectedPixel, err := ioutil.ReadFile("static/images/pixel.png")
	if err != nil {
		t.Fatalf("error reading local pixel: %v", err)
	}
	if string(pixel) != string(expectedPixel) {
		t.Fatal("execution beacon should serve the tracking pixel")
	}

	// 3. 执行事件应已记录，且不改变 result 状态
	full, err := models.GetCampaign(campaign.Id, campaign.UserId)
	if err != nil {
		t.Fatalf("error getting campaign: %v", err)
	}
	foundExecuted, foundDownloaded := false, false
	for _, ev := range full.Events {
		if ev.Message == "Attachment Executed" {
			foundExecuted = true
		}
		if ev.Message == "Attachment Opened" {
			foundDownloaded = true
		}
	}
	if !foundExecuted || !foundDownloaded {
		t.Fatalf("expected Attachment Opened + Executed events, got executed=%v downloaded=%v", foundExecuted, foundDownloaded)
	}
}
