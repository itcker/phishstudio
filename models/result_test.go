package models

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"gopkg.in/check.v1"
)

func (s *ModelsSuite) TestGenerateResultId(c *check.C) {
	r := Result{}
	r.GenerateId(db)
	match, err := regexp.Match("[a-zA-Z0-9]{7}", []byte(r.RId))
	c.Assert(err, check.Equals, nil)
	c.Assert(match, check.Equals, true)
}

func (s *ModelsSuite) TestFormatAddress(c *check.C) {
	r := Result{
		BaseRecipient: BaseRecipient{
			FirstName: "John",
			LastName:  "Doe",
			Email:     "johndoe@example.com",
		},
	}
	expected := &mail.Address{
		Name:    "John Doe",
		Address: "johndoe@example.com",
	}
	c.Assert(r.FormatAddress(), check.Equals, expected.String())

	r = Result{
		BaseRecipient: BaseRecipient{Email: "johndoe@example.com"},
	}
	c.Assert(r.FormatAddress(), check.Equals, r.Email)
}

func (s *ModelsSuite) TestResultSendingStatus(ch *check.C) {
	c := s.createCampaignDependencies(ch)
	ch.Assert(PostCampaign(&c, c.UserId), check.Equals, nil)
	// This campaign wasn't scheduled, so we expect the status to
	// be sending
	for _, r := range c.Results {
		ch.Assert(r.Status, check.Equals, StatusSending)
		ch.Assert(r.ModifiedDate, check.Equals, c.CreatedDate)
	}
}
func (s *ModelsSuite) TestResultScheduledStatus(ch *check.C) {
	c := s.createCampaignDependencies(ch)
	c.LaunchDate = time.Now().UTC().Add(time.Hour * time.Duration(1))
	ch.Assert(PostCampaign(&c, c.UserId), check.Equals, nil)
	// This campaign wasn't scheduled, so we expect the status to
	// be sending
	for _, r := range c.Results {
		ch.Assert(r.Status, check.Equals, StatusScheduled)
		ch.Assert(r.ModifiedDate, check.Equals, c.CreatedDate)
	}
}

func (s *ModelsSuite) TestResultVariableStatus(ch *check.C) {
	c := s.createCampaignDependencies(ch)
	c.LaunchDate = time.Now().UTC()
	c.SendByDate = c.LaunchDate.Add(2 * time.Minute)
	ch.Assert(PostCampaign(&c, c.UserId), check.Equals, nil)

	// The campaign has a window smaller than our group size, so we expect some
	// emails to be sent immediately, while others will be scheduled
	for _, r := range c.Results {
		if r.SendDate.Before(c.CreatedDate) || r.SendDate.Equal(c.CreatedDate) {
			ch.Assert(r.Status, check.Equals, StatusSending)
		} else {
			ch.Assert(r.Status, check.Equals, StatusScheduled)
		}
	}
}

func (s *ModelsSuite) TestDuplicateResults(ch *check.C) {
	group := Group{Name: "Test Group"}
	group.Targets = []Target{
		Target{BaseRecipient: BaseRecipient{Email: "test1@example.com", FirstName: "First", LastName: "Example"}},
		Target{BaseRecipient: BaseRecipient{Email: "test1@example.com", FirstName: "Duplicate", LastName: "Duplicate"}},
		Target{BaseRecipient: BaseRecipient{Email: "test2@example.com", FirstName: "Second", LastName: "Example"}},
	}
	group.UserId = 1
	ch.Assert(PostGroup(&group), check.Equals, nil)

	// Add a template
	t := Template{Name: "Test Template"}
	t.Subject = "{{.RId}} - Subject"
	t.Text = "{{.RId}} - Text"
	t.HTML = "{{.RId}} - HTML"
	t.UserId = 1
	ch.Assert(PostTemplate(&t), check.Equals, nil)

	// Add a landing page
	p := Page{Name: "Test Page"}
	p.HTML = "<html>Test</html>"
	p.UserId = 1
	ch.Assert(PostPage(&p), check.Equals, nil)

	// Add a sending profile
	smtp := SMTP{Name: "Test Page"}
	smtp.UserId = 1
	smtp.Host = "example.com"
	smtp.FromAddress = "test@test.com"
	ch.Assert(PostSMTP(&smtp), check.Equals, nil)

	c := Campaign{Name: "Test campaign"}
	c.UserId = 1
	c.Template = t
	c.Page = p
	c.SMTP = smtp
	c.Groups = []Group{group}

	ch.Assert(PostCampaign(&c, c.UserId), check.Equals, nil)
	ch.Assert(len(c.Results), check.Equals, 2)
	ch.Assert(c.Results[0].Email, check.Equals, group.Targets[0].Email)
	ch.Assert(c.Results[1].Email, check.Equals, group.Targets[2].Email)
}

