package models

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
)

// 凭据报表：聚合演练捕获的「Submitted Data」事件，评估密码强度与风险模式。
//
// 安全边界（设计约束）：
//   - 聚合结果（GetCredentialStats）只包含计数与占比，绝不包含密码明文；
//   - 明细（ExtractSubmittedCredentials）仅供凭据报表页在管理员权限 + 审计下展示。

// CredentialRecord 是一条捕获的凭据提交记录（明细视图，含明文）。
type CredentialRecord struct {
	CampaignID   int64    `json:"campaign_id"`
	CampaignName string   `json:"campaign_name"`
	Email        string   `json:"email"`
	Username     string   `json:"username"`
	Password     string   `json:"password"`
	Time         string   `json:"time"`
	IP           string   `json:"ip"`
	Strength     int      `json:"strength"`      // 0 弱 / 1 一般 / 2 良好 / 3 强
	StrengthText string   `json:"strength_text"` // 中文档位
	Patterns     []string `json:"patterns"`      // 风险模式标签（中文）
}

// CredentialStats 是聚合视图（无明文），供仪表盘与报表页头部使用。
type CredentialStats struct {
	Total          int              `json:"total"`
	UniqueTargets  int              `json:"unique_targets"`
	WeakPercent    float64          `json:"weak_percent"` // 弱 + 一般 占比
	StrengthDist   []StrengthBucket `json:"strength_dist"`
	PatternCounts  []PatternCount   `json:"pattern_counts"`
	ReusedGroups   int              `json:"reused_groups"`   // 同一密码被 ≥2 人使用的组数
	ReusedAccounts int              `json:"reused_accounts"` // 涉及重复密码的记录数
	ByCampaign     []CampaignCount  `json:"by_campaign"`
	ByDay          []DayCount       `json:"by_day"`
}

// StrengthBucket 是强度档位计数。
type StrengthBucket struct {
	Key   string `json:"key"`   // weak/fair/good/strong
	Label string `json:"label"` // 弱/一般/良好/强
	Count int    `json:"count"`
}

// PatternCount 是风险模式计数。
type PatternCount struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// CampaignCount 是按活动的提交计数。
type CampaignCount struct {
	CampaignID   int64  `json:"campaign_id"`
	CampaignName string `json:"campaign_name"`
	Count        int    `json:"count"`
}

// DayCount 是按天的提交计数（凭据捕获趋势）。
type DayCount struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

// 常见弱密码表（国内环境高频弱口令，命中直接判「弱」并归入常见弱密码模式）
var commonWeakPasswords = map[string]bool{
	"123456": true, "123456789": true, "12345678": true, "1234567890": true,
	"111111": true, "000000": true, "666666": true, "888888": true, "999999": true,
	"abc123": true, "abc123456": true, "a123456": true, "a123456789": true,
	"qq123456": true, "taobao123": true, "admin": true, "admin123": true,
	"admin888": true, "root123": true, "password": true, "password1": true,
	"p@ssw0rd": true, "passw0rd": true, "qwerty": true, "qwerty123": true,
	"1qaz2wsx": true, "1q2w3e4r": true, "1q2w3e": true, "asdfghjkl": true,
	"woaini": true, "woaini520": true, "5201314": true, "1314520": true,
	"iloveyou": true, "sunshine": true, "letmein": true, "welcome": true,
	"147258369": true, "987654321": true, "121212": true, "123123": true,
	"112233": true, "123321": true, "654321": true, "789456": true,
}

// 键盘横排序列（连续 ≥4 位视为键盘序列，正反均算）
var keyboardRows = []string{
	"qwertyuiop", "asdfghjkl", "zxcvbnm", "1234567890",
}

// 键盘斜排序列（数字行到字母行的常见斜线组合）
var keyboardDiagonals = []string{
	"1qaz", "2wsx", "3edc", "4rfv", "5tgb", "6yhn", "7ujm",
}

// strengthLabels 与 strengthKeys 按档位下标对应。
var strengthLabels = []string{"弱", "一般", "良好", "强"}
var strengthKeys = []string{"weak", "fair", "good", "strong"}

