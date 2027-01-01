package api

import (
	"encoding/json"
	"net/http"

	"github.com/gophish/gophish/ai"
	"github.com/gophish/gophish/config"
	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/models"
)

// AIStatus returns whether AI features are configured.
func (as *Server) AIStatus(w http.ResponseWriter, r *http.Request) {
	JSONResponse(w, models.Response{
		Success: true,
		Data: map[string]interface{}{
			"enabled": ai.Enabled(),
		},
	}, http.StatusOK)
}

// AIConfig returns the current AI configuration.
func (as *Server) AIConfig(w http.ResponseWriter, r *http.Request) {
	cfg := ai.GetConfig()
	// Mask the API key for security
	masked := map[string]interface{}{
		"model":      cfg.Model,
		"base_url":   cfg.BaseURL,
		"max_tokens": cfg.MaxTokens,
		"enabled":    cfg.Enabled,
	}
	if cfg.APIKey != "" {
		masked["api_key_set"] = true
		masked["api_key_preview"] = cfg.APIKey[:4] + "****" + cfg.APIKey[len(cfg.APIKey)-4:]
	} else {
		masked["api_key_set"] = false
	}
	JSONResponse(w, models.Response{Success: true, Data: masked}, http.StatusOK)
}

// AIUpdateConfig updates the AI configuration at runtime.
func (as *Server) AIUpdateConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Model     string `json:"model"`
		APIKey    string `json:"api_key"`
		BaseURL   string `json:"base_url"`
		MaxTokens int    `json:"max_tokens"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "请求参数无效"}, http.StatusBadRequest)
		return
	}
	if req.Model == "" {
		JSONResponse(w, models.Response{Success: false, Message: "模型名称不能为空"}, http.StatusBadRequest)
		return
	}
	if req.MaxTokens <= 0 {
		req.MaxTokens = 2048
	}
	if err := ai.UpdateConfig(config.AIConfig{
		Model:     req.Model,
		APIKey:    req.APIKey,
		BaseURL:   req.BaseURL,
		MaxTokens: req.MaxTokens,
	}); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "保存配置失败: " + err.Error()}, http.StatusInternalServerError)
		return
	}
	detail := "模型 " + req.Model
	if req.BaseURL != "" {
		detail += "，接口地址 " + req.BaseURL
	}
	if req.APIKey != "" {
		detail += "，更新了 API 密钥"
	}
	recordAudit(r, "update", "ai_config", "AI 配置", detail)
	JSONResponse(w, models.Response{Success: true, Message: "AI 配置已保存并生效"}, http.StatusOK)
}

// AIGenerateEmail generates a phishing email template using AI.
func (as *Server) AIGenerateEmail(w http.ResponseWriter, r *http.Request) {
	if !ai.Enabled() {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "AI 功能未配置，请在 config.json 中设置 ai.api_key",
		}, http.StatusServiceUnavailable)
		return
	}

	var req ai.GenerateEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "请求参数无效",
		}, http.StatusBadRequest)
		return
	}

	if req.Scenario == "" {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "请提供场景描述",
		}, http.StatusBadRequest)
		return
	}

	resp, err := ai.GenerateEmail(req)
	if err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	JSONResponse(w, models.Response{
		Success: true,
		Data:    resp,
	}, http.StatusOK)
}

// AIGenerateTrainingPage generates a security training page using AI.
func (as *Server) AIGenerateTrainingPage(w http.ResponseWriter, r *http.Request) {
	if !ai.Enabled() {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "AI 功能未配置，请在 config.json 中设置 ai.api_key",
		}, http.StatusServiceUnavailable)
		return
	}

	var req ai.GenerateTrainingPageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "请求参数无效",
		}, http.StatusBadRequest)
		return
	}

	if req.Topic == "" {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "请提供培训主题",
		}, http.StatusBadRequest)
		return
	}

	resp, err := ai.GenerateTrainingPage(req)
	if err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	JSONResponse(w, models.Response{
		Success: true,
		Data:    resp,
	}, http.StatusOK)
}

// AIScoreEmail scores an email template using AI.
func (as *Server) AIScoreEmail(w http.ResponseWriter, r *http.Request) {
	if !ai.Enabled() {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "AI 功能未配置，请在 config.json 中设置 ai.api_key",
		}, http.StatusServiceUnavailable)
		return
	}

	var req ai.ScoreEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "请求参数无效",
		}, http.StatusBadRequest)
		return
	}

	resp, err := ai.ScoreEmail(req)
	if err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	JSONResponse(w, models.Response{
		Success: true,
		Data:    resp,
	}, http.StatusOK)
}

// AIAnalyzeCampaign analyzes campaign results using AI.
func (as *Server) AIAnalyzeCampaign(w http.ResponseWriter, r *http.Request) {
	if !ai.Enabled() {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "AI 功能未配置，请在 config.json 中设置 ai.api_key",
		}, http.StatusServiceUnavailable)
		return
	}

	var req ai.AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "请求参数无效",
		}, http.StatusBadRequest)
		return
	}

	// If campaign_id is provided, fetch real stats from DB
	if req.CampaignID > 0 {
		uid := ctx.Get(r, "user_id").(int64)
		summary, err := models.GetCampaignSummary(req.CampaignID, uid)
		if err != nil {
			JSONResponse(w, models.Response{
				Success: false,
				Message: "活动不存在",
			}, http.StatusNotFound)
			return
		}
		req.CampaignName = summary.Name
		req.Total = int(summary.Stats.Total)
		req.Sent = int(summary.Stats.EmailsSent)
		req.Opened = int(summary.Stats.OpenedEmail)
		req.Clicked = int(summary.Stats.ClickedLink)
		req.Submitted = int(summary.Stats.SubmittedData)
		req.Reported = int(summary.Stats.EmailReported)
		req.Error = int(summary.Stats.Total - summary.Stats.EmailsSent)
	}

	resp, err := ai.AnalyzeCampaign(req)
	if err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	JSONResponse(w, models.Response{
		Success: true,
		Data:    resp,
	}, http.StatusOK)
}

// AIChat handles the AI Q&A assistant.
func (as *Server) AIChat(w http.ResponseWriter, r *http.Request) {
	if !ai.Enabled() {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "AI 功能未配置，请在 config.json 中设置 ai.api_key",
		}, http.StatusServiceUnavailable)
		return
	}

	var req ai.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "请求参数无效",
		}, http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		JSONResponse(w, models.Response{
			Success: false,
			Message: "请输入问题",
		}, http.StatusBadRequest)
		return
	}

	resp, err := ai.Chat(req)
	if err != nil {
		JSONResponse(w, models.Response{
			Success: false,
			Message: err.Error(),
		}, http.StatusInternalServerError)
		return
	}

	JSONResponse(w, models.Response{
		Success: true,
		Data:    resp,
	}, http.StatusOK)
}
