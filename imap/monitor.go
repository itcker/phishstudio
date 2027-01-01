package imap

/* TODO:
*		 - Have a counter per config for number of consecutive login errors and backoff (e.g if supplied creds are incorrect)
*		 - Have a DB field "last_login_error" if last login failed
*		 - DB counter for non-campaign emails that the admin should investigate
*		 - Add field to User for numner of non-campaign emails reported
 */
import (
	"bytes"
	"context"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	log "github.com/gophish/gophish/logger"
	"github.com/jordan-wright/email"

	"github.com/gophish/gophish/models"
)

// Pattern for GoPhish emails e.g ?rid=AbC1234
// We include the optional quoted-printable 3D at the front, just in case decoding fails. e.g ?rid=3DAbC1234
// We also include alternative URL encoded representations of '=' and '?' to handle Microsoft ATP URLs e.g %3Frid%3DAbC1234
var goPhishRegex = regexp.MustCompile("((\\?|%3F)rid(=|%3D)(3D)?([A-Za-z0-9]{7}))")

// ---- 退信（NDR / Bounce）检测与回写 ----
// 退信是判定"实际送达"的关键异步信号：SMTP 第一跳 250 只代表下家服务器接受了
// 邮件，对方后续投递失败时会回一封 NDR 到发件邮箱。这里把它解析并回写为
// 「Email Bounced」事件，时间线即可看到投递失败的证据。

var bounceFromRegex = regexp.MustCompile(`(?i)(mailer-daemon|postmaster)@`)
var bounceSubjectRegex = regexp.MustCompile(`(?i)(undelivered mail|delivery status notification|delivery failure|failure notice|returned mail|mail delivery failed|delivery has failed|退信|投递失败|无法送达|发送失败|被退回|未送达)`)
var bounceAddrRegex = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
var bounceMsgIDRegex = regexp.MustCompile(`(?i)message-?id:\s*(<[^>\s]+>)`)

// isBounce 判断一封邮件是否为退信报告（NDR）。
// 注意：Auto-Submitted 头单独不足以判定——RFC 3834 的外出回复、已读回执
// 同样带 auto-replied/auto-generated 值，会把度假自动回复误记成退信、虚高
// 退信率。因此只认 mailer-daemon 发件人或 NDR 主题词两类硬特征。
func isBounce(em *email.Email) bool {
	if bounceFromRegex.MatchString(em.From) {
		return true
	}
	return bounceSubjectRegex.MatchString(em.Subject)
}

// processBounce 解析 NDR 并回写退信事件。匹配策略：
//  1. 优先用 NDR 中回附的原始 Message-ID 精确命中（对应 Sent 事件留档的凭据）
//  2. 回退为按失败收件人地址匹配 30 天内发送过的结果
func processBounce(em *email.Email, monitoredAccount string) {
	content := string(em.Text) + string(em.HTML)
	// 原始邮件常以 message/rfc822 附件形式回附在 NDR 里，一并列扫描
	for _, a := range em.Attachments {
		if a.Header.Get("Content-Type") == "message/rfc822" || filepath.Ext(a.Filename) == ".eml" {
			content += string(a.Content)
		}
	}
	// NDR 自身的收件人是发件方（我们），这些地址不算失败收件人
	own := map[string]bool{}
	for _, addr := range bounceAddrRegex.FindAllString(strings.Join(em.To, ", "), 10) {
		own[strings.ToLower(addr)] = true
	}
	if monitoredAccount != "" {
		own[strings.ToLower(monitoredAccount)] = true
	}

	var matched []models.Result
	// 策略 1：Message-ID 精确匹配
	for _, m := range bounceMsgIDRegex.FindAllStringSubmatch(content, 5) {
		rs, err := models.GetResultsBySentMessageID(m[1])
		if err != nil {
			log.Error("退信 Message-ID 匹配失败: ", err)
			continue
		}
		matched = append(matched, rs...)
	}
	// 策略 2：按失败收件人地址回溯
	failedAddr := ""
	for _, addr := range bounceAddrRegex.FindAllString(content, 50) {
		a := strings.ToLower(addr)
		if own[a] {
			continue
		}
		if failedAddr == "" {
			failedAddr = a
		}
		rs, err := models.GetSentResultsByEmail(a, time.Now().Add(-30*24*time.Hour))
		if err != nil {
			log.Error("退信收件人匹配失败: ", err)
			continue
		}
		matched = append(matched, rs...)
	}
	// 去重
	seen := map[int64]bool{}
	dedup := []models.Result{}
	for _, r := range matched {
		if seen[r.Id] {
			continue
		}
		seen[r.Id] = true
		dedup = append(dedup, r)
	}
	if len(dedup) == 0 {
		log.Infof("收到退信但无法匹配到任何活动结果（主题: %s）", em.Subject)
		return
	}
	// 错误摘要：主题 + 失败收件人附近的正文片段
	excerpt := em.Subject
	if failedAddr != "" {
		if i := strings.Index(strings.ToLower(content), failedAddr); i >= 0 {
			start := i - 80
			if start < 0 {
				start = 0
			}
			end := i + 360
			if end > len(content) {
				end = len(content)
			}
			window := strings.TrimSpace(content[start:end])
			excerpt = excerpt + " | 收件人: " + failedAddr + " | " + window
		}
	}
	if len(excerpt) > 600 {
		excerpt = excerpt[:600]
	}
	for _, r := range dedup {
		if err := r.HandleEmailBounced(models.EventError{Error: excerpt}); err != nil {
			log.Error("回写退信事件失败: ", err)
			continue
		}
		log.Infof("退信已回写：%s（活动 %d）", r.Email, r.CampaignId)
	}
}

