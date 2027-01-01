package controllers

import (
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/NYTimes/gziphandler"
	"github.com/gophish/gophish/config"
	ctx "github.com/gophish/gophish/context"
	"github.com/gophish/gophish/controllers/api"
	log "github.com/gophish/gophish/logger"
	"github.com/gophish/gophish/models"
	"github.com/gophish/gophish/util"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/jordan-wright/unindexed"
	"github.com/oschwald/maxminddb-golang"
)

// ErrInvalidRequest is thrown when a request with an invalid structure is
// received
var ErrInvalidRequest = errors.New("Invalid request")

// ErrCampaignComplete is thrown when an event is received for a campaign that
// has already been marked as complete.
var ErrCampaignComplete = errors.New("Event received on completed campaign")

// TransparencyResponse is the JSON response provided when a third-party
// makes a request to the transparency handler.
type TransparencyResponse struct {
	Server         string    `json:"server"`
	ContactAddress string    `json:"contact_address"`
	SendDate       time.Time `json:"send_date"`
}

// TransparencySuffix (when appended to a valid result ID), will cause Gophish
// to return a transparency response.
const TransparencySuffix = "+"

// botUserAgentSignatures 常见扫描器 / 邮件安全网关沙箱的 User-Agent 特征（小写子串匹配）。
// 命中只做"疑似机器人"标记，不拦截、不删数据，统计时可选择剔除。
var botUserAgentSignatures = []string{
	// 通用工具型 HTTP 客户端
	"python-requests", "python-urllib", "curl/", "wget/", "go-http-client",
	"java/", "apache-httpclient", "okhttp", "libwww-perl", "perl(", "scrapy",
	"node-fetch", "axios/", "guzzlehttp", "rest-client",
	// 无头/自动化浏览器
	"headlesschrome", "headless chrome", "phantomjs", "puppeteer", "playwright",
	"electron/", "selenium", "chromium headless",
	// 安全扫描器
	"masscan", "nmap scripting engine", "nikto", "zgrab", "censysinspect",
	"urlscan", "mimecast", "proofpoint", "sophos", "barracuda", "fortimail",
	"trendmicro", "titanhq", "vadesecure", "bitdefender", "kaspersky",
	"paloalto networks", "zscaler", "netscout",
}

// datacenterASNOrgKeywords ASN 组织名中的数据中心 / 云厂商关键词。
// 员工办公网出口通常为企业自有 ASN；来自云厂商的点击多为安全网关代测（detonation）。
var datacenterASNOrgKeywords = []string{
	"amazon", "aws", "google", "microsoft", "azure", "ovh", "digitalocean",
	"linode", "hetzner", "alibaba", "tencent", "huawei cloud", "oracle",
	"cloudflare", "server", "hosting", "data center", "datacenter", "vps",
	"colo", "datacamp", "leaseweb", "contabo",
}

// isSuspectedBotUA 判断 User-Agent 是否命中扫描器特征
func isSuspectedBotUA(ua string) bool {
	if ua == "" {
		return true // 真实浏览器总会带 UA
	}
	lua := strings.ToLower(ua)
	for _, sig := range botUserAgentSignatures {
		if strings.Contains(lua, sig) {
			return true
		}
	}
	return false
}

// isDatacenterOrg 判断 ASN 组织名是否为数据中心/云厂商
func isDatacenterOrg(org string) bool {
	lorg := strings.ToLower(org)
	for _, kw := range datacenterASNOrgKeywords {
		if strings.Contains(lorg, kw) {
			return true
		}
	}
	return false
}

// mmASN 是 GeoLite2-ASN 数据库的记录结构
type mmASN struct {
	AutonomousSystemOrganization string `maxminddb:"autonomous_system_organization"`
}

var (
	asnReaderOnce sync.Once
	asnReader     *maxminddb.Reader
)

// getASNReader 惰性加载 GeoLite2-ASN 数据库（文件不存在时静默返回 nil，
// 不影响其他功能）。放入 static/db/geolite2-asn.mmdb 即自动启用。
func getASNReader() *maxminddb.Reader {
	asnReaderOnce.Do(func() {
		var data []byte
		if EmbeddedStaticFS != nil {
			data, _ = fs.ReadFile(EmbeddedStaticFS, "static/db/geolite2-asn.mmdb")
		} else {
			data, _ = os.ReadFile("static/db/geolite2-asn.mmdb")
		}
		if len(data) > 0 {
			reader, err := maxminddb.FromBytes(data)
			if err != nil {
				log.Error("geolite2-asn.mmdb 解析失败: ", err)
				return
			}
			asnReader = reader
			log.Info("GeoLite2-ASN 数据库已加载（数据中心 IP 识别启用）")
		}
	})
	return asnReader
}

