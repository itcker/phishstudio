package controllers

import (
	"html/template"
	"net/http"
	"time"

	"github.com/gophish/gophish/models"
)

// TrainingCertificate 培训完成证书页面（可打印/截图保存）。
// GET /training/certificate?rid=xxx&score=95
// 仅对确实完成过培训的 rid 发放（校验 Training Completed 事件）。
func (ps *PhishingServer) TrainingCertificate(w http.ResponseWriter, r *http.Request) {
	rid := r.URL.Query().Get("rid")
	score := r.URL.Query().Get("score")
	if rid == "" {
		http.NotFound(w, r)
		return
	}

	// 校验该 rid 确实有 Training Completed 事件
	result, err := models.GetResult(rid)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	campaign, err := models.GetCampaign(result.CampaignId, 1)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	completed := false
	for _, e := range campaign.Events {
		if e.Email == result.Email && e.Message == "Training Completed" {
			completed = true
			break
		}
	}
	if !completed {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("培训尚未完成，无法颁发证书"))
		return
	}

	name := result.FirstName + result.LastName
	if name == "" {
		name = result.Email
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl := template.Must(template.New("cert").Parse(certTmpl))
	tmpl.Execute(w, map[string]string{
		"Name":     name,
		"Score":    score,
		"Campaign": campaign.Name,
		"Date":     time.Now().Format("2006年01月02日"),
	})
}

const certTmpl = `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><title>安全意识培训完成证书</title>
<style>
body{font-family:"Microsoft YaHei","SimSun",sans-serif;margin:0;padding:40px;background:#f0f2f5;display:flex;justify-content:center;}
.cert{width:700px;background:#fff;border:3px solid #0094ab;border-radius:12px;padding:50px 60px;position:relative;box-shadow:0 4px 20px rgba(0,0,0,.1);}
.cert::before{content:'';position:absolute;inset:8px;border:1px solid #b0bec5;border-radius:8px;pointer-events:none;}
.watermark{position:absolute;top:50%;left:50%;transform:translate(-50%,-50%) rotate(-30deg);font-size:100px;color:rgba(0,148,171,0.06);font-weight:900;white-space:nowrap;}
h1{text-align:center;color:#0094ab;font-size:26px;margin-bottom:6px;letter-spacing:4px;}
.sub{text-align:center;color:#78909c;font-size:13px;margin-bottom:40px;}
.name{text-align:center;font-size:28px;font-weight:700;color:#263238;margin:20px 0;border-bottom:2px solid #0094ab;display:inline-block;padding:0 30px 6px;margin-left:auto;margin-right:auto;display:block;width:fit-content;}
.body{text-align:center;font-size:15px;color:#455a64;line-height:2;margin:20px 0;}
.score{color:#0094ab;font-weight:700;}
.footer{text-align:center;margin-top:50px;font-size:12px;color:#90a4ae;}
.badge{display:block;margin:0 auto 10px;font-size:50px;}
@media print{body{background:#fff;padding:0}.cert{box-shadow:none}}
</style></head><body>
<div class="cert">
<div class="watermark">CERTIFIED</div>
<div style="text-align:center;"><span class="badge">🎓</span></div>
<h1>安全意识培训完成证书</h1>
<p class="sub">Security Awareness Training Certificate of Completion</p>
<div class="body">
本证书授予<br>
<span class="name">{{.Name}}</span><br><br>
在「{{.Campaign}}」安全意识演练中，成功完成<br>
安全培训课程与随堂测验<br>
<div style="margin:16px 0;">测验得分：<span class="score">{{.Score}} 分</span></div>
特此证明，以资鼓励。
</div>
<div class="footer">
颁发日期：{{.Date}}<br>
PhishStudio · 安全意识培训体系
</div>
</div>
</body></html>`
