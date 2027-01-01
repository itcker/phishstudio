package models

import (
	"fmt"

	"gopkg.in/check.v1"
)

// fakeDirectoryClient 是目录服务的假实现：返回预设条目，记录调用参数。
// 本机没有真实 AD，同步逻辑全部跑在这个假目录上。
type fakeDirectoryClient struct {
	entries    []DirectoryEntry
	connectErr error
	bindErr    error
	searchErr  error
	connects   int
	binds      int
	searches   int
	gotBase    string
	gotFilter  string
}

func (f *fakeDirectoryClient) Connect() error {
	f.connects++
	return f.connectErr
}

func (f *fakeDirectoryClient) Bind() error {
	f.binds++
	return f.bindErr
}

func (f *fakeDirectoryClient) Search(baseDN, filter string, attrs []string, sizeLimit int) ([]DirectoryEntry, error) {
	f.searches++
	f.gotBase = baseDN
	f.gotFilter = filter
	if f.searchErr != nil {
		return nil, f.searchErr
	}
	if sizeLimit > 0 && int(sizeLimit) < len(f.entries) {
		return f.entries[:sizeLimit], nil
	}
	return f.entries, nil
}

func (f *fakeDirectoryClient) Close() {}

func testLDAPConfig() *LDAPConfig {
	return &LDAPConfig{
		Host: "dc01.corp.test", Port: 389, Encryption: "starttls",
		BindDN: "CN=svc,DC=corp,DC=test", BindPass: "secret",
		BaseDN: "DC=corp,DC=test", Filter: "(objectClass=person)",
		AttrEmail: "mail", AttrName: "displayName", AttrDept: "department", AttrTitle: "title",
		GroupPrefix: "AD",
	}
}

func (s *ModelsSuite) TestSplitName(c *check.C) {
	cases := []struct {
		in          string
		first, last string
	}{
		{"", "", ""},                    // 空
		{"张三", "三", "张"},                // 中文双字：姓+单名
		{"张三丰", "三丰", "张"},              // 中文三字：姓+双名
		{"欧阳锋", "锋", "欧阳"},              // 三字复姓整体作姓
		{"John Smith", "John", "Smith"}, // 西式：名前姓后
		{"jack", "jack", ""},            // 无空格英文单词整体作名
		{"  张  三  ", "三", "张"},          // 全汉字含空格：去空格按中文姓在前拆
		{"张 伟", "伟", "张"},               // 目录里常见的「姓 名」写法，不能按西式拆反
		{"李 Na", "李", "Na"},             // 中英混合带空格：保持西式拆
	}
	for _, tc := range cases {
		first, last := SplitName(tc.in)
		c.Assert(first, check.Equals, tc.first, check.Commentf("input %q", tc.in))
		c.Assert(last, check.Equals, tc.last, check.Commentf("input %q", tc.in))
	}
}

func (s *ModelsSuite) TestLDAPConfigValidate(c *check.C) {
	// 空配置：报 host 缺失
	err := (&LDAPConfig{}).Validate()
	c.Assert(err, check.Equals, ErrLDAPHostNotSpecified)

	// 只填 host：报 BindDN 缺失
	err = (&LDAPConfig{Host: "dc01"}).Validate()
	c.Assert(err, check.Equals, ErrLDAPBindDNNotSpecified)

	// 只填 host+BindDN：报 BaseDN 缺失
	err = (&LDAPConfig{Host: "dc01", BindDN: "CN=svc"}).Validate()
	c.Assert(err, check.Equals, ErrLDAPBaseDNNotSpecified)

	// 过滤器缺括号
	err = (&LDAPConfig{Host: "dc01", BindDN: "CN=svc", BaseDN: "DC=x", Filter: "objectClass=person"}).Validate()
	c.Assert(err, check.Equals, ErrLDAPFilterInvalid)

	// 加密方式非法
	err = (&LDAPConfig{Host: "dc01", BindDN: "CN=svc", BaseDN: "DC=x", Filter: "(a=b)", Encryption: "ssl"}).Validate()
	c.Assert(err, check.Equals, ErrLDAPEncryptionInvalid)

	// 合法最小配置：默认值被填齐
	lc := &LDAPConfig{Host: "dc01", BindDN: "CN=svc", BaseDN: "DC=x"}
	c.Assert(lc.Validate(), check.Equals, nil)
	c.Assert(lc.Port, check.Equals, uint16(389))
	c.Assert(lc.Encryption, check.Equals, "starttls")
	c.Assert(lc.Filter, check.Equals, "(objectClass=person)")
	c.Assert(lc.AttrEmail, check.Equals, "mail")
	c.Assert(lc.AttrName, check.Equals, "displayName")
	c.Assert(lc.GroupPrefix, check.Equals, "AD")
}