// asnOrgOf 返回 IP 所属 ASN 组织名（无数据库或查询失败返回空串）
func asnOrgOf(ipStr string) string {
	reader := getASNReader()
	if reader == nil {
		return ""
	}
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return ""
	}
	var rec mmASN
	if err := reader.Lookup(ip, &rec); err != nil {
		return ""
	}
	return rec.AutonomousSystemOrganization
}

// trackingScriptTmpl 注入钓鱼页的确认脚本：
//  1. 页面真实渲染后向 /beacon 发送信标（沙箱只抓 HTML 不执行 JS，发不出）
//  2. 为每个表单添加蜜罐字段（真人不可见，自动填表的机器人会填）
//  3. 提交时记录页面加载到提交的耗时（过短说明不是真人操作）
const trackingScriptTmpl = `<script>(function(){
try{
var rid=%s;
var u='/beacon?rid='+encodeURIComponent(rid);
if(navigator.sendBeacon){navigator.sendBeacon(u);}
else if(window.fetch){fetch(u,{method:'POST',keepalive:true}).catch(function(){});}
else{var x=new XMLHttpRequest();x.open('POST',u,true);x.send();}
function arm(f){
 var hp=document.createElement('input');hp.type='text';hp.name='_it_hp';hp.value='';
 hp.tabIndex=-1;hp.autocomplete='off';hp.setAttribute('aria-hidden','true');
 hp.style.cssText='position:absolute;left:-9999px;top:-9999px;opacity:0;height:1px;width:1px;border:0;padding:0;';
 f.appendChild(hp);
}
function ready(fn){if(document.readyState!=='loading'){fn();}else{document.addEventListener('DOMContentLoaded',fn);}}
ready(function(){var fs=document.getElementsByTagName('form');for(var i=0;i<fs.length;i++){arm(fs[i]);}});
document.addEventListener('submit',function(e){
 try{
  var f=e.target;if(!f||f.tagName!=='FORM'){return;}
  var el=document.createElement('input');el.type='hidden';el.name='_elapsed_ms';
  el.value=String(Math.round(performance&&performance.now?performance.now():0));
  f.appendChild(el);
 }catch(_){}
},true);
}catch(_){}
})();</script>`

// injectTrackingScript 将确认脚本插入页面 HTML（</body> 前；无 </body> 则追加到末尾）。
// rid 为空（预览请求）时不注入。
func injectTrackingScript(html, rid string) string {
	if rid == "" {
		return html
	}
	script := fmt.Sprintf(trackingScriptTmpl, strconv.Quote(rid))
	if idx := strings.LastIndex(strings.ToLower(html), "</body>"); idx >= 0 {
		return html[:idx] + script + html[idx:]
	}
	return html + script
}

// isHTMLAttachment 判断附件是否为 HTML（按 MIME 或扩展名）——HTML 附件可注入执行信标
func isHTMLAttachment(fileName, mimeType string) bool {
	if strings.HasPrefix(strings.ToLower(mimeType), "text/html") {
		return true
	}
	lname := strings.ToLower(fileName)
	return strings.HasSuffix(lname, ".html") || strings.HasSuffix(lname, ".htm")
}

