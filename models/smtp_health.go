package models

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// SMTPHealthItem 发信通道健康检查的单项结果
type SMTPHealthItem struct {
	Name       string `json:"name"`
	Status     string `json:"status"` // pass / warn / fail / info
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion,omitempty"`
}

// SMTPHealthReport 发信通道健康报告（SPF/DMARC/MX/PTR/RBL）
type SMTPHealthReport struct {
	FromDomain string           `json:"from_domain"`
	SMTPHost   string           `json:"smtp_host"`
	Score      int              `json:"score"`
	Grade      string           `json:"grade"`
	Items      []SMTPHealthItem `json:"items"`
}

// 常用黑名单（RBL）。Spamhaus/Barracuda 对公共 DNS 出口限流，
// 查询失败按 info 处理而不是 fail，避免误报；Spamhaus zen 的
// 127.0.0.10/11 是 PBL（提交段策略清单，非垃圾源），单独按 warn 处理。
var healthRBLs = []string{
	"zen.spamhaus.org",
	"b.barracudacentral.org",
}

// healthDNSServers 健康检查直连的公共 DNS（阿里 / 腾讯 DNSPod）。
var healthDNSServers = []string{"223.5.5.5:53", "119.29.29.29:53"}

// healthResolver 健康检查专用解析器：绕过本机/网关 DNS，直连公共 DNS 查询。
// 收件方做 SPF/DMARC 校验用的是公网视角，而本机解析器可能不转发 TXT 查询
// （部分路由器/安全软件把 TXT 当 DNS 隧道特征拦截）或给查询名追加搜索域后缀，
// 曾把 qq.com 误报成"未发布 SPF 记录"。PreferGo 强制走 Go 自带 DNS 实现，
// 避免 Windows 系统 DNS API 受本机缓存与搜索域影响。
var healthResolver = &net.Resolver{
	PreferGo: true,
	Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		d := net.Dialer{}
		var lastErr error
		for _, server := range healthDNSServers {
			conn, err := d.DialContext(ctx, "udp", server)
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		return nil, lastErr
	},
}

// dnsUnqueryable 区分"确认无记录"与"查询失败"：NXDOMAIN/无数据是可下结论的
// 未命中（返回 false），超时/拒绝等只说明这次没查到（返回 true），不能据此
// 断言"未发布记录"。
func dnsUnqueryable(err error) bool {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return !dnsErr.IsNotFound
	}
	return !strings.Contains(err.Error(), "no such host")
}

// reverseIP 把 IP 反转成 RBL 查询前缀（1.2.3.4 → 4.3.2.1）
func reverseIP(ip net.IP) string {
	if v4 := ip.To4(); v4 != nil {
		parts := make([]string, 4)
		for i, b := range v4 {
			parts[3-i] = itoa(int(b))
		}
		return strings.Join(parts, ".")
	}
	// IPv6 按 32 个半字节展开反转
	hexed := make([]string, 32)
	for i, b := range ip.To16() {
		hexed[31-2*i] = hexDigit(b >> 4)
		hexed[30-2*i] = hexDigit(b & 0xf)
	}
	return strings.Join(hexed, ".")
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	digits := ""
	for i > 0 {
		digits = string(rune('0'+i%10)) + digits
		i /= 10
	}
	return digits
}

func hexDigit(b byte) string {
	if b < 10 {
		return string(rune('0' + b))
	}
	return string(rune('a' + b - 10))
}

// spfAllMechanism 提取 SPF 记录的 all 机制（-all/~all/?all/+all），无则返回空串
func spfAllMechanism(txt string) string {
	for _, field := range strings.Fields(txt) {
		if strings.EqualFold(field, "-all") {
			return "-all"
		}
		if strings.EqualFold(field, "~all") {
			return "~all"
		}
		if strings.EqualFold(field, "?all") {
			return "?all"
		}
		if strings.EqualFold(field, "+all") {
			return "+all"
		}
	}
	return ""
}

// dmarcPolicy 提取 DMARC 记录的 p= 策略（none/quarantine/reject），无则返回空串
func dmarcPolicy(txt string) string {
	for _, field := range strings.Fields(txt) {
		if len(field) > 2 && strings.EqualFold(field[:2], "p=") {
			return strings.ToLower(strings.TrimSuffix(field[2:], ";"))
		}
	}
	return ""
}

