package ai

import (
	"encoding/json"
	"fmt"
)

// AnalyzeRequest is the request for analyzing campaign results.
type AnalyzeRequest struct {
	CampaignID   int64  `json:"campaign_id"`
	Total        int    `json:"total"`
	Sent         int    `json:"sent"`
	Opened       int    `json:"opened"`
	Clicked      int    `json:"clicked"`
	Submitted    int    `json:"submitted"`
	Reported     int    `json:"reported"`
	Error        int    `json:"error"`
	CampaignName string `json:"campaign_name"`
}

// AnalyzeResponse is the response for campaign analysis.
type AnalyzeResponse struct {
	ExecutiveSummary string         `json:"executive_summary"`
	KeyFindings      []string       `json:"key_findings"`
	RiskIndicators   []string       `json:"risk_indicators"`
	Recommendations  []string       `json:"recommendations"`
	StatsAnalysis    *StatsAnalysis `json:"stats_analysis,omitempty"`
}

// StatsAnalysis contains rate analysis.
type StatsAnalysis struct {
	OpenRate   string `json:"open_rate"`
	ClickRate  string `json:"click_rate"`
	SubmitRate string `json:"submit_rate"`
	Assessment string `json:"assessment"`
}

// AnalyzeCampaign analyzes campaign results using AI.
func AnalyzeCampaign(req AnalyzeRequest) (*AnalyzeResponse, error) {
	userPrompt := fmt.Sprintf(
		"请分析以下钓鱼演练活动的数据：\n\n"+
			"活动名称：%s\n"+
			"目标总数：%d\n"+
			"发送成功：%d\n"+
			"邮件打开：%d\n"+
			"链接点击：%d\n"+
			"信息提交：%d\n"+
			"恶意举报：%d\n"+
			"发送失败：%d\n\n"+
			"请给出详细的分析报告，包括各阶段转化率评估和安全培训建议。",
		req.CampaignName,
		req.Total,
		req.Sent,
		req.Opened,
		req.Clicked,
		req.Submitted,
		req.Reported,
		req.Error,
	)

	result, err := Complete(PromptAnalyzeCampaign, userPrompt)
	if err != nil {
		return nil, err
	}

	var resp AnalyzeResponse
	if err := json.Unmarshal([]byte(result), &resp); err != nil {
		return nil, fmt.Errorf("解析 AI 返回结果失败: %w", err)
	}

	return &resp, nil
}
