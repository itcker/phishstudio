package models

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"
)

// VictimTerminal 中招终端聚合项（按操作系统 × 浏览器家族）
type VictimTerminal struct {
	OS        string `json:"os"`
	Browser   string `json:"browser"`
	Count     int    `json:"count"`     // 中招终端数（点击过链接）
	Submitted int    `json:"submitted"` // 其中提交了凭据的
}

// VictimTerminalStats 中招终端分布统计（仪表盘终端占比图数据源）
type VictimTerminalStats struct {
	Total        int              `json:"total"`         // 中招目标总数（按活动×收件人去重）
	BotsExcluded int              `json:"bots_excluded"` // 已排除的疑似机器人/网关代测
	Items        []VictimTerminal `json:"items"`
}

// parseOSFamily 从 UA 提取操作系统家族（中文标签，解析不出返回空）
func parseOSFamily(ua string) string {
	if ua == "" {
		return ""
	}
	lu := strings.ToLower(ua)
	switch {
	case strings.Contains(ua, "HarmonyOS"), strings.Contains(lu, "openharmony"):
		return "鸿蒙"
	case strings.Contains(lu, "iphone"), strings.Contains(lu, "ipad"), strings.Contains(lu, "cpu os"):
		return "iOS"
	case strings.Contains(lu, "android"):
		return "Android"
	case strings.Contains(lu, "windows"):
		return "Windows"
	case strings.Contains(lu, "mac os x"), strings.Contains(lu, "macintosh"):
		return "macOS"
	case strings.Contains(lu, "linux"):
		return "Linux"
	}
	return ""
}

// parseBrowserFamily 从 UA 提取浏览器家族。国产/移动浏览器优先，
// 识别规则与前端时间线的叠加表保持同源（避免两端口径不一致）。
func parseBrowserFamily(ua string) string {
	if ua == "" {
		return ""
	}
	lu := strings.ToLower(ua)
	pairs := []struct{ sig, name string }{
		{"micromessenger", "微信内置"},
		{"qqbrowser", "QQ 浏览器"},
		{"mqqbrowser", "QQ 浏览器"},
		{"huaweibrowser", "华为浏览器"},
		{"heytapbrowser", "OPPO 浏览器"},
		{"vivobrowser", "vivo 浏览器"},
		{"miuibrowser", "小米浏览器"},
		{"quark", "夸克"},
		{"ucbrowser", "UC 浏览器"},
		{"bidubrowser", "百度浏览器"},
		{"metasr", "搜狗浏览器"},
		{"360se", "360 安全"},
		{"360ee", "360 极速"},
		{"samsungbrowser", "三星浏览器"},
		{"opr/", "Opera"},
		{"edg/", "Edge"},
		{"firefox", "Firefox"},
		{"chrome", "Chrome"},
		{"safari", "Safari"},
	}
	for _, p := range pairs {
		if strings.Contains(lu, p.sig) {
			return p.name
		}
	}
	return ""
}

// osFromBrowserField 旧版事件的 details 里只有结构化 browser.os（如 "Windows 10"），
// 没有原始 UA。UA 解析不出时用它兜底归类。
func osFromBrowserField(os string) string {
	if os == "" {
		return ""
	}
	lo := strings.ToLower(os)
	switch {
	case strings.Contains(lo, "harmony"):
		return "鸿蒙"
	case strings.Contains(lo, "ios"), strings.Contains(lo, "iphone"), strings.Contains(lo, "ipad"):
		return "iOS"
	case strings.Contains(lo, "android"):
		return "Android"
	case strings.Contains(lo, "windows"):
		return "Windows"
	case strings.Contains(lo, "mac"):
		return "macOS"
	case strings.Contains(lo, "linux"):
		return "Linux"
	}
	return ""
}

