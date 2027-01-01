package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	log "github.com/gophish/gophish/logger"
)

// WeChatNotifier sends notifications via WeChat Work robot webhook
type WeChatNotifier struct {
	WebhookURL string
}

// weChatResponse represents the response from WeChat Work API
type weChatResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// weChatMessage represents the markdown message sent to WeChat Work
type weChatMessage struct {
	MsgType  string             `json:"msgtype"`
	Markdown weChatMarkdownBody `json:"markdown"`
}

// weChatMarkdownBody represents the markdown body of a WeChat Work message
type weChatMarkdownBody struct {
	Content string `json:"content"`
}

// Send sends a markdown message to WeChat Work robot webhook
func (w *WeChatNotifier) Send(title string, content string) error {
	msg := weChatMessage{
		MsgType: "markdown",
		Markdown: weChatMarkdownBody{
			Content: content,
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

	resp, err := client.Post(w.WebhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error(err)
		return err
	}
	defer resp.Body.Close()

	var result weChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Error(err)
		return err
	}

	if result.ErrCode != 0 || result.ErrMsg != "ok" {
		errMsg := fmt.Sprintf("wechat error: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
		log.Error(errMsg)
		return fmt.Errorf("%s", errMsg)
	}

	return nil
}
