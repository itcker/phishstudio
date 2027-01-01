package api

import (
	"strings"
	"testing"
)

func TestAuthorizationRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*AuthorizationRequest)
		wantErr string
	}{
		{"完整入参通过", func(ar *AuthorizationRequest) {}, ""},
		{"缺演练名称", func(ar *AuthorizationRequest) { ar.DrillName = " " }, "演练名称"},
		{"缺授权方", func(ar *AuthorizationRequest) { ar.Authorizer = "" }, "授权方"},
		{"缺受托方", func(ar *AuthorizationRequest) { ar.Authorizee = "" }, "受托方"},
		{"开始日期格式错", func(ar *AuthorizationRequest) { ar.StartDate = "2026/10/20" }, "开始日期"},
		{"结束早于开始", func(ar *AuthorizationRequest) { ar.EndDate = "2026-10-19" }, "早于"},
		{"签署日期格式错", func(ar *AuthorizationRequest) { ar.SignDate = "10-20" }, "签署日期"},
	}
	for _, tc := range cases {
		ar := sampleAuthRequest()
		tc.mutate(ar)
		err := ar.Validate()
		if tc.wantErr == "" {
			if err != nil {
				t.Errorf("%s: 意外的错误 %v", tc.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: 期望错误含 %q，实际 %v", tc.name, tc.wantErr, err)
		}
	}
}

func TestAuthorizationValidateDefaults(t *testing.T) {
	ar := sampleAuthRequest()
	ar.Purpose = ""
	ar.TargetsDesc = ""
	ar.RetainDays = 0
	if err := ar.Validate(); err != nil {
		t.Fatalf("校验失败: %v", err)
	}
	if ar.Purpose == "" || ar.TargetsDesc == "" {
		t.Error("目的与人群描述应补默认值")
	}
	if ar.RetainDays != 30 {
		t.Errorf("凭据保留天数默认应为 30，实际 %d", ar.RetainDays)
	}
}

func TestBuildAuthorizationHTMLEscapesInput(t *testing.T) {
	ar := sampleAuthRequest()
	ar.DrillName = `<script>alert("x")</script>`
	ar.Authorizer = "甲&方"
	html := BuildAuthorizationHTML(ar, "关联<活动>")
	for _, raw := range []string{"<script>", "</script>", "甲&方", "关联<活动>"} {
		if strings.Contains(html, raw) {
			t.Errorf("授权书 HTML 不应包含未转义的 %q", raw)
		}
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Error("演练名称应被 HTML 转义")
	}
	if !strings.Contains(html, "演练授权书") || !strings.Contains(html, "甲&amp;方") {
		t.Error("授权书正文应包含标题与甲方名称")
	}
}

func TestBuildAuthorizationHTMLDeterministicSerial(t *testing.T) {
	ar := sampleAuthRequest()
	a := BuildAuthorizationHTML(ar, "")
	b := BuildAuthorizationHTML(ar, "")
	sa := serialOf(t, a)
	sb := serialOf(t, b)
	if sa == "" || sa != sb {
		t.Errorf("同一表单两次生成编号应一致且非空：%q vs %q", sa, sb)
	}
	if !strings.HasPrefix(sa, "AUTH-") {
		t.Errorf("编号应以 AUTH- 开头：%q", sa)
	}
}

func serialOf(t *testing.T, html string) string {
	i := strings.Index(html, "编号：")
	if i < 0 {
		t.Fatal("授权书缺少编号")
	}
	seg := html[i+len("编号："):]
	j := strings.Index(seg, "<")
	if j < 0 {
		t.Fatal("编号段格式异常")
	}
	return seg[:j]
}

func sampleAuthRequest() *AuthorizationRequest {
	return &AuthorizationRequest{
		DrillName:   "2026 年 Q4 全员安全演练",
		Authorizer:  "某某科技有限公司",
		Authorizee:  "某某安全服务团队",
		StartDate:   "2026-10-20",
		EndDate:     "2026-10-21",
		SignDate:    "2026-10-13",
		TargetCount: 120,
	}
}
