package main

// 演示数据填充工具：在项目根目录执行 `go run ./seed`
// 使用前请先停止 gophish 服务（避免 SQLite 写锁竞争），跑完再启动。

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/jinzhu/gorm"
	_ "github.com/mattn/go-sqlite3"
)

// ---- 表结构映射（与 models 包列名保持一致） ----

type SeedTarget struct {
	Id        int64
	Email     string
	FirstName string
	LastName  string
	Position  string
}

func (SeedTarget) TableName() string { return "targets" }

type SeedGroup struct {
	Id           int64
	UserId       int64
	Name         string
	ModifiedDate time.Time
}

func (SeedGroup) TableName() string { return "groups" }

type SeedGroupTarget struct {
	GroupId  int64
	TargetId int64
}

func (SeedGroupTarget) TableName() string { return "group_targets" }

type SeedTemplate struct {
	Id             int64
	UserId         int64
	Name           string
	EnvelopeSender string
	Subject        string
	Text           string
	HTML           string `gorm:"column:html"`
	ModifiedDate   time.Time
}

func (SeedTemplate) TableName() string { return "templates" }

type SeedPage struct {
	Id                 int64
	UserId             int64
	Name               string
	HTML               string `gorm:"column:html"`
	CaptureCredentials bool   `gorm:"column:capture_credentials"`
	CapturePasswords   bool   `gorm:"column:capture_passwords"`
	RedirectURL        string `gorm:"column:redirect_url"`
	TrainingPageId     int64  `gorm:"column:training_page_id"`
	ModifiedDate       time.Time
}

func (SeedPage) TableName() string { return "pages" }

type SeedSMTP struct {
	Id               int64
	UserId           int64
	InterfaceType    string `gorm:"column:interface_type"`
	Name             string
	Host             string
	Username         string
	Password         string
	FromAddress      string `gorm:"column:from_address"`
	IgnoreCertErrors bool   `gorm:"column:ignore_cert_errors"`
	ModifiedDate     time.Time
}

func (SeedSMTP) TableName() string { return "smtp" }

type SeedTrainingPage struct {
	Id           int64
	UserId       int64
	Name         string
	HTML         string `gorm:"column:html"`
	QuizJSON     string `gorm:"column:quiz_json"`
	ModifiedDate time.Time
}

func (SeedTrainingPage) TableName() string { return "training_pages" }

type SeedWebhook struct {
	Id          int64
	Name        string
	URL         string
	Secret      string
	IsActive    bool `gorm:"column:is_active"`
	Type        string
	ExtraConfig string `gorm:"column:extra_config"`
}

func (SeedWebhook) TableName() string { return "webhooks" }

type SeedCampaign struct {
	Id            int64
	UserId        int64
	Name          string
	CreatedDate   time.Time
	LaunchDate    time.Time
	SendByDate    time.Time
	CompletedDate time.Time
	TemplateId    int64
	PageId        int64
	SMTPId        int64
	Status        string
}

func (SeedCampaign) TableName() string { return "campaigns" }

type SeedResult struct {
	Id           int64
	CampaignId   int64
	UserId       int64
	RId          string `gorm:"column:r_id"`
	Status       string
	IP           string
	Latitude     float64
	Longitude    float64
	SendDate     time.Time
	Reported     bool
	ModifiedDate time.Time
	Email        string
	FirstName    string
	LastName     string
	Position     string
}

func (SeedResult) TableName() string { return "results" }

type SeedEvent struct {
	Id         int64
	CampaignId int64
	Email      string
	Time       time.Time
	Message    string
	Details    string
}

func (SeedEvent) TableName() string { return "events" }

// ---- 演示数据 ----

type person struct {
	last, first, pinyin, position string
}

