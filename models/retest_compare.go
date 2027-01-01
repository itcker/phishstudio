package models

import (
	"errors"
	"time"
)

// ErrNoRetestBaseline 找不到可作为复测基线的上一场演练
var ErrNoRetestBaseline = errors.New("未找到目标重叠的上一场演练，无法对比")

// ErrCampaignNotFound 指定活动不存在
var ErrCampaignNotFound = errors.New("活动不存在")

// 复测对比：同一批人在前后两场演练中的表现对比——「演练 → 培训 → 复测」
// 闭环的量化证明（改善率 = 上次中招这次没中的人数 / 上次中招人数）。

// RetestCompare 复测对比结果。
type RetestCompare struct {
	BaseID      int64   `json:"base_id"`
	BaseName    string  `json:"base_name"`
	BaseDate    string  `json:"base_date"`
	PrevID      int64   `json:"prev_id"`
	PrevName    string  `json:"prev_name"`
	PrevDate    string  `json:"prev_date"`
	Overlap     int     `json:"overlap"`      // 两场都覆盖的人数
	BaseVictims int     `json:"base_victims"` // 本场中招（点击/提交）
	PrevVictims int     `json:"prev_victims"` // 上场中招
	Improved    int     `json:"improved"`     // 上次中招 → 本次未中招
	Regressed   int     `json:"regressed"`    // 上次未中招 → 本次中招
	BothHit     int     `json:"both_hit"`     // 两次都中招
	ImproveRate float64 `json:"improve_rate"` // 改善率（上次中招者中本次未中招的比例）
}

// GetRetestCompare 找同期的上一场演练（目标重叠 ≥ 50% 的最近一场）并对比。
// 中招口径：该目标在这场演练中有过点击或提交事件（与派训一致）。
func GetRetestCompare(cid int64) (*RetestCompare, error) {
	// 不按 uid 过滤：历史迁移活动可能归属其他用户（报表视角看全平台）。
	// 注意 GetCampaigns(uid) 基于 gorm Related，uid=0 会报 record not found，
	// 这里直接全量查询。
	var allWith []Campaign
	if err := db.Find(&allWith).Error; err != nil {
		return nil, err
	}
	// 与 GetCampaigns 一致：单个活动详情失败只跳过，不中断整体
	all0 := make([]Campaign, 0, len(allWith))
	for i := range allWith {
		if err := allWith[i].getDetails(); err != nil {
			continue
		}
		all0 = append(all0, allWith[i])
	}
	var base Campaign
	found := false
	for _, c := range all0 {
		if c.Id == cid {
			base = c
			found = true
			break
		}
	}
	if !found {
		return nil, ErrCampaignNotFound
	}

	// 目标集合与中招集合（事件口径）
	victimsOf := func(id int64) (map[string]bool, error) {
		var rows []struct{ Email string }
		err := db.Table("events").
			Select("DISTINCT email").
			Where("campaign_id = ? AND message IN (?)", id,
				[]string{EventClicked, EventDataSubmit}).
			Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		m := map[string]bool{}
		for _, r := range rows {
			m[r.Email] = true
		}
		return m, nil
	}
	targetsOf := func(c Campaign) map[string]bool {
		m := map[string]bool{}
		for _, r := range c.Results {
			m[r.Email] = true
		}
		return m
	}

	baseVictims, err := victimsOf(base.Id)
	if err != nil {
		return nil, err
	}
	baseTargets := targetsOf(base)

	// 找上一场：创建时间早于本场、目标重叠 ≥ 50% 的最近一场
	var prev *Campaign
	bestOverlap := 0
	for i := range all0 {
		c := all0[i]
		if c.Id == base.Id || !c.CreatedDate.Before(base.CreatedDate) {
			continue
		}
		if c.CreatedDate.Before(time.Time{}) {
			continue
		}
		ov := 0
		for e := range targetsOf(c) {
			if baseTargets[e] {
				ov++
			}
		}
		need := len(baseTargets) / 2
		if ov >= need && ov >= bestOverlap && need > 0 {
			bestOverlap = ov
			cp := c
			prev = &cp
		}
	}
	if prev == nil {
		return nil, ErrNoRetestBaseline
	}

	prevVictims, err := victimsOf(prev.Id)
	if err != nil {
		return nil, err
	}
	prevTargets := targetsOf(*prev)

	rc := &RetestCompare{
		BaseID: base.Id, BaseName: base.Name,
		PrevID: prev.Id, PrevName: prev.Name,
	}
	if !base.CreatedDate.IsZero() {
		rc.BaseDate = base.CreatedDate.Format("2006-01-02")
	}
	if !prev.CreatedDate.IsZero() {
		rc.PrevDate = prev.CreatedDate.Format("2006-01-02")
	}
	for e := range baseTargets {
		// 只统计两场都覆盖的人（复测口径）
		if !prevTargets[e] {
			continue
		}
		rc.Overlap++
		b, p := baseVictims[e], prevVictims[e]
		if p && b {
			rc.BothHit++
			rc.PrevVictims++
			rc.BaseVictims++
		} else if p && !b {
			rc.Improved++
			rc.PrevVictims++
		} else if !p && b {
			rc.Regressed++
			rc.BaseVictims++
		}
	}
	if rc.PrevVictims > 0 {
		rc.ImproveRate = float64(rc.Improved) * 100 / float64(rc.PrevVictims)
	}
	return rc, nil
}
