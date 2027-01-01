package api

import (
	"encoding/json"
	"net/http"

	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/models"
)

// TOTP 双因素认证 API：
//   POST /api/totp/setup    生成新密钥（未启用状态）
//   POST /api/totp/enable   {code} 验证并启用
//   POST /api/totp/disable  {code} 校验后关闭
//   GET  /api/totp/status   当前状态

func (as *Server) TOTPStatus(w http.ResponseWriter, r *http.Request) {
	u := ctx.Get(r, "user").(models.User)
	JSONResponse(w, models.Response{Success: true, Data: map[string]interface{}{
		"enabled": u.TOTPEnabled,
	}}, http.StatusOK)
}

func (as *Server) TOTPSetup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	u := ctx.Get(r, "user").(models.User)
	if u.TOTPEnabled {
		JSONResponse(w, models.Response{Success: false, Message: "双因素已启用，如需更换请先关闭"}, http.StatusBadRequest)
		return
	}
	secret, err := models.GenerateTOTPSecret()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "生成密钥失败"}, http.StatusInternalServerError)
		return
	}
	if err := models.SetUserTOTPSecret(u.Id, secret); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "保存密钥失败"}, http.StatusInternalServerError)
		return
	}
	RecordAudit(r, "update", "user", u.Username, "生成双因素认证密钥（未启用）")
	JSONResponse(w, models.Response{Success: true, Data: map[string]string{
		"secret":   secret,
		"auth_uri": models.TOTPAuthURI(secret, u.Username, "PhishStudio"),
	}}, http.StatusOK)
}

func (as *Server) TOTPEnable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	u := ctx.Get(r, "user").(models.User)
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "请求体解析失败"}, http.StatusBadRequest)
		return
	}
	if err := models.EnableUserTOTP(u.Id, req.Code); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}
	RecordAudit(r, "update", "user", u.Username, "启用双因素认证（TOTP）")
	JSONResponse(w, models.Response{Success: true, Message: "双因素认证已启用"}, http.StatusOK)
}

func (as *Server) TOTPDisable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	u := ctx.Get(r, "user").(models.User)
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "请求体解析失败"}, http.StatusBadRequest)
		return
	}
	if err := models.DisableUserTOTP(u.Id, req.Code); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}
	RecordAudit(r, "update", "user", u.Username, "关闭双因素认证（TOTP）")
	JSONResponse(w, models.Response{Success: true, Message: "双因素认证已关闭"}, http.StatusOK)
}
