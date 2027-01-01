package models

import "sort"

// 分组（部门）维度安全分析：LDAP 按部门建组后，组的点击率/提交率/弱口令数
// 即部门维度的安全意识画像——「哪个部门最需要培训」的直接答案。

// GroupRiskStat 一个分组的安全统计。
type GroupRiskStat struct {
	GroupID    int64   `json:"group_id"`
	Name       string  `json:"name"`
	Targets    int     `json:"targets"`    // 组内目标数
	Sent       int     `json:"sent"`       // 历史累计送达（按人去重后计入发送过的活动人次）
	Clicked    int     `json:"clicked"`    // 点击过的人数
	Submitted  int     `json:"submitted"`  // 提交过凭据的人数
	WeakCreds  int     `json:"weak_creds"` // 捕获弱口令的人数（强度 弱/一般）
	ClickRate  float64 `json:"click_rate"`
	SubmitRate float64 `json:"submit_rate"`
}

// GetGroupRiskStats 全部分组的风险聚合。
// 口径：人数按组内 email 去重；点击/提交按 events 判定（与仪表盘统计一致，
// 多场次累计一人只算一次）；弱口令取凭据报表中强度为 弱/一般 的目标。
func GetGroupRiskStats() ([]GroupRiskStat, error) {
	// 1. 组与成员（email 去重）
	type memberRow struct {
		GroupID int64
		Name    string
		Email   string
	}
	var members []memberRow
	err := db.Table("group_targets").
		Select("group_targets.group_id, groups.name, targets.email").
		Joins("JOIN groups ON groups.id = group_targets.group_id").
		Joins("JOIN targets ON targets.id = group_targets.target_id").
		Scan(&members).Error
	if err != nil {
		return nil, err
	}

	groupEmails := map[int64]map[string]bool{}
	groupNames := map[int64]string{}
	for _, m := range members {
		if m.Email == "" {
			continue
		}
		if groupEmails[m.GroupID] == nil {
			groupEmails[m.GroupID] = map[string]bool{}
		}
		groupEmails[m.GroupID][m.Email] = true
		groupNames[m.GroupID] = m.Name
	}

	// 2. 全平台点击/提交过的人群（events 口径，一人一次）
	clicked, submitted := map[string]bool{}, map[string]bool{}
	var evRows []struct{ Email, Message string }
	if err := db.Table("events").
		Select("DISTINCT email, message").
		Where("message IN (?)", []string{EventClicked, EventDataSubmit}).
		Scan(&evRows).Error; err != nil {
		return nil, err
	}
	for _, e := range evRows {
		if e.Message == EventClicked {
			clicked[e.Email] = true
		} else {
			submitted[e.Email] = true
		}
	}

	// 3. 弱口令人群（凭据报表口径：弱 + 一般）
	weak := map[string]bool{}
	if records, err := ExtractSubmittedCredentials(); err == nil {
		for _, r := range records {
			if r.Strength <= 1 {
				weak[r.Email] = true
			}
		}
	}

	// 4. 组装（发送数以组内目标在全平台有 Email Sent 事件的去重人数计）
	sentSet := map[string]bool{}
	var sentRows []struct{ Email string }
	if err := db.Table("events").
		Select("DISTINCT email").
		Where("message = ?", EventSent).
		Scan(&sentRows).Error; err == nil {
		for _, s := range sentRows {
			sentSet[s.Email] = true
		}
	}

	stats := make([]GroupRiskStat, 0, len(groupNames))
	for gid, emails := range groupEmails {
		st := GroupRiskStat{GroupID: gid, Name: groupNames[gid], Targets: len(emails)}
		for e := range emails {
			if sentSet[e] {
				st.Sent++
			}
			if clicked[e] {
				st.Clicked++
			}
			if submitted[e] {
				st.Submitted++
			}
			if weak[e] {
				st.WeakCreds++
			}
		}
		if st.Sent > 0 {
			st.ClickRate = float64(st.Clicked) * 100 / float64(st.Sent)
			st.SubmitRate = float64(st.Submitted) * 100 / float64(st.Sent)
		}
		stats = append(stats, st)
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].ClickRate > stats[j].ClickRate })
	return stats, nil
}
