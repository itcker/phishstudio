package api

import (
	"net/http"

	mid "github.com/gophish/gophish/middleware"
	"github.com/gophish/gophish/middleware/ratelimit"
	"github.com/gophish/gophish/models"
	"github.com/gophish/gophish/worker"
	"github.com/gorilla/mux"
)

// ServerOption is an option to apply to the API server.
type ServerOption func(*Server)

// Server represents the routes and functionality of the Gophish API.
// It's not a server in the traditional sense, in that it isn't started and
// stopped. Rather, it's meant to be used as an http.Handler in the
// AdminServer.
type Server struct {
	handler http.Handler
	worker  worker.Worker
	limiter *ratelimit.PostLimiter
}

// NewServer returns a new instance of the API handler with the provided
// options applied.
func NewServer(options ...ServerOption) *Server {
	defaultWorker, _ := worker.New()
	defaultLimiter := ratelimit.NewPostLimiter()
	as := &Server{
		worker:  defaultWorker,
		limiter: defaultLimiter,
	}
	for _, opt := range options {
		opt(as)
	}
	as.registerRoutes()
	return as
}

// WithWorker is an option that sets the background worker.
func WithWorker(w worker.Worker) ServerOption {
	return func(as *Server) {
		as.worker = w
	}
}

func WithLimiter(limiter *ratelimit.PostLimiter) ServerOption {
	return func(as *Server) {
		as.limiter = limiter
	}
}