// Monitor is a worker that monitors IMAP servers for reported campaign emails
type Monitor struct {
	cancel func()
}

// Monitor.start() checks for campaign emails
// As each account can have its own polling frequency set we need to run one Go routine for
// each, as well as keeping an eye on newly created user accounts.
func (im *Monitor) start(ctx context.Context) {
	usermap := make(map[int64]int) // Keep track of running go routines, one per user. We assume incrementing non-repeating UIDs (for the case where users are deleted and re-added).

	for {
		select {
		case <-ctx.Done():
			return
		default:
			dbusers, err := models.GetUsers() //Slice of all user ids. Each user gets their own IMAP monitor routine.
			if err != nil {
				log.Error(err)
				break
			}
			for _, dbuser := range dbusers {
				if _, ok := usermap[dbuser.Id]; !ok { // If we don't currently have a running Go routine for this user, start one.
					log.Info("Starting new IMAP monitor for user ", dbuser.Username)
					usermap[dbuser.Id] = 1
					go monitor(dbuser.Id, ctx)
				}
			}
			time.Sleep(10 * time.Second) // Every ten seconds we check if a new user has been created
		}
	}
}

// monitor will continuously login to the IMAP settings associated to the supplied user id (if the user account has IMAP settings, and they're enabled.)
// It also verifies the user account exists, and returns if not (for the case of a user being deleted).
func monitor(uid int64, ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			// 1. Check if user exists, if not, return.
			_, err := models.GetUser(uid)
			if err != nil { // Not sure if there's a better way to determine user existence via id.
				log.Info("User ", uid, " seems to have been deleted. Stopping IMAP monitor for this user.")
				return
			}
			// 2. Check if user has IMAP settings.
			imapSettings, err := models.GetIMAP(uid)
			if err != nil {
				log.Error(err)
				break
			}
			if len(imapSettings) > 0 {
				im := imapSettings[0]
				// 3. Check if IMAP is enabled
				if im.Enabled {
					log.Debug("Checking IMAP for user ", uid, ": ", im.Username, " -> ", im.Host)
					checkForNewEmails(im)
					time.Sleep((time.Duration(im.IMAPFreq) - 10) * time.Second) // Subtract 10 to compensate for the default sleep of 10 at the bottom
				}
			}
		}
		time.Sleep(10 * time.Second)
	}
}

// NewMonitor returns a new instance of imap.Monitor
func NewMonitor() *Monitor {
	im := &Monitor{}
	return im
}

// Start launches the IMAP campaign monitor
func (im *Monitor) Start() error {
	log.Info("Starting IMAP monitor manager")
	ctx, cancel := context.WithCancel(context.Background()) // ctx is the derivedContext
	im.cancel = cancel
	go im.start(ctx)
	return nil
}

// Shutdown attempts to gracefully shutdown the IMAP monitor.
func (im *Monitor) Shutdown() error {
	log.Info("Shutting down IMAP monitor manager")
	im.cancel()
	return nil
}

