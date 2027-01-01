package ai

import (
	"encoding/json"
	"fmt"

	log "github.com/gophish/gophish/logger"
)

// GenerateEmailRequest is the request for generating a phishing email.
type GenerateEmailRequest struct {
	Scenario       string `json:"scenario"`
	TargetIndustry string `json:"target_industry"`
	TargetRole     string `json:"target_role"`
	Tone           string `json:"tone"`
}

// GenerateEmailResponse is the response for generating a phishing email.
type GenerateEmailResponse struct {
	Subject    string `json:"subject"`
	HTML       string `json:"html"`
	Text       string `json:"text"`
	SenderName string `json:"sender_name"`
}

// GenerateEmail generates a phishing email template using AI.
func GenerateEmail(req GenerateEmailRequest) (*GenerateEmailResponse, error) {
	userPrompt := fmt.Sprintf(
		"请根据以下要求生成一封钓鱼演练邮件：\n"+
			"- 场景描述：%s\n"+
			"- 目标行业：%s\n"+
			"- 目标角色：%s\n"+
			"- 语气风格：%s\n"+
			"- 语言：中文\n"+
			"\n请确保邮件看起来真实自然，并包含 {{.URL}} 作为钓鱼链接。",
		req.Scenario,
		defaultStr(req.TargetIndustry, "通用"),
		defaultStr(req.TargetRole, "普通员工"),
		defaultStr(req.Tone, "正式"),
	)

	result, err := Complete(PromptGenerateEmail, userPrompt)
	if err != nil {
		return nil, err
	}

	var resp GenerateEmailResponse
	if err := json.Unmarshal([]byte(result), &resp); err != nil {
		return nil, fmt.Errorf("解析 AI 返回结果失败: %w", err)
	}

	return &resp, nil
}

func defaultStr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// GenerateTrainingPageRequest is the request for generating a security training page.
type GenerateTrainingPageRequest struct {
	Topic      string `json:"topic"`
	Difficulty string `json:"difficulty"`
}

// GenerateTrainingPageResponse is the response for generating a training page.
type GenerateTrainingPageResponse struct {
	HTML     string          `json:"html"`
	QuizJSON json.RawMessage `json:"quiz_json"`
}

// GenerateTrainingPage generates a security training page using AI.
func GenerateTrainingPage(req GenerateTrainingPageRequest) (*GenerateTrainingPageResponse, error) {
	userPrompt := fmt.Sprintf(
		"请根据以下要求生成一个安全教育页面：\n"+
			"- 培训主题：%s\n"+
			"- 难度级别：%s\n"+
			"- 语言：中文\n"+
			"\n请生成完整的教育页面 HTML 和配套测验题目。",
		req.Topic,
		defaultStr(req.Difficulty, "初级"),
	)

	result, err := CompleteWithTokens(PromptGenerateTrainingPage, userPrompt, 16384)
	if err != nil {
		return nil, err
	}

	log.Debugf("AI training page response length: %d, first 200 chars: %s", len(result), truncate(result, 200))

	var raw struct {
		HTML     string          `json:"html"`
		QuizJSON json.RawMessage `json:"quiz_json"`
	}
	if err := json.Unmarshal([]byte(result), &raw); err != nil {
		return nil, fmt.Errorf("解析 AI 返回结果失败 (长度 %d): %w\n原始内容前 300 字符: %s", len(result), err, truncate(result, 300))
	}

	return &GenerateTrainingPageResponse{
		HTML:     raw.HTML,
		QuizJSON: raw.QuizJSON,
	}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
