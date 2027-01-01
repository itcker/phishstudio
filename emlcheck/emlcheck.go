package emlcheck

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// 上传体积护栏（与分析接口的 multipart 上限保持一致）
const (
	maxBodyPartBytes = 8 << 20 // 单个正文分片最多读入 8MB
	maxRawSource     = 1 << 20 // 原始源码回传最多 1MB（超出截断）
	maxRIDs          = 20      // rid 提取上限（防滥用）
)

// CampaignRef 平台活动引用（用于比对邮件链接是否指向本平台钓鱼服务）
type CampaignRef struct {
	Name string
	URL  string
}

// Link 邮件中提取的链接
type Link struct {
	URL   string   `json:"url"`
	Text  string   `json:"text"`
	Count int      `json:"count"`
	Flags []string `json:"flags,omitempty"`
}

// Attachment 邮件附件
type Attachment struct {
	Filename    string   `json:"filename"`
	ContentType string   `json:"content_type"`
	Size        int64    `json:"size"`
	Flags       []string `json:"flags,omitempty"`
}

// Hop 一跳邮件中继（Received 头，原始顺序：最前面的最新）
type Hop struct {
	From string `json:"from"`
	By   string `json:"by"`
	With string `json:"with"`
	For  string `json:"for"`
	Date string `json:"date"`
	Raw  string `json:"raw"`
}

// AuthResult 发件认证结果
type AuthResult struct {
	SPF    string `json:"spf"` // pass/fail/softfail/neutral/none/permerror…
	DKIM   string `json:"dkim"`
	DMARC  string `json:"dmarc"`
	Header string `json:"header"` // 原始 Authentication-Results 头（多值合并）
}

// Signal 一条风险信号（评分明细）
type Signal struct {
	Label  string `json:"label"`
	Points int    `json:"points"`
}

// Report 完整分析报告
type Report struct {
	MessageID   string   `json:"message_id"`
	Subject     string   `json:"subject"`
	From        string   `json:"from"`         // 原始 From 头
	FromDisplay string   `json:"from_display"` // 显示名
	FromAddr    string   `json:"from_addr"`
	FromDomain  string   `json:"from_domain"`
	ReplyTo     string   `json:"reply_to"`
	ReturnPath  string   `json:"return_path"`
	To          []string `json:"to"`
	Cc          []string `json:"cc"`
	Date        string   `json:"date"`

	Auth AuthResult `json:"auth"`
	Hops []Hop      `json:"hops"`

	Links       []Link       `json:"links"`
	Attachments []Attachment `json:"attachments"`
	TextBody    string       `json:"text_body"`
	HTMLBody    string       `json:"html_body"`

	RawSource string `json:"raw_source"`

	RIDs            []string `json:"rids"`             // 链接里携带的平台目标标识（rid 参数）
	PlatformMatches []string `json:"platform_matches"` // 命中的本平台活动名

	Score   int      `json:"score"`
	Level   string   `json:"level"` // 低危/中危/高危/严重
	Signals []Signal `json:"signals"`
}

/* ============================ 正则与常量表 ============================ */

var (
	aTagRe = regexp.MustCompile(`(?is)<a\s[^>]*href\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))[^>]*>(.*?)</a>`)
	tagRe  = regexp.MustCompile(`(?is)<[^>]+>`)

	bareURLRe    = regexp.MustCompile(`(?i)\b(?:https?|ftp)://[^\s<>"'）)]+`)
	domainInText = regexp.MustCompile(`(?i)(?:[a-z0-9][a-z0-9-]*\.)+[a-z]{2,}`)

	spfRe   = regexp.MustCompile(`(?i)\bspf=([a-z]+)`)
	dkimRe  = regexp.MustCompile(`(?i)\bdkim=([a-z]+)`)
	dmarcRe = regexp.MustCompile(`(?i)\bdmarc=([a-z]+)`)

	passwordInputRe = regexp.MustCompile(`(?i)<input[^>]*type\s*=\s*["']?password`)

	hopFromRe = regexp.MustCompile(`(?i)\bfrom\s+(\S+)`)
	hopByRe   = regexp.MustCompile(`(?i)\bby\s+(\S+)`)
	hopWithRe = regexp.MustCompile(`(?i)\bwith\s+([^\s;]+)`)
	hopForRe  = regexp.MustCompile(`(?i)\bfor\s+<?([^\s;>]+)`)
	hopDateRe = regexp.MustCompile(`(?s);\s*(.+)$`)

	ridQueryRe = regexp.MustCompile(`(?i)[?&]rid=([a-zA-Z0-9]+)`)
)

