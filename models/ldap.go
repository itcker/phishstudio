package models

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	log "github.com/gophish/gophish/logger"
	"github.com/jinzhu/gorm"
)

const (
	// DefaultLDAPPort 是 LDAP 明文/StartTLS 的默认端口（LDAPS 为 636，需手工填写）
	DefaultLDAPPort = 389
	// DefaultLDAPFilter 是同步员工的默认搜索过滤器
	DefaultLDAPFilter = "(objectClass=person)"
	// DefaultLDAPEncryption 默认用 StartTLS（明文 389 上协商加密，兼容性最好）
	DefaultLDAPEncryption = "starttls"
	// LDAPGroupPrefixDefault 同步生成目标组的默认名称前缀
	LDAPGroupPrefixDefault = "AD"
	// LDAPNoDeptName 目录条目缺失部门属性时归入的组名后缀
	LDAPNoDeptName = "未分配部门"
)

// LDAPConfig 是对接企业目录服务（LDAP/AD，轻量目录访问协议）的配置，
// 每用户一行（照 imap 表模式：保存即删旧插新）。
type LDAPConfig struct {
	Id            int64     `json:"id"`
	UserId        int64     `json:"-"`
	Host          string    `json:"host"`
	Port          uint16    `json:"port,string,omitempty"`
	Encryption    string    `json:"encryption"` // none | starttls | ldaps
	SkipVerify    bool      `json:"skip_cert_errors"`
	BindDN        string    `json:"bind_dn"`
	BindPass      string    `json:"bind_pass"`
	BaseDN        string    `json:"base_dn"`
	Filter        string    `json:"filter"`
	AttrEmail     string    `json:"attr_email"`
	AttrName      string    `json:"attr_name"`
	AttrDept      string    `json:"attr_dept"`
	AttrTitle     string    `json:"attr_title"`
	GroupPrefix   string    `json:"group_prefix"`
	LastSyncTime  time.Time `json:"last_sync_time"`
	LastSyncCount int       `json:"last_sync_count"`
	ModifiedDate  time.Time `json:"modified_date"`
}

// TableName specifies the database tablename for Gorm to use
func (LDAPConfig) TableName() string { return "ldap_configs" }

var (
	// ErrLDAPHostNotSpecified 目录服务器地址未填写
	ErrLDAPHostNotSpecified = errors.New("未指定目录服务器地址")
	// ErrLDAPBindDNNotSpecified 绑定账号（DN）未填写
	ErrLDAPBindDNNotSpecified = errors.New("未指定绑定账号DN")
	// ErrLDAPBaseDNNotSpecified 搜索起点未填写
	ErrLDAPBaseDNNotSpecified = errors.New("未指定Base DN（搜索起点）")
	// ErrLDAPFilterInvalid 过滤器格式非法（必须整体被括号包裹）
	ErrLDAPFilterInvalid = errors.New("搜索过滤器无效（需形如 (objectClass=person) 的括号表达式）")
	// ErrLDAPEncryptionInvalid 加密方式不在枚举内
	ErrLDAPEncryptionInvalid = errors.New("加密方式无效（仅支持 none / starttls / ldaps）")
)

// applyDefaults 把留空的可选字段填成默认值（不动已填字段）。
// GetLDAPConfig（未配置时的预填展示）与 Validate 共用，避免默认值三处漂移。
func (lc *LDAPConfig) applyDefaults() {
	if lc.Port == 0 {
		lc.Port = DefaultLDAPPort
	}
	if lc.Encryption == "" {
		lc.Encryption = DefaultLDAPEncryption
	}
	if lc.Filter == "" {
		lc.Filter = DefaultLDAPFilter
	}
	if lc.AttrEmail == "" {
		lc.AttrEmail = "mail"
	}
	if lc.AttrName == "" {
		lc.AttrName = "displayName"
	}
	if lc.AttrDept == "" {
		lc.AttrDept = "department"
	}
	if lc.AttrTitle == "" {
		lc.AttrTitle = "title"
	}
	if lc.GroupPrefix == "" {
		lc.GroupPrefix = LDAPGroupPrefixDefault
	}
}

