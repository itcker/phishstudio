package imap

import (
	"net/textproto"
	"strings"
	"testing"

	"github.com/gophish/gophish/config"
	"github.com/gophish/gophish/models"
	"github.com/jordan-wright/email"
	check "gopkg.in/check.v1"
)

func TestIMAP(t *testing.T) { check.TestingT(t) }

type IMAPSuite struct {
	campaign models.Campaign
}

var _ = check.Suite(&IMAPSuite{})

func (s *IMAPSuite) SetUpSuite(c *check.C) {
	conf := &config.Config{
		DBName:         "sqlite3",
		DBPath:         ":memory:",
		MigrationsPath: "../db/db_sqlite3/migrations/",
	}
	err := models.Setup(conf)
	if err != nil {
		c.Fatalf("Failed creating database: %v", err)
	}
}

// hasBounceEvent 断言活动时间线里已有退信事件且摘要包含关键字
func hasBounceEvent(ch *check.C, camp models.Campaign, keyword string) bool {
	full, err := models.GetCampaign(camp.Id, camp.UserId)
	ch.Assert(err, check.Equals, nil)
	for _, e := range full.Events {
		if e.Message == models.EventBounced {
			if keyword == "" || strings.Contains(e.Details, keyword) {
				return true
			}
		}
	}
	return false
}

// seedCampaign 建一个只含单个目标的活动并发送，返回该结果（含 Message-ID 凭据）
func (s *IMAPSuite) seedCampaign(ch *check.C, msgID string) models.Result {
	group := models.Group{Name: "Bounce Group", UserId: 1}
	group.Targets = []models.Target{
		{BaseRecipient: models.BaseRecipient{Email: "victim@target.cn", FirstName: "V", LastName: "T"}},
	}
	ch.Assert(models.PostGroup(&group), check.Equals, nil)

	t := models.Template{Name: "Bounce TPL", UserId: 1, Subject: "s", Text: "t", HTML: "h"}
	ch.Assert(models.PostTemplate(&t), check.Equals, nil)

	p := models.Page{Name: "Bounce Page", UserId: 1, HTML: "<html>x</html>"}
	ch.Assert(models.PostPage(&p), check.Equals, nil)

	smtp := models.SMTP{Name: "Bounce SMTP", UserId: 1, Host: "example.com:25", FromAddress: "it@corp.cn"}
	ch.Assert(models.PostSMTP(&smtp), check.Equals, nil)

	camp := models.Campaign{Name: "bounce-test", UserId: 1, Template: t, Page: p, SMTP: smtp, Groups: []models.Group{group}}
	ch.Assert(models.PostCampaign(&camp, camp.UserId), check.Equals, nil)

	r := camp.Results[0]
	details := models.EventDetails{Browser: map[string]string{"message_id": msgID}}
	ch.Assert(r.HandleEmailSent(details), check.Equals, nil)
	s.campaign = camp
	return r
}

func (s *IMAPSuite) TestIsBounce(ch *check.C) {
	// Mailer-Daemon 发件人
	ch.Assert(isBounce(&email.Email{From: "MAILER-DAEMON@relay.qq.com", Subject: "x"}), check.Equals, true)
	ch.Assert(isBounce(&email.Email{From: "postmaster@edu.cn"}), check.Equals, true)
	// Auto-Submitted 头单独不构成退信：外出回复/已读回执也带 auto-replied，
	// 只有无 NDR 特征的自动回复必须排除（2026-10 语义收紧）
	auto := &email.Email{From: "noreply@x.cn", Subject: "hello", Headers: textproto.MIMEHeader{}}
	auto.Headers.Set("Auto-Submitted", "auto-replied")
	ch.Assert(isBounce(auto), check.Equals, false)
	auto.Headers.Set("Auto-Submitted", "no")
	ch.Assert(isBounce(auto), check.Equals, false)
	// 自动提交 + NDR 主题 → 退信
	autoNDR := &email.Email{From: "noreply@x.cn", Subject: "Delivery Status Notification (Failure)", Headers: textproto.MIMEHeader{}}
	autoNDR.Headers.Set("Auto-Submitted", "auto-generated")
	ch.Assert(isBounce(autoNDR), check.Equals, true)
	// 中英文退信主题词
	for _, subj := range []string{
		"Undelivered Mail Returned to Sender",
		"Delivery Status Notification (Failure)",
		"Delivery failure notice",
		"邮件投递失败通知",
		"系统退信",
		"无法送达",
	} {
		ch.Assert(isBounce(&email.Email{From: "a@b.cn", Subject: subj}), check.Equals, true)
	}
	// 普通邮件/用户举报不是退信
	ch.Assert(isBounce(&email.Email{From: "user@corp.cn", Subject: "RE: 这封邮件是钓鱼邮件"}), check.Equals, false)
}