var shorteners = map[string]bool{
	"bit.ly": true, "t.cn": true, "tinyurl.com": true, "is.gd": true,
	"dwz.cn": true, "url.ms": true, "goo.gl": true, "ow.ly": true,
	"shorturl.at": true, "xhslink.com": true,
}

// 高危附件扩展名
var dangerousExts = map[string]bool{
	".exe": true, ".scr": true, ".js": true, ".vbs": true, ".ps1": true,
	".bat": true, ".cmd": true, ".hta": true, ".jar": true, ".lnk": true,
	".iso": true, ".img": true, ".cpl": true, ".msi": true,
	".docm": true, ".xlsm": true, ".apk": true,
}

// 双重扩展名的前置「伪装」扩展名
var decoyExts = map[string]bool{
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".jpg": true, ".jpeg": true, ".png": true, ".txt": true, ".htm": true, ".html": true,
}

// 知名品牌 → 官方域名（仿冒检测用）
var brandDomains = []struct {
	Name    string
	Keys    []string // 显示名/主题中出现的关键词
	Domains []string // 官方域名
}{
	{"腾讯/QQ 邮箱", []string{"腾讯", "QQ邮箱", "QQ邮箱", "QQ 邮箱", "Tencent"}, []string{"qq.com", "tencent.com", "qmail.com"}},
	{"微信", []string{"微信", "WeChat"}, []string{"qq.com", "tencent.com", "wechat.com", "weixin.qq.com"}},
	{"网易邮箱", []string{"网易", "163邮箱", "126邮箱", "NetEase"}, []string{"163.com", "126.com", "netease.com"}},
	{"支付宝", []string{"支付宝", "Alipay"}, []string{"alipay.com", "alibaba.com", "taobao.com"}},
	{"阿里云", []string{"阿里云", "Aliyun", "Alibaba"}, []string{"aliyun.com", "alibaba.com", "taobao.com"}},
	{"京东", []string{"京东", "JD"}, []string{"jd.com"}},
	{"百度", []string{"百度", "Baidu"}, []string{"baidu.com"}},
	{"微软", []string{"微软", "Microsoft", "Outlook", "Office365", "Office 365"}, []string{"microsoft.com", "outlook.com", "hotmail.com", "office.com", "live.com"}},
	{"苹果", []string{"苹果", "Apple", "iCloud"}, []string{"apple.com", "icloud.com"}},
	{"谷歌", []string{"谷歌", "Google", "Gmail"}, []string{"google.com", "gmail.com"}},
	{"微博", []string{"微博", "Weibo"}, []string{"weibo.com"}},
	{"抖音", []string{"抖音", "Douyin"}, []string{"douyin.com", "bytedance.com"}},
}

// 主题/正文紧迫性话术
var urgencyPatterns = []string{
	"紧急", "立即", "马上", "尽快", "限时", "最后", "账号将被", "帐号将被",
	"冻结", "停用", "注销", "过期", "到期", "解冻", "异常登录", "身份验证", "实名认证",
	"urgent", "immediately", "suspend", "verify your", "final warning",
}

/* ============================ 解析主流程 ============================ */

