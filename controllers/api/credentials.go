package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/models"
)

// 凭据报表 API（仅管理员）：
//   - /credentials/stats  聚合统计（无密码明文），仪表盘「凭据分析」与报表页头部共用
//   - /credentials/list   明细列表（含明文，管理员 + 审计留痕）
//   - /credentials/export CSV 导出（含明文，审计留痕）

// CredentialStats 返回凭据聚合统计。聚合结果只含计数与占比，不含任何明文。
func (as *Server) CredentialStats(w http.ResponseWriter, r *http.Request) {
	stats, err := models.GetCredentialStats()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "统计凭据数据失败"}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, models.Response{Success: true, Data: stats}, http.StatusOK)
}

// CredentialList 返回凭据提交明细（支持按活动 / 强度 / 风险模式筛选）。
// 查看凭据明文属敏感操作，逐次记入审计日志。
func (as *Server) CredentialList(w http.ResponseWriter, r *http.Request) {
	records, err := models.ExtractSubmittedCredentials()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "查询凭据记录失败"}, http.StatusInternalServerError)
		return
	}

	// 注意：Atoi("") 返回 0，会把「未筛选」误判为「强度=弱」——必须先判空再解析
	campaignID := int64(0)
	if v := r.URL.Query().Get("campaign_id"); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
			campaignID = parsed
		}
	}
	strength := -1
	if v := r.URL.Query().Get("strength"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 && parsed <= 3 {
			strength = parsed
		}
	}
	pattern := r.URL.Query().Get("pattern")

	filtered := make([]models.CredentialRecord, 0, len(records))
	for _, rec := range records {
		if campaignID > 0 && rec.CampaignID != campaignID {
			continue
		}
		if strength >= 0 && rec.Strength != strength {
			continue
		}
		if pattern != "" && !hasPattern(rec.Patterns, pattern) {
			continue
		}
		filtered = append(filtered, rec)
	}

	RecordAudit(r, "view_credentials", "credentials", "",
		fmt.Sprintf("查看凭据报表明细（%d 条，筛选：活动=%d 强度=%d 模式=%s）", len(filtered), campaignID, strength, pattern))

	// 并入弱口令整改状态（每邮箱一条；无记录视为 pending）
	emails := make([]string, 0, len(filtered))
	for _, rec := range filtered {
		emails = append(emails, rec.Email)
	}
	if rem, err := models.GetRemediationByEmails(emails); err == nil {
		type withRemediation struct {
			models.CredentialRecord
			Remediation string `json:"remediation"`
		}
		out := make([]withRemediation, 0, len(filtered))
		for _, rec := range filtered {
			st := models.RemediationPending
			if v, ok := rem[rec.Email]; ok && v.Status != "" {
				st = v.Status
			}
			out = append(out, withRemediation{CredentialRecord: rec, Remediation: st})
		}
		JSONResponse(w, models.Response{Success: true, Data: out}, http.StatusOK)
		return
	}

	JSONResponse(w, models.Response{Success: true, Data: filtered}, http.StatusOK)
}

func (as *Server) CredentialExport(w http.ResponseWriter, r *http.Request) {
	records, err := models.ExtractSubmittedCredentials()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "导出凭据记录失败"}, http.StatusInternalServerError)
		return
	}

	var b strings.Builder
	b.WriteString("\uFEFF") // Windows Excel 识别 UTF-8 所需 BOM
	b.WriteString("提交时间,演练活动,目标邮箱,提交账号,提交密码,强度,风险模式,IP\r\n")
	for _, rec := range records {
		patterns := make([]string, 0, len(rec.Patterns))
		for _, p := range rec.Patterns {
			if label, ok := credentialPatternLabel(p); ok {
				patterns = append(patterns, label)
			}
		}
		b.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s\r\n",
			csvEscape(rec.Time), csvEscape(rec.CampaignName), csvEscape(rec.Email),
			csvEscape(rec.Username), csvEscape(rec.Password), rec.StrengthText,
			csvEscape(strings.Join(patterns, " / ")), csvEscape(rec.IP)))
	}

	RecordAudit(r, "export_credentials", "credentials", "",
		fmt.Sprintf("导出凭据报表 CSV（%d 条）", len(records)))

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=credentials_report.csv")
	w.Write([]byte(b.String()))
}

// CredentialRemediationUpdate 更新弱口令整改状态（按目标邮箱维度）。
// POST /api/credentials/remediation {email, status, note}
func (as *Server) CredentialRemediationUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Email  string `json:"email"`
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "请求体解析失败"}, http.StatusBadRequest)
		return
	}
	u := ctx.Get(r, "user").(models.User)
	if err := models.UpsertRemediation(req.Email, req.Status, req.Note, u.Username); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}
	RecordAudit(r, "update", "credentials", req.Email,
		"弱口令整改状态 → "+req.Status)
	JSONResponse(w, models.Response{Success: true, Message: "整改状态已更新"}, http.StatusOK)
}

// hasPattern 判断记录是否带有指定风险模式。
func hasPattern(patterns []string, key string) bool {
	for _, p := range patterns {
		if p == key {
			return true
		}
	}
	return false
}

// credentialPatternLabel 模式键转中文（与 models.patternLabels 对应，避免跨包导出）。
func credentialPatternLabel(key string) (string, bool) {
	labels := map[string]string{
		"numeric_only": "纯数字",
		"common_weak":  "常见弱密码",
		"keyboard_seq": "键盘序列",
		"same_as_user": "与账号相同",
		"name_related": "含姓名拼音",
		"reused":       "多人共用",
	}
	label, ok := labels[key]
	return label, ok
}

// csvEscape CSV 字段转义：含逗号/引号/换行时加引号包裹。
func csvEscape(s string) string {
	if strings.ContainsAny(s, ",\"\r\n") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}
