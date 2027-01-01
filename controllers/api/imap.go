package api

import (
	"encoding/json"
	"net/http"
	"time"

	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/imap"
	"github.com/gophish/gophish/models"
)

// IMAPServerValidate handles requests for the /api/imapserver/validate endpoint
func (as *Server) IMAPServerValidate(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET":
		JSONResponse(w, models.Response{Success: false, Message: "仅支持POST请求"}, http.StatusBadRequest)
	case r.Method == "POST":
		im := models.IMAP{}
		err := json.NewDecoder(r.Body).Decode(&im)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "无效的请求"}, http.StatusBadRequest)
			return
		}
		err = imap.Validate(&im)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusOK)
			return
		}
		JSONResponse(w, models.Response{Success: true, Message: "IMAP登录验证成功"}, http.StatusCreated)
	}
}

// IMAPServer handles requests for the /api/imapserver/ endpoint
func (as *Server) IMAPServer(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET":
		ss, err := models.GetIMAP(ctx.Get(r, "user_id").(int64))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, ss, http.StatusOK)

	// POST: Update database
	case r.Method == "POST":
		im := models.IMAP{}
		err := json.NewDecoder(r.Body).Decode(&im)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "数据无效，请检查您的IMAP设置"}, http.StatusBadRequest)
			return
		}
		im.ModifiedDate = time.Now().UTC()
		im.UserId = ctx.Get(r, "user_id").(int64)
		err = models.PostIMAP(&im, ctx.Get(r, "user_id").(int64))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		enabledTxt := "停用"
		if im.Enabled {
			enabledTxt = "启用"
		}
		recordAudit(r, "update", "imap", im.Host, "IMAP 监控"+enabledTxt+"（用户 "+im.Username+"，退信/举报甄别依赖此配置）")
		JSONResponse(w, models.Response{Success: true, Message: "IMAP设置保存成功"}, http.StatusCreated)
	}
}

// IMAPEnabledStatus handles requests for the /api/imap/enabled endpoint.
// 供活动结果页判断是否展示"未配置 IMAP 监控，退信无法统计"提醒横幅。
func (as *Server) IMAPEnabledStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		enabled, err := models.IMAPEnabled()
		if err != nil {
			// 出错时不装作"未配置"，返回 500 让前端走错误分支（不展示提醒横幅）
			JSONResponse(w, models.Response{Success: false, Message: "查询 IMAP 状态失败"}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, models.Response{Success: true, Message: "", Data: enabled}, http.StatusOK)
		return
	}
	JSONResponse(w, models.Response{Success: false, Message: "仅支持GET请求"}, http.StatusBadRequest)
}
