package models

import (
	"bytes"
	"encoding/base64"
	"strings"

	"gopkg.in/check.v1"
)

// TestPresetLibraryIntegrity 校验预置库自洽：ID 唯一、配套培训页 ID 真实存在、
// 模板含必需占位符。防止后续增删预设时悄悄破坏联动。
func (s *ModelsSuite) TestPresetLibraryIntegrity(c *check.C) {
	// 邮件模板：ID 唯一 + 链接与追踪占位符
	seenT := map[string]bool{}
	for _, t := range GetPresetTemplates() {
		c.Assert(seenT[t.Id], check.Equals, false, check.Commentf("模板 ID 重复: "+t.Id))
		seenT[t.Id] = true
		// 附件演练类预设不含 {{.URL}}：其交互载体是自动注入的追踪下载按钮
		if !strings.Contains(t.HTML, "{{.URL}}") && t.AttachmentFile == "" {
			c.Fatal("模板缺少 {{.URL}} 链接占位符: " + t.Id)
		}
		if !strings.Contains(t.HTML, "{{.Tracker}}") {
			c.Fatal("模板缺少 {{.Tracker}} 打开追踪占位符: " + t.Id)
		}
		if t.Subject == "" || t.SenderName == "" {
			c.Fatal("模板缺少主题或发件人名: " + t.Id)
		}
	}
	// 钓鱼页面：ID 唯一 + LinkedTraining 必须指向真实存在的培训页
	seenP := map[string]bool{}
	seenTP := map[string]bool{}
	for _, tp := range GetPresetTrainingPages() {
		seenTP[tp.Id] = true
	}
	for _, p := range GetPresetPages() {
		c.Assert(seenP[p.Id], check.Equals, false, check.Commentf("页面 ID 重复: "+p.Id))
		seenP[p.Id] = true
		if p.LinkedTraining != "" && !seenTP[p.LinkedTraining] {
			c.Fatal("页面 " + p.Id + " 的 LinkedTraining 指向不存在的培训页: " + p.LinkedTraining)
		}
		if !strings.Contains(p.HTML, "name=\"password\"") {
			c.Fatal("页面缺少密码输入框（凭据捕获依赖 name=password）: " + p.Id)
		}
	}
}

// TestImportPresetPageLinksTraining 导入预设钓鱼页应自动导入并挂接配套培训页；
// 二次导入不应重复创建同名培训页（复用已有）。
func (s *ModelsSuite) TestImportPresetPageLinksTraining(c *check.C) {
	uid := int64(1)
	name, err := ImportPresetPage("page-bank-portal", uid)
	c.Assert(err, check.Equals, nil)
	c.Assert(name, check.Equals, "企业财务门户登录页")

	// 钓鱼页应已挂上「钓鱼邮件识别入门」培训页
	pages, err := GetPages(uid)
	c.Assert(err, check.Equals, nil)
	var page *Page
	for i := range pages {
		if pages[i].Name == "企业财务门户登录页" {
			page = &pages[i]
		}
	}
	c.Assert(page, check.NotNil)
	c.Assert(page.TrainingPageId, check.Not(check.Equals), int64(0),
		check.Commentf("导入预设页面未挂接配套培训页"))

	// 培训页名称应能对上
	tp, err := GetGlobalTrainingPage(page.TrainingPageId)
	c.Assert(err, check.Equals, nil)
	c.Assert(tp.Name, check.Equals, "钓鱼邮件识别入门")

	// 再次导入：培训页应复用而非重复创建
	before, _ := GetTrainingPages(uid)
	_, err = ImportPresetPage("page-invoice-check", uid)
	c.Assert(err, check.Equals, nil)
	after, _ := GetTrainingPages(uid)
	same := 0
	for _, a := range after {
		if a.Name == "钓鱼邮件识别入门" {
			same++
		}
	}
	c.Assert(same, check.Equals, 1,
		check.Commentf("两个预设共用同一培训页时应复用，不应重复创建"))
	c.Assert(len(after)-len(before), check.Equals, 0,
		check.Commentf("不应新增培训页"))
}

// TestImportPresetTemplateWithAttachment 附件演练类预设导入后应自动带上配套附件（base64 存储）
func (s *ModelsSuite) TestImportPresetTemplateWithAttachment(c *check.C) {
	uid := int64(1)
	name, err := ImportPresetTemplate("invoice-attachment", uid)
	c.Assert(err, check.Equals, nil)
	c.Assert(name, check.Equals, "电子发票附件")

	// 模板应带 1 个 text/html 附件，内容为 base64 的教育警示页
	ts, err := GetTemplates(uid)
	c.Assert(err, check.Equals, nil)
	var tpl *Template
	for i := range ts {
		if ts[i].Name == "电子发票附件" {
			tpl = &ts[i]
		}
	}
	c.Assert(tpl, check.NotNil)
	c.Assert(len(tpl.Attachments), check.Equals, 1,
		check.Commentf("附件演练预设导入后应附带演练附件"))
	att := tpl.Attachments[0]
	c.Assert(att.Name, check.Equals, "电子发票_202611.html")
	c.Assert(att.Type, check.Equals, "text/html")
	decoded, err := base64.StdEncoding.DecodeString(att.Content)
	c.Assert(err, check.Equals, nil,
		check.Commentf("附件内容应为合法 base64（下载链路按 base64 解码）"))
	c.Assert(bytes.Contains(decoded, []byte(`id="lure"`)), check.Equals, true,
		check.Commentf("解码后应为教育警示页 HTML"))
}