func (s *ModelsSuite) TestSyncLDAPDirectory(c *check.C) {
	uid := int64(1)
	cfg := testLDAPConfig()
	fake := &fakeDirectoryClient{entries: []DirectoryEntry{
		{Email: "zhangsf@corp.test", FirstName: "三丰", LastName: "张", Position: "工程师", Department: "研发部"},
		{Email: "lisi@corp.test", FirstName: "四", LastName: "李", Department: "研发部"},
		{Email: "wangwu@corp.test", FirstName: "五", LastName: "王", Department: "财务部"},
		{Email: "nocn@corp.test", FirstName: "晨", LastName: "赵"}, // 无部门 → 未分配部门组
		{Email: "", FirstName: "无", LastName: "邮"},               // 无邮箱 → 跳过
	}}

	res, err := SyncLDAPDirectory(cfg, uid, fake)
	c.Assert(err, check.IsNil)
	c.Assert(res.Total, check.Equals, 5)
	c.Assert(res.Synced, check.Equals, 4)
	c.Assert(res.Skipped, check.Equals, 1)
	c.Assert(res.Groups, check.HasLen, 3)
	c.Assert(fake.connects, check.Equals, 1)
	c.Assert(fake.binds, check.Equals, 1)
	c.Assert(fake.gotBase, check.Equals, "DC=corp,DC=test")
	c.Assert(fake.gotFilter, check.Equals, "(objectClass=person)")

	// 组按部门建立，组名带前缀
	g1, err := GetGroupByName("AD：研发部", uid)
	c.Assert(err, check.IsNil)
	c.Assert(g1.Id, check.Not(check.Equals), int64(0))
	c.Assert(g1.Targets, check.HasLen, 2)
	c.Assert(g1.Targets[0].Email, check.Equals, "zhangsf@corp.test")
	c.Assert(g1.Targets[0].FirstName, check.Equals, "三丰")
	c.Assert(g1.Targets[0].LastName, check.Equals, "张")
	c.Assert(g1.Targets[0].Position, check.Equals, "工程师")

	g2, err := GetGroupByName("AD：财务部", uid)
	c.Assert(err, check.IsNil)
	c.Assert(g2.Targets, check.HasLen, 1)

	g3, err := GetGroupByName("AD：未分配部门", uid)
	c.Assert(err, check.IsNil)
	c.Assert(g3.Targets, check.HasLen, 1)
}

func (s *ModelsSuite) TestSyncLDAPDirectoryIdempotent(c *check.C) {
	uid := int64(1)
	cfg := testLDAPConfig()
	fake := &fakeDirectoryClient{entries: []DirectoryEntry{
		{Email: "a@corp.test", FirstName: "三", LastName: "张", Department: "研发部"},
		{Email: "b@corp.test", FirstName: "四", LastName: "李", Department: "研发部"},
	}}

	_, err := SyncLDAPDirectory(cfg, uid, fake)
	c.Assert(err, check.IsNil)
	res2, err := SyncLDAPDirectory(cfg, uid, fake)
	c.Assert(err, check.IsNil)
	c.Assert(res2.Synced, check.Equals, 2)

	// 两轮同步后：组不重复、目标不重复
	gs, err := GetGroups(uid)
	c.Assert(err, check.IsNil)
	c.Assert(gs, check.HasLen, 1)
	c.Assert(gs[0].Targets, check.HasLen, 2)
}