// Analyze 解析原始 .eml 内容并产出安全分析报告。campaigns 为本平台活动
// 列表（名称 + 钓鱼页 URL），用于判定邮件是否指向本平台钓鱼服务。
func Analyze(raw []byte, campaigns []CampaignRef) (*Report, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	rep := &Report{
		To: []string{}, Cc: []string{},
		Hops: []Hop{}, Links: []Link{}, Attachments: []Attachment{},
		RIDs: []string{}, PlatformMatches: []string{}, Signals: []Signal{},
		Auth: AuthResult{SPF: "无", DKIM: "无", DMARC: "无"},
	}
	if len(raw) > maxRawSource {
		rep.RawSource = string(raw[:maxRawSource]) + "\n… [原始内容超过 1MB，已截断]"
	} else {
		rep.RawSource = string(raw)
	}
	h := msg.Header

	rep.MessageID = h.Get("Message-Id")
	rep.Subject = decodeHeader(h.Get("Subject"))
	rep.Date = h.Get("Date")
	rep.From = h.Get("From")
	rep.ReplyTo = h.Get("Reply-To")
	rep.ReturnPath = h.Get("Return-Path")

	// 地址解析（解析失败保留原文）
	if addr, err := parseFirstAddress(rep.From); err == nil {
		rep.FromDisplay = addr.Name
		rep.FromAddr = addr.Address
		rep.FromDomain = domainOf(addr.Address)
	} else {
		rep.FromDisplay = rep.From
	}
	rep.To = parseAddressList(h.Get("To"))
	rep.Cc = parseAddressList(h.Get("Cc"))

	// 发件认证
	if vals := h["Authentication-Results"]; len(vals) > 0 {
		rep.Auth.Header = strings.Join(vals, "\n")
		joined := strings.ToLower(rep.Auth.Header)
		if m := spfRe.FindStringSubmatch(joined); m != nil {
			rep.Auth.SPF = m[1]
		}
		if m := dkimRe.FindStringSubmatch(joined); m != nil {
			rep.Auth.DKIM = m[1]
		}
		if m := dmarcRe.FindStringSubmatch(joined); m != nil {
			rep.Auth.DMARC = m[1]
		}
	}

	// 中继链路（保持头部原序：第一条最新）
	for _, rcvd := range h["Received"] {
		rcvd = strings.TrimSpace(rcvd)
		hop := Hop{Raw: rcvd}
		if m := hopFromRe.FindStringSubmatch(rcvd); m != nil {
			hop.From = m[1]
		}
		if m := hopByRe.FindStringSubmatch(rcvd); m != nil {
			hop.By = m[1]
		}
		if m := hopWithRe.FindStringSubmatch(rcvd); m != nil {
			hop.With = m[1]
		}
		if m := hopForRe.FindStringSubmatch(rcvd); m != nil {
			hop.For = m[1]
		}
		if m := hopDateRe.FindStringSubmatch(rcvd); m != nil {
			hop.Date = strings.TrimSpace(m[1])
		}
		rep.Hops = append(rep.Hops, hop)
	}

	// 正文/附件递归解析
	ct := h.Get("Content-Type")
	mediatype, params, err := mime.ParseMediaType(ct)
	if err != nil {
		mediatype = "text/plain"
	}
	if strings.HasPrefix(mediatype, "multipart/") && params["boundary"] != "" {
		mr := multipart.NewReader(msg.Body, params["boundary"])
		walkMultipart(mr, rep)
	} else {
		absorbPart(mediatype, "", h.Get("Content-Transfer-Encoding"), msg.Body, rep)
	}

	// HTML 里兜底捞链接（含 <a> 之外的裸链接），再统一归类打标
	rep.collectLinks()
	rep.flagAttachments()
	rep.matchPlatform(campaigns)
	rep.score()
	return rep, nil
}

// walkMultipart 递归遍历 multipart 结构，收集正文与附件
func walkMultipart(mr *multipart.Reader, rep *Report) {
	for {
		p, err := mr.NextPart()
		if err != nil {
			return
		}
		ct, _, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
		if strings.HasPrefix(ct, "multipart/") {
			boundary := p.Header.Get("Content-Type")
			_, params, err := mime.ParseMediaType(boundary)
			if err == nil && params["boundary"] != "" {
				walkMultipart(multipart.NewReader(p, params["boundary"]), rep)
			}
			continue
		}
		absorbPart(ct, decodeHeader(p.FileName()), p.Header.Get("Content-Transfer-Encoding"), p, rep)
	}
}

