package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	ctx "github.com/gophish/gophish/context"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gophish/gophish/report"
	"github.com/gorilla/mux"
)

// CampaignReport generates and returns an HTML report for the given campaign.
// The report can be opened in a browser and printed to PDF.
func (as *Server) CampaignReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)

	c, err := models.GetCampaign(id, ctx.Get(r, "user").(models.User).Id)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "活动不存在"}, http.StatusNotFound)
		return
	}

	includeAI := r.URL.Query().Get("include_ai") == "true"

	html, err := report.GenerateHTMLReport(c, includeAI)
	if err != nil {
		log.Error(err)
		JSONResponse(w, models.Response{Success: false, Message: "生成报告失败"}, http.StatusInternalServerError)
		return
	}

	// Sanitize campaign name for filename
	safeName := c.Name
	safeName = strings.Map(func(r rune) rune {
		if r == '"' || r == '\\' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, safeName)
	if len(safeName) > 50 {
		safeName = safeName[:50]
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s_report.html"`, safeName))
	w.Write([]byte(html))
}
