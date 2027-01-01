package api

import (
	"net/http"
	"strconv"

	"github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
)

// GetLogs returns recent log entries.
func (as *Server) GetLogs(w http.ResponseWriter, r *http.Request) {
	limit := 200
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}
	since := r.URL.Query().Get("since")
	var entries []logger.LogEntry
	if since != "" {
		entries = logger.GetLogEntriesSince(since)
	} else {
		entries = logger.GetLogEntries(limit)
	}
	JSONResponse(w, models.Response{Success: true, Data: entries}, http.StatusOK)
}