// absorbPart 处理单个叶子分片：正文读入、附件计数。
// 注意：Go 的 net/mail / multipart 都不会解码 base64（multipart 仅自动解
// quoted-printable 并删掉对应头），base64 必须在这里自行包解码器。
func absorbPart(ct, filename, cte string, body io.Reader, rep *Report) {
	var r io.Reader = body
	switch strings.ToLower(strings.TrimSpace(cte)) {
	case "base64":
		// base64.NewDecoder 忽略 MIME 折行中的 \r\n
		r = base64.NewDecoder(base64.StdEncoding, r)
	case "quoted-printable":
		r = quotedprintable.NewReader(r)
	}
	if filename != "" || strings.Contains(ct, "attachment") {
		n, _ := io.Copy(io.Discard, r) // 整封邮件已在内存且有 32MB 上限，附件计数无需再截断
		rep.Attachments = append(rep.Attachments, Attachment{
			Filename:    filename,
			ContentType: ct,
			Size:        n,
		})
		return
	}
	data, _ := io.ReadAll(io.LimitReader(r, maxBodyPartBytes+1))
	text := string(data)
	switch {
	case strings.HasPrefix(ct, "text/html"):
		if rep.HTMLBody == "" {
			rep.HTMLBody = text
		}
	case strings.HasPrefix(ct, "text/plain"), ct == "":
		if rep.TextBody == "" {
			rep.TextBody = text
		}
	}
}

/* ============================ 链接与附件归类 ============================ */

// collectLinks 从正文提取全部链接，合并去重并打风险标
func (rep *Report) collectLinks() {
	type entry struct {
		texts map[string]bool
		count int
	}
	agg := map[string]*entry{}

	add := func(u, text string) {
		u = strings.TrimSpace(u)
		if u == "" || len(u) > 2048 {
			return
		}
		e, ok := agg[u]
		if !ok {
			e = &entry{texts: map[string]bool{}}
			agg[u] = e
		}
		e.count++
		if text != "" && len(text) <= 100 {
			e.texts[strings.TrimSpace(text)] = true
		}
	}

	if rep.HTMLBody != "" {
		for _, m := range aTagRe.FindAllStringSubmatch(rep.HTMLBody, -1) {
			href := m[1]
			if href == "" {
				href = m[2]
			}
			if href == "" {
				href = m[3]
			}
			text := tagRe.ReplaceAllString(m[4], " ")
			text = strings.TrimSpace(text)
			add(href, text)
		}
		for _, m := range bareURLRe.FindAllStringSubmatchIndex(rep.HTMLBody, -1) {
			add(cleanTail(rep.HTMLBody[m[0]:m[1]]), "")
		}
	}
	if rep.TextBody != "" {
		for _, m := range bareURLRe.FindAllStringSubmatchIndex(rep.TextBody, -1) {
			add(cleanTail(rep.TextBody[m[0]:m[1]]), "")
		}
	}

	for u, e := range agg {
		link := Link{URL: u, Count: e.count}
		for t := range e.texts {
			if link.Text == "" {
				link.Text = t
			}
		}
		link.Flags = flagLink(u, link.Text)
		rep.Links = append(rep.Links, link)
	}
	sort.Slice(rep.Links, func(i, j int) bool { return rep.Links[i].Count > rep.Links[j].Count })
}

func cleanTail(u string) string {
	return strings.TrimRight(u, ".,;、)）】>》")
}

// flagLink 单条链接的风险标
func flagLink(rawURL, text string) []string {
	flags := []string{}
	u, err := url.Parse(rawURL)
	if err != nil {
		return flags
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return flags
	}
	if net.ParseIP(host) != nil {
		flags = append(flags, "IP 直链")
	}
	if strings.Contains(host, "xn--") {
		flags = append(flags, "punycode 域名")
	}
	if u.User != nil {
		flags = append(flags, "URL 含用户凭证")
	}
	if shorteners[host] {
		flags = append(flags, "短链接服务")
	}
	if u.Scheme == "http" {
		flags = append(flags, "非加密 HTTP")
	}
	if p := u.Port(); p != "" && p != "80" && p != "443" {
		flags = append(flags, "非常规端口 "+p)
	}
	// 文字与真实目标不符：链接文字里出现的域名 ≠ 实际跳转域名（按注册域比较，避免子域误报）
	if host2 := hostOfText(text); host2 != "" && regDomain(host2) != regDomain(host) {
		flags = append(flags, "文字与链接不符")
	}
	return flags
}

