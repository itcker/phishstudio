package report

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/gophish/gophish/models"
)

// CampaignReportData contains all data needed for the report template
type CampaignReportData struct {
	CampaignName  string
	ReportDate    string
	CreatedDate   string
	LaunchDate    string
	Status        string
	TotalTargets  int
	EmailSent     int
	EmailOpened   int
	ClickedLink   int
	SubmittedData int
	EmailReported int
	Bounced       int
	ErrorCount    int
	DeliveryRate  string
	// DeliveryRatePct 供进度条使用的数值（0-100，未知为 0）：
	// DeliveryRate 字符串可能是"—"，直接塞进 width: 会因非法 CSS 被丢弃、进度条撑满
	DeliveryRatePct      float64
	CampaignFileSafeName string // Windows 非法字符已清理的文件名（Word 下载用）
	SentPct              string
	OpenedPct            string
	ClickedPct           string
	SubmittedPct         string
	ReportedPct          string
	Results              []ResultEntry
	Timeline             []TimelineEntry
	TimelineTotal        int
	AIAnalysis           template.HTML
}

// ResultEntry represents a single result row in the report
type ResultEntry struct {
	Email     string
	FirstName string
	LastName  string
	Position  string
	Status    string
	SendDate  string
	Reported  string
}

// TimelineEntry represents a single timeline event in the report
type TimelineEntry struct {
	Email   string
	Message string
	Time    string
}

// maxTimeline 报告时间线条数上限（防止大活动报告臃肿不可打印）
const maxTimeline = 300

// statusToChinese maps English status strings to Chinese
var statusToChinese = map[string]string{
	"Email Sent":          "已发送",
	"Emails Sent":         "已发送",
	"Email Opened":        "已打开",
	"Clicked Link":        "已点击",
	"Submitted Data":      "已提交数据",
	"Email Reported":      "已报告",
	"Email Bounced":       "投递失败（退信）",
	"Error":               "发送错误",
	"Error Sending Email": "发送失败",
	"Scheduled":           "已计划",
	"Sending":             "发送中",
	"Retrying":            "重试中",
	"Success":             "成功",
	"Unknown":             "未知",
	"In progress":         "进行中",
	"Queued":              "队列中",
	"Completed":           "已完成",
	"Created":             "草稿",
	"Campaign Created":    "活动已创建",
	"Attachment Opened":   "已下载附件",
	"Attachment Executed": "已执行附件",
	"Page Rendered":       "已渲染确认",
	"Proxied request":     "代理请求",
	"Training Completed":  "培训完成",
}

// translateStatus returns the Chinese translation for a status string
func translateStatus(status string) string {
	if cn, ok := statusToChinese[status]; ok {
		return cn
	}
	return status
}

// fmtTime 格式化时间，零值显示为"—"（草稿活动的 LaunchDate 等场景）
func fmtTime(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("2006-01-02 15:04:05")
}

// sanitizeFilename 清理 Windows 文件名非法字符（Word 下载文件名用）
func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"\\", "_", "/", "_", ":", "_", "*", "_",
		"?", "_", "\"", "_", "<", "_", ">", "_", "|", "_",
	)
	cleaned := strings.TrimSpace(replacer.Replace(name))
	if cleaned == "" {
		cleaned = "未命名活动"
	}
	return cleaned
}

// pct calculates a percentage string
func pct(part, total int) string {
	if total == 0 {
		return "0%"
	}
	return fmt.Sprintf("%.1f%%", float64(part)/float64(total)*100)
}

// GenerateHTMLReport generates an HTML report for the given campaign
func GenerateHTMLReport(c models.Campaign, includeAI bool) (string, error) {
	data := buildReportData(c, includeAI)

	tmpl, err := template.New("report").Funcs(template.FuncMap{
		"safe": func(s string) template.HTML {
			return template.HTML(s)
		},
		"add": func(a, b int) int {
			return a + b
		},
	}).Parse(reportTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse report template: %v", err)
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "", fmt.Errorf("failed to execute report template: %v", err)
	}
	return buf.String(), nil
}

