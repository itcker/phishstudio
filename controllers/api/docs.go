package api

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html"
	"net/http"
	"strings"
	"time"

	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/models"
)

// AuthorizationRequest 是演练授权书生成器的表单入参。
// 字段由文档中心页面填写；Preview 与下载共用同一结构，Download 标记
// 是否为正式下载（下载才记审计，预览不记，避免防抖刷新刷屏）。
type AuthorizationRequest struct {
	DrillName         string `json:"drill_name"`
	CampaignId        int64  `json:"campaign_id"`
	Authorizer        string `json:"authorizer"`
	AuthorizerContact string `json:"authorizer_contact"`
	Authorizee        string `json:"authorizee"`
	AuthorizeeContact string `json:"authorizee_contact"`
	Purpose           string `json:"purpose"`
	TargetsDesc       string `json:"targets_desc"`
	TargetCount       int64  `json:"target_count"`
	StartDate         string `json:"start_date"` // yyyy-mm-dd
	EndDate           string `json:"end_date"`   // yyyy-mm-dd
	SendDomain        string `json:"send_domain"`
	RetainDays        int    `json:"retain_days"`
	SignDate          string `json:"sign_date"` // yyyy-mm-dd
	Download          bool   `json:"download"`
}

const defaultPurpose = "检验员工对钓鱼邮件的识别与防范意识，评估组织当前安全意识水平，并根据演练结果开展针对性安全培训。"
const defaultTargetsDesc = "全体在职员工"

// Validate 校验必填字段与日期格式，并补默认值。
func (ar *AuthorizationRequest) Validate() error {
	switch {
	case strings.TrimSpace(ar.DrillName) == "":
		return fmt.Errorf("请填写演练名称")
	case strings.TrimSpace(ar.Authorizer) == "":
		return fmt.Errorf("请填写授权方（甲方）名称")
	case strings.TrimSpace(ar.Authorizee) == "":
		return fmt.Errorf("请填写受托方（乙方）名称")
	}
	sd, err := time.Parse("2006-01-02", ar.StartDate)
	if err != nil {
		return fmt.Errorf("开始日期格式应为 yyyy-mm-dd")
	}
	ed, err := time.Parse("2006-01-02", ar.EndDate)
	if err != nil {
		return fmt.Errorf("结束日期格式应为 yyyy-mm-dd")
	}
	if ed.Before(sd) {
		return fmt.Errorf("结束日期不能早于开始日期")
	}
	if ar.TargetCount < 0 {
		return fmt.Errorf("目标人数不能为负数")
	}
	if ar.SignDate != "" {
		if _, err := time.Parse("2006-01-02", ar.SignDate); err != nil {
			return fmt.Errorf("签署日期格式应为 yyyy-mm-dd")
		}
	}
	if ar.Purpose == "" {
		ar.Purpose = defaultPurpose
	}
	if ar.TargetsDesc == "" {
		ar.TargetsDesc = defaultTargetsDesc
	}
	if ar.RetainDays <= 0 {
		ar.RetainDays = 30
	}
	return nil
}

// cnDate 把 yyyy-mm-dd 转成中文日期（2026年10月20日）；空值返回空白下划线。
func cnDate(s string) string {
	if s == "" {
		return "____年__月__日"
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return s
	}
	return fmt.Sprintf("%d年%d月%d日", t.Year(), int(t.Month()), t.Day())
}

// escAndBr 转义 HTML 并把换行转为 <br>（用于多行文本段落）。
func escAndBr(s string) string {
	return strings.Replace(html.EscapeString(s), "\n", "<br>", -1)
}

// authSerial 生成确定性编号：AUTH-日期-4位哈希。
// 同一表单内容预览与下载编号一致，避免"预览一个号、下载另一个号"。
func authSerial(ar *AuthorizationRequest) string {
	datePart := time.Now().Format("20060102")
	if ar.SignDate != "" {
		if t, err := time.Parse("2006-01-02", ar.SignDate); err == nil {
			datePart = t.Format("20060102")
		}
	}
	h := fnv.New32a()
	h.Write([]byte(ar.DrillName + "|" + ar.Authorizer + "|" + ar.Authorizee + "|" + ar.StartDate))
	return fmt.Sprintf("AUTH-%s-%04X", datePart, h.Sum32()&0xFFFF)
}