// hostOfText 从链接文字中提取看起来像域名的 token
func hostOfText(text string) string {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return ""
	}
	if u, err := url.Parse(text); err == nil && u.Hostname() != "" {
		return strings.ToLower(u.Hostname())
	}
	if m := domainInText.FindString(text); m != "" {
		return m
	}
	return ""
}

// 常见二级后缀（这类 TLD 的注册域在倒数第三级）
var twoLabelTLDs = map[string]bool{
	"com.cn": true, "net.cn": true, "org.cn": true, "gov.cn": true, "edu.cn": true, "ac.cn": true,
	"co.uk": true, "com.hk": true, "com.tw": true, "com.sg": true, "com.au": true, "co.jp": true,
}

// regDomain 取 host 的注册域（近似：最后两/三个标签），用于宽松同域比较
func regDomain(host string) string {
	host = strings.TrimPrefix(strings.ToLower(host), "www.")
	labels := strings.Split(host, ".")
	if len(labels) >= 3 {
		last2 := strings.Join(labels[len(labels)-2:], ".")
		if twoLabelTLDs[last2] {
			return strings.Join(labels[len(labels)-3:], ".")
		}
	}
	if len(labels) >= 2 {
		return strings.Join(labels[len(labels)-2:], ".")
	}
	return host
}

// flagAttachments 附件风险标（危险扩展名/双重扩展名/HTML 附件/压缩包）
func (rep *Report) flagAttachments() {
	for i, a := range rep.Attachments {
		name := strings.ToLower(a.Filename)
		switch {
		case strings.HasSuffix(name, ".html"), strings.HasSuffix(name, ".htm"):
			a.Flags = append(a.Flags, "HTML 附件（常见于凭据钓鱼）")
		case strings.HasSuffix(name, ".zip"), strings.HasSuffix(name, ".rar"), strings.HasSuffix(name, ".7z"):
			a.Flags = append(a.Flags, "压缩包（可能内嵌恶意文件）")
		}
		dots := strings.Split(name, ".")
		if len(dots) >= 3 {
			last := "." + dots[len(dots)-1]
			prev := "." + dots[len(dots)-2]
			if dangerousExts[last] && decoyExts[prev] {
				a.Flags = append(a.Flags, "双重扩展名（伪装成 "+prev+" 文件）")
			}
		}
		if dangerousExts["."+dots[len(dots)-1]] {
			a.Flags = append(a.Flags, "高危可执行类型")
		}
		rep.Attachments[i] = a
	}
}

/* ============================ 平台活动比对 ============================ */

// matchPlatform 判定邮件链接是否指向本平台钓鱼服务（host 级匹配 + rid 参数提取）
func (rep *Report) matchPlatform(campaigns []CampaignRef) {
	byHost := map[string][]string{}
	for _, c := range campaigns {
		if c.URL == "" {
			continue
		}
		if u, err := url.Parse(c.URL); err == nil && u.Hostname() != "" {
			host := strings.ToLower(u.Hostname())
			byHost[host] = append(byHost[host], c.Name)
		}
	}
	seen := map[string]bool{}
	for _, l := range rep.Links {
		if m := ridQueryRe.FindStringSubmatch(l.URL); m != nil && len(rep.RIDs) < maxRIDs && !seen[m[1]] {
			seen[m[1]] = true
			rep.RIDs = append(rep.RIDs, m[1])
		}
		u, err := url.Parse(l.URL)
		if err != nil {
			continue
		}
		host := strings.ToLower(u.Hostname())
		for _, name := range byHost[host] {
			if !seen["camp:"+name] {
				seen["camp:"+name] = true
				rep.PlatformMatches = append(rep.PlatformMatches, name)
			}
		}
	}
}