func (as *Server) registerRoutes() {
	root := mux.NewRouter()
	root = root.StrictSlash(true)
	router := root.PathPrefix("/api/").Subrouter()
	router.Use(mid.RequireAPIKey)
	router.Use(mid.EnforceViewOnly)
	router.HandleFunc("/imap/", as.IMAPServer)
	router.HandleFunc("/imap/validate", as.IMAPServerValidate)
	router.HandleFunc("/imap/enabled", as.IMAPEnabledStatus)
	router.HandleFunc("/reset", as.Reset)
	router.HandleFunc("/campaigns/", as.Campaigns)
	router.HandleFunc("/campaigns/summary", as.CampaignsSummary)
	router.HandleFunc("/campaigns/{id:[0-9]+}", as.Campaign)
	router.HandleFunc("/campaigns/{id:[0-9]+}/results", as.CampaignResults)
	router.HandleFunc("/campaigns/{id:[0-9]+}/summary", as.CampaignSummary)
	router.HandleFunc("/campaigns/{id:[0-9]+}/complete", as.CampaignComplete)
	router.HandleFunc("/campaigns/{id:[0-9]+}/launch", as.CampaignLaunch)
	router.HandleFunc("/campaigns/{id:[0-9]+}/report", as.CampaignReport)
	// Retest comparison: this campaign vs previous run over the same targets
	router.HandleFunc("/campaigns/{id:[0-9]+}/retest-compare", as.RetestCompare)
	// 中招人员派发安全培训（对外发信动作，Web 端弹窗人工确认后调用）
	router.HandleFunc("/campaigns/{id:[0-9]+}/training/send", as.SendTraining)
	router.HandleFunc("/groups/", as.Groups)
	router.HandleFunc("/groups/summary", as.GroupsSummary)
	router.HandleFunc("/groups/{id:[0-9]+}", as.Group)
	router.HandleFunc("/groups/{id:[0-9]+}/summary", as.GroupSummary)
	router.HandleFunc("/templates/", as.Templates)
	router.HandleFunc("/templates/{id:[0-9]+}", as.Template)
	router.HandleFunc("/pages/", as.Pages)
	router.HandleFunc("/pages/{id:[0-9]+}", as.Page)
	router.HandleFunc("/training_pages/", as.TrainingPages)
	router.HandleFunc("/training_pages/{id:[0-9]+}", as.TrainingPage)
	router.HandleFunc("/smtp/", as.SendingProfiles)
	router.HandleFunc("/smtp/{id:[0-9]+}", as.SendingProfile)
	router.HandleFunc("/smtp/{id:[0-9]+}/health", as.SendingProfileHealth)
	router.HandleFunc("/users/", mid.Use(as.Users, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/users/{id:[0-9]+}", mid.Use(as.User))
	router.HandleFunc("/util/send_test_email", as.SendTestEmail)
	router.HandleFunc("/import/group", as.ImportGroup)
	router.HandleFunc("/import/email", as.ImportEmail)
	router.HandleFunc("/import/site", as.ImportSite)
	router.HandleFunc("/webhooks/", mid.Use(as.Webhooks, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/webhooks/{id:[0-9]+}/validate", mid.Use(as.ValidateWebhook, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/webhooks/{id:[0-9]+}", mid.Use(as.Webhook, mid.RequirePermission(models.PermissionModifySystem)))
	// Preset template endpoints
	router.HandleFunc("/preset_templates/", as.PresetTemplates)
	router.HandleFunc("/preset_templates/{id}/import", as.ImportPreset)
	// Preset landing/training page endpoints
	router.HandleFunc("/preset_pages/", as.PresetPages)
	router.HandleFunc("/preset_pages/{id}/import", as.ImportPresetPage)
	router.HandleFunc("/preset_training_pages/", as.PresetTrainingPages)
	router.HandleFunc("/preset_training_pages/{id}/import", as.ImportPresetTrainingPage)
	// AI endpoints
	router.HandleFunc("/ai/status", as.AIStatus)
	router.HandleFunc("/ai/config", as.AIConfig)
	router.HandleFunc("/ai/update-config", mid.Use(as.AIUpdateConfig, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/ai/generate-email", as.AIGenerateEmail)
	router.HandleFunc("/ai/generate-training-page", as.AIGenerateTrainingPage)
	router.HandleFunc("/ai/score-email", as.AIScoreEmail)
	router.HandleFunc("/ai/analyze-campaign", as.AIAnalyzeCampaign)
	router.HandleFunc("/ai/chat", as.AIChat)
	// Logs endpoint
	router.HandleFunc("/logs", as.GetLogs)
	// Audit log endpoint (admin only): 谁在什么时候对什么资源做了什么
	router.HandleFunc("/audit/", mid.Use(as.AuditLog, mid.RequirePermission(models.PermissionModifySystem)))
	// Credential report endpoints (admin only): 演练捕获凭据的统计 / 明细 / 导出
	router.HandleFunc("/credentials/stats", mid.Use(as.CredentialStats, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/credentials/list", mid.Use(as.CredentialList, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/credentials/export", mid.Use(as.CredentialExport, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/credentials/remediation", mid.Use(as.CredentialRemediationUpdate, mid.RequirePermission(models.PermissionModifySystem)))
	// Basic Auth front-protection endpoints (admin only)
	router.HandleFunc("/basic_auth/", mid.Use(as.BasicAuthStatus, mid.RequirePermission(models.PermissionModifySystem)))
	router.HandleFunc("/basic_auth/update", mid.Use(as.BasicAuthUpdate, mid.RequirePermission(models.PermissionModifySystem)))
	// EICAR standard test file download (admin only): 防护通道检验用无害样本
	router.HandleFunc("/eicar/download", mid.Use(as.EICARTestFile, mid.RequirePermission(models.PermissionModifySystem)))
	// TOTP two-factor auth endpoints (per-user self-service)
	router.HandleFunc("/totp/status", as.TOTPStatus)
	router.HandleFunc("/totp/setup", as.TOTPSetup)
	router.HandleFunc("/totp/enable", as.TOTPEnable)
	router.HandleFunc("/totp/disable", as.TOTPDisable)
	// System stats endpoint (admin-authenticated, for dashboard polling)
	router.HandleFunc("/system/stats", as.SystemStats)
	// Dashboard activity feed (merged system logs + campaign events)
	router.HandleFunc("/dashboard/activity", as.DashboardActivity)
	// Victim terminal distribution (OS × browser aggregation for dashboard pie)
	router.HandleFunc("/dashboard/victim-terminals", as.DashboardVictimTerminals)
	// Group (department) risk ranking for dashboard
	router.HandleFunc("/dashboard/group-risk", as.DashboardGroupRisk)
	// Recent credential capture feed (masked, no plaintext) for dashboard scroll
	router.HandleFunc("/dashboard/credential-feed", as.DashboardCredentialFeed)
	// EML mail file security analysis (upload .eml → report)
	router.HandleFunc("/eml/analyze", as.EMLAnalyze)
	router.HandleFunc("/eml/ai-analyze", as.EMLAIAnalyze)
	// 文档中心：演练授权书生成（登录即可用，下载动作记审计）
	router.HandleFunc("/docs/authorization", as.AuthorizationDoc)
	// 企业通讯录（LDAP/AD）：配置 / 连接测试 / 按部门同步目标组
	router.HandleFunc("/ldap/", as.LDAPConfigHandler)
	router.HandleFunc("/ldap/test", as.LDAPTestHandler)
	router.HandleFunc("/ldap/sync", as.LDAPSyncHandler)
	as.handler = router
}

func (as *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	as.handler.ServeHTTP(w, r)
}
