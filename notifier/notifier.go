package notifier

// NotifierType defines the type of notifier
type NotifierType string

const (
	TypeGeneric  NotifierType = "generic"
	TypeDingTalk NotifierType = "dingtalk"
	TypeWeChat   NotifierType = "wechat"
)

// Notifier is the interface for sending notifications
type Notifier interface {
	Send(title string, content string) error
}

// WebhookConfig holds the configuration for creating a notifier
type WebhookConfig struct {
	URL    string
	Secret string
	Type   string
}

// NewNotifier creates a notifier based on the webhook config
func NewNotifier(wh WebhookConfig) Notifier {
	switch NotifierType(wh.Type) {
	case TypeDingTalk:
		return &DingTalkNotifier{
			WebhookURL: wh.URL,
			Secret:     wh.Secret,
		}
	case TypeWeChat:
		return &WeChatNotifier{
			WebhookURL: wh.URL,
		}
	case TypeGeneric:
		// generic 类型复用原有 webhook 通用推送逻辑，notifier 内不单独处理
		return nil
	default:
		return nil
	}
}
