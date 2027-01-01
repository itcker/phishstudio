package api

import (
	"encoding/json"
	"net/http"

	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/models"
	"github.com/gorilla/mux"
)

// presetRequest 用于 POST /preset_templates/ 获取单个模板详情
type presetRequest struct {
	Id string `json:"id"`
}

// PresetTemplates 返回预置模板列表或模板详情
func (as *Server) PresetTemplates(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET":
		// 返回所有预置模板列表
		templates := models.GetPresetTemplates()
		JSONResponse(w, templates, http.StatusOK)
	case r.Method == "POST":
		// 按 id 返回单个模板详情
		req := presetRequest{}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "无效的JSON结构"}, http.StatusBadRequest)
			return
		}
		if req.Id == "" {
			JSONResponse(w, models.Response{Success: false, Message: "未指定模板ID"}, http.StatusBadRequest)
			return
		}
		preset, err := models.GetPresetTemplate(req.Id)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "预置模板不存在"}, http.StatusNotFound)
			return
		}
		JSONResponse(w, preset, http.StatusOK)
	}
}

// ImportPreset 导入预置模板到用户模板库
func (as *Server) ImportPreset(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	vars := mux.Vars(r)
	presetId := vars["id"]
	if presetId == "" {
		JSONResponse(w, models.Response{Success: false, Message: "未指定预置模板ID"}, http.StatusBadRequest)
		return
	}
	u := ctx.Get(r, "user").(models.User)
	userId := u.Id
	name, err := models.ImportPresetTemplate(presetId, userId)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "导入预置模板失败：" + err.Error()}, http.StatusBadRequest)
		return
	}
	recordAudit(r, "import", "template", name, "来源：预置模板库")
	JSONResponse(w, models.Response{Success: true, Message: "预置模板导入成功！"}, http.StatusCreated)
}

// PresetPages 返回预置钓鱼页面列表（GET）
func (as *Server) PresetPages(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	pages := models.GetPresetPages()
	JSONResponse(w, pages, http.StatusOK)
}

// ImportPresetPage 导入预置钓鱼页面到用户页面库
func (as *Server) ImportPresetPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	vars := mux.Vars(r)
	presetId := vars["id"]
	if presetId == "" {
		JSONResponse(w, models.Response{Success: false, Message: "未指定预置页面ID"}, http.StatusBadRequest)
		return
	}
	u := ctx.Get(r, "user").(models.User)
	userId := u.Id
	name, err := models.ImportPresetPage(presetId, userId)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "导入预置页面失败：" + err.Error()}, http.StatusBadRequest)
		return
	}
	recordAudit(r, "import", "page", name, "来源：预置页面库")
	JSONResponse(w, models.Response{Success: true, Message: "预置页面导入成功！"}, http.StatusCreated)
}

// PresetTrainingPages 返回预置培训页面列表（GET）
func (as *Server) PresetTrainingPages(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	pages := models.GetPresetTrainingPages()
	JSONResponse(w, pages, http.StatusOK)
}

// ImportPresetTrainingPage 导入预置培训页面到用户培训页面库
func (as *Server) ImportPresetTrainingPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		JSONResponse(w, models.Response{Success: false, Message: "方法不允许"}, http.StatusMethodNotAllowed)
		return
	}
	vars := mux.Vars(r)
	presetId := vars["id"]
	if presetId == "" {
		JSONResponse(w, models.Response{Success: false, Message: "未指定预置培训页面ID"}, http.StatusBadRequest)
		return
	}
	u := ctx.Get(r, "user").(models.User)
	userId := u.Id
	name, err := models.ImportPresetTrainingPage(presetId, userId)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "导入预置培训页面失败：" + err.Error()}, http.StatusBadRequest)
		return
	}
	recordAudit(r, "import", "training_page", name, "来源：预置培训页面库")
	JSONResponse(w, models.Response{Success: true, Message: "预置培训页面导入成功！"}, http.StatusCreated)
}
