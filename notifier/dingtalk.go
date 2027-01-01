package notifier

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	log "github.com/gophish/gophish/logger"
)

// DingTalkNotifier sends notifications via DingTalk robot webhook
type DingTalkNotifier struct {
	WebhookURL string
	Secret     string
}

// dingTalkResponse represents the response from DingTalk API
type dingTalkResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// dingTalkMessage represents the markdown message sent to DingTalk
type dingTalkMessage struct {
	MsgType  string               `json:"msgtype"`
	Markdown dingTalkMarkdownBody `json:"markdown"`
}

// dingTalkMarkdownBody represents the markdown body of a DingTalk message
type dingTalkMarkdownBody struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Send sends a markdown message to DingTalk robot webhook
func (d *DingTalkNotifier) Send(title string, content string) error {
	webhookURL := d.WebhookURL

	// If secret is configured, compute the signature
	if d.Secret != "" {
		timestamp := time.Now().UnixNano() / 1e6 // milliseconds
		stringToSign := fmt.Sprintf("%d\n%s", timestamp, d.Secret)

		mac := hmac.New(sha256.New, []byte(d.Secret))
		mac.Write([]byte(stringToSign))
		signData := mac.Sum(nil)
		sign := url.QueryEscape(base64.StdEncoding.EncodeToString(signData))

		webhookURL = fmt.Sprintf("%s&timestamp=%d&sign=%s", webhookURL, timestamp, sign)
	}

	msg := dingTalkMessage{
		MsgType: "markdown",
		Markdown: dingTalkMarkdownBody{
			Title: title,
			Text:  content,
		},
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		log.Error(err)
		return err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error(err)
		return err
	}
	defer resp.Body.Close()

	var result dingTalkResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Error(err)
		return err
	}

	if result.ErrCode != 0 {
		errMsg := fmt.Sprintf("dingtalk error: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
		log.Error(errMsg)
		return fmt.Errorf("%s", errMsg)
	}

	return nil
}
