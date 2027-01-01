package models

import (
	"errors"
	"time"
)

// 弱口令整改跟踪：凭据报表发现的弱口令按目标邮箱维度记录处置进度，
// 形成「发现 → 通知 → 整改」的第二条闭环。

// CredentialRemediation 一条整改跟踪记录（每邮箱一行）。
type CredentialRemediation struct {
	Id          int64     `json:"-"`
	Email       string    `json:"email" gorm:"column:email;unique_index"`
	Status      string    `json:"status" gorm:"column:status"` // pending / notified / fixed
	Note        string    `json:"note" gorm:"column:note"`
	UpdatedBy   string    `json:"updated_by" gorm:"column:updated_by"`
	UpdatedDate time.Time `json:"updated_date" gorm:"column:updated_date"`
}

// 整改状态常量与展示文案
const (
	RemediationPending  = "pending"
	RemediationNotified = "notified"
	RemediationFixed    = "fixed"
)

// ValidRemediationStatuses 状态机允许的取值（顺序即推进方向）。
var ValidRemediationStatuses = []string{RemediationPending, RemediationNotified, RemediationFixed}

// ErrInvalidRemediationStatus 非法状态
var ErrInvalidRemediationStatus = errors.New("非法的整改状态（允许：pending / notified / fixed）")

// TableName gorm 表名映射。
func (CredentialRemediation) TableName() string { return "credential_remediation" }

// GetRemediationByEmails 批量取邮箱的整改状态（无记录的邮箱不在结果里，视为 pending）。
func GetRemediationByEmails(emails []string) (map[string]CredentialRemediation, error) {
	out := map[string]CredentialRemediation{}
	if len(emails) == 0 {
		return out, nil
	}
	var rows []CredentialRemediation
	if err := db.Where("email in (?)", emails).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.Email] = r
	}
	return out, nil
}

// UpsertRemediation 更新（或创建）一条整改记录。
func UpsertRemediation(email, status, note, updatedBy string) error {
	if email == "" {
		return errors.New("邮箱不能为空")
	}
	valid := false
	for _, s := range ValidRemediationStatuses {
		if s == status {
			valid = true
			break
		}
	}
	if !valid {
		return ErrInvalidRemediationStatus
	}
	var existing CredentialRemediation
	err := db.Where("email = ?", email).First(&existing).Error
	now := time.Now().UTC()
	if err == nil {
		existing.Status = status
		if note != "" {
			existing.Note = note
		}
		existing.UpdatedBy = updatedBy
		existing.UpdatedDate = now
		return db.Save(&existing).Error
	}
	// 首次插入（未找到时 First 返回 record not found）
	return db.Save(&CredentialRemediation{
		Email: email, Status: status, Note: note,
		UpdatedBy: updatedBy, UpdatedDate: now,
	}).Error
}
