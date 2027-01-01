package api

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gophish/gophish/ai"
	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/emlcheck"
	"github.com/gophish/gophish/models"
)

// 上传邮件文件的最大体积（与分析侧护栏保持一致）
const emlMaxUploadBytes = 32 << 20

// readEMLUpload 读取并校验 multipart 里的 "file" 字段，失败时已写好响应
func readEMLUpload(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "仅支持 POST"}, http.StatusMethodNotAllowed)
		return nil, false
	}
	if err := r.ParseMultipartForm(emlMaxUploadBytes); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "上传解析失败，邮件文件不得超过 32MB"}, http.StatusBadRequest)
		return nil, false
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "请选择要分析的 .eml 邮件文件"}, http.StatusBadRequest)
		return nil, false
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, emlMaxUploadBytes+1))
	if err != nil || len(raw) == 0 {
		JSONResponse(w, models.Response{Success: false, Message: "读取邮件文件失败"}, http.StatusBadRequest)
		return nil, false
	}
	if len(raw) > emlMaxUploadBytes {
		JSONResponse(w, models.Response{Success: false, Message: "邮件文件不得超过 32MB"}, http.StatusBadRequest)
		return nil, false
	}
	return raw, true
}

// analyzeEML 跑一遍完整规则分析（含平台比对与 rid 命中），两个端点共用
func (as *Server) analyzeEML(raw []byte, uid int64) (*emlcheck.Report, error) {
	campaigns, err := models.GetCampaigns(uid)
	if err != nil {
		campaigns = []models.Campaign{}
	}
	refs := make([]emlcheck.CampaignRef, 0, len(campaigns))
	for _, c := range campaigns {
		refs = append(refs, emlcheck.CampaignRef{Name: c.Name, URL: c.URL})
	}
	report, err := emlcheck.Analyze(raw, refs)
	if err != nil {
		return nil, err
	}
	// rid 精确命中：链接携带的平台目标标识能在 results 表查到 → 铁证是本平台演练邮件
	seen := map[string]bool{}
	for _, name := range report.PlatformMatches {
		seen[name] = true
	}
	for i, rid := range report.RIDs {
		if i >= 5 {
			break
		}
		res, err := models.GetResult(rid)
		if err != nil {
			continue
		}
		name := "未知活动"
		if c, err := models.GetCampaign(res.CampaignId, uid); err == nil {
			name = c.Name
		}
		label := name + "（rid 命中目标 " + res.Email + "）"
		if !seen[label] {
			seen[label] = true
			report.PlatformMatches = append(report.PlatformMatches, label)
		}
	}
	return report, nil
}

// EMLAnalyze 解析上传的 .eml 邮件文件，返回安全分析报告：
// 发件认证（SPF/DKIM/DMARC）、中继链路、链接与附件风险标、风险评分，
// 以及与本平台钓鱼活动的比对结果（链接 host 命中活动钓鱼页，或 rid 精确命中目标）。
func (as *Server) EMLAnalyze(w http.ResponseWriter, r *http.Request) {
	raw, ok := readEMLUpload(w, r)
	if !ok {
		return
	}
	u := ctx.Get(r, "user").(models.User)
	report, err := as.analyzeEML(raw, u.Id)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "无法解析邮件内容，请确认是完整的 .eml 原始文件"}, http.StatusBadRequest)
		return
	}
	JSONResponse(w, models.Response{Success: true, Data: report}, http.StatusOK)
}

// EMLAIAnalyze 在规则报告之上做 AI 深度研判（第二意见，走 DeepSeek）。
// 前端复用同一个上传文件，服务端重跑规则分析后把摘要交给大模型。
func (as *Server) EMLAIAnalyze(w http.ResponseWriter, r *http.Request) {
	if !ai.Enabled() {
		JSONResponse(w, models.Response{Success: false, Message: "AI 未启用，请先在设置中配置 AI 服务"}, http.StatusBadRequest)
		return
	}
	raw, ok := readEMLUpload(w, r)
	if !ok {
		return
	}
	u := ctx.Get(r, "user").(models.User)
	report, err := as.analyzeEML(raw, u.Id)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "无法解析邮件内容，请确认是完整的 .eml 原始文件"}, http.StatusBadRequest)
		return
	}

	// 摘要组装：链接（含文字与风险标）最多 15 条，附件最多 10 个，正文摘录截断
	var links []string
	for i, l := range report.Links {
		if i >= 15 {
			links = append(links, "…（其余 "+strconv.Itoa(len(report.Links)-15)+" 条略）")
			break
		}
		s := l.URL
		if l.Text != "" {
			s += "（显示为: " + l.Text + "）"
		}
		if len(l.Flags) > 0 {
			s += " [风险: " + strings.Join(l.Flags, "/") + "]"
		}
		links = append(links, s)
	}
	var atts []string
	for i, a := range report.Attachments {
		if i >= 10 {
			atts = append(atts, "…（其余略）")
			break
		}
		s := a.Filename + "（" + a.ContentType + "，" + emlcheck.FmtSize(a.Size) + "）"
		if len(a.Flags) > 0 {
			s += " [风险: " + strings.Join(a.Flags, "/") + "]"
		}
		atts = append(atts, s)
	}
	var signals []string
	for _, s := range report.Signals {
		signals = append(signals, s.Label+"（+"+strconv.Itoa(s.Points)+"）")
	}
	excerpt := report.TextBody
	if len(excerpt) > 2000 {
		excerpt = excerpt[:2000] + "…（已截断）"
	}
	if len(report.PlatformMatches) > 0 {
		excerpt += "\n\n【平台比对】" + strings.Join(report.PlatformMatches, "；")
	}

	resp, err := ai.AnalyzeMail(ai.AnalyzeMailRequest{
		Subject:     report.Subject,
		From:        report.From,
		AuthSummary: "SPF=" + report.Auth.SPF + " DKIM=" + report.Auth.DKIM + " DMARC=" + report.Auth.DMARC,
		RuleScore:   report.Score,
		RuleLevel:   report.Level,
		RuleSignals: signals,
		Links:       links,
		Attachments: atts,
		TextExcerpt: excerpt,
	})
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "AI 研判失败：" + err.Error()}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, models.Response{Success: true, Data: resp}, http.StatusOK)
}
