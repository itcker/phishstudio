package ai

import (
	"encoding/json"
	"fmt"
)

// ScoreEmailRequest is the request for scoring an email template.
type ScoreEmailRequest struct {
	Subject    string `json:"subject"`
	HTML       string `json:"html"`
	Text       string `json:"text"`
	SenderName string `json:"sender_name"`
}

// ScoreEmailResponse is the response for scoring an email template.
type ScoreEmailResponse struct {
	OverallScore    int             `json:"overall_score"`
	Categories      []ScoreCategory `json:"categories"`
	Strengths       []string        `json:"strengths"`
	Weaknesses      []string        `json:"weaknesses"`
	Recommendations []string        `json:"recommendations"`
}

// ScoreCategory represents a single scoring dimension.
type ScoreCategory struct {
	Name    string `json:"name"`
	Key     string `json:"key"`
	Score   int    `json:"score"`
	Comment string `json:"comment"`
}

// ScoreEmail scores an email template using AI.
func ScoreEmail(req ScoreEmailRequest) (*ScoreEmailResponse, error) {
	userPrompt := fmt.Sprintf(
		"请对以下钓鱼演练邮件模板进行评分：\n\n"+
			"【邮件主题】%s\n\n"+
			"【发件人名称】%s\n\n"+
			"【HTML 正文】\n%s\n\n"+
			"【纯文本正文】\n%s\n\n"+
			"请从各个维度评分并给出详细的改进建议。",
		req.Subject,
		req.SenderName,
		req.HTML,
		req.Text,
	)

	result, err := Complete(PromptScoreEmail, userPrompt)
	if err != nil {
		return nil, err
	}

	var resp ScoreEmailResponse
	if err := json.Unmarshal([]byte(result), &resp); err != nil {
		return nil, fmt.Errorf("解析 AI 返回结果失败: %w", err)
	}

	return &resp, nil
}