var people = []person{
	{"张", "伟", "zhangwei", "财务专员"}, {"王", "芳", "wangfang", "财务主管"},
	{"李", "娜", "lina", "会计"}, {"刘", "洋", "liuyang", "财务专员"},
	{"陈", "静", "chenjing", "出纳"}, {"杨", "帆", "yangfan", "财务分析师"},
	{"赵", "磊", "zhaolei", "审计专员"}, {"黄", "敏", "huangmin", "财务专员"},
	{"周", "杰", "zhoujie", "HR经理"}, {"吴", "倩", "wuqian", "HR专员"},
	{"徐", "强", "xuqiang", "高级开发工程师"}, {"孙", "丽", "sunli", "前端工程师"},
	{"马", "超", "machao", "后端工程师"}, {"朱", "婷", "zhuting", "测试工程师"},
	{"胡", "军", "hujun", "运维工程师"}, {"郭", "靖", "guojing", "系统架构师"},
	{"何", "雨", "heyu", "产品经理"}, {"高", "翔", "gaoxiang", "项目经理"},
	{"林", "悦", "linyue", "市场专员"}, {"罗", "凯", "luokai", "销售总监"},
	{"郑", "双", "zhengshuang", "销售经理"}, {"梁", "波", "liangbo", "法务专员"},
	{"谢", "娜", "xiena", "行政前台"}, {"宋", "佳", "songjia", "采购专员"},
	{"唐", "磊", "tanglei", "仓库主管"}, {"韩", "雪", "hanxue", "客服主管"},
	{"冯", "刚", "fenggang", "信息安全员"}, {"曹", "颖", "caoying", "总经理秘书"},
	{"邓", "超", "dengchao", "培训讲师"}, {"彭", "虎", "penghu", "网络工程师"},
}

// 城市坐标（IP 归属地）
var cities = []struct {
	lat, lng float64
	ipPrefix string
}{
	{39.90, 116.40, "219.142"}, {31.23, 121.47, "202.106"},
	{23.13, 113.26, "113.108"}, {22.54, 114.05, "119.123"},
	{30.57, 104.06, "182.150"}, {30.27, 120.15, "115.236"},
	{30.59, 114.30, "58.49"}, {34.34, 108.94, "113.200"},
}

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func randMinutes(min, max int) time.Duration {
	return time.Duration(min+rng.Intn(max-min+1)) * time.Minute
}

