package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	ctx "github.com/gophish/gophish/context"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gorilla/mux"
	"github.com/jinzhu/gorm"
)

// TrainingPages handles the functionality for the /api/training_pages/ endpoint
func (as *Server) TrainingPages(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET":
		tps, err := models.GetTrainingPages(ctx.Get(r, "user").(models.User).Id)
		if err != nil {
			log.Error(err)
		}
		JSONResponse(w, tps, http.StatusOK)
	// POST: Create a new training page and return it as JSON
	case r.Method == "POST":
		tp := models.TrainingPage{}
		err := json.NewDecoder(r.Body).Decode(&tp)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "无效的JSON结构"}, http.StatusBadRequest)
			return
		}
		_, err = models.GetTrainingPageByName(tp.Name, ctx.Get(r, "user").(models.User).Id)
		if err != gorm.ErrRecordNotFound {
			JSONResponse(w, models.Response{Success: false, Message: "培训页面名称已被使用"}, http.StatusConflict)
			return
		}
		tp.ModifiedDate = time.Now().UTC()
		tp.UserId = ctx.Get(r, "user").(models.User).Id
		err = models.PostTrainingPage(&tp)
		if err == models.ErrTrainingNameNotSpecified || err == models.ErrTrainingQuizInvalid {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "插入培训页面到数据库失败"}, http.StatusInternalServerError)
			log.Error(err)
			return
		}
		recordAudit(r, "create", "training_page", tp.Name, "")
		JSONResponse(w, tp, http.StatusCreated)
	}
}

// TrainingPage handles the functions for the /api/training_pages/:id endpoint
func (as *Server) TrainingPage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	tp, err := models.GetTrainingPage(id, ctx.Get(r, "user").(models.User).Id)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "培训页面不存在"}, http.StatusNotFound)
		return
	}
	switch {
	case r.Method == "GET":
		JSONResponse(w, tp, http.StatusOK)
	case r.Method == "DELETE":
		// 挂接检查：钓鱼页面引用着此培训页时拒绝删除，
		// 否则会留下悬空引用（提交凭据后的教育内容渲染静默失效）
		if usage, err := models.CountPagesUsingTrainingPage(id); err == nil && usage > 0 {
			JSONResponse(w, models.Response{Success: false,
				Message: fmt.Sprintf("有 %d 个钓鱼页面挂接着此培训页，请先在钓鱼页面中解除挂接或改挂其他培训页", usage)}, http.StatusBadRequest)
			return
		}
		name := tp.Name
		err = models.DeleteTrainingPage(id, ctx.Get(r, "user").(models.User).Id)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: "删除培训页面失败"}, http.StatusInternalServerError)
			return
		}
		recordAudit(r, "delete", "training_page", name, "")
		JSONResponse(w, models.Response{Success: true, Message: "培训页面删除成功"}, http.StatusOK)
	case r.Method == "PUT":
		tp = models.TrainingPage{}
		err = json.NewDecoder(r.Body).Decode(&tp)
		if err != nil {
			log.Error(err)
		}
		if tp.Id != id {
			JSONResponse(w, models.Response{Success: false, Message: "错误：URL路径ID与请求体ID不匹配"}, http.StatusBadRequest)
			return
		}
		tp.ModifiedDate = time.Now().UTC()
		tp.UserId = ctx.Get(r, "user").(models.User).Id
		err = models.PutTrainingPage(&tp)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		recordAudit(r, "update", "training_page", tp.Name, "")
		JSONResponse(w, tp, http.StatusOK)
	}
}