// checkForNewEmails logs into an IMAP account and checks unread emails for the
// rid campaign identifier.
func checkForNewEmails(im models.IMAP) {
	im.Host = im.Host + ":" + strconv.Itoa(int(im.Port)) // Append port
	mailServer := Mailbox{
		Host:             im.Host,
		TLS:              im.TLS,
		IgnoreCertErrors: im.IgnoreCertErrors,
		User:             im.Username,
		Pwd:              im.Password,
		Folder:           im.Folder,
	}

	msgs, err := mailServer.GetNewEmails(im.ProcessedUID)
	if err != nil {
		log.Error(err)
		return
	}
	// Update last_succesful_login here via im.Host
	err = models.SuccessfulLogin(&im)

	if len(msgs) > 0 {
		log.Debugf("%d new emails for %s", len(msgs), im.Username)
		var reportingFailed []uint32 // UIDs of emails that were unable to be reported to phishing server, mark as unread
		var deleteEmails []uint32    // UIDs of campaign emails. If DeleteReportedCampaignEmail is true, we will delete these
		var processedEmails []uint32 // UIDs of emails successfully handled (bounce / triaged / reported), mark as read
		for _, m := range msgs {
			// 退信（NDR）优先处理：Mailer-Daemon 的投递失败报告不是用户举报，
			// 且来自对方邮件服务器，需绕过企业域名过滤
			if isBounce(m.Email) {
				processBounce(m.Email, im.Username)
				processedEmails = append(processedEmails, m.UID)
				continue
			}
			// Check if sender is from company's domain, if enabled. TODO: Make this an IMAP filter
			if im.RestrictDomain != "" { // e.g domainResitct = widgets.com
				splitEmail := strings.Split(m.Email.From, "@")
				senderDomain := splitEmail[len(splitEmail)-1]
				if senderDomain != im.RestrictDomain {
					log.Debug("Ignoring email as not from company domain: ", senderDomain)
					continue
				}
			}

			rids, err := matchEmail(m.Email) // Search email Text, HTML, and each attachment for rid parameters

			if err != nil {
				log.Errorf("Error searching email for rids from user '%s': %s", m.Email.From, err.Error())
				continue
			}
			if len(rids) < 1 {
				log.Infof("User '%s' reported email with subject '%s'. This is not a GoPhish campaign; you should investigate it.", m.Email.From, m.Email.Subject)
				// 甄别举报邮件：匹配不到本平台活动 → 规则评分 + 钉钉/企微实时告警
				triageReportedEmail(im.UserId, m.Email)
				processedEmails = append(processedEmails, m.UID)
			}
			handled := false
			for rid := range rids {
				log.Infof("User '%s' reported email with rid %s", m.Email.From, rid)
				result, err := models.GetResult(rid)
				if err != nil {
					log.Error("Error reporting GoPhish email with rid ", rid, ": ", err.Error())
					reportingFailed = append(reportingFailed, m.UID)
					continue
				}
				err = result.HandleEmailReport(models.EventDetails{})
				if err != nil {
					log.Error("Error updating GoPhish email with rid ", rid, ": ", err.Error())
					continue
				}
				handled = true
				if im.DeleteReportedCampaignEmail {
					deleteEmails = append(deleteEmails, m.UID)
				}
			}
			if handled {
				processedEmails = append(processedEmails, m.UID)
			}

		}
		// 已处理的邮件（退信 / 甄别 / 举报）统一标记已读，便于在邮箱侧区分；
		// 失败的置回未读。跨轮询去重以持久化的 UID 水位为准（见函数末尾）
		if len(processedEmails) > 0 {
			log.Debugf("Marking %d emails as read (processed)", len(processedEmails))
			err := mailServer.MarkAsRead(processedEmails)
			if err != nil {
				log.Error("Unable to mark emails as read: ", err.Error())
			}
		}
		// Check if any emails were unable to be reported, so we can mark them as unread
		if len(reportingFailed) > 0 {
			log.Debugf("Marking %d emails as unread as failed to report", len(reportingFailed))
			err := mailServer.MarkAsUnread(reportingFailed) // Set emails as unread that we failed to report to GoPhish
			if err != nil {
				log.Error("Unable to mark emails as unread: ", err.Error())
			}
		}
		// If the DeleteReportedCampaignEmail flag is set, delete reported Gophish campaign emails
		if len(deleteEmails) > 0 {
			log.Debugf("Deleting %d campaign emails", len(deleteEmails))
			err := mailServer.DeleteEmails(deleteEmails) // Delete GoPhish campaign emails.
			if err != nil {
				log.Error("Failed to delete emails: ", err.Error())
			}
		}

		// 推进已处理水位到本轮最大 UID。失败的邮件（reportingFailed）也一并
		// 越过：这类失败（rid 在库中不存在等）重试不会成功，卡住水位反而
		// 让后续邮件每轮重复拉取。所有分支（退信/甄别/举报/失败）都已处理完毕。
		maxUID := im.ProcessedUID
		for _, m := range msgs {
			if m.UID > maxUID {
				maxUID = m.UID
			}
		}
		if maxUID > im.ProcessedUID {
			if err := models.UpdateProcessedUID(im.UserId, maxUID); err != nil {
				log.Error("Unable to advance IMAP processed UID: ", err.Error())
			} else {
				im.ProcessedUID = maxUID
			}
		}

	} else {
		log.Debug("No new emails for ", im.Username)
	}
}

func checkRIDs(em *email.Email, rids map[string]bool) {
	// Check Text and HTML
	emailContent := string(em.Text) + string(em.HTML)
	for _, r := range goPhishRegex.FindAllStringSubmatch(emailContent, -1) {
		newrid := r[len(r)-1]
		if !rids[newrid] {
			rids[newrid] = true
		}
	}
}

// returns a slice of gophish rid paramters found in the email HTML, Text, and attachments
func matchEmail(em *email.Email) (map[string]bool, error) {
	rids := make(map[string]bool)
	checkRIDs(em, rids)

	// Next check each attachment
	for _, a := range em.Attachments {
		ext := filepath.Ext(a.Filename)
		if a.Header.Get("Content-Type") == "message/rfc822" || ext == ".eml" {

			// Let's decode the email
			rawBodyStream := bytes.NewReader(a.Content)
			attachmentEmail, err := email.NewEmailFromReader(rawBodyStream)
			if err != nil {
				return rids, err
			}

			checkRIDs(attachmentEmail, rids)
		}
	}

	return rids, nil
}