/* ============================ 风险评分 ============================ */

// score 汇总风险信号并计算 0-100 分
func (rep *Report) score() {
	add := func(label string, pts int) {
		if pts <= 0 {
			return
		}
		rep.Signals = append(rep.Signals, Signal{Label: label, Points: pts})
	}

	// —— 发件认证 ——
	switch strings.ToLower(rep.Auth.SPF) {
	case "fail":
		add("SPF 验证失败（发件 IP 未授权）", 25)
	case "softfail":
		add("SPF 软失败", 15)
	case "none", "无", "":
		add("缺少 SPF 验证结果", 6)
	}
	switch strings.ToLower(rep.Auth.DKIM) {
	case "fail":
		add("DKIM 签名验证失败", 20)
	case "none", "无", "":
		add("缺少 DKIM 验证结果", 5)
	}
	switch strings.ToLower(rep.Auth.DMARC) {
	case "fail":
		add("DMARC 策略校验失败", 15)
	case "none", "无", "":
		add("缺少 DMARC 验证结果", 5)
	}

	// —— 发件身份 ——
	if rep.FromDomain != "" {
		if rp := domainOf(rep.ReturnPath); rp != "" && rp != rep.FromDomain {
			add("Return-Path 与发件域不一致", 8)
		}
		if rt := domainOf(rep.ReplyTo); rt != "" && rt != rep.FromDomain {
			add("Reply-To 与发件域不一致（回复劫持）", 10)
		}
		// 显示名/主题里出现品牌词，但发件域不是官方域名
		brandHits := 0
		probe := rep.FromDisplay + " " + rep.Subject
		for _, b := range brandDomains {
			if !containsAny(probe, b.Keys) {
				continue
			}
			official := false
			for _, d := range b.Domains {
				if rep.FromDomain == d || strings.HasSuffix(rep.FromDomain, "."+d) {
					official = true
					break
				}
			}
			if !official {
				add("仿冒知名品牌「"+b.Name+"」", 12)
				brandHits++
				if brandHits >= 2 {
					break
				}
			}
		}
	}

	// —— 链路特征（每类信号只计一次/封顶） ——
	hasIP, hasPuny, hasCred, hasPort := false, false, false, false
	httpN, shortN, mismatchN := 0, 0, 0
	for _, l := range rep.Links {
		for _, f := range l.Flags {
			switch {
			case strings.HasPrefix(f, "IP 直链"):
				hasIP = true
			case strings.HasPrefix(f, "punycode"):
				hasPuny = true
			case strings.HasPrefix(f, "URL 含用户凭证"):
				hasCred = true
			case strings.HasPrefix(f, "短链接"):
				shortN++
			case strings.HasPrefix(f, "非加密"):
				httpN++
			case strings.HasPrefix(f, "非常规端口"):
				hasPort = true
			case strings.HasPrefix(f, "文字与链接不符"):
				mismatchN++
			}
		}
	}
	if hasIP {
		add("链接使用裸 IP 地址", 10)
	}
	if hasPuny {
		add("链接含 punycode 混淆域名", 10)
	}
	if hasCred {
		add("URL 内嵌用户凭证（@ 混淆）", 8)
	}
	if shortN > 0 {
		pts := 8 * shortN
		if pts > 16 {
			pts = 16
		}
		add("使用短链接服务跳转", pts)
	}
	if httpN > 0 {
		pts := 3 * httpN
		if pts > 6 {
			pts = 6
		}
		add("链接使用非加密 HTTP", pts)
	}
	if hasPort {
		add("链接指向非常规端口", 5)
	}
	if mismatchN > 0 {
		pts := 12 * mismatchN
		if pts > 24 {
			pts = 24
		}
		add("链接文字与实际跳转不符", pts)
	}

	// —— 附件特征 ——
	dangerN, hasDouble, htmlAtt, hasArchive := 0, false, false, false
	for _, a := range rep.Attachments {
		for _, f := range a.Flags {
			switch {
			case strings.HasPrefix(f, "高危可执行"):
				dangerN++
			case strings.HasPrefix(f, "双重扩展名"):
				hasDouble = true
			case strings.HasPrefix(f, "HTML 附件"):
				htmlAtt = true
			case strings.HasPrefix(f, "压缩包"):
				hasArchive = true
			}
		}
	}
	if dangerN > 0 {
		pts := 15 * dangerN
		if pts > 25 {
			pts = 25
		}
		add("包含高危可执行附件", pts)
	}
	if hasDouble {
		add("附件使用双重扩展名伪装", 10)
	}
	if htmlAtt {
		add("包含 HTML 附件（凭据钓鱼常用载体）", 8)
	}
	if hasArchive {
		add("包含压缩包附件", 4)
	}

	// —— 内容话术 ——
	if containsAny(rep.Subject, urgencyPatterns) {
		add("主题含紧迫性话术", 6)
	}
	plainText := rep.TextBody + " " + stripTags(rep.HTMLBody)
	if containsAny(plainText, urgencyPatterns) {
		add("正文含紧迫性话术", 5)
	}
	if passwordInputRe.MatchString(rep.HTMLBody) {
		add("页面包含密码输入框", 8)
	}

	// 汇总
	total := 0
	for _, s := range rep.Signals {
		total += s.Points
	}
	if total > 100 {
		total = 100
	}
	sort.SliceStable(rep.Signals, func(i, j int) bool { return rep.Signals[i].Points > rep.Signals[j].Points })
	rep.Score = total
	switch {
	case total >= 75:
		rep.Level = "严重"
	case total >= 50:
		rep.Level = "高危"
	case total >= 25:
		rep.Level = "中危"
	default:
		rep.Level = "低危"
	}
}

