package report

import (
	"strings"
	"testing"
	"time"

	"github.com/gophish/gophish/models"
)

func mkCampaign() models.Campaign {
	base := time.Date(2026, 9, 30, 10, 0, 0, 0, time.UTC)
	return models.Campaign{
		Name:        "退信统计测试活动",
		Status:      models.CampaignComplete,
		CreatedDate: base,
		LaunchDate:  base,
		Results: []models.Result{
			{BaseRecipient: models.BaseRecipient{Email: "a@ex.com"}, Status: models.EventSent, SendDate: base},
			{BaseRecipient: models.BaseRecipient{Email: "b@ex.com"}, Status: models.EventOpened, SendDate: base},
			{BaseRecipient: models.BaseRecipient{Email: "c@ex.com"}, Status: models.EventClicked, SendDate: base},
			{BaseRecipient: models.BaseRecipient{Email: "d@ex.com"}, Status: models.EventSent, SendDate: base},
		},
		Events: []models.Event{
			{Email: "", Message: "Campaign Created", Time: base},
			{Email: "a@ex.com", Message: models.EventSent, Time: base},
			{Email: "b@ex.com", Message: models.EventSent, Time: base},
			{Email: "c@ex.com", Message: models.EventSent, Time: base},
			{Email: "d@ex.com", Message: models.EventSent, Time: base},
			// 同一邮箱两条退信事件只应计一次
			{Email: "a@ex.com", Message: models.EventBounced, Time: base.Add(time.Minute)},
			{Email: "a@ex.com", Message: models.EventBounced, Time: base.Add(2 * time.Minute)},
		},
	}
}

func TestBuildReportDataBouncedDedup(t *testing.T) {
	data := buildReportData(mkCampaign(), false)
	if data.Bounced != 1 {
		t.Fatalf("退信应按邮箱去重计 1，实际 %d", data.Bounced)
	}
	// 已发送 = sent(1) + opened(1) + clicked(1) + sent(1) = 4
	if data.EmailSent != 4 {
		t.Fatalf("已发送应为 4，实际 %d", data.EmailSent)
	}
	if data.DeliveryRate != "75.0%" {
		t.Fatalf("送达率应为 75.0%%，实际 %s", data.DeliveryRate)
	}
}

func TestBuildReportDataZeroSent(t *testing.T) {
	c := mkCampaign()
	c.Results = nil
	c.Events = nil
	data := buildReportData(c, false)
	if data.DeliveryRate != "—" {
		t.Fatalf("零发送时送达率应为占位符，实际 %s", data.DeliveryRate)
	}
	if data.Bounced != 0 {
		t.Fatalf("零事件时退信应为 0，实际 %d", data.Bounced)
	}
}

func TestBuildReportDataTimelineCap(t *testing.T) {
	c := mkCampaign()
	base := time.Date(2026, 9, 30, 10, 0, 0, 0, time.UTC)
	for i := 0; i < maxTimeline+50; i++ {
		c.Events = append(c.Events, models.Event{
			Email: "a@ex.com", Message: models.EventSent, Time: base.Add(time.Duration(i) * time.Second),
		})
	}
	data := buildReportData(c, false)
	if len(data.Timeline) != maxTimeline {
		t.Fatalf("时间线应截断为 %d 条，实际 %d", maxTimeline, len(data.Timeline))
	}
	if data.TimelineTotal != maxTimeline+50+7 {
		t.Fatalf("时间线总数应记录原始值，实际 %d", data.TimelineTotal)
	}
	// 最近一条应排在最前（倒序）：最后事件 = base + 349s = 10:05:49
	if !strings.HasSuffix(data.Timeline[0].Time, "10:05:49") {
		t.Fatalf("时间线应按时间倒序，首条时间 %s", data.Timeline[0].Time)
	}
}

func TestTranslateStatusCoversNewEvents(t *testing.T) {
	for _, s := range []string{
		models.EventBounced, models.EventAttachmentExecuted, models.EventRendered,
		models.CampaignCreated, models.EventAttachmentOpened,
	} {
		if translateStatus(s) == s {
			t.Fatalf("状态 %s 缺少中文翻译", s)
		}
	}
}

func TestGenerateHTMLReportRender(t *testing.T) {
	html, err := GenerateHTMLReport(mkCampaign(), false)
	if err != nil {
		t.Fatalf("生成报告失败: %v", err)
	}
	for _, want := range []string{"送达率", "退信", "downloadWord", "PhishStudio", "投递失败"} {
		if !strings.Contains(html, want) {
			t.Fatalf("报告缺少关键内容: %s", want)
		}
	}
}
