package api

import (
	"net/http"

	"github.com/gophish/gophish/auth"
	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/models"
)

// Reset (/api/reset) resets the currently authenticated user's API key
func (as *Server) Reset(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "POST":
		u := ctx.Get(r, "user").(models.User)
		u.ApiKey = auth.GenerateSecureKey(auth.APIKeyLength)
		err := models.PutUser(&u)
		if err != nil {
			http.Error(w, "设置API密钥失败", http.StatusInternalServerError)
		} else {
			recordAudit(r, "reset_key", "user", u.Username, "重置了 API 密钥（旧密钥立即失效）")
			JSONResponse(w, models.Response{Success: true, Message: "API密钥重置成功！", Data: u.ApiKey}, http.StatusOK)
		}
	}
}