// 完整链路 1：NDR 带原始 Message-ID → 精确命中。
// 注意：正文里的失败收件人故意用一个不在任何结果里的地址，确保命中只能来自
// Message-ID 路径（如果靠收件人回溯也能命中，就掩盖不了精确路径的缺陷）。
func (s *IMAPSuite) TestProcessBounceByMessageID(ch *check.C) {
	r := s.seedCampaign(ch, "<snd-001@corp.cn>")
	ndr := &email.Email{
		From:    "Mailer-Daemon@relay.target.cn",
		To:      []string{"it@corp.cn"},
		Subject: "Undelivered Mail Returned to Sender",
		Text: []byte("This is the mail system at relay.target.cn.\r\n" +
			"The following recipient(s) could not be reached:\r\n\r\n" +
			"<stranger@elsewhere.cn>\r\n" +
			"Remote server replied: 554 5.7.1 Recipient address rejected: relay access denied\r\n\r\n" +
			"Message-ID: <snd-001@corp.cn>"),
		Headers: textproto.MIMEHeader{},
	}
	processBounce(ndr, "it@corp.cn")

	ch.Assert(hasBounceEvent(ch, s.campaign, "stranger@elsewhere.cn"), check.Equals, true)
	// 状态不被退信改动
	got, err := models.GetResult(r.RId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Status, check.Equals, models.EventSent)
}

// 完整链路 2：NDR 无 Message-ID → 按失败收件人回溯命中
func (s *IMAPSuite) TestProcessBounceByRecipient(ch *check.C) {
	s.seedCampaign(ch, "<snd-002@corp.cn>")
	ndr := &email.Email{
		From:    "postmaster@target.cn",
		To:      []string{"it@corp.cn"},
		Subject: "投递失败通知",
		Text: []byte("您发送到 victim@target.cn 的邮件未能送达。\r\n" +
			"错误原因：收件人地址不存在（550 5.1.1 user unknown）"),
		Headers: textproto.MIMEHeader{},
	}
	processBounce(ndr, "it@corp.cn")
	ch.Assert(hasBounceEvent(ch, s.campaign, "victim@target.cn"), check.Equals, true)
}

// 监控账户自身的地址不应被当作失败收件人（发件方地址出现在正文里时不误匹配）
func (s *IMAPSuite) TestProcessBounceIgnoresOwnAddress(ch *check.C) {
	r := s.seedCampaign(ch, "<snd-003@corp.cn>")
	// 正文只提到我们自己的地址，没有别的收件人，也没有 Message-ID → 不应写退信
	ndr := &email.Email{
		From:    "Mailer-Daemon@relay.target.cn",
		To:      []string{"it@corp.cn"},
		Subject: "Undelivered Mail Returned to Sender",
		Text:    []byte("Returned message originally from it@corp.cn could not be delivered."),
		Headers: textproto.MIMEHeader{},
	}
	processBounce(ndr, "it@corp.cn")
	ch.Assert(hasBounceEvent(ch, s.campaign, ""), check.Equals, false)
	// 状态也没变
	got, err := models.GetResult(r.RId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Status, check.Equals, models.EventSent)
}