// BuildAuthorizationHTML 渲染授权书 HTML（A4 版式，Word 兼容）。
// 预览与下载共用此单一来源；所有用户输入均经 HTML 转义。
func BuildAuthorizationHTML(ar *AuthorizationRequest, campaignName string) string {
	campaignLine := ""
	if campaignName != "" {
		campaignLine = "（关联平台演练活动：" + html.EscapeString(campaignName) + "）"
	}
	retain := ar.RetainDays
	signCN := cnDate(ar.SignDate)
	return `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>钓鱼邮件安全演练授权书</title>
<style>
@page { size: A4; margin: 2.54cm 3.17cm; }
body { font-family:"SimSun","宋体",serif; font-size:12pt; color:#000; line-height:1.9; margin:0; }
h1 { font-family:"SimHei","黑体",sans-serif; font-size:18pt; text-align:center; margin:0 0 4pt; letter-spacing:2pt; font-weight:bold; }
.doc-sub { text-align:center; font-size:10.5pt; color:#555; margin:0 0 14pt; }
.doc-serial { text-align:right; font-size:10.5pt; color:#444; margin:0 0 16pt; }
.doc-para { text-indent:2em; margin:0 0 5pt; text-align:justify; }
.doc-sec { font-family:"SimHei","黑体",sans-serif; font-weight:bold; margin:10pt 0 3pt; }
.doc-item { margin:0 0 3pt 2em; text-align:justify; }
.doc-fill { border-bottom:1pt solid #000; }
.sig-table { width:100%; margin-top:30pt; border-collapse:collapse; }
.sig-table td { width:50%; vertical-align:top; padding:6pt 4pt; font-size:12pt; }
.doc-foot { margin-top:34pt; border-top:1pt dashed #999; padding-top:6pt; font-size:9pt; color:#888; text-align:center; }
</style>
</head>
<body>
<h1>钓鱼邮件安全演练授权书</h1>
<div class="doc-sub">Network Phishing Simulation Exercise Authorization Letter</div>
<div class="doc-serial">编号：` + authSerial(ar) + `</div>
<p class="doc-para"><b>授权方（甲方）：</b>` + html.EscapeString(ar.Authorizer) + `</p>
<p class="doc-para"><b>甲方联系人／职务：</b>` + html.EscapeString(defaultTo(ar.AuthorizerContact, "__________________")) + `</p>
<p class="doc-para"><b>受托方（乙方）：</b>` + html.EscapeString(ar.Authorizee) + `</p>
<p class="doc-para"><b>乙方联系人／职务：</b>` + html.EscapeString(defaultTo(ar.AuthorizeeContact, "__________________")) + `</p>
<p class="doc-para">鉴于乙方具备网络与信息安全技术服务能力，甲方为检验本单位人员对钓鱼邮件的识别与防范意识，现委托乙方在甲方书面授权范围内组织开展模拟钓鱼邮件安全演练（以下简称"本次演练"）。双方经协商一致，达成如下授权条款：</p>
<div class="doc-sec">一、演练名称</div>
<p class="doc-para">` + html.EscapeString(ar.DrillName) + campaignLine + `</p>
<div class="doc-sec">二、演练目的</div>
<p class="doc-para">` + escAndBr(ar.Purpose) + `</p>
<div class="doc-sec">三、演练对象与范围</div>
<p class="doc-para">目标人群：` + html.EscapeString(ar.TargetsDesc) + `，共计 ` + fmt.Sprintf("%d", ar.TargetCount) + ` 人。演练范围：仅限甲方书面确认的目标人员电子邮箱；演练邮件不携带真实恶意载荷（恶意程序、勒索软件、远控工具等）；不涉及对甲方信息系统未授权的扫描、探测或渗透测试；演练过程中不存储、不传播目标人员的真实业务数据。</p>
<div class="doc-sec">四、演练时间窗口</div>
<p class="doc-para">自 ` + cnDate(ar.StartDate) + ` 起至 ` + cnDate(ar.EndDate) + ` 止。时间窗口之外的任何发送行为均视为未授权。</p>
<div class="doc-sec">五、发信通道与演练域名</div>
<p class="doc-para">乙方使用域名 <b>` + html.EscapeString(defaultTo(ar.SendDomain, "＿＿＿＿＿＿＿＿")) + `</b> 及配套发信通道发送演练邮件；邮件中的全部链接仅指向演练专用页面，页面仅记录行为数据用于统计，不用于任何其他用途。</p>
<div class="doc-sec">六、数据处理与保密要求</div>
<div class="doc-item">1. 乙方仅收集演练必需的行为数据（邮件打开、链接点击、表单提交的时间与匿名化技术特征），并以汇总统计形式向甲方报告；</div>
<div class="doc-item">2. 如目标人员在演练页面提交了真实账号口令等凭据，乙方仅作中招计数使用，加密存储，且于演练结束后 ` + fmt.Sprintf("%d", retain) + ` 日内彻底销毁，不得留存、不得外传；</div>
<div class="doc-item">3. 双方对演练方案、目标名单、结果数据及演练中发现的薄弱环节负有保密义务，未经甲方书面同意不得向任何第三方披露；</div>
<div class="doc-item">4. 上述保密义务不因本次演练结束而失效。</div>
<div class="doc-sec">七、安全承诺与应急处置</div>
<div class="doc-item">1. 乙方保证演练内容与方式符合国家有关法律法规及网络安全管理要求；</div>
<div class="doc-item">2. 演练期间如发现真实安全事件（真实钓鱼攻击、系统漏洞利用等），乙方应立即中止演练并第一时间通报甲方联系人；</div>
<div class="doc-item">3. 演练中产生的争议数据，由双方在演练结束后共同确认处理方式。</div>
<div class="doc-sec">八、生效与有效期</div>
<p class="doc-para">本授权书自双方授权代表签字（盖章）之日起生效，至演练结束且相关数据按约定销毁完成为止。</p>
<table class="sig-table"><tr>
<td>甲方（授权方）盖章：<br><br>授权代表签字：__________________<br><br>日期：` + signCN + `</td>
<td>乙方（受托方）盖章：<br><br>授权代表签字：__________________<br><br>日期：` + signCN + `</td>
</tr></table>
<div class="doc-foot">本文档由PhishStudio「文档中心」生成，供双方签署使用；扫描件与原件具有同等存档效力。</div>
</body>
</html>`
}

