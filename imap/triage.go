package imap

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gophish/gophish/emlcheck"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gophish/gophish/notifier"
	"github.com/jordan-wright/email"
)

// 举报邮件自动甄别（真实攻击检测）：
// 员工通过举报按钮转发的邮件先进 IMAP 监控。带 rid 的命中本平台活动，
// 走正常 EventReported 流程；**匹配不到任何活动**的举报邮件在这里做二次甄别——
// 跑 emlcheck 规则分析后，若链接也不指向本平台钓鱼服务，判定为疑似真实攻击，
// 推送钉钉/企微实时告警。这是「演练平台」延伸为「演练+检测+响应闭环」的关键一环。

// 告警节流：同一波攻击邮件常被多名员工先后举报，同一封（按 Message-ID，
// 缺失时按发件人+主题）在窗口期内只告警一次，避免告警风暴。
const triageAlertWindow = 6 * time.Hour

var (
	triageMu   sync.Mutex
	triageSeen = map[string]time.Time{}
)

// triageKey 唯一标识一封被举报的邮件
func triageKey(em *email.Email) string {
	if id := em.Headers.Get("Message-Id"); id != "" {
		return id
	}
	return strings.ToLower(em.From + "|" + em.Subject)
}

// shouldTriageAlert 判定该邮件在节流窗口内是否首次出现；同时顺手清理过期项
func shouldTriageAlert(key string, now time.Time) bool {
	triageMu.Lock()
	defer triageMu.Unlock()
	for k, t := range triageSeen {
		if now.Sub(t) > triageAlertWindow {
			delete(triageSeen, k)
		}
	}
	if _, ok := triageSeen[key]; ok {
		return false
	}
	triageSeen[key] = now
	return true
}

// triageReportedEmail 甄别一封匹配不到活动的举报邮件。
// 链接命中本平台钓鱼服务 → 视为演练邮件（转发副本剥离了 rid 的边缘情况），只记日志；
// 否则视为疑似真实攻击，评分并推送告警。
func triageReportedEmail(uid int64, em *email.Email) {
	raw, err := em.Bytes()
	if err != nil {
		log.Error("举报甄别：重建邮件原始内容失败: ", err)
		return
	}
	campaigns, err := models.GetCampaigns(uid)
	if err != nil {
		campaigns = []models.Campaign{}
	}
	refs := make([]emlcheck.CampaignRef, 0, len(campaigns))
	for _, c := range campaigns {
		refs = append(refs, emlcheck.CampaignRef{Name: c.Name, URL: c.URL})
	}
	rep, err := emlcheck.Analyze(raw, refs)
	if err != nil {
		log.Errorf("举报甄别：邮件解析失败（主题 %s）: %v", em.Subject, err)
		return
	}
	if len(rep.PlatformMatches) > 0 {
		log.Infof("举报甄别：邮件链接命中本平台活动（%s），按演练邮件处理", strings.Join(rep.PlatformMatches, "、"))
		return
	}
	if !shouldTriageAlert(triageKey(em), time.Now()) {
		log.Infof("举报甄别：邮件（主题 %s）在告警窗口期内已告警过，跳过", em.Subject)
		return
	}
	title, content := formatTriageAlert(em, rep)
	whs, err := models.GetActiveWebhooks()
	if err != nil {
		log.Error("举报甄别：获取告警通道失败: ", err)
		return
	}
	sent := 0
	for _, wh := range whs {
		switch notifier.NotifierType(wh.Type) {
		case notifier.TypeDingTalk, notifier.TypeWeChat:
			n := notifier.NewNotifier(notifier.WebhookConfig{URL: wh.URL, Secret: wh.Secret, Type: wh.Type})
			if n == nil {
				continue
			}
			sent++
			go func(name string, n notifier.Notifier) {
				if err := n.Send(title, content); err != nil {
					log.Errorf("举报甄别：%s 告警发送失败: %v", name, err)
				}
			}(wh.Name, n)
		}
	}
	if sent == 0 {
		log.Warn("举报甄别：疑似真实攻击邮件，但没有可用的钉钉/企微告警通道（请在 Webhooks 里配置并启用）")
	}
	log.Warnf("疑似真实钓鱼邮件告警：举报人 %s，主题「%s」，规则评分 %d（%s）",
		em.From, em.Subject, rep.Score, rep.Level)
}

// formatTriageAlert 组装告警文案（钉钉/企微 markdown 兼容）
func formatTriageAlert(em *email.Email, rep *emlcheck.Report) (title, content string) {
	title = "⚠️ 疑似真实钓鱼邮件告警"
	var sb strings.Builder
	sb.WriteString("### ⚠️ 员工举报了非本平台活动的邮件\n\n")
	sb.WriteString("**经规则引擎甄别，疑似真实攻击邮件，请立即处置！**\n\n")
	sb.WriteString("- **邮件主题**：" + em.Subject + "\n")
	sb.WriteString("- **发件人**：" + em.From + "\n")
	sb.WriteString("- **举报人**：" + strings.Join(em.To, ", ") + "\n")
	sb.WriteString("- **规则评分**：" + strconv.Itoa(rep.Score) + " 分（" + rep.Level + "）\n")
	if len(rep.Signals) > 0 {
		sb.WriteString("- **命中信号**：")
		for i, s := range rep.Signals {
			if i >= 5 {
				sb.WriteString(" 等")
				break
			}
			if i > 0 {
				sb.WriteString("；")
			}
			sb.WriteString(s.Label)
		}
		sb.WriteString("\n")
	}
	if len(rep.Links) > 0 {
		l := rep.Links[0]
		link := l.URL
		if len(link) > 120 {
			link = link[:120] + "…"
		}
		sb.WriteString("- **首个链接**：" + link + "\n")
	}
	if len(rep.Attachments) > 0 {
		names := make([]string, 0, len(rep.Attachments))
		for i, a := range rep.Attachments {
			if i >= 3 {
				names = append(names, "…")
				break
			}
			names = append(names, a.Filename)
		}
		sb.WriteString("- **附件**：" + strings.Join(names, "、") + "\n")
	}
	if rep.Score < 25 {
		sb.WriteString("\n> 规则评分较低，也可能是正常邮件被误报，请管理员复核。\n")
	} else {
		sb.WriteString("\n> 建议立即隔离该邮件并提醒全员警惕，可登录管理后台「邮件分析」页上传 .eml 复检。\n")
	}
	return title, sb.String()
}
