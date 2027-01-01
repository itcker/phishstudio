package models

import (
	"time"

	log "github.com/gophish/gophish/logger"
)

// AuditEntry 管理端敏感操作审计记录。
// 只记录"成功执行"的写操作（创建/修改/删除/启动/完成等），
// 失败请求由系统日志负责，审计日志回答"谁在什么时候动了什么"。
type AuditEntry struct {
	Id          int64     `json:"id"`
	CreatedDate time.Time `json:"created_date"`
	UserName    string    `json:"username" gorm:"column:username"` // 操作者用户名
	Source      string    `json:"source"`                          // Web / API
	Action      string    `json:"action"`                          // create / update / delete / launch / complete / import / reset_key ...
	TargetType  string    `json:"target_type"`                     // campaign / group / template / page / smtp / imap / user / webhook ...
	TargetName  string    `json:"target_name"`
	Detail      string    `json:"detail,omitempty"`
	IPAddress   string    `json:"ip"`
	UserAgent   string    `json:"user_agent"`
}

// TableName specifies the database tablename for Gorm to use
func (a AuditEntry) TableName() string {
	return "audit_entries"
}

// PostAuditEntry 写入一条审计记录。审计失败不阻断业务，只记日志。
func PostAuditEntry(a *AuditEntry) {
	if a.CreatedDate.IsZero() {
		a.CreatedDate = time.Now().UTC()
	}
	if err := db.Create(a).Error; err != nil {
		log.Warnf("写入审计日志失败: %v", err)
	}
}

// GetAuditEntries 返回最近的审计记录（时间倒序）。
// limit<=0 用默认 200；超过上限时收敛到 1000（而不是打回 200），
// 否则前端选"最近 1000 条"反而只拿到 200 条。
func GetAuditEntries(limit int) ([]AuditEntry, error) {
	if limit <= 0 {
		limit = 200
	}
	if limit > 1000 {
		limit = 1000
	}
	entries := []AuditEntry{}
	err := db.Order("created_date desc").Limit(limit).Find(&entries).Error
	if err != nil {
		log.Error(err)
		return entries, err
	}
	return entries, nil
}