func main() {
	dbPath := "gophish.db"
	if len(os.Args) > 1 {
		dbPath = os.Args[1]
	}
	db, err := gorm.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()

	// 找到管理员账号（数据归属）
	admin := struct {
		Id       int64
		Username string
		ApiKey   string
	}{}
	if err := db.Table("users").Where("username=?", "admin").Scan(&admin).Error; err != nil {
		log.Fatalf("查询管理员失败: %v", err)
	}
	if admin.Id == 0 {
		log.Fatal("未找到 admin 用户，请先用服务初始化数据库")
	}
	uid := admin.Id
	fmt.Printf("管理员: id=%d username=%s\n", uid, admin.Username)

	now := time.Now().UTC()
	day := func(n int) time.Time { return now.AddDate(0, 0, n) }

	// ---------- 0. 清理旧演示数据（使本工具可重复执行，只删本工具生成的数据） ----------
	cleanup := func() {
		campNames := []string{"Q3 全员安全意识演练", "财务部发票专项演练", "IT 部红蓝对抗演练",
			"新员工安全入职测试", "Q4 全员钓鱼演练（待启动）"}
		var campIds []int64
		db.Table("campaigns").Where("name IN (?)", campNames).Pluck("id", &campIds)
		if len(campIds) > 0 {
			db.Where("campaign_id IN (?)", campIds).Delete(&SeedResult{})
			db.Where("campaign_id IN (?)", campIds).Delete(&SeedEvent{})
			db.Where("id IN (?)", campIds).Delete(&SeedCampaign{})
		}
		db.Where("email LIKE ?", "%@corp-demo.cn").Delete(&SeedTarget{})
		groupNames := []string{"全员通讯录", "财务部", "IT部门", "新员工"}
		var groupIds []int64
		db.Table("groups").Where("name IN (?)", groupNames).Pluck("id", &groupIds)
		if len(groupIds) > 0 {
			db.Exec("DELETE FROM group_targets WHERE group_id IN (?)", groupIds)
			db.Where("id IN (?)", groupIds).Delete(&SeedGroup{})
		}
		itemNames := []string{
			"【紧急】企业邮箱密码过期提醒", "电子发票开具通知", "年度绩效考核自评通知",
			"企业邮箱登录页", "OA 办公系统登录页",
			"企业内部邮件中继", "演练专用测试通道",
			"钓鱼邮件识别入门", "密码安全与双因素认证"}
		for _, n := range itemNames {
			db.Where("name=?", n).Delete(&SeedTemplate{})
			db.Where("name=?", n).Delete(&SeedPage{})
			db.Where("name=?", n).Delete(&SeedSMTP{})
			db.Where("name=?", n).Delete(&SeedTrainingPage{})
		}
		db.Where("name=?", "钉钉群告警（示例，未启用）").Delete(&SeedWebhook{})
	}
	cleanup()
	fmt.Println("已清理旧演示数据")

	// ---------- 1. 目标与分组 ----------
	targetIds := make([]int64, 0, len(people))
	for _, p := range people {
		t := SeedTarget{
			Email: p.pinyin + "@corp-demo.cn", FirstName: p.first,
			LastName: p.last, Position: p.position,
		}
		if err := db.Create(&t).Error; err != nil {
			log.Fatalf("写入目标失败: %v", err)
		}
		targetIds = append(targetIds, t.Id)
	}

	rangeIds := func(from, to int) []int64 {
		ids := make([]int64, 0, to-from+1)
		for i := from; i <= to; i++ {
			ids = append(ids, targetIds[i])
		}
		return ids
	}
	groupDefs := []struct {
		name   string
		target []int64
	}{
		{"全员通讯录", rangeIds(0, len(people)-1)},
		{"财务部", rangeIds(0, 7)},
		{"IT部门", rangeIds(10, 16)},
		{"新员工", []int64{targetIds[2], targetIds[9], targetIds[17], targetIds[23], targetIds[27]}},
	}
	for _, g := range groupDefs {
		sg := SeedGroup{UserId: uid, Name: g.name, ModifiedDate: now}
		if err := db.Create(&sg).Error; err != nil {
			log.Fatalf("写入分组失败: %v", err)
		}
		for _, tid := range g.target {
			db.Create(&SeedGroupTarget{GroupId: sg.Id, TargetId: tid})
		}
		fmt.Printf("分组: %s（%d 人）\n", sg.Name, len(g.target))
	}

	// ---------- 2. 邮件模板 ----------
	resetURL := `<p>{{.FirstName}}{{.LastName}} 您好，</p>
<p>系统例行安全巡检发现您的企业邮箱密码策略即将到期，<b>24 小时后账户将被临时冻结</b>。为避免影响正常办公，请尽快完成密码重置：</p>
<p style="text-align:center;margin:24px 0"><a href="{{.URL}}" style="background:#1a73e8;color:#fff;padding:10px 28px;border-radius:4px;text-decoration:none">立即重置密码</a></p>
<p>如需帮助请联系 IT 服务台（分机 8888）。</p>
<p style="color:#888;font-size:12px">—— IT 支持中心 · 本邮件由系统自动发送</p>
{{.Tracker}}`

	invoiceURL := `<p>您好，</p>
<p>贵司 9 月份技术服务费发票已开具完毕，发票代码 026001900311，金额 ¥12,800.00（含税）。</p>
<p>请点击下方链接核验收票信息并确认寄送地址：</p>
<p style="text-align:center;margin:24px 0"><a href="{{.URL}}">查看电子发票</a></p>
<p style="color:#888;font-size:12px">—— 财务共享服务中心</p>
{{.Tracker}}`

	reviewURL := `<p>{{.FirstName}}{{.LastName}} 你好，</p>
<p>2026 年度半年度绩效考核已启动，请于 <b>本周五 18:00 前</b>登录人事系统完成自评，逾期未提交将影响绩效系数核算。</p>
<p style="text-align:center;margin:24px 0"><a href="{{.URL}}">进入自评系统</a></p>
<p style="color:#888;font-size:12px">—— 人力资源部</p>
{{.Tracker}}`

	templates := []SeedTemplate{
		{UserId: uid, Name: "【紧急】企业邮箱密码过期提醒", EnvelopeSender: "it-support@corp-demo.cn",
			Subject: "【重要】您的邮箱密码将于 24 小时后过期", HTML: resetURL,
			Text: "您的企业邮箱密码将于24小时后过期，请及时重置：{{.URL}}", ModifiedDate: day(-26)},
		{UserId: uid, Name: "电子发票开具通知", EnvelopeSender: "finance@corp-demo.cn",
			Subject: "【财务】9月服务费电子发票已开具，请核对", HTML: invoiceURL,
			Text: "9月服务费电子发票已开具，请核对收票信息：{{.URL}}", ModifiedDate: day(-13)},
		{UserId: uid, Name: "年度绩效考核自评通知", EnvelopeSender: "hr@corp-demo.cn",
			Subject: "【人事】2026半年度绩效自评通道已开启", HTML: reviewURL,
			Text: "请于本周五前完成半年度绩效自评：{{.URL}}", ModifiedDate: day(-6)},
	}
	for i := range templates {
		if err := db.Create(&templates[i]).Error; err != nil {
			log.Fatalf("写入模板失败: %v", err)
		}
	}
	fmt.Printf("邮件模板: %d 个\n", len(templates))

	// ---------- 3. 钓鱼页面 ----------
	mailPage := `<div style="max-width:380px;margin:60px auto;font-family:'Microsoft YaHei',sans-serif">
<h3 style="text-align:center">企业邮箱统一登录</h3>
<form method="post">
<input name="username" placeholder="邮箱账号" style="width:100%;padding:10px;margin:8px 0;box-sizing:border-box;border:1px solid #ccc;border-radius:4px">
<input name="password" type="password" placeholder="密码" style="width:100%;padding:10px;margin:8px 0;box-sizing:border-box;border:1px solid #ccc;border-radius:4px">
<button style="width:100%;padding:10px;background:#1a73e8;color:#fff;border:0;border-radius:4px">登 录</button>
</form>
<p style="text-align:center;color:#999;font-size:12px">忘记密码？请联系 IT 服务台</p></div>`
	oaPage := `<div style="max-width:380px;margin:60px auto;font-family:'Microsoft YaHei',sans-serif">
<h3 style="text-align:center">协同办公 OA 系统</h3>
<form method="post">
<input name="username" placeholder="域账号" style="width:100%;padding:10px;margin:8px 0;box-sizing:border-box;border:1px solid #ccc;border-radius:4px">
<input name="password" type="password" placeholder="密码" style="width:100%;padding:10px;margin:8px 0;box-sizing:border-box;border:1px solid #ccc;border-radius:4px">
<button style="width:100%;padding:10px;background:#e6a23c;color:#fff;border:0;border-radius:4px">登 录</button>
</form></div>`
	pages := []SeedPage{
		{UserId: uid, Name: "企业邮箱登录页", HTML: mailPage, CaptureCredentials: true, CapturePasswords: true,
			RedirectURL: "https://mail.corp-demo.cn", TrainingPageId: 1, ModifiedDate: day(-26)},
		{UserId: uid, Name: "OA 办公系统登录页", HTML: oaPage, CaptureCredentials: true, CapturePasswords: true,
			RedirectURL: "https://oa.corp-demo.cn", TrainingPageId: 1, ModifiedDate: day(-13)},
	}
	for i := range pages {
		if err := db.Create(&pages[i]).Error; err != nil {
			log.Fatalf("写入钓鱼页面失败: %v", err)
		}
	}
	fmt.Printf("钓鱼页面: %d 个\n", len(pages))

	// ---------- 4. 发送配置 ----------
	smtps := []SeedSMTP{
		{UserId: uid, InterfaceType: "SMTP", Name: "企业内部邮件中继", Host: "smtp.corp-demo.cn:25",
			Username: "it-support", Password: "demo-password-1", FromAddress: "it-support@corp-demo.cn", ModifiedDate: day(-26)},
		{UserId: uid, InterfaceType: "SMTP", Name: "演练专用测试通道", Host: "127.0.0.1:1025",
			Username: "", Password: "", FromAddress: "no-reply@drill.local", ModifiedDate: day(-6)},
	}
	for i := range smtps {
		if err := db.Create(&smtps[i]).Error; err != nil {
			log.Fatalf("写入发送配置失败: %v", err)
		}
	}
	fmt.Printf("发送配置: %d 个\n", len(smtps))

	// ---------- 5. 培训页面 ----------
	quiz1 := `[{"question":"收到陌生邮件中的链接，最稳妥的做法是？","options":["直接点击查看","先核实发件人身份，不轻易点击","转发给同事一起点"],"answer":1,"explanation":"钓鱼链接往往伪装成正常网址，先核实发件人再决定是否访问。"},{"question":"以下哪种密码最安全？","options":["123456","zhangsan2010","长度12位以上的随机字符组合"],"answer":2,"explanation":"长随机密码配合双因素认证是最可靠的组合。"},{"question":"邮箱收到\"密码即将过期\"的提醒，应该？","options":["点击邮件内链接立即修改","通过官方入口自行登录修改","忽略不理"],"answer":1,"explanation":"任何时候都应通过官方入口操作，而非邮件中的链接。"}]`
	quiz2 := `[{"question":"双因素认证（2FA）的作用是？","options":["让登录更快","即使密码泄露也能阻止他人登录","加密邮件内容"],"answer":1,"explanation":"2FA 要求第二重验证，密码泄露时账户仍然安全。"},{"question":"把工作密码用在个人网站注册，风险是？","options":["没有风险","个人网站被拖库后工作账户被撞库","只会收到更多垃圾邮件"],"answer":1,"explanation":"撞库攻击会拿泄露的密码批量尝试其他系统。"}]`
	trainingPages := []SeedTrainingPage{
		{UserId: uid, Name: "钓鱼邮件识别入门", HTML: `<h2>三分钟学会识别钓鱼邮件</h2><ul><li>看发件人：显示名可以伪造，重点看完整地址</li><li>看链接：鼠标悬停查看真实跳转地址</li><li>看语气：制造紧迫感（"24小时后冻结"）是典型套路</li><li>看附件：来路不明的附件不要打开</li></ul><p>本次演练中您险些中招，建议完成下方小测验巩固。</p>`,
			QuizJSON: quiz1, ModifiedDate: day(-26)},
		{UserId: uid, Name: "密码安全与双因素认证", HTML: `<h2>密码安全四原则</h2><ul><li>不同系统使用不同密码</li><li>长度优先：12 位以上随机组合</li><li>开启双因素认证（2FA）</li><li>定期检查是否有泄露记录</li></ul>`,
			QuizJSON: quiz2, ModifiedDate: day(-13)},
	}
	for i := range trainingPages {
		if err := db.Create(&trainingPages[i]).Error; err != nil {
			log.Fatalf("写入培训页面失败: %v", err)
		}
	}
	// 让钓鱼页面关联到真实培训页 ID
	db.Model(&SeedPage{}).Where("id=?", pages[0].Id).Update("training_page_id", trainingPages[0].Id)
	db.Model(&SeedPage{}).Where("id=?", pages[1].Id).Update("training_page_id", trainingPages[1].Id)
	fmt.Printf("培训页面: %d 个\n", len(trainingPages))

	// ---------- 6. Webhook 示例 ----------
	db.Create(&SeedWebhook{
		Name: "钉钉群告警（示例，未启用）", URL: "https://oapi.dingtalk.com/robot/send?access_token=demo-token",
		Secret: "", IsActive: false, Type: "dingtalk",
	})

	// ---------- 7. 活动与结果 ----------
	// bucket = i % 20 的漏斗分布：
	// 0-9 仅发送(50%) 10-13 已打开(20%) 14-16 已点击(15%) 17 已提交(5%) 18 发送失败(5%) 19 仅发送
	type campDef struct {
		name      string
		target    []int64
		template  *SeedTemplate
		page      *SeedPage
		smtp      *SeedSMTP
		status    string
		created   time.Time
		launch    time.Time
		completed time.Time
		offset    int // 漏斗分布错开，让每个活动呈现不同的风险画像
	}
	camps := []campDef{
		{name: "Q3 全员安全意识演练", target: groupDefs[0].target, template: &templates[0], page: &pages[0], smtp: &smtps[0],
			status: "Completed", created: day(-26), launch: day(-25), completed: day(-24), offset: 0},
		// offset=10：8 人中 3 打开 3 点击 1 提交凭据 —— 财务部高风险画像
		{name: "财务部发票专项演练", target: groupDefs[1].target, template: &templates[1], page: &pages[1], smtp: &smtps[0],
			status: "Completed", created: day(-13), launch: day(-12), completed: day(-11), offset: 10},
		// offset=6：7 人中 4 仅打开 0 点击 —— IT 部安全意识较好的画像
		{name: "IT 部红蓝对抗演练", target: groupDefs[2].target, template: &templates[2], page: &pages[0], smtp: &smtps[1],
			status: "Completed", created: day(-6), launch: day(-5), completed: day(-4), offset: 6},
		{name: "新员工安全入职测试", target: groupDefs[3].target, template: &templates[0], page: &pages[1], smtp: &smtps[0],
			status: "In progress", created: day(-1), launch: day(-1), offset: 0},
		{name: "Q4 全员钓鱼演练（待启动）", target: groupDefs[0].target, template: &templates[1], page: &pages[0], smtp: &smtps[0],
			status: "Queued", created: now.Add(-2 * time.Hour), launch: day(3), offset: 0},
	}

	eventCount := 0
	for _, cd := range camps {
		c := SeedCampaign{
			UserId: uid, Name: cd.name, CreatedDate: cd.created, LaunchDate: cd.launch,
			CompletedDate: cd.completed, TemplateId: cd.template.Id, PageId: cd.page.Id, SMTPId: cd.smtp.Id,
			Status: cd.status,
		}
		if err := db.Create(&c).Error; err != nil {
			log.Fatalf("写入活动失败: %v", err)
		}
		if cd.status == "Queued" {
			fmt.Printf("活动: %s [%s]（无结果，等待启动）\n", c.Name, c.Status)
			continue
		}

		totalSent := 0
		for i, tid := range cd.target {
			var t SeedTarget
			if err := db.Where("id=?", tid).Find(&t).Error; err != nil || t.Id == 0 {
				log.Fatalf("查询目标 %d 失败: %v", tid, err)
			}
			bucket := (i + cd.offset) % 20
			status := "Email Sent"
			if cd.status == "In progress" {
				// 进行中活动：3 人已投递（其中 1 打开 1 点击）、1 发送中、其余排队
				switch {
				case i == 0:
					status = "Email Sent"
				case i == 1:
					status = "Email Opened"
				case i == 2:
					status = "Clicked Link"
				case i == 3:
					status = "Sending"
				default:
					status = "Scheduled"
				}
			} else {
				switch {
				case bucket >= 10 && bucket <= 13:
					status = "Email Opened"
				case bucket >= 14 && bucket <= 16:
					status = "Clicked Link"
				case bucket == 17:
					status = "Submitted Data"
				case bucket == 18:
					status = "Error Sending Email"
				}
			}
			city := cities[(i+cd.offset)%len(cities)]
			sendAt := cd.launch.Add(randMinutes(2, 40))
			r := SeedResult{
				CampaignId: c.Id, UserId: uid, RId: fmt.Sprintf("%x", rng.Uint64())[:12],
				Status: status, IP: fmt.Sprintf("%s.%d.%d", city.ipPrefix, 1+rng.Intn(254), 1+rng.Intn(254)),
				Latitude: city.lat, Longitude: city.lng,
				SendDate: sendAt, ModifiedDate: now,
				Email: t.Email, FirstName: t.FirstName, LastName: t.LastName, Position: t.Position,
			}
			if err := db.Create(&r).Error; err != nil {
				log.Fatalf("写入结果失败: %v", err)
			}
			if status == "Scheduled" || status == "Sending" {
				continue
			}
			totalSent++
			browser := `{"browser":{"name":"Chrome","version":"125","os":"Windows 10"}}`
			addEvent := func(at time.Time, msg, details string) {
				db.Create(&SeedEvent{CampaignId: c.Id, Email: t.Email, Time: at, Message: msg, Details: details})
				eventCount++
			}
			addEvent(sendAt, "Email Sent", browser)
			if status == "Error Sending Email" {
				addEvent(sendAt.Add(randMinutes(1, 5)), "Error Sending Email",
					`{"error":"452 4.2.2 mailbox full"}`)
				continue
			}
			opened := status == "Email Opened" || status == "Clicked Link" || status == "Submitted Data"
			if opened {
				openAt := sendAt.Add(randMinutes(20, 900))
				addEvent(openAt, "Email Opened", browser)
				if status == "Clicked Link" || status == "Submitted Data" {
					clickAt := openAt.Add(randMinutes(1, 25))
					addEvent(clickAt, "Clicked Link", browser)
					if status == "Submitted Data" {
						addEvent(clickAt.Add(randMinutes(1, 6)), "Submitted Data",
							`{"payload":{"username":"`+t.Email+`","password":"P@ssw0rd2026"},"browser":{"name":"Chrome","version":"125"}}`)
					}
				}
			}
			// 约 1/9 的已发送用户举报了邮件（统计按 reported 标记计数）
			if bucket%9 == 2 {
				db.Model(&SeedResult{}).Where("id=?", r.Id).Update("reported", true)
				addEvent(sendAt.Add(randMinutes(60, 1800)), "Email Reported", browser)
			}
		}
		fmt.Printf("活动: %s [%s] 发送 %d/%d\n", c.Name, c.Status, totalSent, len(cd.target))
	}

	fmt.Printf("\n完成！共写入 %d 条事件。管理员 API Key: %s\n", eventCount, admin.ApiKey)
	fmt.Println("现在可以启动 gophish 服务查看演示数据。")
}
