package models

import (
	"encoding/base64"
	"errors"
	"fmt"
	"time"
)

// PresetTemplate 表示一个预置的钓鱼邮件模板（纯内存数据，不存数据库）
type PresetTemplate struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Difficulty  string `json:"difficulty"`
	Subject     string `json:"subject"`
	SenderName  string `json:"sender_name"`
	Text        string `json:"text"`
	HTML        string `json:"html"`
	// AttachmentFile/AttachmentHTML 附件演练素材：导入时自动创建模板附件。
	// 附件通过平台追踪下载按钮分发（非真实邮件附件），HTML 附件下载打开时
	// 由 injectAttachmentBeacon 注入执行信标；文件内容为「诱饵 → 教育警示页」，
	// 不含任何可执行代码。AttachmentFile 形如 "发票.html"。
	AttachmentFile string `json:"attachment_file,omitempty"`
	AttachmentHTML string `json:"attachment_html,omitempty"`
}

// ErrPresetNotFound 预置模板不存在
var ErrPresetNotFound = errors.New("预置模板不存在")

// GetPresetTemplates 返回所有预置模板
func GetPresetTemplates() []PresetTemplate {
	return presetTemplates
}

// GetPresetTemplate 按 ID 查找预置模板
func GetPresetTemplate(id string) (PresetTemplate, error) {
	for _, t := range presetTemplates {
		if t.Id == id {
			return t, nil
		}
	}
	return PresetTemplate{}, fmt.Errorf("%w: %s", ErrPresetNotFound, id)
}

// ImportPresetTemplate 导入预置模板，返回导入后的模板名（供审计记录使用）。
func ImportPresetTemplate(presetId string, userId int64) (string, error) {
	preset, err := GetPresetTemplate(presetId)
	if err != nil {
		return "", err
	}
	t := &Template{
		UserId:         userId,
		Name:           preset.Name,
		EnvelopeSender: "",
		Subject:        preset.Subject,
		Text:           preset.Text,
		HTML:           preset.HTML,
		ModifiedDate:   time.Now().UTC(),
		Attachments:    []Attachment{},
	}
	// 附件演练类预设：带上配套演练附件（追踪下载按钮分发，内容为教育警示页）。
	// Attachment.Content 按平台约定存 base64（API 层与追踪下载/信标注入链路统一）
	if preset.AttachmentFile != "" && preset.AttachmentHTML != "" {
		t.Attachments = []Attachment{{
			Name:    preset.AttachmentFile,
			Content: base64.StdEncoding.EncodeToString([]byte(preset.AttachmentHTML)),
			Type:    "text/html",
		}}
	}
	if err := PostTemplate(t); err != nil {
		return "", err
	}
	return t.Name, nil
}

// PresetPage 表示一个预置的钓鱼页面（纯内存数据，不存数据库）
type PresetPage struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Difficulty  string `json:"difficulty"`
	HTML        string `json:"html"`
	// LinkedTraining 配套培训页的预置 ID：导入钓鱼页时自动挂接，
	// 目标提交凭据后原地渲染教育内容（无需另配跳转）。
	LinkedTraining string `json:"linked_training,omitempty"`
}

// GetPresetPages 返回所有预置钓鱼页面
func GetPresetPages() []PresetPage {
	return presetPages
}

// GetPresetPage 按 ID 查找预置钓鱼页面
func GetPresetPage(id string) (PresetPage, error) {
	for _, p := range presetPages {
		if p.Id == id {
			return p, nil
		}
	}
	return PresetPage{}, fmt.Errorf("%w: %s", ErrPresetNotFound, id)
}

// ImportPresetPage 将预置钓鱼页面转为用户页面存入数据库
// 默认开启"捕获提交的数据"，不勾选"捕获密码"（密码明文存储有风险，由用户自行开启）
// 若预设声明了配套培训页（LinkedTraining），自动导入（已导入过则复用）并挂接，
// 目标提交凭据后原地渲染教育内容。ImportPresetPage 返回导入后的页面名（供审计记录使用）。
func ImportPresetPage(presetId string, userId int64) (string, error) {
	preset, err := GetPresetPage(presetId)
	if err != nil {
		return "", err
	}
	p := &Page{
		UserId:             userId,
		Name:               preset.Name,
		HTML:               preset.HTML,
		CaptureCredentials: true,
		CapturePasswords:   false,
		ModifiedDate:       time.Now().UTC(),
	}
	linkTrainingPage(p, preset.LinkedTraining, userId)
	if err := PostPage(p); err != nil {
		return "", err
	}
	return p.Name, nil
}

// linkTrainingPage 为钓鱼页挂接配套培训页：已导入过同名培训页则直接复用，
// 否则先导入再挂接；任何失败都只跳过挂接，不阻断钓鱼页导入。
func linkTrainingPage(p *Page, presetTrainingId string, userId int64) {
	if presetTrainingId == "" {
		return
	}
	preset, err := GetPresetTrainingPage(presetTrainingId)
	if err != nil {
		return
	}
	pages, err := GetTrainingPages(userId)
	if err != nil {
		return
	}
	for _, tp := range pages {
		if tp.Name == preset.Name {
			p.TrainingPageId = tp.Id
			return
		}
	}
	if _, err := ImportPresetTrainingPage(presetTrainingId, userId); err != nil {
		return
	}
	// 导入后重查拿 id
	if pages, err = GetTrainingPages(userId); err == nil {
		for _, tp := range pages {
			if tp.Name == preset.Name {
				p.TrainingPageId = tp.Id
				return
			}
		}
	}
}

// PresetTrainingPage 表示一个预置的培训页面（纯内存数据，不存数据库）
type PresetTrainingPage struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Difficulty  string `json:"difficulty"`
	HTML        string `json:"html"`
	QuizJSON    string `json:"quiz_json"`
}

// GetPresetTrainingPages 返回所有预置培训页面
func GetPresetTrainingPages() []PresetTrainingPage {
	return presetTrainingPages
}

// GetPresetTrainingPage 按 ID 查找预置培训页面
func GetPresetTrainingPage(id string) (PresetTrainingPage, error) {
	for _, t := range presetTrainingPages {
		if t.Id == id {
			return t, nil
		}
	}
	return PresetTrainingPage{}, fmt.Errorf("%w: %s", ErrPresetNotFound, id)
}

// ImportPresetTrainingPage 导入预置培训页面，返回导入后的页面名（供审计记录使用）。
func ImportPresetTrainingPage(presetId string, userId int64) (string, error) {
	preset, err := GetPresetTrainingPage(presetId)
	if err != nil {
		return "", err
	}
	t := &TrainingPage{
		UserId:       userId,
		Name:         preset.Name,
		HTML:         preset.HTML,
		QuizJSON:     preset.QuizJSON,
		ModifiedDate: time.Now().UTC(),
	}
	if err := PostTrainingPage(t); err != nil {
		return "", err
	}
	return t.Name, nil
}
