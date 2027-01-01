package notifier

import (
	"fmt"
	"time"
)

// EventData contains the fields needed to format a notification
type EventData struct {
	CampaignId int64
	Email      string
	Message    string
	Details    string
	Time       time.Time
}

// eventTypeNameMap maps English event types to Chinese names
var eventTypeNameMap = map[string]string{
	"Email Sent":          "邮件已发送",
	"Error Sending Email": "邮件发送失败",
	"Email Opened":        "邮件已打开",
	"Clicked Link":        "链接已点击",
	"Submitted Data":      "数据已提交",
	"Email Reported":      "邮件已报告",
	"Attachment Opened":   "附件已下载",
	"Proxied request":     "代理请求",
	"Campaign Created":    "活动已创建",
}

// getEventTypeName returns the Chinese name for an event type
func getEventTypeName(msg string) string {
	if name, ok := eventTypeNameMap[msg]; ok {
		return name
	}
	return msg
}

// FormatEvent formats an event into a title and markdown content
// suitable for DingTalk and WeChat Work notifications
func FormatEvent(event EventData) (title string, content string) {
	eventType := getEventTypeName(event.Message)
	title = fmt.Sprintf("[钓鱼演练] %s", eventType)

	var timeStr string
	if !event.Time.IsZero() {
		timeStr = event.Time.Format("2006-01-02 15:04:05")
	} else {
		timeStr = time.Now().UTC().Format("2006-01-02 15:04:05")
	}

	content = fmt.Sprintf(
		"### %s\n\n"+
			"> **事件类型**: %s\n\n"+
			"> **活动ID**: %d\n\n"+
			"> **目标邮箱**: %s\n\n"+
			"> **时间**: %s\n\n",
		title,
		eventType,
		event.CampaignId,
		event.Email,
		timeStr,
	)

	if event.Details != "" {
		content += fmt.Sprintf("> **详情**: %s\n", event.Details)
	}

	return title, content
}
