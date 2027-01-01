package models

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/big"
	"net"
	"strings"
	"time"

	log "github.com/gophish/gophish/logger"
	"github.com/jinzhu/gorm"
	"github.com/oschwald/maxminddb-golang"
)

// EmbeddedStaticFS is set by main package for embedded asset access.
var EmbeddedStaticFS fs.FS

type mmCity struct {
	GeoPoint mmGeoPoint `maxminddb:"location"`
}

type mmGeoPoint struct {
	Latitude  float64 `maxminddb:"latitude"`
	Longitude float64 `maxminddb:"longitude"`
}

// Result contains the fields for a result object,
// which is a representation of a target in a campaign.
type Result struct {
	Id           int64     `json:"-"`
	CampaignId   int64     `json:"-"`
	UserId       int64     `json:"-"`
	RId          string    `json:"id"`
	Status       string    `json:"status" sql:"not null"`
	IP           string    `json:"ip"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	SendDate     time.Time `json:"send_date"`
	Reported     bool      `json:"reported" sql:"not null"`
	ModifiedDate time.Time `json:"modified_date"`
	BaseRecipient
}

func (r *Result) createEvent(status string, details interface{}) (*Event, error) {
	e := &Event{Email: r.Email, Message: status}
	if details != nil {
		// 关闭 HTML 转义：details 里的 Message-ID（<id@host>）、退信摘要等需要
		// 按原始字符入库，否则退信精确匹配的 LIKE 会因 < 转义而失配
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(details); err != nil {
			return nil, err
		}
		e.Details = strings.TrimSuffix(buf.String(), "\n")
	}
	AddEvent(e, r.CampaignId)
	return e, nil
}

// HandleEmailSent updates a Result to indicate that the email has been
// successfully sent to the remote SMTP server
func (r *Result) HandleEmailSent(details EventDetails) error {
	event, err := r.createEvent(EventSent, details)
	if err != nil {
		return err
	}
	r.SendDate = event.Time
	r.Status = EventSent
	r.ModifiedDate = event.Time
	return db.Save(r).Error
}

// HandleEmailError updates a Result to indicate that there was an error when
// attempting to send the email to the remote SMTP server.
func (r *Result) HandleEmailError(err error) error {
	event, err := r.createEvent(EventSendingError, EventError{Error: err.Error()})
	if err != nil {
		return err
	}
	r.Status = Error
	r.ModifiedDate = event.Time
	return db.Save(r).Error
}

// HandleEmailBackoff updates a Result to indicate that the email received a
// temporary error and needs to be retried
func (r *Result) HandleEmailBackoff(err error, sendDate time.Time) error {
	event, err := r.createEvent(EventSendingError, EventError{Error: err.Error()})
	if err != nil {
		return err
	}
	r.Status = StatusRetry
	r.SendDate = sendDate
	r.ModifiedDate = event.Time
	return db.Save(r).Error
}

// HandleEmailOpened updates a Result in the case where the recipient opened the
// email.
func (r *Result) HandleEmailOpened(details EventDetails) error {
	event, err := r.createEvent(EventOpened, details)
	if err != nil {
		return err
	}
	// Don't update the status if the user already clicked the link
	// or submitted data to the campaign
	if r.Status == EventClicked || r.Status == EventDataSubmit {
		return nil
	}
	r.Status = EventOpened
	r.ModifiedDate = event.Time
	return db.Save(r).Error
}

// HandleClickedLink updates a Result in the case where the recipient clicked
// the link in an email.
func (r *Result) HandleClickedLink(details EventDetails) error {
	event, err := r.createEvent(EventClicked, details)
	if err != nil {
		return err
	}
	// Don't update the status if the user has already submitted data via the
	// landing page form.
	if r.Status == EventDataSubmit {
		return nil
	}
	r.Status = EventClicked
	r.ModifiedDate = event.Time
	return db.Save(r).Error
}

// HandleFormSubmit updates a Result in the case where the recipient submitted
// credentials to the form on a Landing Page.
func (r *Result) HandleFormSubmit(details EventDetails) error {
	event, err := r.createEvent(EventDataSubmit, details)
	if err != nil {
		return err
	}
	r.Status = EventDataSubmit
	r.ModifiedDate = event.Time
	return db.Save(r).Error
}

// HandleEmailBounced 记录退信（NDR）事件：对方服务器接受邮件（第一跳 250）之后
// 异步投递失败时回写的证据。仅记录事件，不改动结果状态，统计口径保持稳定。
func (r *Result) HandleEmailBounced(details EventError) error {
	_, err := r.createEvent(EventBounced, details)
	return err
}

// HandleEmailReport updates a Result in the case where they report a simulated
// phishing email using the HTTP handler.
func (r *Result) HandleEmailReport(details EventDetails) error {
	event, err := r.createEvent(EventReported, details)
	if err != nil {
		return err
	}
	r.Reported = true
	r.ModifiedDate = event.Time
	return db.Save(r).Error
}

// HandleTrainingCompletedEvent records a Training Completed event for the result.
// Unlike other event handlers, it does not change the result status.
func (r *Result) HandleTrainingCompletedEvent(details EventDetails) (*Event, error) {
	return r.createEvent(EventTrainingCompleted, details)
}

// HandleTrainingSentEvent records a Training Sent event (安全培训邮件已派发给该目标).
// It does not change the result status.
func (r *Result) HandleTrainingSentEvent(details EventDetails) (*Event, error) {
	return r.createEvent(EventTrainingSent, details)
}

// HandleTrainingViewedEvent records a Training Viewed event (目标打开了培训链接).
// It does not change the result status.
func (r *Result) HandleTrainingViewedEvent(details EventDetails) (*Event, error) {
	return r.createEvent(EventTrainingViewed, details)
}

// HandlePageRendered records a Page Rendered event, confirming the phishing
// page was actually rendered by a real browser (sandboxes that only fetch the
// HTML without executing JavaScript never fire this beacon).
// It does not change the result status.
func (r *Result) HandlePageRendered(details EventDetails) error {
	_, err := r.createEvent(EventRendered, details)
	return err
}

// GetSentResultsByEmail 返回指定时间之后给该地址发过邮件且未发送失败的结果，
// 供退信（NDR）按失败收件人地址回溯匹配使用。
// 排除 Scheduled（尚未发送）：退信只可能发生在真实发过的邮件上。
func GetSentResultsByEmail(email string, since time.Time) ([]Result, error) {
	rs := []Result{}
	err := db.Where("email = ? AND send_date > ? AND status NOT IN (?)", email, since,
		[]string{Error, StatusScheduled, StatusSending}).Find(&rs).Error
	return rs, err
}

// GetResultsBySentMessageID 用「Email Sent」事件留档的 Message-ID 精确反查结果。
// 这是退信匹配的首选路径：同一收件人可能参与多个活动，Message-ID 唯一对应一封邮件。
// 兼容两种入库形态：新事件未转义（<id>），历史事件可能被 json.Marshal 转成 <id>。
func GetResultsBySentMessageID(msgID string) ([]Result, error) {
	rs := []Result{}
	// 历史事件可能被 json.Marshal 转义成 &amp;/&lt;/&gt;，生成对应变体做兼容匹配
	// （此前误写成原字符替换原字符，第二分支恒等于第一分支，等于没有兼容）
	escaped := strings.ReplaceAll(msgID, "&", "&amp;")
	escaped = strings.ReplaceAll(escaped, "<", "&lt;")
	escaped = strings.ReplaceAll(escaped, ">", "&gt;")
	err := db.Table("events").
		Select("DISTINCT results.*").
		Joins("JOIN results ON results.campaign_id = events.campaign_id AND results.email = events.email").
		Where("events.message = ? AND (events.details LIKE ? OR events.details LIKE ?)",
			EventSent, `%"message_id":"`+msgID+`"%`, `%"message_id":"`+escaped+`"%`).
		Find(&rs).Error
	return rs, err
}

// UpdateGeo updates the latitude and longitude of the result in
// the database given an IP address
func (r *Result) UpdateGeo(addr string) error {
	// Open a connection to the maxmind db (embedded or disk)
	var mmdb *maxminddb.Reader
	if EmbeddedStaticFS != nil {
		data, readErr := fs.ReadFile(EmbeddedStaticFS, "static/db/geolite2-city.mmdb")
		if readErr != nil {
			log.Error(readErr)
			return nil
		}
		var openErr error
		mmdb, openErr = maxminddb.FromBytes(data)
		if openErr != nil {
			log.Error(openErr)
			return nil
		}
	} else {
		var openErr error
		mmdb, openErr = maxminddb.Open("static/db/geolite2-city.mmdb")
		if openErr != nil {
			log.Error(openErr)
			return nil
		}
	}
	defer mmdb.Close()
	ip := net.ParseIP(addr)
	var city mmCity
	// Get the record
	err := mmdb.Lookup(ip, &city)
	if err != nil {
		return err
	}
	// Update the database with the record information
	r.IP = addr
	r.Latitude = city.GeoPoint.Latitude
	r.Longitude = city.GeoPoint.Longitude
	return db.Save(r).Error
}

func generateResultId() (string, error) {
	const alphaNum = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	k := make([]byte, 7)
	for i := range k {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphaNum))))
		if err != nil {
			return "", err
		}
		k[i] = alphaNum[idx.Int64()]
	}
	return string(k), nil
}

// GenerateId generates a unique key to represent the result
// in the database
func (r *Result) GenerateId(tx *gorm.DB) error {
	// Keep trying until we generate a unique key (shouldn't take more than one or two iterations)
	maxRetries := 100
	for i := 0; i < maxRetries; i++ {
		rid, err := generateResultId()
		if err != nil {
			return err
		}
		r.RId = rid
		err = tx.Table("results").Where("r_id=?", r.RId).First(&Result{}).Error
		if err == gorm.ErrRecordNotFound {
			break
		}
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}
		if i == maxRetries-1 {
			return fmt.Errorf("failed to generate unique result ID after %d attempts", maxRetries)
		}
	}
	return nil
}

// GetResult returns the Result object from the database
// given the ResultId
func GetResult(rid string) (Result, error) {
	r := Result{}
	err := db.Where("r_id=?", rid).First(&r).Error
	return r, err
}

// GetTrainingSentEmails 返回某活动已派发过培训邮件的目标邮箱集合，
// 用于派训时去重（避免对同一目标重复发送培训邮件）。
func GetTrainingSentEmails(cid int64) (map[string]bool, error) {
	var evs []Event
	err := db.Where("campaign_id=? AND message=?", cid, EventTrainingSent).Find(&evs).Error
	if err != nil {
		return nil, err
	}
	sent := make(map[string]bool, len(evs))
	for _, e := range evs {
		sent[e.Email] = true
	}
	return sent, nil
}