// patternLabels 是风险模式的统一文案。
var patternLabels = map[string]string{
	"numeric_only": "纯数字",
	"common_weak":  "常见弱密码",
	"keyboard_seq": "键盘序列",
	"same_as_user": "与账号相同",
	"name_related": "含姓名拼音",
	"reused":       "多人共用",
}

// ExtractSubmittedCredentials 拉取全部凭据提交事件并解析。
// 兼容两种 payload 形态：原版 gophish 的值为数组（{"password":["x"]}），
// 本平台为字符串（{"password":"x"}）；字段名按包含关系模糊提取。
func ExtractSubmittedCredentials() ([]CredentialRecord, error) {
	type eventRow struct {
		CampaignID   int64
		CampaignName string
		Email        string
		Time         string
		Details      string
		ResultIP     string
	}
	var rows []eventRow
	err := db.Table("events").
		Select("events.campaign_id, COALESCE(campaigns.name, '未知活动') AS campaign_name, events.email, CAST(events.time AS TEXT) AS time, events.details, COALESCE(results.ip, '') AS result_ip").
		Joins("LEFT JOIN campaigns ON campaigns.id = events.campaign_id").
		Joins("LEFT JOIN results ON results.campaign_id = events.campaign_id AND results.email = events.email").
		Where("events.message = ?", EventDataSubmit).
		Order("events.time DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	records := make([]CredentialRecord, 0, len(rows))
	for _, row := range rows {
		username, password, browserIP := parseSubmitPayload(row.Details)
		if password == "" && username == "" {
			continue // 非凭据类提交（如纯按钮点击）不计入
		}
		ip := browserIP
		if ip == "" {
			ip = row.ResultIP
		}
		rec := CredentialRecord{
			CampaignID:   row.CampaignID,
			CampaignName: row.CampaignName,
			Email:        row.Email,
			Username:     username,
			Password:     password,
			Time:         localEventTime(row.Time),
			IP:           ip,
			Strength:     PasswordStrength(password),
			StrengthText: strengthLabels[PasswordStrength(password)],
			Patterns:     DetectPatterns(password, username, row.Email),
		}
		records = append(records, rec)
	}

	// 多人共用：同一密码（忽略大小写）被 ≥2 条记录使用
	seen := map[string]int{}
	for _, r := range records {
		if r.Password != "" {
			seen[strings.ToLower(r.Password)]++
		}
	}
	for i := range records {
		if records[i].Password != "" && seen[strings.ToLower(records[i].Password)] >= 2 {
			records[i].Patterns = appendUniquePattern(records[i].Patterns, "reused")
		}
	}
	return records, nil
}

// parseSubmitPayload 解析事件 details JSON，返回（账号, 密码, browser.address 中的 IP）。
func parseSubmitPayload(details string) (string, string, string) {
	var parsed struct {
		Payload map[string]interface{} `json:"payload"`
		Browser struct {
			Address string `json:"address"`
		} `json:"browser"`
	}
	if err := json.Unmarshal([]byte(details), &parsed); err != nil {
		return "", "", ""
	}
	var username, password string
	// payload 键顺序不保证，先收集全部键值再做语义匹配
	for key, raw := range parsed.Payload {
		lk := strings.ToLower(key)
		value := firstString(raw)
		if value == "" {
			continue
		}
		switch {
		case strings.Contains(lk, "pass") || strings.Contains(lk, "pwd"):
			if password == "" {
				password = value
			}
		case strings.Contains(lk, "user") || strings.Contains(lk, "account") ||
			strings.Contains(lk, "name") || strings.Contains(lk, "email") || strings.Contains(lk, "login"):
			if username == "" {
				username = value
			}
		}
	}
	return username, password, parsed.Browser.Address
}

// firstString 兼容字符串与字符串数组两种 payload 值形态，取首个非空。
func firstString(raw interface{}) string {
	switch v := raw.(type) {
	case string:
		return v
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

// PasswordStrength 评估密码强度，返回 0弱/1一般/2良好/3强。
// 规则（面向演练报告的可解释口径）：
//
//	弱    ：长度<6、命中常见弱密码表、键盘序列、纯数字且≤8位、单一字符类别且<10位
//	一般  ：长度<8，或字符类别≤2 且长度<12
//	良好  ：字符类别≥3 或长度≥12
//	强    ：字符类别≥3 且长度≥12
func PasswordStrength(password string) int {
	if password == "" {
		return 0
	}
	p := strings.ToLower(password)
	length := len(password)
	if length < 6 || commonWeakPasswords[p] || isKeyboardSequence(p) {
		return 0
	}
	numericOnly := isAllDigits(p)
	if numericOnly && length <= 8 {
		return 0
	}
	classes := charClasses(password)
	if classes == 1 && length < 10 {
		return 0
	}
	switch {
	case classes >= 3 && length >= 12:
		return 3
	case classes >= 3 || length >= 12:
		return 2
	case length >= 8 && classes >= 2:
		return 1
	default:
		return 1
	}
}

// DetectPatterns 识别密码的风险模式（不含 reused，由批量统计补充）。
func DetectPatterns(password, username, email string) []string {
	if password == "" {
		return nil
	}
	p := strings.ToLower(password)
	var patterns []string
	if isAllDigits(p) {
		patterns = appendUniquePattern(patterns, "numeric_only")
	}
	if commonWeakPasswords[p] {
		patterns = appendUniquePattern(patterns, "common_weak")
	}
	if isKeyboardSequence(p) {
		patterns = appendUniquePattern(patterns, "keyboard_seq")
	}
	if username != "" && p == strings.ToLower(username) {
		patterns = appendUniquePattern(patterns, "same_as_user")
	} else if email != "" {
		// 邮箱前缀通常是姓名拼音（zhang.wei / zhang_wei / zhangwei），
		// 去掉分隔符后比对，命中即视为与身份相关
		prefix := strings.ToLower(email)
		if at := strings.Index(prefix, "@"); at > 0 {
			prefix = prefix[:at]
		}
		prefix = stripSeparators(prefix)
		if len(prefix) >= 3 && strings.Contains(stripSeparators(p), prefix) {
			patterns = appendUniquePattern(patterns, "name_related")
		}
	}
	return patterns
}

// stripSeparators 去掉常见分隔符（./-/_），用于姓名拼音比对。
func stripSeparators(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '.' || r == '-' || r == '_' {
			return -1
		}
		return r
	}, s)
}

// isAllDigits 判断是否全为数字。
func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

// isKeyboardSequence 检测键盘序列：横排连续 ≥4 位窗口或斜排组合（正反、包含即命中）。
func isKeyboardSequence(p string) bool {
	if len(p) < 4 {
		return false
	}
	for _, row := range keyboardRows {
		for i := 0; i+4 <= len(row); i++ {
			seg := row[i : i+4]
			if strings.Contains(p, seg) || strings.Contains(p, reverseString(seg)) {
				return true
			}
		}
	}
	for _, d := range keyboardDiagonals {
		if strings.Contains(p, d) || strings.Contains(p, reverseString(d)) {
			return true
		}
	}
	return false
}

// charClasses 统计字符类别数（小写/大写/数字/符号）。
func charClasses(s string) int {
	var lower, upper, digit, symbol bool
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			lower = true
		case r >= 'A' && r <= 'Z':
			upper = true
		case r >= '0' && r <= '9':
			digit = true
		default:
			symbol = true
		}
	}
	n := 0
	for _, b := range []bool{lower, upper, digit, symbol} {
		if b {
			n++
		}
	}
	return n
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func appendUniquePattern(patterns []string, key string) []string {
	for _, existing := range patterns {
		if existing == key {
			return patterns
		}
	}
	return append(patterns, key)
}

