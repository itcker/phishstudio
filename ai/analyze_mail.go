package ai

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AnalyzeMailRequest 邮件深度研判请求（字段来自 emlcheck 规则报告）
type AnalyzeMailRequest struct {
	Subject     string   `json:"subject"`
	From        string   `json:"from"`
	Reporter    string   `json:"reporter"` // 举报人（可空，管理端手动分析时无）
	AuthSummary string   `json:"auth_summary"`
	RuleScore   int      `json:"rule_score"`
	RuleLevel   string   `json:"rule_level"`
	RuleSignals []string `json:"rule_signals"`
	Links       []string `json:"links"`
	Attachments []string `json:"attachments"`
	TextExcerpt string   `json:"text_excerpt"`
}

// AnalyzeMailResponse AI 研判结论（辅助意见，不替代规则评分）
type AnalyzeMailResponse struct {
	Verdict    string   `json:"verdict"` // phishing/suspicious/benign/unsure
	Confidence int      `json:"confidence"`
	AttackType string   `json:"attack_type"`
	Reasoning  string   `json:"reasoning"`
	Indicators []string `json:"indicators"`
	Advice     string   `json:"advice"`
}

// AnalyzeMail 调用大模型对邮件做第二意见研判：规则引擎抓确定性特征，
// AI 补语义维度（社工话术、身份伪装、BEC 纯话术诈骗）。
func AnalyzeMail(req AnalyzeMailRequest) (*AnalyzeMailResponse, error) {
	var sb strings.Builder
	sb.WriteString("【邮件主题】" + req.Subject + "\n\n")
	sb.WriteString("【发件人】" + req.From + "\n\n")
	if req.Reporter != "" {
		sb.WriteString("【举报人】" + req.Reporter + "\n\n")
	}
	sb.WriteString("【发件认证】" + req.AuthSummary + "\n\n")
	sb.WriteString(fmt.Sprintf("【规则引擎评分】%d 分（%s）\n", req.RuleScore, req.RuleLevel))
	if len(req.RuleSignals) > 0 {
		sb.WriteString("【规则命中信号】\n- " + strings.Join(req.RuleSignals, "\n- ") + "\n")
	} else {
		sb.WriteString("【规则命中信号】无\n")
	}
	sb.WriteString("\n")
	if len(req.Links) > 0 {
		sb.WriteString("【邮件内链接】\n- " + strings.Join(req.Links, "\n- ") + "\n")
	} else {
		sb.WriteString("【邮件内链接】无\n")
	}
	if len(req.Attachments) > 0 {
		sb.WriteString("【附件】\n- " + strings.Join(req.Attachments, "\n- ") + "\n")
	} else {
		sb.WriteString("【附件】无\n")
	}
	sb.WriteString("\n【正文摘录】\n" + req.TextExcerpt + "\n\n请给出研判结论。")

	result, err := Complete(PromptAnalyzeMail, sb.String())
	if err != nil {
		return nil, err
	}
	var resp AnalyzeMailResponse
	if err := json.Unmarshal([]byte(result), &resp); err != nil {
		// 模型偶尔会包一层代码块，剥掉再试
		trimmed := extractJSON(result)
		if jerr := json.Unmarshal([]byte(trimmed), &resp); jerr != nil {
			return nil, fmt.Errorf("解析 AI 研判结果失败: %w", jerr)
		}
	}
	switch resp.Verdict {
	case "phishing", "suspicious", "benign", "unsure":
	default:
		resp.Verdict = "unsure"
	}
	if resp.Confidence < 0 {
		resp.Confidence = 0
	}
	if resp.Confidence > 100 {
		resp.Confidence = 100
	}
	return &resp, nil
}
