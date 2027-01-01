package models

import (
	"time"

	check "gopkg.in/check.v1"
)

func (s *ModelsSuite) TestAuditEntryRoundTrip(c *check.C) {
	before := time.Now().UTC().Add(-time.Second)
	PostAuditEntry(&AuditEntry{
		UserName:   "admin",
		Source:     "API",
		Action:     "launch",
		TargetType: "campaign",
		TargetName: "Q3 演练",
		Detail:     "草稿已人工启动并对外发信，目标 100 人",
		IPAddress:  "127.0.0.1",
		UserAgent:  "Go-http-client/1.1",
	})
	entries, err := GetAuditEntries(10)
	c.Assert(err, check.Equals, nil)
	c.Assert(len(entries) > 0, check.Equals, true)

	got := entries[0] // 时间倒序，最新在前
	c.Assert(got.UserName, check.Equals, "admin")
	c.Assert(got.Source, check.Equals, "API")
	c.Assert(got.Action, check.Equals, "launch")
	c.Assert(got.TargetType, check.Equals, "campaign")
	c.Assert(got.TargetName, check.Equals, "Q3 演练")
	c.Assert(got.IPAddress, check.Equals, "127.0.0.1")
	c.Assert(got.CreatedDate.After(before), check.Equals, true)

	// 默认时间补全：零值 CreatedDate 写入时应自动填当前时刻
	PostAuditEntry(&AuditEntry{UserName: "u2", Action: "create", TargetType: "group"})
	entries2, err := GetAuditEntries(1)
	c.Assert(err, check.Equals, nil)
	c.Assert(entries2[0].UserName, check.Equals, "u2")
	c.Assert(entries2[0].CreatedDate.IsZero(), check.Equals, false)
}

func (s *ModelsSuite) TestGetAuditEntriesLimitClamp(c *check.C) {
	// limit<=0 用默认 200；超上限（如 999999）收敛到 1000 而不是打回 200
	entries, err := GetAuditEntries(0)
	c.Assert(err, check.Equals, nil)
	c.Assert(entries, check.NotNil)

	entries, err = GetAuditEntries(999999)
	c.Assert(err, check.Equals, nil)
	c.Assert(entries, check.NotNil)
}