// GetCredentialStats 聚合凭据统计（无明文）。
func GetCredentialStats() (*CredentialStats, error) {
	records, err := ExtractSubmittedCredentials()
	if err != nil {
		return nil, err
	}
	stats := &CredentialStats{Total: len(records)}
	stats.StrengthDist = make([]StrengthBucket, 4)
	for i := 0; i < 4; i++ {
		stats.StrengthDist[i] = StrengthBucket{Key: strengthKeys[i], Label: strengthLabels[i]}
	}

	patternTotals := map[string]int{}
	pwUsage := map[string]int{}
	targets := map[string]bool{}
	campaigns := map[int64]*CampaignCount{}
	days := map[string]int{}

	for _, r := range records {
		stats.StrengthDist[r.Strength].Count++
		targets[r.Email] = true
		for _, p := range r.Patterns {
			patternTotals[p]++
		}
		if r.Password != "" {
			key := strings.ToLower(r.Password)
			pwUsage[key]++
		}
		cc, ok := campaigns[r.CampaignID]
		if !ok {
			cc = &CampaignCount{CampaignID: r.CampaignID, CampaignName: r.CampaignName}
			campaigns[r.CampaignID] = cc
		}
		cc.Count++
		if day := dayOf(r.Time); day != "" {
			days[day]++
		}
	}

	stats.UniqueTargets = len(targets)
	if stats.Total > 0 {
		weak := stats.StrengthDist[0].Count + stats.StrengthDist[1].Count
		stats.WeakPercent = float64(weak) * 100 / float64(stats.Total)
	}
	for _, count := range pwUsage {
		if count >= 2 {
			stats.ReusedGroups++
			stats.ReusedAccounts += count
		}
	}
	for key, count := range patternTotals {
		if label, ok := patternLabels[key]; ok {
			stats.PatternCounts = append(stats.PatternCounts, PatternCount{Key: key, Label: label, Count: count})
		}
	}
	sort.Slice(stats.PatternCounts, func(i, j int) bool { return stats.PatternCounts[i].Count > stats.PatternCounts[j].Count })
	for _, cc := range campaigns {
		stats.ByCampaign = append(stats.ByCampaign, *cc)
	}
	sort.Slice(stats.ByCampaign, func(i, j int) bool { return stats.ByCampaign[i].Count > stats.ByCampaign[j].Count })
	for day, count := range days {
		stats.ByDay = append(stats.ByDay, DayCount{Day: day, Count: count})
	}
	sort.Slice(stats.ByDay, func(i, j int) bool { return stats.ByDay[i].Day < stats.ByDay[j].Day })
	return stats, nil
}