func (s *ModelsSuite) TestSyncLDAPDirectoryRefresh(c *check.C) {
	uid := int64(1)
	cfg := testLDAPConfig()

	// 第一轮：李四在研发部
	fake := &fakeDirectoryClient{entries: []DirectoryEntry{
		{Email: "a@corp.test", FirstName: "三", LastName: "张", Department: "研发部"},
		{Email: "b@corp.test", FirstName: "四", LastName: "李", Department: "研发部"},
	}}
	_, err := SyncLDAPDirectory(cfg, uid, fake)
	c.Assert(err, check.IsNil)

	// 第二轮：李四调到财务部，张三改职位
	fake.entries = []DirectoryEntry{
		{Email: "a@corp.test", FirstName: "三", LastName: "张", Position: "架构师", Department: "研发部"},
		{Email: "b@corp.test", FirstName: "四", LastName: "李", Department: "财务部"},
	}
	_, err = SyncLDAPDirectory(cfg, uid, fake)
	c.Assert(err, check.IsNil)

	g1, err := GetGroupByName("AD：研发部", uid)
	c.Assert(err, check.IsNil)
	c.Assert(g1.Targets, check.HasLen, 1)
	c.Assert(g1.Targets[0].Email, check.Equals, "a@corp.test")
	c.Assert(g1.Targets[0].Position, check.Equals, "架构师") // 已有目标被更新而非重建

	g2, err := GetGroupByName("AD：财务部", uid)
	c.Assert(err, check.IsNil)
	c.Assert(g2.Targets, check.HasLen, 1)
	c.Assert(g2.Targets[0].Email, check.Equals, "b@corp.test")

	// 目标表里同一邮箱只有一行（调部门不产生重复行）
	var cnt int
	db.Table("targets").Where("email=?", "b@corp.test").Count(&cnt)
	c.Assert(cnt, check.Equals, 1)
}

func (s *ModelsSuite) TestSyncLDAPDirectoryConnError(c *check.C) {
	cfg := testLDAPConfig()
	fake := &fakeDirectoryClient{connectErr: fmt.Errorf("dial timeout")}
	_, err := SyncLDAPDirectory(cfg, int64(1), fake)
	c.Assert(err, check.ErrorMatches, "连接目录服务器失败：.*")

	fake = &fakeDirectoryClient{bindErr: fmt.Errorf("invalid credentials")}
	_, err = SyncLDAPDirectory(cfg, int64(1), fake)
	c.Assert(err, check.ErrorMatches, "绑定（登录）目录失败：.*")
}

func (s *ModelsSuite) TestPostLDAPConfigKeepsPasswordAndStats(c *check.C) {
	uid := int64(1)
	cfg := testLDAPConfig()
	c.Assert(PostLDAPConfig(cfg, uid), check.IsNil)

	// 编辑场景：GET 不回传密码 → 提交空密码应沿用旧密码；同步统计也不丢
	saved, err := GetLDAPConfig(uid)
	c.Assert(err, check.IsNil)
	c.Assert(saved.BindPass, check.Equals, "secret")
	c.Assert(TouchLDAPSync(uid, 42), check.IsNil)

	cfg2 := testLDAPConfig()
	cfg2.BindPass = ""
	cfg2.Host = "dc02.corp.test"
	c.Assert(PostLDAPConfig(cfg2, uid), check.IsNil)

	saved2, err := GetLDAPConfig(uid)
	c.Assert(err, check.IsNil)
	c.Assert(saved2.Host, check.Equals, "dc02.corp.test")
	c.Assert(saved2.BindPass, check.Equals, "secret") // 留空 = 未修改
	c.Assert(saved2.LastSyncCount, check.Equals, 42)  // 改配置不清同步统计

	// 未配置用户拿到预填默认值
	def, err := GetLDAPConfig(999)
	c.Assert(err, check.IsNil)
	c.Assert(def.Host, check.Equals, "")
	c.Assert(def.Port, check.Equals, uint16(389))
	c.Assert(def.Encryption, check.Equals, "starttls")
}