// validDomain 粗验域名可查性：仅小写字母/数字/点/连字符且至少一个点
func validDomain(domain string) bool {
	if len(domain) < 4 || !strings.Contains(domain, ".") {
		return false
	}
	for _, r := range domain {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// gradeFromScore 把 0-100 分映射为等级
func gradeFromScore(score int) string {
	switch {
	case score >= 85:
		return "优"
	case score >= 70:
		return "良"
	case score >= 50:
		return "中"
	default:
		return "差"
	}
}

// lookupTXT 经公共 DNS 的带超时 TXT 查询。第二个返回值为 true 表示查询
// 超时/被拒，空结果不能作为"无记录"的结论。
func lookupTXT(ctx context.Context, name string) ([]string, bool) {
	txts, err := healthResolver.LookupTXT(ctx, name)
	if err != nil {
		return nil, dnsUnqueryable(err)
	}
	return txts, false
}

// CheckSMTPHealth 对发件配置做 DNS 层健康检查（公共 DNS 视角，直连
// 223.5.5.5 / 119.29.29.29，不受本机 DNS 环境影响）：
// SPF / DMARC / MX / 发信主机 PTR / RBL 黑名单，输出加权评分与中文建议。
// 纯网络诊断，不修改任何数据。
func CheckSMTPHealth(fromAddress, host string) SMTPHealthReport {
	report := SMTPHealthReport{
		SMTPHost: host,
		Items:    []SMTPHealthItem{},
	}

	// 提取发件域名（FromAddress 形如 "姓名 <user@domain>" 或裸地址）
	addr := fromAddress
	if i := strings.LastIndex(addr, "<"); i != -1 {
		addr = addr[i+1:]
	}
	if i := strings.LastIndex(addr, ">"); i != -1 {
		addr = addr[:i]
	}
	if i := strings.LastIndex(addr, "@"); i != -1 {
		addr = addr[i+1:]
	}
	report.FromDomain = strings.Trim(strings.ToLower(addr), " .")

	baseCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	withTimeout := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(baseCtx, 3*time.Second)
	}

	score := 0

	// --- 1. SPF（25 分）---
	if !validDomain(report.FromDomain) {
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "发件地址",
			Status:     "fail",
			Detail:     "无法从发件地址中解析出有效域名：" + fromAddress,
			Suggestion: "发件人应为 形如 user@domain.tld 的地址（domain 部分须为可公网解析的域名）",
		})
		report.Score = 0
		report.Grade = gradeFromScore(0)
		return report
	}
	// 发件域为裸 IP（如 user@192.168.1.5）时 SPF/DMARC/MX 认证检查不适用，按 info 展示
	ipLiteral := net.ParseIP(report.FromDomain) != nil
	spfCtx, spfCancel := withTimeout()
	spfRaw, spfUnqueryable := lookupTXT(spfCtx, report.FromDomain)
	spfCancel()
	spfRecords := []string{}
	for _, txt := range spfRaw {
		lower := strings.ToLower(txt)
		// 匹配 "v=spf1 " 带尾随空格（或整条恰为 "v=spf1"），避免误匹配 v=spf10 之类的记录
		if lower == "v=spf1" || strings.HasPrefix(lower, "v=spf1 ") {
			spfRecords = append(spfRecords, txt)
		}
	}
	spfRecord := ""
	if len(spfRecords) == 1 {
		spfRecord = spfRecords[0]
	}
	allMech := spfAllMechanism(spfRecord)
	switch {
	case ipLiteral:
		report.Items = append(report.Items, SMTPHealthItem{
			Name:   "SPF 记录",
			Status: "info",
			Detail: "发件域为裸 IP 地址，SPF 检查不适用",
		})
	case spfUnqueryable:
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "SPF 记录",
			Status:     "warn",
			Detail:     "公共 DNS 不可达，SPF 查询超时，无法确认是否发布记录",
			Suggestion: "检查本机到公共 DNS（223.5.5.5 / 119.29.29.29）的 UDP 53 出口是否被防火墙拦截，恢复后重测",
		})
	case len(spfRecords) > 1:
		// RFC 7208：一个域名发布多条 SPF 记录属 permerror，收件方按无效记录处理
		score += 5
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "SPF 记录",
			Status:     "warn",
			Detail:     fmt.Sprintf("%s 发布了 %d 条 SPF 记录（多条 SPF 属 permerror，收件方会判为无效）", report.FromDomain, len(spfRecords)),
			Suggestion: "只保留一条记录，将 include/ip4 等机制合并进同一条后删除其余",
		})
	case spfRecord == "":
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "SPF 记录",
			Status:     "fail",
			Detail:     report.FromDomain + " 未发布 SPF 记录",
			Suggestion: "在 DNS 添加 v=spf1 include:<发信服务商> -all；无 SPF 的域名发出的邮件极易进垃圾箱",
		})
	case allMech == "-all":
		score += 25
		report.Items = append(report.Items, SMTPHealthItem{
			Name:   "SPF 记录",
			Status: "pass",
			Detail: spfRecord,
		})
	case allMech == "~all":
		score += 20
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "SPF 记录",
			Status:     "pass",
			Detail:     spfRecord,
			Suggestion: "all 机制为 ~all（软失败），条件允许时收紧为 -all 可进一步提升可信度",
		})
	default:
		score += 5
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "SPF 记录",
			Status:     "warn",
			Detail:     spfRecord,
			Suggestion: "all 机制为 " + allMech + "，几乎不产生拒绝效力，建议收紧为 -all",
		})
	}

	// --- 2. DMARC（25 分）---
	dmarcCtx, dmarcCancel := withTimeout()
	dmarcRaw, dmarcUnqueryable := lookupTXT(dmarcCtx, "_dmarc."+report.FromDomain)
	dmarcCancel()
	dmarcRecord := ""
	for _, txt := range dmarcRaw {
		if strings.HasPrefix(strings.ToLower(txt), "v=dmarc1") {
			dmarcRecord = txt
			break
		}
	}
	switch policy := dmarcPolicy(dmarcRecord); {
	case ipLiteral:
		report.Items = append(report.Items, SMTPHealthItem{
			Name:   "DMARC 记录",
			Status: "info",
			Detail: "发件域为裸 IP 地址，DMARC 检查不适用",
		})
	case dmarcUnqueryable:
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "DMARC 记录",
			Status:     "warn",
			Detail:     "公共 DNS 不可达，DMARC 查询超时，无法确认是否发布记录",
			Suggestion: "检查本机到公共 DNS（223.5.5.5 / 119.29.29.29）的 UDP 53 出口是否被防火墙拦截，恢复后重测",
		})
	case dmarcRecord == "":
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "DMARC 记录",
			Status:     "fail",
			Detail:     "_dmarc." + report.FromDomain + " 未发布 DMARC 记录",
			Suggestion: "发布 v=DMARC1; p=quarantine; rua=mailto:<收报告邮箱>，可显著降低被拒收概率并防域名被仿冒",
		})
	case policy == "reject":
		score += 25
		report.Items = append(report.Items, SMTPHealthItem{Name: "DMARC 记录", Status: "pass", Detail: dmarcRecord})
	case policy == "quarantine":
		score += 20
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "DMARC 记录",
			Status:     "pass",
			Detail:     dmarcRecord,
			Suggestion: "策略为 quarantine，条件允许时可升级为 reject",
		})
	case policy == "none":
		score += 10
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "DMARC 记录",
			Status:     "warn",
			Detail:     dmarcRecord,
			Suggestion: "策略为 none（仅观察），收件方不会据此拦截，建议至少升级到 quarantine",
		})
	default:
		score += 10
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "DMARC 记录",
			Status:     "warn",
			Detail:     dmarcRecord,
			Suggestion: "未识别到 p= 策略，请检查记录格式",
		})
	}

	// --- 3. MX（10 分，信息项）---
	mxCtx, mxCancel := withTimeout()
	mxs, mxErr := healthResolver.LookupMX(mxCtx, report.FromDomain)
	mxCancel()
	if ipLiteral {
		report.Items = append(report.Items, SMTPHealthItem{
			Name:   "MX 记录",
			Status: "info",
			Detail: "发件域为裸 IP 地址，MX 检查不适用",
		})
	} else if mxErr != nil && dnsUnqueryable(mxErr) {
		report.Items = append(report.Items, SMTPHealthItem{
			Name:   "MX 记录",
			Status: "info",
			Detail: "公共 DNS 不可达，MX 查询超时",
		})
	} else if mxErr != nil || len(mxs) == 0 {
		report.Items = append(report.Items, SMTPHealthItem{
			Name:   "MX 记录",
			Status: "info",
			Detail: report.FromDomain + " 无 MX 记录（若该域名只用于发信可忽略）",
		})
	} else {
		score += 10
		names := make([]string, 0, len(mxs))
		for _, mx := range mxs {
			names = append(names, strings.TrimSuffix(mx.Host, "."))
		}
		report.Items = append(report.Items, SMTPHealthItem{
			Name:   "MX 记录",
			Status: "pass",
			Detail: strings.Join(names, ", "),
		})
	}

	// --- 4/5. 发信主机 PTR（20 分）+ RBL（20 分）---
	// 正确处理 IPv6 字面量："[::1]:25" → "::1"；"smtp.example.com:587" → 主机名
	smtpHost := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		smtpHost = h
	} else {
		smtpHost = strings.Trim(host, "[]") // 无端口：可能是带方括号的裸 IPv6 字面量
	}
	ipCtx, ipCancel := withTimeout()
	ips, ipErr := healthResolver.LookupIPAddr(ipCtx, smtpHost)
	ipCancel()
	if ipErr != nil || len(ips) == 0 {
		// 内网发信主机名（如 mail.corp.local）公共 DNS 查不到，回退系统解析兜底
		fbCtx, fbCancel := withTimeout()
		ips, ipErr = net.DefaultResolver.LookupIPAddr(fbCtx, smtpHost)
		fbCancel()
	}
	if ipErr != nil || len(ips) == 0 {
		report.Items = append(report.Items, SMTPHealthItem{
			Name:       "发信主机解析",
			Status:     "fail",
			Detail:     smtpHost + " 无法解析出 IP",
			Suggestion: "检查发信服务器地址是否正确；若是内网主机，DNS 检查需在能解析内网域名的环境执行",
		})
	} else {
		ipStrs := make([]string, 0, len(ips))
		pubIPs := make([]net.IP, 0, len(ips))
		for _, ip := range ips {
			ipStrs = append(ipStrs, ip.String())
			// 内网/回环/链路本地地址查公网 PTR/RBL 只会得到无意义甚至误报的结果，跳过
			if ip.IP.IsPrivate() || ip.IP.IsLoopback() || ip.IP.IsLinkLocalUnicast() ||
				ip.IP.IsUnspecified() || ip.IP.IsMulticast() {
				continue
			}
			pubIPs = append(pubIPs, ip.IP)
		}
		if len(pubIPs) == 0 {
			report.Items = append(report.Items, SMTPHealthItem{
				Name:   "发信主机 PTR（反向解析）",
				Status: "info",
				Detail: strings.Join(ipStrs, ", ") + " 为内网/本机地址，跳过公网 PTR 检查",
			})
			report.Items = append(report.Items, SMTPHealthItem{
				Name:   "RBL 黑名单",
				Status: "info",
				Detail: "发信主机为内网/本机地址，跳过黑名单检查",
			})
		} else {
			// PTR：并发查每个公网 IP 的反向解析（各 5 秒独立预算），至少一个命中即通过
			ptrNames := make([]string, len(pubIPs))
			var ptrWG sync.WaitGroup
			for i, ip := range pubIPs {
				ptrWG.Add(1)
				go func(i int, ipStr string) {
					defer ptrWG.Done()
					ptrCtx, ptrCancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer ptrCancel()
					names, err := healthResolver.LookupAddr(ptrCtx, ipStr)
					if err == nil && len(names) > 0 {
						ptrNames[i] = strings.TrimSuffix(names[0], ".")
					}
				}(i, ip.String())
			}
			ptrWG.Wait()
			ptrHits := make([]string, 0, len(ptrNames))
			for _, n := range ptrNames {
				if n != "" {
					ptrHits = append(ptrHits, n)
				}
			}
			if len(ptrHits) > 0 {
				score += 20
				report.Items = append(report.Items, SMTPHealthItem{
					Name:   "发信主机 PTR（反向解析）",
					Status: "pass",
					Detail: strings.Join(ipStrs, ", ") + " → " + strings.Join(ptrHits, ", "),
				})
			} else {
				report.Items = append(report.Items, SMTPHealthItem{
					Name:       "发信主机 PTR（反向解析）",
					Status:     "warn",
					Detail:     strings.Join(ipStrs, ", ") + " 无 PTR 记录",
					Suggestion: "多个收件方（如部分国内邮箱）会直接拒收无 PTR 的发信 IP；使用企业邮箱 smarthost 通常自带 PTR",
				})
			}
			// RBL：所有查询并发执行且用独立 8 秒预算（不挤占共享 3 秒超时）。
			// 任一 IP 命中垃圾源清单即 fail；命中 Spamhaus PBL 单独按 warn；
			// 查询失败按 info
			rblCtx, rblCancel := context.WithTimeout(context.Background(), 8*time.Second)
			var rblWG sync.WaitGroup
			var mu sync.Mutex
			spamListed := []string{}
			pblListed := []string{}
			blocked := []string{}
			timedOut := []string{}
			checked := false
			for _, ip := range pubIPs {
				ip4 := ip.To4()
				if ip4 == nil {
					continue // 主流 RBL 只查 IPv4
				}
				for _, rbl := range healthRBLs {
					rblWG.Add(1)
					checked = true
					go func(query, rbl string) {
						defer rblWG.Done()
						queryCtx, queryCancel := context.WithTimeout(rblCtx, 5*time.Second)
						defer queryCancel()
						addrs, err := healthResolver.LookupHost(queryCtx, query)
						mu.Lock()
						defer mu.Unlock()
						if err != nil {
							// NXDOMAIN = 未命中；超时与限流等其他错误区分记录
							if strings.Contains(err.Error(), "no such host") {
								return
							}
							if errors.Is(err, context.DeadlineExceeded) ||
								strings.Contains(err.Error(), "context deadline exceeded") ||
								strings.Contains(err.Error(), "i/o timeout") {
								if !containsStr(timedOut, rbl) {
									timedOut = append(timedOut, rbl)
								}
							} else if !containsStr(blocked, rbl) {
								blocked = append(blocked, rbl)
							}
							return
						}
						for _, a := range addrs {
							switch {
							case strings.HasPrefix(a, "127.255.255."):
								// Spamhaus 的查询限流应答
								if !containsStr(blocked, rbl) {
									blocked = append(blocked, rbl)
								}
							case a == "127.0.0.10" || a == "127.0.0.11":
								// PBL：登记的是"该段 IP 不应直连对方邮件服务器"的策略而非垃圾源
								hit := rbl + "（" + a + "，PBL）"
								if !containsStr(pblListed, hit) {
									pblListed = append(pblListed, hit)
								}
							default:
								hit := rbl + "（" + a + "）"
								if !containsStr(spamListed, hit) {
									spamListed = append(spamListed, hit)
								}
							}
						}
					}(reverseIP(ip4)+"."+rbl, rbl)
				}
			}
			rblWG.Wait()
			rblCancel()
			switch {
			case !checked:
				report.Items = append(report.Items, SMTPHealthItem{
					Name:   "RBL 黑名单",
					Status: "info",
					Detail: "发信主机无 IPv4 地址，跳过黑名单检查",
				})
			case len(spamListed) > 0:
				report.Items = append(report.Items, SMTPHealthItem{
					Name:       "RBL 黑名单",
					Status:     "fail",
					Detail:     "发信 IP 已被列入：" + strings.Join(spamListed, ", "),
					Suggestion: "立即到对应黑名单申请移除（如 spamhaus.org/removal），否则大量邮件会被直接拒收",
				})
			case len(pblListed) > 0:
				score += 15
				report.Items = append(report.Items, SMTPHealthItem{
					Name:       "RBL 黑名单",
					Status:     "warn",
					Detail:     "发信 IP 位于 Spamhaus PBL：" + strings.Join(pblListed, ", ") + "（提交段策略清单，非垃圾源记录）",
					Suggestion: "PBL 表示该段 IP 不应直接向对方邮件服务器投递。经 smtp.qq.com 等运营商 smarthost 中转发信时，实际投递由服务商发信集群完成，通常不受影响；若用该 IP 自建 MTA 直投会被对方拒收",
				})
			case len(blocked) > 0 || len(timedOut) > 0:
				score += 15
				unreach := make([]string, 0, len(blocked)+len(timedOut))
				unreach = append(unreach, blocked...)
				unreach = append(unreach, timedOut...)
				report.Items = append(report.Items, SMTPHealthItem{
					Name:   "RBL 黑名单",
					Status: "info",
					Detail: strings.Join(unreach, ", ") + " 查询超时或被拒绝（公共 DNS 出口常被限流），未发现命中；可在专用 DNS 环境复核",
				})
			default:
				score += 20
				report.Items = append(report.Items, SMTPHealthItem{
					Name:   "RBL 黑名单",
					Status: "pass",
					Detail: strings.Join(healthRBLs, ", ") + " 均未命中",
				})
			}
		}
	}

	report.Score = score
	report.Grade = gradeFromScore(score)
	return report
}

func containsStr(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}