// injectViewport 给钓鱼页补 viewport 声明：员工多从手机打开邮件链接，缺 viewport 时
// 移动端按 980px 布局视口整页缩放，内容过小难交互。预设页 / 克隆页 / 自建页统一兜底。
func injectViewport(html string) string {
	head := strings.ToLower(html[:min(2000, len(html))])
	if strings.Contains(head, "name=\"viewport\"") || strings.Contains(head, "name='viewport'") ||
		strings.Contains(head, `name=view`+"port") {
		return html
	}
	meta := "<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">"
	if idx := strings.Index(strings.ToLower(html), "<head>"); idx >= 0 {
		at := idx + len("<head>")
		return html[:at] + meta + html[at:]
	}
	if idx := strings.Index(strings.ToLower(html), "<html"); idx >= 0 {
		// 无 <head>：在 <html ...> 标签后补一个
		end := strings.Index(html[idx:], ">")
		if end >= 0 {
			at := idx + end + 1
			return html[:at] + "<head>" + meta + "</head>" + html[at:]
		}
	}
	return meta + html
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// injectAttachmentBeacon 将执行信标插入 HTML 附件（</body> 前；无 </body> 则追加到末尾）。
// 信标是隐藏 img：附件被目标在本地打开后，浏览器会请求该 URL，平台据此记录"附件已执行"。
func injectAttachmentBeacon(html, beaconURL string) string {
	img := "<img alt='' style='display: none' src='" + beaconURL + "'>"
	if idx := strings.LastIndex(strings.ToLower(html), "</body>"); idx >= 0 {
		return html[:idx] + img + html[idx:]
	}
	return html + img
}

// requestScheme 返回请求对外暴露的协议（钓鱼端启用 TLS 或反代场景下正确生成信标 URL）
func requestScheme(r *http.Request) string {
	if fp := r.Header.Get("X-Forwarded-Proto"); fp != "" {
		return fp
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

// PhishingServerOption is a functional option that is used to configure the
// the phishing server
type PhishingServerOption func(*PhishingServer)

// PhishingServer is an HTTP server that implements the campaign event
// handlers, such as email open tracking, click tracking, and more.
type PhishingServer struct {
	server         *http.Server
	config         config.PhishServer
	contactAddress string
}

// NewPhishingServer returns a new instance of the phishing server with
// provided options applied.
func NewPhishingServer(config config.PhishServer, options ...PhishingServerOption) *PhishingServer {
	defaultServer := &http.Server{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		Addr:         config.ListenURL,
	}
	ps := &PhishingServer{
		server: defaultServer,
		config: config,
	}
	for _, opt := range options {
		opt(ps)
	}
	ps.registerRoutes()
	return ps
}

// Start launches the phishing server, listening on the configured address.
func (ps *PhishingServer) Start() {
	if ps.config.UseTLS {
		// Only support TLS 1.2 and above - ref #1691, #1689
		ps.server.TLSConfig = defaultTLSConfig
		err := util.CheckAndCreateSSL(ps.config.CertPath, ps.config.KeyPath)
		if err != nil {
			log.Fatal(err)
		}
		log.Infof("Starting phishing server at https://%s", ps.config.ListenURL)
		log.Fatal(ps.server.ListenAndServeTLS(ps.config.CertPath, ps.config.KeyPath))
	}
	// If TLS isn't configured, just listen on HTTP
	log.Infof("Starting phishing server at http://%s", ps.config.ListenURL)
	log.Fatal(ps.server.ListenAndServe())
}

// Shutdown attempts to gracefully shutdown the server.
func (ps *PhishingServer) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	return ps.server.Shutdown(ctx)
}

// CreatePhishingRouter creates the router that handles phishing connections.
func (ps *PhishingServer) registerRoutes() {
	router := mux.NewRouter()
	var fileServer http.Handler
	if EmbeddedStaticFS != nil {
		fsys, _ := fs.Sub(EmbeddedStaticFS, "static/endpoint")
		fileServer = http.FileServer(http.FS(fsys))
	} else {
		fileServer = http.FileServer(unindexed.Dir("./static/endpoint/"))
	}
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", fileServer))
	router.HandleFunc("/track", ps.TrackHandler)
	router.HandleFunc("/attachment/{token}", ps.AttachmentHandler)
	router.HandleFunc("/ao/{token}", ps.AOHandler)
	router.HandleFunc("/robots.txt", ps.RobotsHandler)
	router.HandleFunc("/{path:.*}/track", ps.TrackHandler)
	router.HandleFunc("/{path:.*}/report", ps.ReportHandler)
	router.HandleFunc("/report", ps.ReportHandler)
	router.HandleFunc("/training/certificate", ps.TrainingCertificate)
	router.HandleFunc("/training/quiz", ps.TrainingQuizHandler)
	router.HandleFunc("/training", ps.TrainingViewHandler)
	router.HandleFunc("/beacon", ps.BeaconHandler)
	router.HandleFunc("/{path:.*}", ps.PhishHandler)

	// Setup GZIP compression
	gzipWrapper, _ := gziphandler.NewGzipLevelHandler(gzip.BestCompression)
	phishHandler := gzipWrapper(router)

	// Respect X-Forwarded-For and X-Real-IP headers in case we're behind a
	// reverse proxy.
	phishHandler = handlers.ProxyHeaders(phishHandler)

	// Setup logging
	phishHandler = handlers.CombinedLoggingHandler(log.Writer(), phishHandler)
	ps.server.Handler = phishHandler
}

// sanitizeFilename removes characters that could cause HTTP header injection.
func sanitizeFilename(name string) string {
	safe := strings.Map(func(r rune) rune {
		if r == '"' || r == '\\' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, name)
	if len(safe) > 200 {
		safe = safe[:200]
	}
	return safe
}

// AttachmentHandler handles tracked attachment downloads.
// When a user clicks the download button in a phishing email,
// this handler records the event and serves the actual file.
func (ps *PhishingServer) AttachmentHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	token := vars["token"]
	if token == "" {
		http.NotFound(w, r)
		return
	}
	ta, err := models.GetTrackedAttachmentByToken(token)
	if err != nil {
		log.Error(err)
		http.NotFound(w, r)
		return
	}
	// Check if the associated campaign is complete
	rs, err := models.GetResult(ta.RId)
	if err == nil {
		c, err := models.GetCampaign(rs.CampaignId, rs.UserId)
		if err == nil && c.Status == models.CampaignComplete {
			http.NotFound(w, r)
			return
		}
	}
	// Record the attachment opened event
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	details := models.EventDetails{
		Payload: nil,
		Browser: map[string]string{
			"address":    ip,
			"user-agent": r.Header.Get("User-Agent"),
			"file_name":  ta.FileName,
		},
	}
	err = ta.HandleAttachmentOpened(details)
	if err != nil {
		log.Error(err)
	}
	// Decode and serve the file
	data, err := base64.StdEncoding.DecodeString(ta.Content)
	if err != nil {
		log.Error(err)
		http.NotFound(w, r)
		return
	}
	// HTML 附件：注入执行信标后返回——附件被目标打开时回传平台，
	// 记录 Attachment Executed（文件被真正打开，比"已下载"更进一步）
	if isHTMLAttachment(ta.FileName, ta.MimeType) {
		beaconURL := requestScheme(r) + "://" + r.Host + "/ao/" + token
		served := []byte(injectAttachmentBeacon(string(data), beaconURL))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Disposition", attachmentDisposition(ta.FileName))
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(served)))
		w.Write(served)
		return
	}
	w.Header().Set("Content-Type", ta.MimeType)
	w.Header().Set("Content-Disposition", attachmentDisposition(ta.FileName))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Write(data)
}

