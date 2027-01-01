package api

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
)

// isAccessLog 判断是否为 HTTP 访问日志行
// （形如 `127.0.0.1 - - [19/Nov/2026:11:29:13 +0800] "GET /api/... HTTP/1.1" 200 1234`）。
func isAccessLog(msg string) bool {
	i := strings.IndexByte(msg, '"')
	if i < 0 {
		return false
	}
	rest := msg[i+1:]
	for _, method := range []string{"GET ", "POST ", "PUT ", "DELETE ", "HEAD ", "OPTIONS ", "PATCH "} {
		if strings.HasPrefix(rest, method) {
			return true
		}
	}
	return false
}

// ActivityItem 是仪表盘时间线的单条动态。
type ActivityItem struct {
	Time    string `json:"time"`
	Level   string `json:"level"` // info/warn/error 或 event-clicked/event-submitted 等
	Message string `json:"message"`
}

// DashboardActivity 聚合系统日志与最近的活动事件，按时间倒序（最新在最上）。
func (as *Server) DashboardActivity(w http.ResponseWriter, r *http.Request) {
	type stampedItem struct {
		at   time.Time
		item ActivityItem
	}
	merged := []stampedItem{}

	// 1. 数据库中的最近活动事件（点击/提交凭据等业务动态，UTC 存储）。
	//    时间为 NULL/零值的事件（历史演示数据）跳过，避免显示成 0001-01-01。
	events, err := models.GetRecentEvents(15)
	if err != nil {
		logger.Errorf("查询最近活动事件失败: %v", err)
	}
	if err == nil {
		for _, e := range events {
			at := parseEventTime(e.Time)
			if at.IsZero() {
				continue
			}
			merged = append(merged, stampedItem{at: at, item: ActivityItem{
				Time:    at.Local().Format("2006-01-02 15:04:05"),
				Level:   eventLevel(e.Message),
				Message: "「" + e.CampaignName + "」" + e.Email + " " + eventText(e.Message),
			}})
		}
	}

	// 2. 进程内系统日志（服务启动/发送进度/错误，本地时间）。
	//    跳过 HTTP 访问日志（"GET /x 200" 这类），信息价值低且会淹没业务动态；
	//    完整日志仍可在「系统日志」页查看。
	for _, entry := range logger.GetLogEntries(10) {
		if entry.Level == "debug" || isAccessLog(entry.Message) {
			continue
		}
		at, _ := time.ParseInLocation("2006-01-02 15:04:05", entry.Timestamp, time.Local)
		merged = append(merged, stampedItem{at: at, item: ActivityItem{
			Time:    entry.Timestamp,
			Level:   entry.Level,
			Message: entry.Message,
		}})
	}

	// 合并后按时间倒序：最新的一条排在最上面
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].at.After(merged[j].at) })
	if len(merged) > 15 {
		merged = merged[:15]
	}
	items := make([]ActivityItem, 0, len(merged))
	for _, m := range merged {
		items = append(items, m.item)
	}

	JSONResponse(w, models.Response{Success: true, Data: items}, http.StatusOK)
}

// parseEventTime 解析事件时间字符串（UTC 存储）。
// 兼容三种形态：gorm 驱动返回的 RFC3339Nano（"2026-10-22T07:37:36.755Z"）、
// CAST AS TEXT 得到的 "2026-10-22 07:37:36.755+00:00"、无时区的本地串。
func parseEventTime(s string) time.Time {
	layouts := []string{
		time.RFC3339Nano,                      // T 分隔 + Z/+00:00
		"2006-01-02 15:04:05.999999999Z07:00", // 空格分隔 + Z 后缀
		"2006-01-02 15:04:05.999999999-07:00", // 空格分隔 + 数字偏移
		"2006-01-02T15:04:05.999999999-07:00", // T 分隔 + 数字偏移（RFC3339Nano 已覆盖）
		"2006-01-02 15:04:05",                 // 无时区（按 UTC 处理）
	}
	for _, layout := range layouts {
		if at, err := time.Parse(layout, s); err == nil {
			return at
		}
	}
	return time.Time{}
}

// DashboardVictimTerminals 中招终端分布（按操作系统 × 浏览器聚合；
// 口径：点击过链接即中招，首条中招事件的 UA 定终端，疑似机器人整体排除）
func (as *Server) DashboardVictimTerminals(w http.ResponseWriter, r *http.Request) {
	stats, err := models.GetVictimTerminalStats()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "查询中招终端分布失败"}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, models.Response{Success: true, Data: stats}, http.StatusOK)
}

// DashboardGroupRisk 分组（部门）维度安全分析：点击率/提交率/弱口令排名。
func (as *Server) DashboardGroupRisk(w http.ResponseWriter, r *http.Request) {
	stats, err := models.GetGroupRiskStats()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "查询分组风险统计失败"}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, models.Response{Success: true, Data: stats}, http.StatusOK)
}

// DashboardCredentialFeed 最近凭据捕获流（脱敏无明文，供仪表盘滚动展示）。
func (as *Server) DashboardCredentialFeed(w http.ResponseWriter, r *http.Request) {
	JSONResponse(w, models.Response{Success: true, Data: models.GetRecentCredentialFeed(12)}, http.StatusOK)
}

// eventLevel 把事件消息映射为时间线颜色等级。
func eventLevel(message string) string {
	switch message {
	case models.EventDataSubmit:
		return "danger"
	case models.EventClicked:
		return "event-clicked"
	case models.EventOpened:
		return "warning"
	case models.EventSendingError, models.Error:
		return "error"
	case models.EventReported:
		return "event-reported"
	default:
		return "info"
	}
}

// eventText 把事件消息翻译为中文描述。
func eventText(message string) string {
	switch message {
	case models.EventSent:
		return "收到钓鱼邮件"
	case models.EventOpened:
		return "打开了邮件"
	case models.EventClicked:
		return "点击了钓鱼链接"
	case models.EventDataSubmit:
		return "提交了凭据（中招）"
	case models.EventReported:
		return "举报了钓鱼邮件"
	case models.EventSendingError:
		return "邮件发送失败"
	default:
		return message
	}
}
