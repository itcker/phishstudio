package middleware

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/gophish/gophish/config"
	ctx "github.com/gophish/gophish/context"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gorilla/csrf"
	"golang.org/x/crypto/bcrypt"
)

// CSRFExemptPrefixes are a list of routes that are exempt from CSRF protection
var CSRFExemptPrefixes = []string{
	"/api",
}

// CSRFExceptions is a middleware that prevents CSRF checks on routes listed in
// CSRFExemptPrefixes.
func CSRFExceptions(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for _, prefix := range CSRFExemptPrefixes {
			if strings.HasPrefix(r.URL.Path, prefix) {
				r = csrf.UnsafeSkipCheck(r)
				break
			}
		}
		handler.ServeHTTP(w, r)
	}
}

// Use allows us to stack middleware to process the request
// Example taken from https://github.com/gorilla/mux/pull/36#issuecomment-25849172
func Use(handler http.HandlerFunc, mid ...func(http.Handler) http.HandlerFunc) http.HandlerFunc {
	for _, m := range mid {
		handler = m(handler)
	}
	return handler
}

// GetContext wraps each request in a function which fills in the context for a given request.
// This includes setting the User and Session keys and values as necessary for use in later functions.
func GetContext(handler http.Handler) http.HandlerFunc {
	// Set the context here
	return func(w http.ResponseWriter, r *http.Request) {
		// Parse the request form
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "请求解析失败", http.StatusInternalServerError)
		}
		// Set the context appropriately here.
		// Set the session
		session, _ := Store.Get(r, SessionName)
		// Put the session in the context so that we can
		// reuse the values in different handlers
		r = ctx.Set(r, "session", session)
		if id, ok := session.Values["id"]; ok {
			uid, ok := id.(int64)
			if !ok {
				r = ctx.Set(r, "user", nil)
			} else {
				u, err := models.GetUser(uid)
				if err != nil {
					r = ctx.Set(r, "user", nil)
				} else {
					r = ctx.Set(r, "user", u)
				}
			}
		} else {
			r = ctx.Set(r, "user", nil)
		}
		handler.ServeHTTP(w, r)
		// Remove context contents
		ctx.Clear(r)
	}
}

// RequireAPIKey ensures that a valid API key is set as either the api_key GET
// parameter, or a Bearer token.
func RequireAPIKey(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == "OPTIONS" {
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Max-Age", "1000")
			w.Header().Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept")
			return
		}
		r.ParseForm()
		ak := r.Form.Get("api_key")
		// If we can't get the API key, we'll also check for the
		// Authorization Bearer token
		if ak == "" {
			tokens, ok := r.Header["Authorization"]
			if ok && len(tokens) >= 1 {
				ak = tokens[0]
				ak = strings.TrimPrefix(ak, "Bearer ")
			}
		}
		if ak == "" {
			JSONError(w, http.StatusUnauthorized, "未设置API密钥")
			return
		}
		u, err := models.GetUserByAPIKey(ak)
		if err != nil {
			JSONError(w, http.StatusUnauthorized, "无效的API密钥")
			return
		}
		if u.AccountLocked {
			JSONError(w, http.StatusUnauthorized, "账户已被锁定")
			return
		}
		r = ctx.Set(r, "user", u)
		r = ctx.Set(r, "user_id", u.Id)
		r = ctx.Set(r, "api_key", ak)
		handler.ServeHTTP(w, r)
	})
}

// --- 运行时可切换的 Basic Auth 状态 ---
// 开关与凭据保存在内存中（启动时来自 config.json），
// 可通过设置界面即时切换，变更会持久化回 config.json。

var (
	basicAuthMu      sync.RWMutex
	basicAuthCfg     config.BasicAuthConfig
	basicAuthAppConf *config.Config
)

// InitBasicAuth 初始化运行时 Basic Auth 状态，并保留根配置引用用于持久化。
func InitBasicAuth(cfg config.BasicAuthConfig, conf *config.Config) {
	basicAuthMu.Lock()
	defer basicAuthMu.Unlock()
	basicAuthCfg = cfg
	basicAuthAppConf = conf
	if cfg.Enabled {
		log.Infof("Basic Auth 前置防护已启用（用户: %s）", cfg.Username)
	}
}

// GetBasicAuth 返回当前 Basic Auth 配置的副本。
func GetBasicAuth() config.BasicAuthConfig {
	basicAuthMu.RLock()
	defer basicAuthMu.RUnlock()
	return basicAuthCfg
}

