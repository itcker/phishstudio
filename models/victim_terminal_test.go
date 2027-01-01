package models

import (
	"gopkg.in/check.v1"
)

func (s *ModelsSuite) TestParseTerminalFamilies(c *check.C) {
	cases := []struct {
		ua          string
		os, browser string
	}{
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36", "Windows", "Chrome"},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0", "Windows", "Edge"},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1", "iOS", "Safari"},
		{"Mozilla/5.0 (Linux; Android 13; HarmonyOS/4.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36", "鸿蒙", "Chrome"},
		{"Mozilla/5.0 (Linux; Android 13; SM-G9810) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/116.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.42", "Android", "微信内置"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36", "macOS", "Chrome"},
		{"Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/78.0.3904.108 Safari/537.36 QIHU 360SE", "Windows", "360 安全"},
		{"Mozilla/5.0 (X11; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/115.0", "Linux", "Firefox"},
		{"", "", ""},
	}
	for _, tc := range cases {
		c.Assert(parseOSFamily(tc.ua), check.Equals, tc.os)
		c.Assert(parseBrowserFamily(tc.ua), check.Equals, tc.browser)
	}
}

// 旧版事件只有结构化 browser.os/name（无原始 UA）时的兜底归类
func (s *ModelsSuite) TestParseBrowserFieldFallback(c *check.C) {
	cases := []struct {
		osField, nameField string
		os, browser        string
	}{
		{"Windows 10", "Chrome", "Windows", "Chrome"},
		{"macOS 14", "Safari", "macOS", "Safari"},
		{"iOS 17", "Mobile Safari", "iOS", "Safari"},
		{"HarmonyOS 4.0", "Huawei Browser", "鸿蒙", "华为浏览器"},
		{"Android 13", "WeChat", "Android", "微信内置"},
		{"", "", "", ""},
	}
	for _, tc := range cases {
		c.Assert(osFromBrowserField(tc.osField), check.Equals, tc.os)
		c.Assert(browserFromNameField(tc.nameField), check.Equals, tc.browser)
	}
}

// 聚合口径：中招去重、机器人排除、提交计数、OS×浏览器分组
func (s *ModelsSuite) TestGetVictimTerminalStats(c *check.C) {
	camp := s.createCampaign(c)
	r := camp.Results[0]

	chromeUA := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	botUA := "Mozilla/5.0 (compatible; curl/8.0)"

	// 真人中招：点击 + 提交（Windows·Chrome 应计 1，其中提交 1）
	c.Assert(r.HandleClickedLink(EventDetails{Browser: map[string]string{"user-agent": chromeUA}}), check.Equals, nil)
	c.Assert(r.HandleFormSubmit(EventDetails{Browser: map[string]string{"user-agent": chromeUA}}), check.Equals, nil)
	// 网关代测：首条点击带机器人标记 → 整体排除
	r2 := camp.Results[1]
	c.Assert(r2.HandleClickedLink(EventDetails{Browser: map[string]string{"user-agent": botUA, "suspected_bot": "ua"}}), check.Equals, nil)
	// 同一目标重复点击不重复计数
	c.Assert(r.HandleClickedLink(EventDetails{Browser: map[string]string{"user-agent": chromeUA}}), check.Equals, nil)
	// 旧式事件：details 只有结构化 browser 字段（无原始 UA）→ 兜底归类
	r3 := camp.Results[2]
	c.Assert(r3.HandleClickedLink(EventDetails{Browser: map[string]string{"name": "Safari", "os": "macOS 14"}}), check.Equals, nil)

	stats, err := GetVictimTerminalStats()
	c.Assert(err, check.Equals, nil)
	c.Assert(stats.Total, check.Equals, 2)
	c.Assert(stats.BotsExcluded, check.Equals, 1)
	c.Assert(len(stats.Items), check.Equals, 2)
	byKey := map[string]VictimTerminal{}
	for _, it := range stats.Items {
		byKey[it.OS+"|"+it.Browser] = it
	}
	chrome := byKey["Windows|Chrome"]
	c.Assert(chrome.Count, check.Equals, 1)
	c.Assert(chrome.Submitted, check.Equals, 1)
	safari := byKey["macOS|Safari"]
	c.Assert(safari.Count, check.Equals, 1)
	c.Assert(safari.Submitted, check.Equals, 0)
}
