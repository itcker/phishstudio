package api

import (
	"net"
	"net/http"
	"strconv"
	"strings"

	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/models"
)

// auditSource 依据 User-Agent 判别操作来源：
// 浏览器 UA 以 Mozilla 开头，其余按 API 客户端处理。
func auditSource(userAgent string) string {
	ua := strings.ToLower(userAgent)
	if strings.HasPrefix(ua, "mozilla") {
		return "Web"
	}
	return "API"
}

// extractIP 从 RemoteAddr 提取纯 IP：
// "127.0.0.1:8443" → "127.0.0.1"；"[::1]:8443" → "::1"；
// 反代改写后的裸 IP（无端口，含 IPv6）原样保留。解析失败也原样保留以便排查。
func extractIP(remoteAddr string) string {
	if remoteAddr == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		remoteAddr = host
	}
	return strings.Trim(remoteAddr, "[]")
}

// truncateRunes 按字符数安全截断（避免切坏多字节中文）
func truncateRunes(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}

// recordAudit 记录一条"已成功执行"的管理操作。审计失败不阻断业务。
func recordAudit(r *http.Request, action, targetType, targetName, detail string) {
	user, ok := ctx.Get(r, "user").(models.User)
	if !ok {
		return
	}
	ua := r.UserAgent()
	ip := extractIP(r.RemoteAddr)
	entry := &models.AuditEntry{
		UserName:   user.Username,
		Source:     auditSource(ua),
		Action:     action,
		TargetType: targetType,
		TargetName: truncateRunes(targetName, 250),
		Detail:     truncateRunes(detail, 500),
		IPAddress:  ip,
		UserAgent:  truncateRunes(ua, 500),
	}
	models.PostAuditEntry(entry)
}

// RecordAudit 是 recordAudit 的导出封装，
// 供非 api 包（如 Web 页面路由 route.go）记录审计日志。
func RecordAudit(r *http.Request, action, targetType, targetName, detail string) {
	recordAudit(r, action, targetType, targetName, detail)
}

// translateAuditCampaignStatus 活动状态的审计友好文案
func translateAuditCampaignStatus(status string) string {
	switch status {
	case models.CampaignCreated:
		return "草稿（未发信）"
	case models.CampaignQueued:
		return "队列中"
	case models.CampaignInProgress:
		return "进行中（立即发信）"
	case models.CampaignComplete:
		return "已完成"
	}
	return status
}

// AuditLog handles requests for the /api/audit/ endpoint (admin only).
func (as *Server) AuditLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "仅支持GET请求"}, http.StatusBadRequest)
		return
	}
	limit := 200
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			limit = parsed
		}
	}
	entries, err := models.GetAuditEntries(limit)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "查询审计日志失败"}, http.StatusInternalServerError)
		return
	}
	JSONResponse(w, models.Response{Success: true, Message: "", Data: entries}, http.StatusOK)
}