// 退信（NDR）回溯查询：按失败收件人地址在时间窗内匹配
func (s *ModelsSuite) TestGetSentResultsByEmail(ch *check.C) {
	c := s.createCampaign(ch)
	since := time.Now().Add(-30 * 24 * time.Hour)

	// 标记已发送后应命中（campaign 创建即视为待发，send_date 已有值）
	r := c.Results[0]
	ch.Assert(r.HandleEmailSent(EventDetails{}), check.Equals, nil)
	rs, err := GetSentResultsByEmail(r.Email, since)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(rs), check.Equals, 1)
	ch.Assert(rs[0].RId, check.Equals, r.RId)

	// 时间窗晚于发送时间的不应命中
	rs, err = GetSentResultsByEmail(r.Email, time.Now().Add(24*time.Hour))
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(rs), check.Equals, 0)

	// 发送失败的（Error 状态）不应命中——退信只属于「下家已接受」的邮件
	r2 := c.Results[1]
	ch.Assert(r2.HandleEmailSent(EventDetails{}), check.Equals, nil)
	ch.Assert(r2.HandleEmailError(errors.New("535 authentication failed")), check.Equals, nil)
	rs, err = GetSentResultsByEmail(r2.Email, since)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(rs), check.Equals, 0)
}

// 退信（NDR）精确匹配：按「Email Sent」事件留档的 Message-ID 反查
func (s *ModelsSuite) TestGetResultsBySentMessageID(ch *check.C) {
	c := s.createCampaign(ch)
	msgID := "<bounce-probe-001@corp.cn>"
	r := c.Results[0]
	ch.Assert(r.HandleEmailSent(EventDetails{Browser: map[string]string{"message_id": msgID}}), check.Equals, nil)

	rs, err := GetResultsBySentMessageID(msgID)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(rs), check.Equals, 1)
	ch.Assert(rs[0].RId, check.Equals, r.RId)

	// 同邮箱参与另一个活动、发的是另一封邮件（不同 Message-ID），不应误命中
	c2 := s.createCampaign(ch)
	ch.Assert(c2.Results[0].Email, check.Equals, r.Email)
	ch.Assert(c2.Results[0].HandleEmailSent(EventDetails{Browser: map[string]string{"message_id": "<other-002@corp.cn>"}}), check.Equals, nil)

	rs, err = GetResultsBySentMessageID(msgID)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(rs), check.Equals, 1)
	ch.Assert(rs[0].RId, check.Equals, r.RId)

	// 不存在的 Message-ID 返回空
	rs, err = GetResultsBySentMessageID("<nonexistent@x>")
	ch.Assert(err, check.Equals, nil)
	ch.Assert(len(rs), check.Equals, 0)
}

// 退信事件写入：只记录事件，不改动结果状态（统计口径稳定）
func (s *ModelsSuite) TestHandleEmailBounced(ch *check.C) {
	c := s.createCampaign(ch)
	r := c.Results[0]
	ch.Assert(r.HandleEmailSent(EventDetails{}), check.Equals, nil)
	ch.Assert(r.HandleEmailBounced(EventError{Error: "554 5.7.1 relay access denied"}), check.Equals, nil)

	// 状态仍是已发送，不因退信降级或改变
	got, err := GetResult(r.RId)
	ch.Assert(err, check.Equals, nil)
	ch.Assert(got.Status, check.Equals, EventSent)

	// 时间线中出现退信事件且带错误摘要
	full, err := GetCampaign(c.Id, c.UserId)
	ch.Assert(err, check.Equals, nil)
	found := false
	for _, e := range full.Events {
		if e.Message == EventBounced {
			found = true
			ch.Assert(strings.Contains(e.Details, "relay access denied"), check.Equals, true)
		}
	}
	ch.Assert(found, check.Equals, true)
}