/* ============================ 工具函数 ============================ */

// decodeHeader 解码 MIME encoded-word（=?UTF-8?B?...?= / GB2312 等）
func decodeHeader(s string) string {
	if s == "" || !strings.Contains(s, "=?") {
		return s
	}
	dec := &mime.WordDecoder{
		CharsetReader: func(charset string, input io.Reader) (io.Reader, error) {
			switch strings.ToLower(charset) {
			case "gb2312", "gbk", "gb18030":
				return simplifiedchinese.GB18030.NewDecoder().Reader(input), nil
			case "hz-gb2312":
				return simplifiedchinese.HZGB2312.NewDecoder().Reader(input), nil
			default:
				return nil, charsetErr(charset)
			}
		},
	}
	if out, err := dec.DecodeHeader(s); err == nil {
		return out
	}
	return s
}

type charsetErr string

func (e charsetErr) Error() string { return "不支持的字符集: " + string(e) }

func parseFirstAddress(s string) (*mail.Address, error) {
	if s == "" {
		return nil, charsetErr("empty")
	}
	list, err := mail.ParseAddressList(decodeHeader(s))
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return list[0], nil
}

func parseAddressList(s string) []string {
	out := []string{}
	if s == "" {
		return out
	}
	list, err := mail.ParseAddressList(decodeHeader(s))
	if err != nil {
		return []string{s}
	}
	for _, a := range list {
		if a.Name != "" {
			out = append(out, a.Name+" <"+a.Address+">")
		} else {
			out = append(out, a.Address)
		}
	}
	return out
}

func domainOf(addr string) string {
	i := strings.LastIndex(addr, "@")
	if i < 0 {
		return ""
	}
	return strings.ToLower(addr[i+1:])
}

func stripTags(html string) string {
	return tagRe.ReplaceAllString(html, " ")
}

func containsAny(s string, keys []string) bool {
	if s == "" {
		return false
	}
	ls := strings.ToLower(s)
	for _, k := range keys {
		if strings.Contains(ls, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

// FmtSize 字节数人性化（前端与测试共用）
func FmtSize(n int64) string {
	if n >= 1<<20 {
		return strconv.FormatInt(n>>20, 10) + " MB"
	}
	if n >= 1<<10 {
		return strconv.FormatInt(n>>10, 10) + " KB"
	}
	return strconv.FormatInt(n, 10) + " B"
}
