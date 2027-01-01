package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"

	ctx "github.com/gophish/gophish/context"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gorilla/mux"
)

// trainingSendRequest 是中招派训的入参。
// TrainingPageId 指定培训内容（0 = 用活动钓鱼页面挂接的培训页）。
type trainingSendRequest struct {
	TrainingPageId int64 `json:"training_page_id"`
}

// trainingSendEmailTpl 是内置培训提醒邮件（HTML）。
// 培训链接由 {{.BaseURL}}/training?t={{.RId}}&p=<培训页ID> 拼出，
// 带目标身份（rid）与培训页指向，打开培训页记 Training Viewed 事件。
func trainingSendEmailHTML(tpid int64) string {
	link := fmt.Sprintf("{{.BaseURL}}/training?t={{.RId}}&p=%d", tpid)
	return `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="margin:0;padding:0;background-color:#f4f6f8;font-family:'Microsoft YaHei','SimSun',Arial,sans-serif;">
<table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f4f6f8;padding:20px 0;">
<tr><td align="center">
<table width="600" cellpadding="0" cellspacing="0" style="background-color:#ffffff;border-radius:6px;overflow:hidden;box-shadow:0 1px 4px rgba(0,0,0,0.08);">
<tr><td style="background-color:#0d47a1;padding:18px 30px;">
<table width="100%" cellpadding="0" cellspacing="0">
<tr><td style="color:#ffffff;font-size:18px;font-weight:bold;">&#128218; 安全意识培训</td>
<td align="right" style="color:#ffffff;font-size:12px;opacity:0.85;">信息安全团队</td></tr>
</table>
</td></tr>
<tr><td style="padding:28px 30px;">
<p style="color:#333;font-size:14px;line-height:1.9;">{{.FirstName}} 您好：</p>
<p style="color:#333;font-size:14px;line-height:1.9;">在近期组织的 <strong>钓鱼邮件安全演练</strong> 中，您访问了模拟钓鱼内容。这不是您的失误被追责，而是绝大多数人都会遇到的真实风险场景——攻击者正是利用同样的手法窃取账号与数据。</p>
<p style="color:#333;font-size:14px;line-height:1.9;">我们为您准备了一段 <strong>约 3 分钟的交互式安全培训</strong>，帮助您快速掌握识别钓鱼邮件的方法。完成随堂小测后本次培训即记为完成。</p>
<table width="100%" cellpadding="0" cellspacing="0" style="margin:20px 0;">
<tr><td align="center">
<a href="` + link + `" style="display:inline-block;background-color:#0d47a1;color:#ffffff;padding:12px 40px;text-decoration:none;border-radius:4px;font-size:15px;font-weight:bold;">开始安全培训</a>
</td></tr>
</table>
<p style="color:#888;font-size:12px;line-height:1.8;">本邮件来自企业授权的安全演练项目，培训内容不收集任何真实数据。如有疑问请联系信息安全团队。</p>
</td></tr>
<tr><td style="background-color:#f8f9fa;padding:14px 30px;border-top:1px solid #e0e0e0;">
<p style="color:#999;font-size:11px;margin:0;text-align:center;">信息安全团队 · 安全意识提升计划</p>
</td></tr>
</table>
{{.Tracker}}
</td></tr>
</table>
</body>
</html>`
}

func trainingSendEmailText(tpid int64) string {
	return fmt.Sprintf(`{{.FirstName}} 您好：

在近期组织的钓鱼邮件安全演练中，您访问了模拟钓鱼内容。这不是追责，而是真实风险的预演——攻击者正利用同样的手法窃取账号与数据。

我们为您准备了约 3 分钟的交互式安全培训，完成随堂小测后即记为完成：

{{.BaseURL}}/training?t={{.RId}}&p=%d

本邮件来自企业授权的安全演练项目，培训不收集任何真实数据。

信息安全团队`, tpid)
}

// sendTrainingMu 串行化派训请求：「查询已派发 → 发信」是先查后发的竞态窗口，
// 并发两个请求会对同一批目标各发一遍。平台单实例部署，进程内互斥即可杜绝。
var sendTrainingMu sync.Mutex