// browserFromNameField 旧版事件的 details 里只有结构化 browser.name（如 "Chrome"），
// 没有原始 UA。UA 解析不出时用它兜底归类。
func browserFromNameField(name string) string {
	if name == "" {
		return ""
	}
	lo := strings.ToLower(name)
	pairs := []struct{ sig, label string }{
		{"micromessenger", "微信内置"}, {"wechat", "微信内置"}, {"微信", "微信内置"},
		{"qq", "QQ 浏览器"},
		{"huawei", "华为浏览器"},
		{"heytap", "OPPO 浏览器"}, {"oppo", "OPPO 浏览器"},
		{"vivo", "vivo 浏览器"},
		{"miui", "小米浏览器"}, {"xiaomi", "小米浏览器"},
		{"quark", "夸克"},
		{"uc", "UC 浏览器"},
		{"baidu", "百度浏览器"}, {"bidu", "百度浏览器"},
		{"sogou", "搜狗浏览器"}, {"metasr", "搜狗浏览器"},
		{"360se", "360 安全"}, {"360 安全", "360 安全"}, {"360 extreme", "360 极速"},
		{"360ee", "360 极速"}, {"360 极速", "360 极速"},
		{"samsung", "三星浏览器"}, {"三星", "三星浏览器"},
		{"opera", "Opera"}, {"opr", "Opera"},
		{"edg", "Edge"},
		{"firefox", "Firefox"},
		{"chrome", "Chrome"},
		{"safari", "Safari"},
	}
	for _, p := range pairs {
		if strings.Contains(lo, p.sig) {
			return p.label
		}
	}
	return ""
}

// victimEventRow 中招事件原始行（点击/提交）
type victimEventRow struct {
	CampaignId int64     `gorm:"column:campaign_id"`
	Email      string    `gorm:"column:email"`
	Time       time.Time `gorm:"column:time"`
	Message    string    `gorm:"column:message"`
	Details    string    `gorm:"column:details"`
}

// GetVictimTerminalStats 聚合中招终端分布。口径说明：
//   - 中招 = 该收件人在该活动中点击过链接（提交凭据者必然先点击）
//   - 终端取其首条中招事件的 User-Agent（时间最早，网关代测通常先于真人）
//   - 首条中招事件带疑似机器人标记的目标整体排除，单独计数
func GetVictimTerminalStats() (*VictimTerminalStats, error) {
	rows := []victimEventRow{}
	err := db.Table("events").
		Select("campaign_id, email, time, message, details").
		Where("message IN (?)", []string{EventClicked, EventDataSubmit}).
		Order("time asc").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	type target struct {
		ua        string
		osField   string // 旧版结构化 browser.os 兜底
		nameField string // 旧版结构化 browser.name 兜底
		bot       bool
		submitted bool
		decided   bool
	}
	targets := map[string]*target{}

	for _, row := range rows {
		key := row.Email + "|" + strconv.FormatInt(row.CampaignId, 10)
		t, ok := targets[key]
		if !ok {
			t = &target{}
			targets[key] = t
		}
		if row.Message == EventDataSubmit {
			t.submitted = true
		}
		// 首条中招事件定终端与机器人标记
		if !t.decided && row.Message == EventClicked {
			var d struct {
				Browser struct {
					UserAgent    string `json:"user-agent"`
					SuspectedBot string `json:"suspected_bot"`
					Name         string `json:"name"`
					OS           string `json:"os"`
				} `json:"browser"`
			}
			_ = json.Unmarshal([]byte(row.Details), &d)
			t.ua = d.Browser.UserAgent
			t.osField = d.Browser.OS
			t.nameField = d.Browser.Name
			t.bot = d.Browser.SuspectedBot != ""
			t.decided = true
		}
	}

	stats := &VictimTerminalStats{Items: []VictimTerminal{}}
	agg := map[string]*VictimTerminal{}
	for _, t := range targets {
		if t.bot {
			stats.BotsExcluded++
			continue
		}
		stats.Total++
		os := parseOSFamily(t.ua)
		if os == "" {
			os = osFromBrowserField(t.osField)
		}
		browser := parseBrowserFamily(t.ua)
		if browser == "" {
			browser = browserFromNameField(t.nameField)
		}
		if os == "" {
			os = "未知系统"
		}
		if browser == "" {
			browser = "未知浏览器"
		}
		key := os + "|" + browser
		vt, ok := agg[key]
		if !ok {
			vt = &VictimTerminal{OS: os, Browser: browser}
			agg[key] = vt
		}
		vt.Count++
		if t.submitted {
			vt.Submitted++
		}
	}

	for _, vt := range agg {
		stats.Items = append(stats.Items, *vt)
	}
	sort.Slice(stats.Items, func(i, j int) bool {
		return stats.Items[i].Count > stats.Items[j].Count
	})
	return stats, nil
}