// UpdateBasicAuth 在运行时应用新配置并持久化到 config.json，立即生效。
func UpdateBasicAuth(cfg config.BasicAuthConfig) error {
	basicAuthMu.Lock()
	basicAuthCfg = cfg
	conf := basicAuthAppConf
	basicAuthMu.Unlock()

	if conf != nil {
		conf.AdminConf.BasicAuth = cfg
		if err := config.SaveConfig(conf); err != nil {
			log.Errorf("保存 Basic Auth 配置失败: %v", err)
			return err
		}
	}
	if cfg.Enabled {
		log.Infof("Basic Auth 前置防护已开启（用户: %s）", cfg.Username)
	} else {
		log.Info("Basic Auth 前置防护已关闭")
	}
	return nil
}

// RequireBasicAuth 为管理后台提供 HTTP Basic Auth 前置防护。
// 每个请求都读取运行时开关，因此可在设置界面即时启停。
// 仅用于 admin server，不影响钓鱼页面服务。
//
// Bearer 请求（API key 认证）在此豁免：Web 前端的 XHR 也会带 Bearer 头
// （gophish.js 对每个 /api/ 调用设置 Authorization: Bearer，会覆盖浏览器
// 自动附带的 Basic 凭据），若不豁免，Basic Auth 开启后所有数据请求被本层
// 401 拦截——页面能开而数据全空，形成登录态死循环。豁免不构成旁路：内层
// RequireAPIKey 对无效 key 照样返回 401。
func RequireBasicAuth(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg := GetBasicAuth()
		if !cfg.Enabled {
			handler.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			handler.ServeHTTP(w, r)
			return
		}
		realm := cfg.Realm
		if realm == "" {
			realm = "PhishStudio 管理后台"
		}
		user, pass, ok := r.BasicAuth()
		userOK := subtle.ConstantTimeCompare([]byte(user), []byte(cfg.Username)) == 1
		if !ok || !userOK || !checkBasicAuthPassword(pass, cfg.Password) {
			w.Header().Set("WWW-Authenticate", `Basic realm="`+realm+`", charset="UTF-8"`)
			http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}
}

// checkBasicAuthPassword 校验 Basic Auth 密码。
// 存储值以 $2 开头时按 bcrypt 哈希比较，否则按明文常量时间比较。
func checkBasicAuthPassword(pass, stored string) bool {
	if strings.HasPrefix(stored, "$2") {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(pass)) == nil
	}
	return subtle.ConstantTimeCompare([]byte(pass), []byte(stored)) == 1
}

// RequireLogin checks to see if the user is currently logged in.
// If not, the function returns a 302 redirect to the login page.
func RequireLogin(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if u := ctx.Get(r, "user"); u != nil {
			// If a password change is required for the user, then redirect them
			// to the login page
			currentUser := u.(models.User)
			if currentUser.PasswordChangeRequired && r.URL.Path != "/reset_password" {
				q := r.URL.Query()
				q.Set("next", r.URL.Path)
				http.Redirect(w, r, fmt.Sprintf("/reset_password?%s", q.Encode()), http.StatusTemporaryRedirect)
				return
			}
			handler.ServeHTTP(w, r)
			return
		}
		q := r.URL.Query()
		q.Set("next", r.URL.Path)
		http.Redirect(w, r, fmt.Sprintf("/login?%s", q.Encode()), http.StatusTemporaryRedirect)
	}
}

// EnforceViewOnly is a global middleware that limits the ability to edit
// objects to accounts with the PermissionModifyObjects permission.
func EnforceViewOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// If the request is for any non-GET HTTP method, e.g. POST, PUT,
		// or DELETE, we need to ensure the user has the appropriate
		// permission.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			user := ctx.Get(r, "user").(models.User)
			access, err := user.HasPermission(models.PermissionModifyObjects)
			if err != nil {
				http.Error(w, "服务器内部错误", http.StatusInternalServerError)
				return
			}
			if !access {
				http.Error(w, "权限不足", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequirePermission checks to see if the user has the requested permission
// before executing the handler. If the request is unauthorized, a JSONError
// is returned.
func RequirePermission(perm string) func(http.Handler) http.HandlerFunc {
	return func(next http.Handler) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			user := ctx.Get(r, "user").(models.User)
			access, err := user.HasPermission(perm)
			if err != nil {
				JSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if !access {
				JSONError(w, http.StatusForbidden, "权限不足")
				return
			}
			next.ServeHTTP(w, r)
		}
	}
}

// ApplySecurityHeaders applies various security headers according to best-
// practices.
func ApplySecurityHeaders(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		csp := "frame-ancestors 'none';"
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	}
}

// JSONError returns an error in JSON format with the given
// status code and message
func JSONError(w http.ResponseWriter, c int, m string) {
	cj, _ := json.MarshalIndent(models.Response{Success: false, Message: m}, "", "  ")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(c)
	fmt.Fprintf(w, "%s", cj)
}
