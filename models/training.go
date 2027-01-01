package models

import (
	"encoding/json"
	"errors"
	"time"

	log "github.com/gophish/gophish/logger"
)

// TrainingPage contains the fields for a training page model
type TrainingPage struct {
	Id           int64     `json:"id" gorm:"column:id; primary_key:yes"`
	UserId       int64     `json:"-" gorm:"column:user_id"`
	Name         string    `json:"name"`
	HTML         string    `json:"html" gorm:"column:html"`
	QuizJSON     string    `json:"quiz_json" gorm:"column:quiz_json"`
	ModifiedDate time.Time `json:"modified_date"`
}

// ErrTrainingNameNotSpecified is thrown if the name of the training page is blank.
var ErrTrainingNameNotSpecified = errors.New("未指定培训页面名称")

// ErrTrainingQuizInvalid is thrown if the quiz JSON is not valid JSON.
// QuizJSON 会被原样内嵌到培训页的 <script> 里，保存前必须卡住非法输入。
var ErrTrainingQuizInvalid = errors.New("随堂小测不是合法的JSON")

// Validate ensures that a training page contains the appropriate details
func (t *TrainingPage) Validate() error {
	if t.Name == "" {
		return ErrTrainingNameNotSpecified
	}
	if err := ValidateTemplate(t.HTML); err != nil {
		return err
	}
	if t.QuizJSON != "" && !json.Valid([]byte(t.QuizJSON)) {
		return ErrTrainingQuizInvalid
	}
	return nil
}

// GetTrainingPages returns the training pages owned by the given user.
func GetTrainingPages(uid int64) ([]TrainingPage, error) {
	tps := []TrainingPage{}
	err := db.Where("user_id=?", uid).Find(&tps).Error
	if err != nil {
		log.Error(err)
		return tps, err
	}
	return tps, err
}

// GetTrainingPage returns the training page, if it exists, specified by the given id and user_id.
func GetTrainingPage(id int64, uid int64) (TrainingPage, error) {
	tp := TrainingPage{}
	err := db.Where("user_id=? and id=?", uid, id).Find(&tp).Error
	if err != nil {
		log.Error(err)
	}
	return tp, err
}

// GetTrainingPageByName returns the training page, if it exists, specified by the given name and user_id.
func GetTrainingPageByName(n string, uid int64) (TrainingPage, error) {
	tp := TrainingPage{}
	err := db.Where("user_id=? and name=?", uid, n).Find(&tp).Error
	if err != nil {
		log.Error(err)
	}
	return tp, err
}

// GetGlobalTrainingPage returns a training page by id only (no user filter),
// used by the phishing server which does not have a user context.
func GetGlobalTrainingPage(id int64) (TrainingPage, error) {
	tp := TrainingPage{}
	err := db.Where("id=?", id).Find(&tp).Error
	if err != nil {
		log.Error(err)
	}
	return tp, err
}

// PostTrainingPage creates a new training page in the database.
func PostTrainingPage(t *TrainingPage) error {
	err := t.Validate()
	if err != nil {
		log.Error(err)
		return err
	}
	err = db.Save(t).Error
	if err != nil {
		log.Error(err)
	}
	return err
}

// PutTrainingPage edits an existing TrainingPage in the database.
// Per the PUT Method RFC, it presumes all data for a training page is provided.
func PutTrainingPage(t *TrainingPage) error {
	err := t.Validate()
	if err != nil {
		return err
	}
	err = db.Where("id=?", t.Id).Save(t).Error
	if err != nil {
		log.Error(err)
	}
	return err
}

// CountPagesUsingTrainingPage 统计挂接着指定培训页的钓鱼页面数。
// 删除培训页前必须检查：直接删会留下悬空引用（页面提交凭据后渲染培训内容
// 静默失效），库里已出现过一例（page 挂着已删除的培训页 id）。
func CountPagesUsingTrainingPage(tpid int64) (int64, error) {
	var n int64
	err := db.Model(&Page{}).Where("training_page_id=?", tpid).Count(&n).Error
	if err != nil {
		log.Error(err)
	}
	return n, err
}

// DeleteTrainingPage deletes an existing training page in the database.
// An error is returned if a training page with the given user id and id is not found.
func DeleteTrainingPage(id int64, uid int64) error {
	err := db.Where("user_id=?", uid).Delete(TrainingPage{Id: id}).Error
	if err != nil {
		log.Error(err)
	}
	return err
}

// FilterHumanVictims 从中招结果中剔除「只有疑似扫描器/安全网关点击过」的目标。
// 这些点击在事件里带 suspected_bot 标记（UA/ASN/蜜罐识别），并不代表真实员工
// 中招，向其派发培训会造成误报。判定口径：目标的全部点击/提交/附件事件都带
// suspected_bot 标记则剔除，存在任一真人事件则保留。
func FilterHumanVictims(cid int64, rs []Result) []Result {
	var evs []Event
	if err := db.Where("campaign_id=? and message in (?)", cid,
		[]string{EventClicked, EventDataSubmit, EventAttachmentOpened, EventAttachmentExecuted}).Find(&evs).Error; err != nil {
		log.Error(err)
		return rs // 查询失败宁可多派，不静默丢真人
	}
	botOnly := make(map[string]bool, len(rs))
	for _, r := range rs {
		if r.Status == EventClicked || r.Status == EventDataSubmit ||
			r.Status == EventAttachmentOpened || r.Status == EventAttachmentExecuted {
			botOnly[r.Email] = true // 先假设全是扫描器，出现真人事件再摘除
		}
	}
	for _, e := range evs {
		var d struct {
			Browser struct {
				SuspectedBot string `json:"suspected_bot"`
			} `json:"browser"`
		}
		if err := json.Unmarshal([]byte(e.Details), &d); err != nil || d.Browser.SuspectedBot == "" {
			delete(botOnly, e.Email)
		}
	}
	out := make([]Result, 0, len(rs))
	for _, r := range rs {
		if botOnly[r.Email] {
			continue
		}
		out = append(out, r)
	}
	return out
}

// TrainingTotals 周期内培训事件的去重人数统计。
type TrainingTotals struct {
	Sent      int
	Viewed    int
	Completed int
}

// GetTrainingTotals 统计时间窗口内的培训去重人数（按 email 去重、每事件类型独立计数）。
func GetTrainingTotals(start, end time.Time) TrainingTotals {
	var rows []struct {
		Email   string
		Message string
		Time    time.Time `gorm:"column:time"`
	}
	t := TrainingTotals{}
	if err := db.Table("events").
		Select("DISTINCT email, message, time").
		Where("message IN (?) AND time >= ? AND time <= ?",
			[]string{EventTrainingSent, EventTrainingViewed, EventTrainingCompleted},
			start, end).
		Scan(&rows).Error; err != nil {
		return t
	}
	sent, viewed, done := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range rows {
		switch r.Message {
		case EventTrainingSent:
			sent[r.Email] = true
		case EventTrainingViewed:
			viewed[r.Email] = true
		case EventTrainingCompleted:
			done[r.Email] = true
		}
	}
	t.Sent, t.Viewed, t.Completed = len(sent), len(viewed), len(done)
	return t
}