// defaultTo 空串回退占位文本（先回退再统一转义，避免占位符被二次处理）。
func defaultTo(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

// AuthorizationDoc handles POST /api/docs/authorization：
// 根据表单生成授权书 HTML；download=true 时记审计（生成并下载）。
func (as *Server) AuthorizationDoc(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "仅支持POST请求"}, http.StatusBadRequest)
		return
	}
	var req AuthorizationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "请求体解析失败"}, http.StatusBadRequest)
		return
	}
	if err := req.Validate(); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}
	// 关联活动仅用于落款补充说明，查不到不阻断生成
	campaignName := ""
	if req.CampaignId > 0 {
		uid, _ := ctx.Get(r, "user_id").(int64)
		if c, err := models.GetCampaign(req.CampaignId, uid); err == nil {
			campaignName = c.Name
		}
	}
	docHTML := BuildAuthorizationHTML(&req, campaignName)
	if req.Download {
		recordAudit(r, "generate", "doc", req.DrillName,
			fmt.Sprintf("生成并下载演练授权书（甲方：%s 乙方：%s 目标 %d 人 窗口 %s~%s）",
				req.Authorizer, req.Authorizee, req.TargetCount, req.StartDate, req.EndDate))
	}
	JSONResponse(w, models.Response{Success: true, Message: "", Data: map[string]string{"html": docHTML}}, http.StatusOK)
}