// attachmentDisposition 生成兼容中文文件名的下载头：
// mime.FormatMediaType 对非 ASCII 文件名自动做 RFC 2231 编码（filename*），中文附件名不乱码。
func attachmentDisposition(filename string) string {
	return mime.FormatMediaType("attachment", map[string]string{"filename": sanitizeFilename(filename)})
}

// AOHandler 处理附件执行信标：HTML 附件被目标打开后，其中内嵌的隐藏 img
// 会请求该地址，据此记录"附件已执行"事件（不改 result.status，统计口径稳定）。
// 出于演练隐蔽性，任何错误或拦截场景都返回追踪像素，不暴露 token 有效性。
func (ps *PhishingServer) AOHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	ta, err := models.GetTrackedAttachmentByToken(vars["token"])
	if err != nil {
		servePixel(w, r)
		return
	}
	// Check if the associated campaign is complete
	rs, err := models.GetResult(ta.RId)
	if err == nil {
		c, err := models.GetCampaign(rs.CampaignId, rs.UserId)
		if err == nil && c.Status == models.CampaignComplete {
			servePixel(w, r)
			return
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	ua := r.Header.Get("User-Agent")
	details := models.EventDetails{
		Payload: nil,
		Browser: map[string]string{
			"address":    ip,
			"user-agent": ua,
			"file_name":  ta.FileName,
		},
	}
	// 执行回调同样可能来自邮件安全网关的沙箱代测，标记疑似机器人（只标记不拦截）
	if isSuspectedBotUA(ua) {
		details.Browser["suspected_bot"] = "ua"
	}
	if err := ta.HandleAttachmentExecuted(details); err != nil {
		log.Error(err)
	}
	servePixel(w, r)
}

// TrackHandler tracks emails as they are opened, updating the status for the given Result
func (ps *PhishingServer) TrackHandler(w http.ResponseWriter, r *http.Request) {
	r, err := setupContext(r)
	if err != nil {
		// Log the error if it wasn't something we can safely ignore
		if err != ErrInvalidRequest && err != ErrCampaignComplete {
			log.Error(err)
		}
		http.NotFound(w, r)
		return
	}
	// Check for a preview
	if _, ok := ctx.Get(r, "result").(models.EmailRequest); ok {
		servePixel(w, r)
		return
	}
	rs, ok := ctx.Get(r, "result").(models.Result)
	if !ok {
		http.NotFound(w, r)
		return
	}
	rid, _ := ctx.Get(r, "rid").(string)
	d, _ := ctx.Get(r, "details").(models.EventDetails)

	// Check for a transparency request
	if strings.HasSuffix(rid, TransparencySuffix) {
		ps.TransparencyHandler(w, r)
		return
	}

	err = rs.HandleEmailOpened(d)
	if err != nil {
		log.Error(err)
	}
	servePixel(w, r)
}

// servePixel serves the tracking pixel from embedded or disk filesystem.
func servePixel(w http.ResponseWriter, r *http.Request) {
	if EmbeddedStaticFS != nil {
		data, err := fs.ReadFile(EmbeddedStaticFS, "static/images/pixel.png")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(data)
	} else {
		http.ServeFile(w, r, "static/images/pixel.png")
	}
}

// ReportHandler tracks emails as they are reported, updating the status for the given Result
func (ps *PhishingServer) ReportHandler(w http.ResponseWriter, r *http.Request) {
	r, err := setupContext(r)
	w.Header().Set("Access-Control-Allow-Origin", "*") // To allow Chrome extensions (or other pages) to report a campaign without violating CORS
	if err != nil {
		// Log the error if it wasn't something we can safely ignore
		if err != ErrInvalidRequest && err != ErrCampaignComplete {
			log.Error(err)
		}
		http.NotFound(w, r)
		return
	}
	// Check for a preview
	if _, ok := ctx.Get(r, "result").(models.EmailRequest); ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	rs, ok := ctx.Get(r, "result").(models.Result)
	if !ok {
		http.NotFound(w, r)
		return
	}
	rid, _ := ctx.Get(r, "rid").(string)
	d, _ := ctx.Get(r, "details").(models.EventDetails)

	// Check for a transparency request
	if strings.HasSuffix(rid, TransparencySuffix) {
		ps.TransparencyHandler(w, r)
		return
	}

	err = rs.HandleEmailReport(d)
	if err != nil {
		log.Error(err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// PhishHandler handles incoming client connections and registers the associated actions performed
// (such as clicked link, etc.)
func (ps *PhishingServer) PhishHandler(w http.ResponseWriter, r *http.Request) {
	r, err := setupContext(r)
	if err != nil {
		// Log the error if it wasn't something we can safely ignore
		if err != ErrInvalidRequest && err != ErrCampaignComplete {
			log.Error(err)
		}
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Server", config.ServerName) // Useful for checking if this is a GoPhish server (e.g. for campaign reporting plugins)
	var ptx models.PhishingTemplateContext
	// Check for a preview
	if preview, ok := ctx.Get(r, "result").(models.EmailRequest); ok {
		ptx, err = models.NewPhishingTemplateContext(&preview, preview.BaseRecipient, preview.RId)
		if err != nil {
			log.Error(err)
			http.NotFound(w, r)
			return
		}
		p, err := models.GetPage(preview.PageId, preview.UserId)
		if err != nil {
			log.Error(err)
			http.NotFound(w, r)
			return
		}
		renderPhishResponse(w, r, ptx, p, "")
		return
	}
	rs, ok := ctx.Get(r, "result").(models.Result)
	if !ok {
		http.NotFound(w, r)
		return
	}
	rid, _ := ctx.Get(r, "rid").(string)
	c, _ := ctx.Get(r, "campaign").(models.Campaign)
	d, _ := ctx.Get(r, "details").(models.EventDetails)

	// Check for a transparency request
	if strings.HasSuffix(rid, TransparencySuffix) {
		ps.TransparencyHandler(w, r)
		return
	}

	p, err := models.GetPage(c.PageId, c.UserId)
	if err != nil {
		log.Error(err)
		http.NotFound(w, r)
		return
	}
	switch {
	case r.Method == "GET":
		err = rs.HandleClickedLink(d)
		if err != nil {
			log.Error(err)
		}
	case r.Method == "POST":
		// 提交行为指纹：蜜罐字段被填 / 加载到提交耗时过短 → 标记疑似机器人
		if hp := r.Form.Get("_it_hp"); hp != "" {
			d.Browser["suspected_bot"] = "honeypot"
			d.Browser["honeypot_filled"] = fmt.Sprintf("%.50s", hp)
		}
		if msStr := r.Form.Get("_elapsed_ms"); msStr != "" {
			if ms, convErr := strconv.Atoi(msStr); convErr == nil && ms >= 0 {
				d.Browser["submit_ms"] = msStr
				if ms < 2000 {
					d.Browser["fast_submit"] = "true"
				}
			}
		}
		err = rs.HandleFormSubmit(d)
		if err != nil {
			log.Error(err)
		}
	}
	ptx, err = models.NewPhishingTemplateContext(&c, rs.BaseRecipient, rs.RId)
	if err != nil {
		log.Error(err)
		http.NotFound(w, r)
		return
	}
	renderPhishResponse(w, r, ptx, p, rs.RId)
}

// BeaconHandler 处理钓鱼页渲染确认信标：页面脚本在真实浏览器中执行后
// 才会发出该请求，用于区分"真人渲染"与"沙箱仅抓取 HTML"。
func (ps *PhishingServer) BeaconHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	r, err := setupContext(r)
	if err != nil {
		if err != ErrInvalidRequest && err != ErrCampaignComplete {
			log.Error(err)
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	rs, ok := ctx.Get(r, "result").(models.Result)
	if !ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	d, _ := ctx.Get(r, "details").(models.EventDetails)
	if err := rs.HandlePageRendered(d); err != nil {
		log.Error(err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// renderPhishResponse handles rendering the correct response to the phishing
// connection. This usually involves writing out the page HTML or redirecting
// the user to the correct URL. rid is the result ID used to inject the
// render-confirmation script (empty for previews).
func renderPhishResponse(w http.ResponseWriter, r *http.Request, ptx models.PhishingTemplateContext, p models.Page, rid string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// If the request was a form submit and a redirect URL was specified, we
	// should send the user to that URL
	if r.Method == "POST" {
		if p.RedirectURL != "" {
			redirectURL, err := models.ExecuteTemplate(p.RedirectURL, ptx)
			if err != nil {
				log.Error(err)
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, redirectURL, http.StatusFound)
			return
		}
		// If no redirect URL but a training page is configured, render the training page
		if p.TrainingPageId > 0 {
			tp, err := models.GetGlobalTrainingPage(p.TrainingPageId)
			if err != nil {
				log.Error(err)
			} else {
				html, err := models.ExecuteTemplate(tp.HTML, ptx)
				if err != nil {
					log.Error(err)
				} else {
					w.Write([]byte(html))
					return
				}
			}
		}
	}
	// Otherwise, we just need to write out the templated HTML
	html, err := models.ExecuteTemplate(p.HTML, ptx)
	if err != nil {
		log.Error(err)
		http.NotFound(w, r)
		return
	}
	html = injectTrackingScript(html, rid)
	html = injectViewport(html)
	w.Write([]byte(html))
}

// TrainingQuizHandler handles quiz submissions from training pages.
// It records a Training Completed event for the associated result.
func (ps *PhishingServer) TrainingQuizHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	rid := r.FormValue("rid")
	if rid == "" {
		http.NotFound(w, r)
		return
	}
	score := r.FormValue("score")
	scoreVal, err := strconv.Atoi(score)
	if err != nil || scoreVal < 0 || scoreVal > 100 {
		http.Error(w, "Invalid score", http.StatusBadRequest)
		return
	}
	rs, err := models.GetResult(rid)
	if err != nil {
		log.Error(err)
		http.NotFound(w, r)
		return
	}
	d := models.EventDetails{
		Browser: map[string]string{
			"training_score": score,
		},
	}
	_, err = rs.HandleTrainingCompletedEvent(d)
	if err != nil {
		log.Error(err)
	}
	w.WriteHeader(http.StatusOK)
}

// defaultTrainingHTML 是未配置任何培训页时的内置兜底教育页：
// 简要说明演练性质与四条核心防钓鱼要点。
const defaultTrainingHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>安全培训</title></head>
<body style="margin:0;padding:0;background:#f5f7fa;font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;">
<div style="max-width:720px;margin:0 auto;padding:36px 20px;">
<div style="background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 20px rgba(0,0,0,0.06);">
<div style="background:linear-gradient(135deg,#0d47a1,#1565c0);padding:30px 36px;color:#ffffff;">
<div style="font-size:12px;opacity:0.75;letter-spacing:2px;margin-bottom:8px;">安全意识培训</div>
<h1 style="margin:0 0 8px;font-size:22px;">刚才那是一封演练钓鱼邮件</h1>
<p style="margin:0;font-size:14px;opacity:0.85;">您在近期安全演练中访问了模拟钓鱼内容，请花 3 分钟了解如何保护自己</p>
</div>
<div style="padding:28px 36px;font-size:14px;color:#37474f;line-height:2.0;">
<h2 style="font-size:16px;margin:0 0 12px;color:#0d47a1;">&#128269; 钓鱼邮件的四个破绽</h2>
<ul style="padding-left:20px;margin:0 0 20px;">
<li><b>发件人不对：</b>显示名可以随意伪造，请核对真实邮箱域名（如 service@bankc.com ≠ service@bank.com）</li>
<li><b>制造紧迫：</b>"账号即将停用""逾期断网""24 小时内"——越催你快，越要慢下来</li>
<li><b>索要凭据：</b>正规系统绝不会通过邮件链接索要账号密码或验证码</li>
<li><b>链接不符：</b>鼠标悬停查看真实地址，与显示文字不一致即是陷阱</li>
</ul>
<h2 style="font-size:16px;margin:0 0 12px;color:#0d47a1;">&#9873; 记住三步处置</h2>
<ol style="padding-left:20px;margin:0 0 20px;">
<li><b>不点、不填：</b>不点击可疑链接，不在弹出的页面输入任何凭据</li>
<li><b>报告：</b>使用邮箱"举报垃圾邮件"功能，或联系 IT 安全团队</li>
<li><b>改密：</b>若已输入过密码，立即通过官方渠道修改并开启双因素认证</li>
</ol>
<div style="background:#e3f2fd;border-radius:8px;padding:14px 18px;font-size:13px;color:#1565c0;">
&#128274; 本页面来自企业的授权安全演练，不会收集您的任何真实数据。
</div>
</div>
</div>
</div>
</body>
</html>`

// quizRunnerTpl 是注入培训页的测验运行器：渲染 QuizJSON 题目、判分、
// 提交 /training/quiz 记录 Training Completed 事件。纯原生 JS，无外部依赖。
const quizRunnerTpl = `<div id="gophish-quiz" style="max-width:720px;margin:24px auto;padding:26px 30px;background:#ffffff;border-radius:12px;box-shadow:0 4px 20px rgba(0,0,0,0.06);font-family:'Microsoft YaHei','PingFang SC',Arial,sans-serif;"></div>
<script>
(function () {
    var QUIZ = %QUIZJSON%;
    var RID = "%RID%";
    if (!QUIZ || !QUIZ.length) return;
    var box = document.getElementById('gophish-quiz');
    var html = '<div style="font-size:17px;font-weight:bold;color:#0d47a1;margin-bottom:6px;">&#9997; 随堂小测</div>' +
        '<div style="font-size:12.5px;color:#90a4ae;margin-bottom:18px;">完成测验即记录培训完成，答错可重做</div><form id="gq-form">';
    for (var i = 0; i < QUIZ.length; i++) {
        html += '<div style="margin-bottom:16px;"><div style="font-size:14px;font-weight:600;color:#37474f;margin-bottom:8px;">' + (i + 1) + '. ' + QUIZ[i].question + '</div>';
        for (var j = 0; j < QUIZ[i].options.length; j++) {
            html += '<label style="display:block;font-size:13.5px;color:#546e7a;padding:6px 10px;margin:2px 0;border:1px solid #eceff1;border-radius:6px;cursor:pointer;">' +
                '<input type="radio" name="q' + i + '" value="' + j + '" style="margin-right:8px;">' + QUIZ[i].options[j] + '</label>';
        }
        html += '</div>';
    }
    html += '<button type="submit" style="margin-top:6px;padding:10px 32px;border:0;border-radius:6px;background:#0d47a1;color:#fff;font-size:14px;cursor:pointer;">提交答卷</button></form>' +
        '<div id="gq-result" style="margin-top:16px;font-size:14px;display:none;"></div>';
    box.innerHTML = html;
    document.getElementById('gq-form').onsubmit = function (e) {
        e.preventDefault();
        var correct = 0, answered = 0;
        for (var i = 0; i < QUIZ.length; i++) {
            var sel = document.querySelector('input[name=q' + i + ']:checked');
            if (sel) { answered++; if (parseInt(sel.value, 10) === QUIZ[i].answer) correct++; }
        }
        if (answered < QUIZ.length) { alert('还有题目未作答，请完成全部 ' + QUIZ.length + ' 题'); return; }
        var score = Math.round(correct * 100 / QUIZ.length);
        var el = document.getElementById('gq-result');
        el.style.display = 'block';
        if (score >= 80) {
            el.innerHTML = '<div style="padding:16px;background:#e8f5e9;border:1px solid #a5d6a7;border-radius:8px;color:#2e7d32;font-weight:bold;text-align:center;">&#127891; 得分 ' + score + ' 分，培训完成！</div>' +
                '<div style="text-align:center;margin-top:14px;"><a href="/training/certificate?rid=' + ridParam + '&score=' + score + '" target="_blank" style="display:inline-block;padding:10px 24px;background:#0094ab;color:#fff;text-decoration:none;border-radius:6px;font-size:14px;">
"><i>🎓</i> 下载培训完成证书</a></div>';
        } else {
            el.innerHTML = '<div style="padding:12px 16px;background:#fff3e0;border:1px solid #ffcc80;border-radius:8px;color:#e65100;">得分 ' + score + ' 分，建议回顾上方内容后<a href="#" onclick="location.reload();return false;" style="color:#1565c0;">重做测验</a></div>';
        }
        var body = 'rid=' + encodeURIComponent(RID) + '&score=' + score;
        fetch('/training/quiz', { method: 'POST', headers: { 'Content-Type': 'application/x-www-form-urlencoded' }, body: body }).catch(function () {});
    };
})();
</script>`

// TrainingViewHandler 渲染目标打开的培训页（/training?t=<rid>&p=<培训页ID>）。
// 活动结束后链接依然可用（演练收尾派训是常见时序）；记录 Training Viewed 事件。
func (ps *PhishingServer) TrainingViewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.NotFound(w, r)
		return
	}
	rid := r.URL.Query().Get("t")
	if rid == "" {
		http.NotFound(w, r)
		return
	}
	rs, err := models.GetResult(rid)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	c, err := models.GetCampaign(rs.CampaignId, rs.UserId)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	// 培训页优先取链接参数 p，缺省回退活动钓鱼页面挂接的培训页，最后内置兜底
	tpid, _ := strconv.ParseInt(r.URL.Query().Get("p"), 10, 64)
	if tpid <= 0 {
		if p, err := models.GetPage(c.PageId, c.UserId); err == nil {
			tpid = p.TrainingPageId
		}
	}
	var html, quizJSON string
	if tpid > 0 {
		if tp, err := models.GetGlobalTrainingPage(tpid); err == nil {
			html = tp.HTML
			quizJSON = tp.QuizJSON
		}
	}
	if html == "" {
		html = defaultTrainingHTML
	}
	ptx, err := models.NewPhishingTemplateContext(&c, rs.BaseRecipient, rid)
	if err != nil {
		log.Error(err)
		http.NotFound(w, r)
		return
	}
	rendered, err := models.ExecuteTemplate(html, ptx)
	if err != nil {
		// 培训页模板出错时退回原文渲染，不让目标看到报错
		log.Error(err)
		rendered = html
	}
	// 培训页查看事件（记录来源 IP 与 UA 便于排查代看）
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	if _, err := rs.HandleTrainingViewedEvent(models.EventDetails{
		Browser: map[string]string{
			"address":    ip,
			"user-agent": r.Header.Get("User-Agent"),
		},
	}); err != nil {
		log.Error(err)
	}
	if quizJSON != "" && json.Valid([]byte(quizJSON)) {
		// 题目 JSON 内嵌进 <script>：先做闭合转义——把 </script> 换成 <\/script>
		// （JSON 合法的等价写法），防止题目文本里的字面量提前闭合脚本标签。
		// 保存时已校验 JSON 合法性，这里是注入前的兜底。
		safeJSON := strings.ReplaceAll(quizJSON, "</script>", `<\/script>`)
		runner := strings.Replace(quizRunnerTpl, "%QUIZJSON%", safeJSON, 1)
		runner = strings.Replace(runner, "%RID%", rid, 1)
		if idx := strings.LastIndex(rendered, "</body>"); idx >= 0 {
			rendered = rendered[:idx] + runner + rendered[idx:]
		} else {
			rendered += runner // 无 </body> 的培训页直接追加，小测不至于静默丢失
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(rendered))
}

// RobotsHandler prevents search engines, etc. from indexing phishing materials
func (ps *PhishingServer) RobotsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "User-agent: *\nDisallow: /")
}

// TransparencyHandler returns a TransparencyResponse for the provided result
// and campaign.
func (ps *PhishingServer) TransparencyHandler(w http.ResponseWriter, r *http.Request) {
	rs := ctx.Get(r, "result").(models.Result)
	tr := &TransparencyResponse{
		Server:         config.ServerName,
		SendDate:       rs.SendDate,
		ContactAddress: ps.contactAddress,
	}
	api.JSONResponse(w, tr, http.StatusOK)
}

// setupContext handles some of the administrative work around receiving a new
// request, such as checking the result ID, the campaign, etc.
func setupContext(r *http.Request) (*http.Request, error) {
	err := r.ParseForm()
	if err != nil {
		log.Error(err)
		return r, err
	}
	rid := r.Form.Get(models.RecipientParameter)
	if rid == "" {
		return r, ErrInvalidRequest
	}
	// Since we want to support the common case of adding a "+" to indicate a
	// transparency request, we need to take care to handle the case where the
	// request ends with a space, since a "+" is technically reserved for use
	// as a URL encoding of a space.
	if strings.HasSuffix(rid, " ") {
		// We'll trim off the space
		rid = strings.TrimRight(rid, " ")
		// Then we'll add the transparency suffix
		rid = fmt.Sprintf("%s%s", rid, TransparencySuffix)
	}
	// Finally, if this is a transparency request, we'll need to verify that
	// a valid rid has been provided, so we'll look up the result with a
	// trimmed parameter.
	id := strings.TrimSuffix(rid, TransparencySuffix)
	// Check to see if this is a preview or a real result
	if strings.HasPrefix(id, models.PreviewPrefix) {
		rs, err := models.GetEmailRequestByResultId(id)
		if err != nil {
			return r, err
		}
		r = ctx.Set(r, "result", rs)
		return r, nil
	}
	rs, err := models.GetResult(id)
	if err != nil {
		return r, err
	}
	c, err := models.GetCampaign(rs.CampaignId, rs.UserId)
	if err != nil {
		log.Error(err)
		return r, err
	}
	// Don't process events for completed campaigns
	if c.Status == models.CampaignComplete {
		return r, ErrCampaignComplete
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	// Handle post processing such as GeoIP
	err = rs.UpdateGeo(ip)
	if err != nil {
		log.Error(err)
	}
	d := models.EventDetails{
		Payload: r.Form,
		Browser: make(map[string]string),
	}
	d.Browser["address"] = ip
	ua := r.Header.Get("User-Agent")
	d.Browser["user-agent"] = ua
	// 追踪准确性增强：标记疑似机器人/安全网关沙箱（只标记，不拦截）
	if isSuspectedBotUA(ua) {
		d.Browser["suspected_bot"] = "ua"
	}
	if org := asnOrgOf(ip); org != "" {
		d.Browser["asn_org"] = org
		if isDatacenterOrg(org) {
			if d.Browser["suspected_bot"] == "" {
				d.Browser["suspected_bot"] = "asn"
			} else {
				d.Browser["suspected_bot"] += "+asn"
			}
		}
	}
	// 发送后 60 秒内即"打开"，多为邮件网关代收件人预取像素（辅助信号，不单独定性）
	if elapsed := time.Since(rs.SendDate); elapsed >= 0 && elapsed < time.Minute {
		d.Browser["fast_open"] = "true"
	}

	r = ctx.Set(r, "rid", rid)
	r = ctx.Set(r, "result", rs)
	r = ctx.Set(r, "campaign", c)
	r = ctx.Set(r, "details", d)
	return r, nil
}