// Validate 校验配置并填充默认值。
// 端口类型是 uint16（0-65535 天然合法，0 视为未填走默认），无需区间校验。
func (lc *LDAPConfig) Validate() error {
	if lc.Host == "" {
		return ErrLDAPHostNotSpecified
	}
	if lc.BindDN == "" {
		return ErrLDAPBindDNNotSpecified
	}
	if lc.BaseDN == "" {
		return ErrLDAPBaseDNNotSpecified
	}
	lc.applyDefaults()
	if lc.Encryption != "none" && lc.Encryption != "starttls" && lc.Encryption != "ldaps" {
		return ErrLDAPEncryptionInvalid
	}
	if !strings.HasPrefix(lc.Filter, "(") || !strings.HasSuffix(lc.Filter, ")") {
		return ErrLDAPFilterInvalid
	}
	return nil
}

// GetLDAPConfig 返回指定用户的目录同步配置；未配置时返回预填默认值的空配置。
func GetLDAPConfig(uid int64) (*LDAPConfig, error) {
	lc := LDAPConfig{}
	err := db.Where("user_id=?", uid).First(&lc).Error
	if err == gorm.ErrRecordNotFound {
		// 未配置：返回带默认值的对象，前端首次进入即可看到推荐填法。
		lc = LDAPConfig{}
		lc.applyDefaults()
		return &lc, nil
	}
	if err != nil {
		log.Error(err)
		return nil, err
	}
	return &lc, nil
}

// PostLDAPConfig 保存配置（单用户单行：事务内删旧插新，照 imap 模式）。
// 密码留空表示沿用旧密码（GET 不回传密码，编辑场景必然为空）。
func PostLDAPConfig(lc *LDAPConfig, uid int64) error {
	if err := lc.Validate(); err != nil {
		return err
	}
	// 请求体可携带任意 id：gorm 的 Save 对带主键的记录走 UPDATE WHERE id=?，
	// 不带 user_id 条件，会覆写他人在同一主键上的行——这里强制清零走插入。
	lc.Id = 0
	lc.UserId = uid

	var old LDAPConfig
	db.Where("user_id=?", uid).First(&old)
	if lc.BindPass == "" {
		lc.BindPass = old.BindPass // 编辑时留空 = 不修改密码
	}
	// 保留同步统计（改配置不应清掉上次同步时间/条数）
	lc.LastSyncTime = old.LastSyncTime
	lc.LastSyncCount = old.LastSyncCount

	// 删旧插新包在同一事务：中途失败不会把已存配置连密码一起弄丢
	tx := db.Begin()
	if err := tx.Where("user_id=?", uid).Delete(&LDAPConfig{}).Error; err != nil {
		tx.Rollback()
		log.Error(err)
		return err
	}
	if err := tx.Save(lc).Error; err != nil {
		tx.Rollback()
		log.Error("Unable to save LDAP config: ", err.Error())
		return err
	}
	return tx.Commit().Error
}

// TouchLDAPSync 更新最近一次同步的时间与人数
func TouchLDAPSync(uid int64, count int) error {
	err := db.Model(&LDAPConfig{}).Where("user_id=?", uid).
		Updates(map[string]interface{}{"last_sync_time": time.Now().UTC(), "last_sync_count": count}).Error
	if err != nil {
		log.Error("Unable to update LDAP sync stats: ", err.Error())
	}
	return err
}

// DirectoryEntry 是从目录服务读到的一条员工记录（已完成属性映射与姓名拆分）
type DirectoryEntry struct {
	Email      string
	FirstName  string
	LastName   string
	Position   string
	Department string
}

// DirectoryClient 抽象目录服务的连接与查询。
// 接口定义在使用方（models）而实现放外围包（ldap/），便于用假实现做单测——
// 本机没有真实 AD，所有同步逻辑的测试都跑在假目录上。
type DirectoryClient interface {
	// Connect 建立连接（含 StartTLS/LDAPS 协商）
	Connect() error
	// Bind 用配置的账号绑定（登录）
	Bind() error
	// Search 从 baseDN 起按过滤器取条目；sizeLimit<=0 表示不限制
	Search(baseDN, filter string, attrs []string, sizeLimit int) ([]DirectoryEntry, error)
	// Close 关闭连接
	Close()
}

// compoundSurnames 常见中文复姓（拆姓名时前两字命中则整体作姓）
var compoundSurnames = map[string]bool{
	"欧阳": true, "司马": true, "上官": true, "诸葛": true, "尉迟": true,
	"公孙": true, "皇甫": true, "令狐": true, "长孙": true, "慕容": true,
	"轩辕": true, "司徒": true, "司空": true, "申屠": true, "澹台": true,
	"西门": true, "南宫": true, "独孤": true, "东方": true, "夏侯": true,
	"闻人": true, "赫连": true, "端木": true, "拓跋": true, "呼延": true,
}

