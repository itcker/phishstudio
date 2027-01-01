package models

import (
	"gopkg.in/check.v1"
)

func (s *ModelsSuite) TestTrainingPageQuizValidation(c *check.C) {
	tp := TrainingPage{Name: "小测页", HTML: "<p>培训</p>"}
	c.Assert(tp.Validate(), check.IsNil)

	// QuizJSON 非空时必须是合法 JSON：它会被原样内嵌进培训页 <script>
	tp.QuizJSON = "{bad"
	c.Assert(tp.Validate(), check.Equals, ErrTrainingQuizInvalid)

	tp.QuizJSON = `[{"q":"1+1=?","options":["1","2"],"answer":1}]`
	c.Assert(tp.Validate(), check.IsNil)
}

func (s *ModelsSuite) TestFilterHumanVictims(c *check.C) {
	const cid = int64(99123)
	rs := []Result{
		{BaseRecipient: BaseRecipient{Email: "human@x.test"}, Status: EventClicked},
		{BaseRecipient: BaseRecipient{Email: "bot@x.test"}, Status: EventClicked},
		{BaseRecipient: BaseRecipient{Email: "ok@x.test"}, Status: EventSent}, // 未中招不在过滤口径内
	}
	events := []Event{
		// bot：唯一一次点击来自扫描器（UA 识别）→ 剔除
		{CampaignId: cid, Email: "bot@x.test", Message: EventClicked, Details: `{"browser":{"suspected_bot":"ua"}}`},
		// human：先被扫描器点过、后来真人提交了凭据 → 保留
		{CampaignId: cid, Email: "human@x.test", Message: EventClicked, Details: `{"browser":{"suspected_bot":"ua"}}`},
		{CampaignId: cid, Email: "human@x.test", Message: EventDataSubmit, Details: `{"payload":{"username":"a"}}`},
	}
	for i := range events {
		db.Save(&events[i])
	}
	defer db.Where("campaign_id=?", cid).Delete(&Event{})

	out := FilterHumanVictims(cid, rs)
	c.Assert(out, check.HasLen, 2)
	c.Assert(out[0].Email, check.Equals, "human@x.test")
	c.Assert(out[1].Email, check.Equals, "ok@x.test")
}
