package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	ctx "github.com/gophish/gophish/context"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gorilla/mux"
	"github.com/jinzhu/gorm"
)

// SendingProfiles handles requests for the /api/smtp/ endpoint
func (as *Server) SendingProfiles(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET":
		ss, err := models.GetSMTPs(ctx.Get(r, "user_id").(int64))
		if err != nil {
			log.Error(err)
		}
		JSONResponse(w, ss, http.StatusOK)
	//POST: Create a new SMTP and return it as JSON
	case r.Method == "POST":
		s := models.SMTP{}
		// Put the request into a page
		err := json.NewDecoder(r.Body).Decode(&s)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "无效的请求"}, http.StatusBadRequest)
			return
		}
		// Check to make sure the name is unique
		_, err = models.GetSMTPByName(s.Name, ctx.Get(r, "user_id").(int64))
		if err != gorm.ErrRecordNotFound {
			JSONResponse(w, models.Response{Success: false, Message: "发送配置名称已被使用"}, http.StatusConflict)
			log.Error(err)
			return
		}
		s.ModifiedDate = time.Now().UTC()
		s.UserId = ctx.Get(r, "user_id").(int64)
		err = models.PostSMTP(&s)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		recordAudit(r, "create", "smtp", s.Name, "发件人 "+s.FromAddress+" → "+s.Host)
		JSONResponse(w, s, http.StatusCreated)
	}
}

// SendingProfile contains functions to handle the GET'ing, DELETE'ing, and PUT'ing
// of a SMTP object
func (as *Server) SendingProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	s, err := models.GetSMTP(id, ctx.Get(r, "user_id").(int64))
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "发送配置不存在"}, http.StatusNotFound)
		return
	}
	switch {
	case r.Method == "GET":
		JSONResponse(w, s, http.StatusOK)
	case r.Method == "DELETE":
		name := s.Name
		err = models.DeleteSMTP(id, ctx.Get(r, "user_id").(int64))
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "删除发送配置失败"}, http.StatusInternalServerError)
			return
		}
		recordAudit(r, "delete", "smtp", name, "")
		JSONResponse(w, models.Response{Success: true, Message: "发送配置删除成功！"}, http.StatusOK)
	case r.Method == "PUT":
		orig := s
		s = models.SMTP{}
		err = json.NewDecoder(r.Body).Decode(&s)
		if err != nil {
			log.Error(err)
		}
		if s.Id != id {
			JSONResponse(w, models.Response{Success: false, Message: "错误：URL路径ID与请求体ID不匹配"}, http.StatusBadRequest)
			return
		}
		// GET 返回的密码已脱敏，客户端（Web 编辑框等）拿不到真实密码：
		// 密码留空 = 保留现有密码；请求体未携带 headers 字段 = 保留现有自定义邮件头
		if s.Password == "" {
			if cur, err := models.GetSMTPByName(orig.Name, ctx.Get(r, "user_id").(int64)); err == nil {
				s.Password = cur.Password
			}
		}
		if s.Headers == nil {
			s.Headers = orig.Headers
		}
		err = s.Validate()
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		s.ModifiedDate = time.Now().UTC()
		s.UserId = ctx.Get(r, "user_id").(int64)
		err = models.PutSMTP(&s)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "更新发送配置失败"}, http.StatusInternalServerError)
			return
		}
		recordAudit(r, "update", "smtp", s.Name, "发件人 "+s.FromAddress+" → "+s.Host)
		JSONResponse(w, s, http.StatusOK)
	}
}

// SendingProfileHealth handles requests for the /api/smtp/:id/health endpoint.
// 对发件配置做 DNS 层健康检查（SPF/DMARC/MX/PTR/RBL），只读诊断，不改数据。
func (as *Server) SendingProfileHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		JSONResponse(w, models.Response{Success: false, Message: "仅支持GET请求"}, http.StatusBadRequest)
		return
	}
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	s, err := models.GetSMTP(id, ctx.Get(r, "user_id").(int64))
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "发送配置不存在"}, http.StatusNotFound)
		return
	}
	report := models.CheckSMTPHealth(s.FromAddress, s.Host)
	JSONResponse(w, models.Response{Success: true, Message: "", Data: report}, http.StatusOK)
}