// SendTraining handles POST /api/campaigns/{id}/training/send：
// 向活动中招人员（点击过链接或提交过凭据）派发培训邮件。
// 已派发过的目标自动跳过；仅被扫描器/安全网关代点击的目标不派；
// 每封发送成功记 Training Sent 事件；发信通道复用活动自身的发件配置。
func (as *Server) SendTraining(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "仅支持POST请求"}, http.StatusBadRequest)
		return
	}
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 0, 64)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "无效的活动ID"}, http.StatusBadRequest)
		return
	}
	uid, _ := ctx.Get(r, "user_id").(int64)
	c, err := models.GetCampaign(id, uid)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "活动不存在"}, http.StatusNotFound)
		return
	}
	var req trainingSendRequest
	json.NewDecoder(r.Body).Decode(&req) // 参数可缺省，忽略解析错误
	tpid := req.TrainingPageId
	tpName := ""
	if tpid > 0 {
		// 指定培训页必须属于当前用户，防止跨用户引用他人培训内容
		tp, err := models.GetTrainingPage(tpid, uid)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "指定的培训页面不存在"}, http.StatusBadRequest)
			return
		}
		tpName = tp.Name
	} else if p, err := models.GetPage(c.PageId, c.UserId); err == nil && p.TrainingPageId > 0 {
		// 缺省回退：活动钓鱼页面挂接的培训页（页面已按归属查过，无需再校）
		tpid = p.TrainingPageId
		if tp, err := models.GetGlobalTrainingPage(tpid); err == nil {
			tpName = tp.Name
		}
	}

	sendTrainingMu.Lock()
	defer sendTrainingMu.Unlock()

	// 中招目标：点击过链接或提交过凭据；排除仅被扫描器代点击者；
	// 已在收口去重里排除已派发者
	sent, err := models.GetTrainingSentEmails(c.Id)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "查询派发记录失败"}, http.StatusInternalServerError)
		return
	}
	var targets []models.Result
	for i := range c.Results {
		st := c.Results[i].Status
		// 中招口径：点击过链接 / 提交过凭据 / 打开或执行过演练附件
		if st != models.EventClicked && st != models.EventDataSubmit &&
			st != models.EventAttachmentOpened && st != models.EventAttachmentExecuted {
			continue
		}
		if sent[c.Results[i].Email] {
			continue
		}
		targets = append(targets, c.Results[i])
	}
	targets = models.FilterHumanVictims(c.Id, targets)
	if len(targets) == 0 {
		JSONResponse(w, models.Response{Success: false, Message: "没有待派发的中招人员（全部已派发过、没有点击/提交记录，或中招点击均来自疑似扫描器）"}, http.StatusBadRequest)
		return
	}

	html := trainingSendEmailHTML(tpid)
	text := trainingSendEmailText(tpid)
	sentOK, fail := 0, 0
	var failures []string
	for i := range targets {
		t := targets[i]
		s := &models.EmailRequest{
			Template: models.Template{
				Subject: "【安全培训】您有一条待完成的安全意识培训",
				Text:    text,
				HTML:    html,
			},
			SMTP:          c.SMTP,
			URL:           c.URL,
			UserId:        uid,
			RId:           t.RId,
			BaseRecipient: t.BaseRecipient,
			// gomail 渲染 From 头需要显式发件地址（SendTestEmail 处理器同样有此步骤）
			FromAddress: c.SMTP.FromAddress,
			ErrorChan:   make(chan error),
		}
		if err := as.worker.SendTestEmail(s); err != nil {
			fail++
			failures = append(failures, t.Email+"："+err.Error())
			continue
		}
		if _, err := t.HandleTrainingSentEvent(models.EventDetails{
			Payload: url.Values{"training_page": {tpName}},
		}); err != nil {
			// 邮件已发出、事件写入失败只记日志，不影响派训计数
			log.Error("记录培训派发事件失败（", t.Email, "）: ", err)
		}
		sentOK++
	}
	recordAudit(r, "send_training", "campaign", c.Name,
		fmt.Sprintf("向 %d 名中招人员派发安全培训（培训页：%s，失败 %d）", sentOK, tpName, fail))
	JSONResponse(w, models.Response{
		Success: true,
		Message: fmt.Sprintf("已向 %d 名中招人员派发安全培训", sentOK),
		Data: map[string]interface{}{
			"sent": sentOK, "failed": fail, "training_page": tpName, "failures": failures,
		},
	}, http.StatusOK)
}
