package models

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	log "github.com/gophish/gophish/logger"
)

// TrackedAttachment represents a tracked attachment that records when a user downloads it
type TrackedAttachment struct {
	Id         int64     `json:"-" gorm:"column:id; primary_key:yes"`
	CampaignId int64     `json:"campaign_id"`
	RId        string    `json:"rid" gorm:"column:rid"`
	Token      string    `json:"token" gorm:"column:token; unique"`
	FileName   string    `json:"file_name"`
	Content    string    `json:"-" gorm:"column:content"`
	MimeType   string    `json:"mime_type"`
	CreatedAt  time.Time `json:"created_at"`
}

// generateToken creates a cryptographically secure random token
func generateAttachmentToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CreateTrackedAttachment creates a new tracked attachment record
func CreateTrackedAttachment(campaignId int64, rid string, fileName string, content string, mimeType string) (*TrackedAttachment, error) {
	token, err := generateAttachmentToken()
	if err != nil {
		return nil, err
	}
	ta := &TrackedAttachment{
		CampaignId: campaignId,
		RId:        rid,
		Token:      token,
		FileName:   fileName,
		Content:    content,
		MimeType:   mimeType,
		CreatedAt:  time.Now().UTC(),
	}
	err = db.Save(ta).Error
	if err != nil {
		return nil, err
	}
	return ta, nil
}

// GetTrackedAttachmentByToken finds a tracked attachment by its token
func GetTrackedAttachmentByToken(token string) (*TrackedAttachment, error) {
	ta := &TrackedAttachment{}
	err := db.Where("token=?", token).First(ta).Error
	if err != nil {
		return nil, err
	}
	return ta, nil
}

// HandleAttachmentOpened records the attachment opened event
func (ta *TrackedAttachment) HandleAttachmentOpened(details EventDetails) error {
	r, err := GetResult(ta.RId)
	if err != nil {
		log.Error(err)
		return err
	}
	_, err = r.createEvent(EventAttachmentOpened, details)
	return err
}

// HandleAttachmentExecuted records the attachment executed event（附件下载后
// 被目标真正打开/执行时，由注入在 HTML 附件里的信标回调触发）
func (ta *TrackedAttachment) HandleAttachmentExecuted(details EventDetails) error {
	r, err := GetResult(ta.RId)
	if err != nil {
		log.Error(err)
		return err
	}
	_, err = r.createEvent(EventAttachmentExecuted, details)
	return err
}
