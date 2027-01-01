package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/ldap"
	"github.com/gophish/gophish/models"
)

// LDAPConfigHandler handles /api/ldap/：
// GET 返回当前配置（密码不回传，留空提交表示不修改）；
// POST 校验并保存配置。
func (as *Server) LDAPConfigHandler(w http.ResponseWriter, r *http.Request) {
	uid, _ := ctx.Get(r, "user_id").(int64)
	switch {
	case r.Method == "GET":
		lc, err := models.GetLDAPConfig(uid)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "查询用户同步配置失败"}, http.StatusInternalServerError)
			return
		}
		lc.BindPass = "" // 密码不回传前端
		JSONResponse(w, lc, http.StatusOK)

	case r.Method == "POST":
		lc := models.LDAPConfig{}
		if err := json.NewDecoder(r.Body).Decode(&lc); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "无效的请求"}, http.StatusBadRequest)
			return
		}
		lc.ModifiedDate = time.Now().UTC()
		if err := models.PostLDAPConfig(&lc, uid); err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		recordAudit(r, "update", "ldap", lc.Host,
			fmt.Sprintf("用户同步配置（%s:%d %s，Base DN：%s）", lc.Host, lc.Port, lc.Encryption, lc.BaseDN))
		JSONResponse(w, models.Response{Success: true, Message: "用户同步配置保存成功"}, http.StatusCreated)

	default:
		JSONResponse(w, models.Response{Success: false, Message: "仅支持GET/POST请求"}, http.StatusBadRequest)
	}
}

// LDAPTestHandler handles POST /api/ldap/test：
// 用提交的配置（未保存也能测；密码留空则用已存密码）连接目录服务器，
// 绑定并搜索前 5 条，把样例返回给前端核对属性映射是否正确。
func (as *Server) LDAPTestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "仅支持POST请求"}, http.StatusBadRequest)
		return
	}
	uid, _ := ctx.Get(r, "user_id").(int64)
	lc := models.LDAPConfig{}
	if err := json.NewDecoder(r.Body).Decode(&lc); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "无效的请求"}, http.StatusBadRequest)
		return
	}
	if lc.BindPass == "" {
		// 密码留空：取已保存的密码（编辑场景 GET 不回传密码）
		if saved, err := models.GetLDAPConfig(uid); err == nil {
			lc.BindPass = saved.BindPass
		}
	}
	if err := lc.Validate(); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
		return
	}

	client := ldap.NewClient(&lc)
	if err := client.Connect(); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "连接目录服务器失败：" + err.Error()}, http.StatusOK)
		return
	}
	defer client.Close()
	if err := client.Bind(); err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "绑定（登录）目录失败：" + err.Error()}, http.StatusOK)
		return
	}
	entries, err := client.Search(lc.BaseDN, lc.Filter,
		[]string{lc.AttrEmail, lc.AttrName, lc.AttrDept, lc.AttrTitle}, 5)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "搜索目录失败：" + err.Error()}, http.StatusOK)
		return
	}
	samples := make([]map[string]string, 0, len(entries))
	for _, e := range entries {
		samples = append(samples, map[string]string{
			"email": e.Email, "first_name": e.FirstName, "last_name": e.LastName,
			"position": e.Position, "department": e.Department,
		})
	}
	JSONResponse(w, models.Response{
		Success: true,
		Message: fmt.Sprintf("连接成功，读取到 %d 条样例（属性映射见下表）", len(entries)),
		Data:    samples,
	}, http.StatusOK)
}

// LDAPSyncHandler handles POST /api/ldap/sync：
// 用已保存的配置立即同步目录，按部门自动生成/刷新目标组。
func (as *Server) LDAPSyncHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "仅支持POST请求"}, http.StatusBadRequest)
		return
	}
	uid, _ := ctx.Get(r, "user_id").(int64)
	lc, err := models.GetLDAPConfig(uid)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "查询通讯录配置失败"}, http.StatusInternalServerError)
		return
	}
	if lc.Host == "" || lc.BindDN == "" {
		JSONResponse(w, models.Response{Success: false, Message: "尚未配置目录服务，请先填写并保存连接信息"}, http.StatusBadRequest)
		return
	}

	result, err := models.SyncLDAPDirectory(lc, uid, ldap.NewClient(lc))
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "同步失败：" + err.Error()}, http.StatusInternalServerError)
		return
	}
	recordAudit(r, "sync", "ldap", lc.Host,
		fmt.Sprintf("同步企业目录：%d 人入库（跳过 %d），生成/刷新 %d 个部门组",
			result.Synced, result.Skipped, len(result.Groups)))
	JSONResponse(w, models.Response{
		Success: true,
		Message: fmt.Sprintf("同步完成：%d 人入库，%d 个部门组", result.Synced, len(result.Groups)),
		Data:    result,
	}, http.StatusOK)
}