// dayOf 从事件时间字符串截取日期部分（兼容多种时区后缀格式）。
func dayOf(eventTime string) string {
	if len(eventTime) >= 10 {
		return eventTime[:10]
	}
	return ""
}

// localEventTime 把数据库事件时间（UTC 存储，带时区后缀）转为本地时间字符串。
// 页面明细、CSV 导出与按天聚合统一使用本地时间。
func localEventTime(s string) string {
	layouts := []string{
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02T15:04:05.999999999-07:00",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if at, err := time.Parse(layout, s); err == nil {
			return at.Local().Format("2006-01-02 15:04:05")
		}
	}
	return s
}

// CredentialFeedItem 凭据捕获流单条（仪表盘滚动展示用，全部脱敏无明文）。
type CredentialFeedItem struct {
	Time         string `json:"time"`
	EmailMasked  string `json:"email_masked"`
	CampaignName string `json:"campaign_name"`
	Strength     int    `json:"strength"`
	StrengthText string `json:"strength_text"`
}

// GetRecentCredentialFeed 最近 limit 条凭据捕获记录（时间倒序，邮箱打码）。
func GetRecentCredentialFeed(limit int) []CredentialFeedItem {
	if limit <= 0 {
		limit = 10
	}
	records, err := ExtractSubmittedCredentials()
	if err != nil {
		return []CredentialFeedItem{}
	}
	// ExtractSubmittedCredentials 按 time 倒序返回
	out := make([]CredentialFeedItem, 0, limit)
	for i, r := range records {
		if i >= limit {
			break
		}
		out = append(out, CredentialFeedItem{
			Time:         r.Time,
			EmailMasked:  maskEmail(r.Email),
			CampaignName: r.CampaignName,
			Strength:     r.Strength,
			StrengthText: r.StrengthText,
		})
	}
	return out
}

// maskEmail 邮箱打码：zhang.wei@corp.cn → zh***@corp.cn。
func maskEmail(email string) string {
	at := strings.Index(email, "@")
	if at <= 2 {
		if at < 0 {
			return email
		}
		return email[:at] + "***" + email[at:]
	}
	return email[:2] + "***" + email[at:]
}