// buildReportData constructs the report data from a campaign
func buildReportData(c models.Campaign, includeAI bool) CampaignReportData {
	_ = includeAI // reserved for future AI analysis integration
	data := CampaignReportData{
		CampaignName: c.Name,
		ReportDate:   time.Now().Format("2006-01-02 15:04:05"),
		CreatedDate:  fmtTime(c.CreatedDate),
		LaunchDate:   fmtTime(c.LaunchDate),
		Status:       translateStatus(c.Status),
		TotalTargets: len(c.Results),
	}
	data.CampaignFileSafeName = sanitizeFilename(c.Name)

	// Count stats from results
	for _, r := range c.Results {
		status := r.Status
		switch status {
		case models.EventSent:
			data.EmailSent++
		case models.EventOpened:
			data.EmailOpened++
		case models.EventClicked:
			data.ClickedLink++
		case models.EventDataSubmit:
			data.SubmittedData++
		case models.Error:
			data.ErrorCount++
		}
		if r.Reported {
			data.EmailReported++
		}
	}

	// Backfill: Submitted Data implies Clicked Link
	data.ClickedLink += data.SubmittedData
	// Backfill: Clicked Link implies Opened
	data.EmailOpened += data.ClickedLink
	// Backfill: Opened implies Sent
	data.EmailSent += data.EmailOpened

	// 退信独立于 result.status，从事件表统计（按邮箱去重，防止多条 NDR 重复计数）
	bouncedEmails := make(map[string]bool)
	for _, e := range c.Events {
		if e.Message == models.EventBounced && !bouncedEmails[e.Email] {
			bouncedEmails[e.Email] = true
			data.Bounced++
		}
	}
	// 送达率 =（已发送 - 退信）/ 已发送（下限 0，防止退信数大于已发送数时出现负值）
	if data.EmailSent > 0 {
		rate := float64(data.EmailSent-data.Bounced) / float64(data.EmailSent) * 100
		if rate < 0 {
			rate = 0
		}
		data.DeliveryRate = fmt.Sprintf("%.1f%%", rate)
		data.DeliveryRatePct = rate
	} else {
		data.DeliveryRate = "—"
	}

	total := data.TotalTargets
	data.SentPct = pct(data.EmailSent, total)
	data.OpenedPct = pct(data.EmailOpened, total)
	data.ClickedPct = pct(data.ClickedLink, total)
	data.SubmittedPct = pct(data.SubmittedData, total)
	data.ReportedPct = pct(data.EmailReported, total)

	// Build results table
	data.Results = make([]ResultEntry, 0, len(c.Results))
	for _, r := range c.Results {
		reported := "否"
		if r.Reported {
			reported = "是"
		}
		data.Results = append(data.Results, ResultEntry{
			Email:     r.Email,
			FirstName: r.FirstName,
			LastName:  r.LastName,
			Position:  r.Position,
			Status:    translateStatus(r.Status),
			SendDate:  fmtTime(r.SendDate),
			Reported:  reported,
		})
	}

	// Build timeline (most recent first, capped to keep the report printable)
	data.TimelineTotal = len(c.Events)
	start := 0
	if len(c.Events) > maxTimeline {
		start = len(c.Events) - maxTimeline
	}
	data.Timeline = make([]TimelineEntry, 0, len(c.Events)-start)
	for i := len(c.Events) - 1; i >= start; i-- {
		e := c.Events[i]
		data.Timeline = append(data.Timeline, TimelineEntry{
			Email:   e.Email,
			Message: translateStatus(e.Message),
			Time:    e.Time.Format("2006-01-02 15:04:05"),
		})
	}

	return data
}

const reportTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>钓鱼演练报告 - {{.CampaignName}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: "Microsoft YaHei", "微软雅黑", "Helvetica Neue", Helvetica, Arial, sans-serif;
            color: #333;
            line-height: 1.6;
            background: #f5f7fa;
            padding: 20px;
        }
        .container {
            max-width: 1000px;
            margin: 0 auto;
            background: #fff;
            box-shadow: 0 2px 12px rgba(0,0,0,0.08);
            border-radius: 8px;
            overflow: hidden;
        }
        .no-print {
            position: fixed;
            top: 20px;
            right: 20px;
            z-index: 1000;
        }
        .no-print button {
            padding: 10px 24px;
            background: #0A84FF;
            color: #fff;
            border: none;
            border-radius: 6px;
            font-size: 14px;
            cursor: pointer;
            font-family: inherit;
            box-shadow: 0 2px 8px rgba(10,132,255,0.3);
        }
        .no-print button:hover {
            background: #0070e0;
        }
        .no-print .close-btn {
            background: #6B7280;
            margin-right: 8px;
            box-shadow: 0 2px 8px rgba(107,114,128,0.3);
        }
        .no-print .close-btn:hover {
            background: #555;
        }

        /* Cover Section */
        .cover {
            text-align: center;
            padding: 80px 40px 60px;
            background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
            color: #fff;
        }
        .cover .logo {
            font-size: 48px;
            margin-bottom: 10px;
        }
        .cover h1 {
            font-size: 32px;
            font-weight: 600;
            margin-bottom: 8px;
        }
        .cover .subtitle {
            font-size: 16px;
            opacity: 0.8;
            margin-bottom: 30px;
        }
        .cover .meta-table {
            display: inline-block;
            text-align: left;
            background: rgba(255,255,255,0.1);
            border-radius: 8px;
            padding: 20px 40px;
        }
        .cover .meta-table .meta-row {
            display: flex;
            justify-content: space-between;
            padding: 6px 0;
            min-width: 400px;
        }
        .cover .meta-table .meta-label {
            opacity: 0.7;
            margin-right: 30px;
        }
        .cover .meta-table .meta-value {
            font-weight: 500;
        }

        /* Section */
        .section {
            padding: 30px 40px;
        }
        .section-title {
            font-size: 20px;
            font-weight: 600;
            color: #1a1a2e;
            margin-bottom: 20px;
            padding-bottom: 10px;
            border-bottom: 2px solid #0A84FF;
        }

        /* Stats Grid */
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 16px;
            margin-bottom: 10px;
        }
        .stat-card {
            background: #f8fafc;
            border: 1px solid #e2e8f0;
            border-radius: 8px;
            padding: 20px;
            text-align: center;
        }
        .stat-card .number {
            font-size: 36px;
            font-weight: 700;
            line-height: 1.2;
        }
        .stat-card .number.green { color: #10B981; }
        .stat-card .number.amber { color: #F59E0B; }
        .stat-card .number.blue  { color: #0A84FF; }
        .stat-card .number.red   { color: #EF4444; }
        .stat-card .number.cyan  { color: #06B6D4; }
        .stat-card .number.gray  { color: #6B7280; }
        .stat-card .number.dark  { color: #1a1a2e; }
        .stat-card .label {
            font-size: 13px;
            color: #6B7280;
            margin-top: 4px;
        }
        .stat-card .pct {
            font-size: 12px;
            color: #9CA3AF;
            margin-top: 2px;
        }

        /* Progress Bar */
        .funnel-section {
            margin-top: 16px;
        }
        .funnel-bar {
            margin-bottom: 10px;
        }
        .funnel-bar .bar-label {
            display: flex;
            justify-content: space-between;
            font-size: 13px;
            margin-bottom: 4px;
        }
        .funnel-bar .bar-label .name { color: #374151; }
        .funnel-bar .bar-label .val  { color: #6B7280; }
        .funnel-bar .bar-track {
            height: 8px;
            background: #f1f5f9;
            border-radius: 4px;
            overflow: hidden;
        }
        .funnel-bar .bar-fill {
            height: 100%;
            border-radius: 4px;
            transition: width 0.3s;
        }

        /* Table */
        table {
            width: 100%;
            border-collapse: collapse;
            font-size: 13px;
        }
        thead th {
            background: #f8fafc;
            color: #374151;
            font-weight: 600;
            padding: 10px 12px;
            text-align: left;
            border-bottom: 2px solid #e2e8f0;
            white-space: nowrap;
        }
        tbody td {
            padding: 8px 12px;
            border-bottom: 1px solid #f1f5f9;
            color: #4b5563;
        }
        tbody tr:hover {
            background: #f8fafc;
        }
        .status-badge {
            display: inline-block;
            padding: 2px 8px;
            border-radius: 10px;
            font-size: 12px;
            font-weight: 500;
        }
        .status-sent      { background: #d1fae5; color: #065f46; }
        .status-opened    { background: #fef3c7; color: #92400e; }
        .status-clicked   { background: #dbeafe; color: #1e40af; }
        .status-submitted { background: #fee2e2; color: #991b1b; }
        .status-reported  { background: #cffafe; color: #155e75; }
        .status-error     { background: #f3f4f6; color: #374151; }
        .status-other     { background: #f3f4f6; color: #374151; }

        /* Timeline */
        .timeline-list {
            list-style: none;
        }
        .timeline-list li {
            padding: 8px 0;
            border-bottom: 1px solid #f1f5f9;
            font-size: 13px;
        }
        .timeline-list li:last-child {
            border-bottom: none;
        }
        .timeline-time {
            color: #9CA3AF;
            font-size: 12px;
            margin-right: 12px;
        }
        .timeline-email {
            color: #6B7280;
            font-size: 12px;
        }

        /* Footer */
        .footer {
            text-align: center;
            padding: 20px;
            font-size: 12px;
            color: #9CA3AF;
            border-top: 1px solid #f1f5f9;
        }

        /* Print Styles */
        @media print {
            .no-print { display: none !important; }
            body {
                background: #fff;
                padding: 0;
            }
            .container {
                box-shadow: none;
                border-radius: 0;
            }
            .cover {
                -webkit-print-color-adjust: exact;
                print-color-adjust: exact;
            }
            .stat-card .number,
            .bar-fill {
                -webkit-print-color-adjust: exact;
                print-color-adjust: exact;
            }
            .section {
                page-break-inside: avoid;
            }
        }
    </style>
</head>
<body>
    <div class="no-print">
        <button class="close-btn" onclick="window.close()">关闭</button>
        <button onclick="downloadWord()">下载 Word</button>
        <button onclick="window.print()">打印 / 导出 PDF</button>
    </div>

    <div class="container">
        <!-- Cover -->
        <div class="cover">
            <div class="logo">&#128274;</div>
            <h1>钓鱼演练报告</h1>
            <div class="subtitle">Phishing Simulation Report</div>
            <div class="meta-table">
                <div class="meta-row">
                    <span class="meta-label">活动名称</span>
                    <span class="meta-value">{{.CampaignName}}</span>
                </div>
                <div class="meta-row">
                    <span class="meta-label">报告时间</span>
                    <span class="meta-value">{{.ReportDate}}</span>
                </div>
                <div class="meta-row">
                    <span class="meta-label">创建时间</span>
                    <span class="meta-value">{{.CreatedDate}}</span>
                </div>
                <div class="meta-row">
                    <span class="meta-label">启动时间</span>
                    <span class="meta-value">{{.LaunchDate}}</span>
                </div>
                <div class="meta-row">
                    <span class="meta-label">活动状态</span>
                    <span class="meta-value">{{.Status}}</span>
                </div>
            </div>
        </div>

        <!-- Stats Overview -->
        <div class="section">
            <h2 class="section-title">统计概览</h2>
            <div class="stats-grid">
                <div class="stat-card">
                    <div class="number dark">{{.TotalTargets}}</div>
                    <div class="label">总目标数</div>
                </div>
                <div class="stat-card">
                    <div class="number green">{{.EmailSent}}</div>
                    <div class="label">邮件已发送</div>
                    <div class="pct">{{.SentPct}}</div>
                </div>
                <div class="stat-card">
                    <div class="number amber">{{.EmailOpened}}</div>
                    <div class="label">邮件已打开</div>
                    <div class="pct">{{.OpenedPct}}</div>
                </div>
                <div class="stat-card">
                    <div class="number blue">{{.ClickedLink}}</div>
                    <div class="label">链接已点击</div>
                    <div class="pct">{{.ClickedPct}}</div>
                </div>
                <div class="stat-card">
                    <div class="number red">{{.SubmittedData}}</div>
                    <div class="label">数据已提交</div>
                    <div class="pct">{{.SubmittedPct}}</div>
                </div>
                <div class="stat-card">
                    <div class="number cyan">{{.EmailReported}}</div>
                    <div class="label">邮件已报告</div>
                    <div class="pct">{{.ReportedPct}}</div>
                </div>
                <div class="stat-card">
                    <div class="number red">{{.Bounced}}</div>
                    <div class="label">退信（投递失败）</div>
                    <div class="pct">基于 NDR 自动识别</div>
                </div>
                <div class="stat-card">
                    <div class="number green">{{.DeliveryRate}}</div>
                    <div class="label">送达率</div>
                    <div class="pct">(已发送-退信)/已发送</div>
                </div>
            </div>

            <!-- Funnel bars -->
            <div class="funnel-section">
                <div class="funnel-bar">
                    <div class="bar-label">
                        <span class="name">送达率</span>
                        <span class="val">{{.DeliveryRate}}（退信 {{.Bounced}} / 已发送 {{.EmailSent}}）</span>
                    </div>
                    <div class="bar-track">
                        <div class="bar-fill" style="width:{{.DeliveryRatePct}}%; background:#10B981;"></div>
                    </div>
                </div>
                <div class="funnel-bar">
                    <div class="bar-label">
                        <span class="name">发送率</span>
                        <span class="val">{{.EmailSent}} / {{.TotalTargets}} ({{.SentPct}})</span>
                    </div>
                    <div class="bar-track">
                        <div class="bar-fill" style="width:{{.SentPct}}; background:#10B981;"></div>
                    </div>
                </div>
                <div class="funnel-bar">
                    <div class="bar-label">
                        <span class="name">打开率</span>
                        <span class="val">{{.EmailOpened}} / {{.TotalTargets}} ({{.OpenedPct}})</span>
                    </div>
                    <div class="bar-track">
                        <div class="bar-fill" style="width:{{.OpenedPct}}; background:#F59E0B;"></div>
                    </div>
                </div>
                <div class="funnel-bar">
                    <div class="bar-label">
                        <span class="name">点击率</span>
                        <span class="val">{{.ClickedLink}} / {{.TotalTargets}} ({{.ClickedPct}})</span>
                    </div>
                    <div class="bar-track">
                        <div class="bar-fill" style="width:{{.ClickedPct}}; background:#0A84FF;"></div>
                    </div>
                </div>
                <div class="funnel-bar">
                    <div class="bar-label">
                        <span class="name">提交率</span>
                        <span class="val">{{.SubmittedData}} / {{.TotalTargets}} ({{.SubmittedPct}})</span>
                    </div>
                    <div class="bar-track">
                        <div class="bar-fill" style="width:{{.SubmittedPct}}; background:#EF4444;"></div>
                    </div>
                </div>
                <div class="funnel-bar">
                    <div class="bar-label">
                        <span class="name">报告率</span>
                        <span class="val">{{.EmailReported}} / {{.TotalTargets}} ({{.ReportedPct}})</span>
                    </div>
                    <div class="bar-track">
                        <div class="bar-fill" style="width:{{.ReportedPct}}; background:#06B6D4;"></div>
                    </div>
                </div>
            </div>
        </div>

        <!-- Results Detail -->
        <div class="section">
            <h2 class="section-title">结果明细</h2>
            {{if .Results}}
            <table>
                <thead>
                    <tr>
                        <th>序号</th>
                        <th>邮箱</th>
                        <th>姓名</th>
                        <th>职位</th>
                        <th>状态</th>
                        <th>发送时间</th>
                        <th>已报告</th>
                    </tr>
                </thead>
                <tbody>
                    {{range $i, $r := .Results}}
                    <tr>
                        <td>{{add $i 1}}</td>
                        <td>{{$r.Email}}</td>
                        <td>{{$r.FirstName}} {{$r.LastName}}</td>
                        <td>{{$r.Position}}</td>
                        <td>{{$r.Status}}</td>
                        <td>{{$r.SendDate}}</td>
                        <td>{{$r.Reported}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
            {{else}}
            <p style="text-align:center; color:#9CA3AF; padding:20px;">暂无结果数据</p>
            {{end}}
        </div>

        <!-- Timeline -->
        <div class="section">
            <h2 class="section-title">事件时间线</h2>
            {{if .Timeline}}
            {{if gt .TimelineTotal (len .Timeline)}}
            <p style="font-size:12px;color:#9CA3AF;margin-bottom:10px;">
                * 共 {{.TimelineTotal}} 条事件，仅展示最近 {{len .Timeline}} 条（完整数据可在平台导出 CSV）。
            </p>
            {{end}}
            <ul class="timeline-list">
                {{range .Timeline}}
                <li>
                    <span class="timeline-time">{{.Time}}</span>
                    <span>{{.Message}}</span>
                    {{if .Email}}<span class="timeline-email"> - {{.Email}}</span>{{end}}
                </li>
                {{end}}
            </ul>
            {{else}}
            <p style="text-align:center; color:#9CA3AF; padding:20px;">暂无事件数据</p>
            {{end}}
        </div>

        <!-- Footer -->
        <div class="footer">
            本报告由PhishStudio自动生成 &mdash; {{.ReportDate}}
        </div>
    </div>
    <script>
        // 把整页 HTML 包装成 .doc 下载（Word 可直接打开编辑，零依赖方案）
        function downloadWord() {
            var html = '<html xmlns:o="urn:schemas-microsoft-com:office:office" ' +
                'xmlns:w="urn:schemas-microsoft-com:office:word" ' +
                'xmlns="http://www.w3.org/TR/REC-html40">' +
                '<head><meta charset="UTF-8"><title>钓鱼演练报告</title></head>' +
                '<body>' + document.querySelector('.container').outerHTML + '</body></html>';
            var blob = new Blob(['\uFEFF' + html], { type: 'application/msword' });
            var link = document.createElement('a');
            link.href = URL.createObjectURL(blob);
            link.download = '钓鱼演练报告-{{.CampaignFileSafeName}}.doc';
            document.body.appendChild(link);
            link.click();
            document.body.removeChild(link);
            URL.revokeObjectURL(link.href);
        }
    </script>
</body>
</html>`
