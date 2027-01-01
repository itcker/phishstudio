package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	"github.com/gophish/gophish/config"
	log "github.com/gophish/gophish/logger"
)

const defaultTimeout = 300 * time.Second

var client *AIClient
var appConfig *config.Config

// AIClient wraps an HTTP client for OpenAI-compatible chat completion APIs.
type AIClient struct {
	httpClient *http.Client
	apiKey     string
	baseURL    string
	model      string
	maxTokens  int
	enabled    bool
}

// chatRequest is the request body for OpenAI-compatible chat completions.
type chatRequest struct {
	Model     string        `json:"model"`
	Messages  []chatMessage `json:"messages"`
	MaxTokens int           `json:"max_tokens,omitempty"`
}

// chatMessage represents a single message in the chat.
type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatResponse is the response from the chat completions API.
type chatResponse struct {
	Choices []struct {
		Message struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content,omitempty"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Init initializes the AI client with the given config.
func Init(cfg config.AIConfig, cfgRef *config.Config) {
	appConfig = cfgRef
	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultBaseURL(cfg.Provider)
	}

	timeout := defaultTimeout
	if cfg.TimeoutSeconds > 0 {
		timeout = time.Duration(cfg.TimeoutSeconds) * time.Second
	}

	client = &AIClient{
		httpClient: &http.Client{Timeout: timeout},
		apiKey:     cfg.APIKey,
		baseURL:    baseURL,
		model:      cfg.Model,
		maxTokens:  cfg.MaxTokens,
		enabled:    cfg.APIKey != "",
	}

	if client.enabled {
		log.Infof("AI module enabled: provider=%s model=%s", cfg.Provider, cfg.Model)
	} else {
		log.Info("AI module disabled: no api_key configured")
	}
}

// Enabled returns true if the AI client has been configured with an API key.
func Enabled() bool {
	return client != nil && client.enabled
}

// GetConfig returns the current AI configuration.
func GetConfig() config.AIConfig {
	if client == nil {
		return config.AIConfig{}
	}
	return config.AIConfig{
		APIKey:    client.apiKey,
		Model:     client.model,
		BaseURL:   client.baseURL,
		MaxTokens: client.maxTokens,
		Enabled:   client.enabled,
	}
}

// UpdateConfig updates the AI client configuration at runtime and persists to config.json.
func UpdateConfig(cfg config.AIConfig) error {
	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultBaseURL(cfg.Provider)
	}

	if cfg.APIKey != "" {
		client.apiKey = cfg.APIKey
	}
	client.baseURL = baseURL
	client.model = cfg.Model
	client.maxTokens = cfg.MaxTokens
	client.enabled = client.apiKey != ""

	// Persist to config.json (only update non-empty fields)
	if cfg.Provider != "" {
		appConfig.AIConf.Provider = cfg.Provider
	}
	if cfg.APIKey != "" {
		appConfig.AIConf.APIKey = cfg.APIKey
	}
	if cfg.Model != "" {
		appConfig.AIConf.Model = cfg.Model
	}
	appConfig.AIConf.BaseURL = cfg.BaseURL
	if cfg.MaxTokens > 0 {
		appConfig.AIConf.MaxTokens = cfg.MaxTokens
	}
	// Don't persist runtime state
	appConfig.AIConf.Enabled = false

	if err := config.SaveConfig(appConfig); err != nil {
		log.Errorf("Failed to save AI config: %v", err)
		return err
	}

	if client.enabled {
		log.Infof("AI config updated: model=%s baseURL=%s", cfg.Model, baseURL)
	} else {
		log.Info("AI module disabled: no api_key configured")
	}
	return nil
}

// Complete sends a chat completion request and returns the response content.
func Complete(systemPrompt, userPrompt string) (string, error) {
	return CompleteWithTokens(systemPrompt, userPrompt, 0)
}

// CompleteWithTokens sends a chat completion request with an optional maxTokens override.
// If maxTokensOverride <= 0, the configured default is used.
func CompleteWithTokens(systemPrompt, userPrompt string, maxTokensOverride int) (string, error) {
	if !Enabled() {
		return "", errors.New("AI 功能未配置，请在 config.json 中设置 ai.api_key")
	}

	maxTokens := client.maxTokens
	if maxTokensOverride > 0 {
		maxTokens = maxTokensOverride
	}

	reqBody := chatRequest{
		Model: client.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		MaxTokens: maxTokens,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	url := client.baseURL + "/chat/completions"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+client.apiKey)

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求 AI 服务失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp chatResponse
		_ = json.Unmarshal(body, &errResp)
		if errResp.Error != nil && errResp.Error.Message != "" {
			return "", fmt.Errorf("AI 服务错误 (%d): %s", resp.StatusCode, errResp.Error.Message)
		}
		return "", fmt.Errorf("AI 服务返回错误状态码: %d", resp.StatusCode)
	}

	var chatResp chatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", errors.New("AI 服务返回空结果")
	}

	choice := chatResp.Choices[0]
	content := strings.TrimSpace(choice.Message.Content)
	if content == "" {
		if choice.FinishReason == "length" {
			return "", fmt.Errorf("AI 输出被 max_tokens=%d 截断（推理模型思考过程耗尽预算，finish_reason=length），请在 config.json 调大 ai.max_tokens 或换用非推理模型（如 deepseek-chat）", maxTokens)
		}
		if choice.Message.ReasoningContent != "" {
			return "", errors.New("AI 仅返回思考过程（reasoning_content），正文为空，请调大 ai.max_tokens 或换用非推理模型（如 deepseek-chat）")
		}
		return "", errors.New("AI 服务返回空结果")
	}

	return extractJSON(content), nil
}

// defaultBaseURL returns the default API endpoint for known providers.
func defaultBaseURL(provider string) string {
	switch strings.ToLower(provider) {
	case "openai":
		return "https://api.openai.com/v1"
	case "deepseek":
		return "https://api.deepseek.com/v1"
	case "qwen", "tongyi":
		return "https://dashscope.aliyuncs.com/compatible-mode/v1"
	case "moonshot", "kimi":
		return "https://api.moonshot.cn/v1"
	case "zhipu", "glm":
		return "https://open.bigmodel.cn/api/paas/v4"
	default:
		return "https://api.openai.com/v1"
	}
}

// extractJSON strips markdown code fences if present and returns the JSON content.
func extractJSON(s string) string {
	// Remove ```json ... ``` wrapper
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimSuffix(s, "```")
		s = strings.TrimSpace(s)
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
		s = strings.TrimSpace(s)
	}
	return s
}
