package api

import (
	"encoding/json"
	"net/http"

	"github.com/gophish/gophish/config"
	mid "github.com/gophish/gophish/middleware"
	"github.com/gophish/gophish/models"
)

// BasicAuthStatus 返回当前 Basic Auth 前置防护配置（密码不回传）。
func (as *Server) BasicAuthStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	cfg := mid.GetBasicAuth()
	JSONResponse(w, models.Response{
		Success: true,
		Data: map[string]interface{}{
			"enabled":             cfg.Enabled,
			"username":            cfg.Username,
			"realm":               cfg.Realm,
			"password_set":        cfg.Password != "",
			"password_is_default": cfg.Password == "" || cfg.Password == "changeme",
		},
	}, http.StatusOK)
}

// BasicAuthUpdate 在运行时更新 Basic Auth 前置防护配置并持久化到 config.json。
// Password 为空表示保持现有密码不变。
func (as *Server) BasicAuthUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONResponse(w, models.Response{Success: false, Message: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Enabled  bool   `json:"enabled"`
		Username string `json:"username"`
		Password string `json:"password"`
		Realm    string `json:"realm"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "请求参数无效"}, http.StatusBadRequest)
		return
	}
	cur := mid.GetBasicAuth()
	if req.Username == "" {
		req.Username = cur.Username
	}
	if req.Password == "" {
		req.Password = cur.Password
	}
	if req.Realm == "" {
		req.Realm = cur.Realm
	}
	if req.Enabled {
		if req.Username == "" || req.Password == "" {
			JSONResponse(w, models.Response{Success: false, Message: "开启 Basic Auth 前需要配置用户名和密码"}, http.StatusBadRequest)
			return
		}
		if req.Password == "changeme" {
			JSONResponse(w, models.Response{Success: false, Message: "默认密码不安全，请先设置新的 Basic Auth 密码"}, http.StatusBadRequest)
			return
		}
	}
	newCfg := config.BasicAuthConfig{
		Enabled:  req.Enabled,
		Username: req.Username,
		Password: req.Password,
		Realm:    req.Realm,
	}
	if err := mid.UpdateBasicAuth(newCfg); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "保存配置失败: " + err.Error()}, http.StatusInternalServerError)
		return
	}
	message := "Basic Auth 设置已保存并即时生效"
	if req.Enabled && !cur.Enabled {
		message = "Basic Auth 前置防护已开启，下次访问将要求输入凭据"
	} else if !req.Enabled && cur.Enabled {
		message = "Basic Auth 前置防护已关闭"
	}
	enabledTxt := "关闭"
	if req.Enabled {
		enabledTxt = "开启"
	}
	recordAudit(r, "update", "basic_auth", "管理端前置防护", "Basic Auth 已"+enabledTxt+"（用户名 "+req.Username+"）")
	JSONResponse(w, models.Response{Success: true, Data: map[string]interface{}{"enabled": newCfg.Enabled}, Message: message}, http.StatusOK)
}