// SplitName 把目录里的整段姓名拆成 gophish 目标的 名（FirstName）/ 姓（LastName）。
// 规则：全汉字的名字（含「张 伟」这类中间带空格的写法）去掉空格后按「姓在前」
// 取首字（命中常见复姓则取前两字）；其余含空白的名字按西式「名 前 姓 后」拆；
// 无空白的英文单词整体作为名。
func SplitName(name string) (first, last string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ""
	}
	if i := strings.IndexAny(name, " \t"); i >= 0 {
		collapsed := strings.Join(strings.Fields(name), "")
		if !isAllHan(collapsed) {
			return name[:i], strings.TrimSpace(name[i+1:])
		}
		name = collapsed // 「张 伟」按中文姓名处理，避免被西式规则拆反
	}
	for _, r := range name {
		if unicode.Is(unicode.Han, r) {
			runes := []rune(name)
			if len(runes) >= 3 && compoundSurnames[string(runes[:2])] {
				return string(runes[2:]), string(runes[:2])
			}
			return string(runes[1:]), string(runes[:1])
		}
	}
	return name, ""
}

// isAllHan 判断字符串是否全部由汉字构成（空串返回 false）
func isAllHan(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return true
}

// LDAPSyncResult 汇报一次目录同步的结果
type LDAPSyncResult struct {
	Total   int             `json:"total"`   // 读到的员工总数（含跳过）
	Synced  int             `json:"synced"`  // 实际入库人数
	Skipped int             `json:"skipped"` // 缺邮箱被跳过的人数
	Groups  []LDAPGroupStat `json:"groups"`  // 各部门分组结果（按组名排序）
}

// LDAPGroupStat 是单个同步生成组的人数
type LDAPGroupStat struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// SyncLDAPDirectory 从目录服务拉取员工并按部门同步到目标组：
// 每个部门一个组（组名 = 前缀：部门），组已存在则全量刷新成员（调部门的员工
// 会从旧组消失、进入新组），目标已存在时更新姓名职位，不会产生重复邮箱。
func SyncLDAPDirectory(cfg *LDAPConfig, uid int64, client DirectoryClient) (*LDAPSyncResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := client.Connect(); err != nil {
		return nil, fmt.Errorf("连接目录服务器失败：%v", err)
	}
	defer client.Close()
	if err := client.Bind(); err != nil {
		return nil, fmt.Errorf("绑定（登录）目录失败：%v", err)
	}
	entries, err := client.Search(cfg.BaseDN, cfg.Filter,
		[]string{cfg.AttrEmail, cfg.AttrName, cfg.AttrDept, cfg.AttrTitle}, 0)
	if err != nil {
		return nil, fmt.Errorf("搜索目录失败：%v", err)
	}

	// 按部门分桶（map 遍历序不定，落库前排序保证组名顺序稳定）
	buckets := make(map[string][]Target)
	result := &LDAPSyncResult{Total: len(entries)}
	for _, e := range entries {
		if e.Email == "" {
			result.Skipped++ // 没有邮箱地址的账号无法作为演练目标
			continue
		}
		dept := e.Department
		if dept == "" {
			dept = LDAPNoDeptName
		}
		buckets[dept] = append(buckets[dept], Target{BaseRecipient: BaseRecipient{
			Email:     e.Email,
			FirstName: e.FirstName,
			LastName:  e.LastName,
			Position:  e.Position,
		}})
	}

	depts := make([]string, 0, len(buckets))
	for dept := range buckets {
		depts = append(depts, dept)
	}
	sort.Strings(depts)

	for _, dept := range depts {
		targets := buckets[dept]
		groupName := cfg.GroupPrefix + "：" + dept
		g, err := GetGroupByName(groupName, uid)
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("查询目标组失败：%v", err)
		}
		if g.Id == 0 {
			g = Group{UserId: uid, Name: groupName, Targets: targets}
			err = PostGroup(&g)
		} else {
			// 已存在的组全量刷新成员：PutGroup 会移除不再属于该组的邮箱并更新已有目标
			g.Targets = targets
			err = PutGroup(&g)
		}
		if err != nil {
			return nil, fmt.Errorf("写入目标组 %q 失败：%v", groupName, err)
		}
		result.Synced += len(targets)
		result.Groups = append(result.Groups, LDAPGroupStat{Name: groupName, Count: len(targets)})
	}

	TouchLDAPSync(uid, result.Synced)
	return result, nil
}
