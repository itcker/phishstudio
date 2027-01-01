package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"

	log "github.com/gophish/gophish/logger"
)

// AdminServer represents the Admin server configuration details
type AdminServer struct {
	ListenURL            string          `json:"listen_url"`
	UseTLS               bool            `json:"use_tls"`
	CertPath             string          `json:"cert_path"`
	KeyPath              string          `json:"key_path"`
	CSRFKey              string          `json:"csrf_key"`
	AllowedInternalHosts []string        `json:"allowed_internal_hosts"`
	TrustedOrigins       []string        `json:"trusted_origins"`
	BasicAuth            BasicAuthConfig `json:"basic_auth"`
}

// BasicAuthConfig 是管理后台的 HTTP Basic Auth 前置防护配置。
// Password 支持明文，或 bcrypt 哈希（以 $2 开头时自动按哈希校验）。
// 仅作用于管理后台（admin server），钓鱼页面服务（phish server）不受影响。
type BasicAuthConfig struct {
	Enabled  bool   `json:"enabled"`
	Username string `json:"username"`
	Password string `json:"password"`
	Realm    string `json:"realm"`
}

// PhishServer represents the Phish server configuration details
type PhishServer struct {
	ListenURL string `json:"listen_url"`
	UseTLS    bool   `json:"use_tls"`
	CertPath  string `json:"cert_path"`
	KeyPath   string `json:"key_path"`
}

// AIConfig represents the AI service configuration.
type AIConfig struct {
	Provider       string `json:"provider"`
	APIKey         string `json:"api_key"`
	Model          string `json:"model"`
	BaseURL        string `json:"base_url"`
	MaxTokens      int    `json:"max_tokens"`
	Enabled        bool   `json:"enabled"`
	TimeoutSeconds int    `json:"timeout_seconds"` // AI 请求超时（秒），默认 300
}

// BrandingConfig 白标/客户品牌配置：私有化部署时让客户看到自己的品牌。
type BrandingConfig struct {
	ProductName string `json:"product_name"` // 产品名称（导航栏、页脚、登录页标题）
	LogoPath    string `json:"logo_path"`    // logo 图片路径（/images/ 下，留空用默认盾牌）
	FooterText  string `json:"footer_text"`  // 页脚版权文字（留空用默认）
	ContactText string `json:"contact_text"` // 登录页底部联系信息（可选）
}

// Branding 返回平台品牌配置。Conf 未初始化时(单元测试)返回零值,
// 避免登录页等直接解引用全局配置导致 panic。
func Branding() BrandingConfig {
	if Conf == nil {
		return BrandingConfig{}
	}
	return Conf.Branding
}

// Config represents the configuration information.
type Config struct {
	AdminConf      AdminServer    `json:"admin_server"`
	PhishConf      PhishServer    `json:"phish_server"`
	AIConf         AIConfig       `json:"ai"`
	DBName         string         `json:"db_name"`
	DBPath         string         `json:"db_path"`
	DBSSLCaPath    string         `json:"db_sslca_path"`
	MigrationsPath string         `json:"migrations_prefix"`
	TestFlag       bool           `json:"test_flag"`
	ContactAddress string         `json:"contact_address"`
	Branding       BrandingConfig `json:"branding"`
	Logging        *log.Config    `json:"logging"`
}

// Version contains the current gophish version
var Version = ""

// Conf 运行时全局配置引用（gophish.go 启动时设置），供模板参数等场景读取品牌配置。
var Conf *Config

// ServerName is the server type that is returned in the transparency response.
const ServerName = "SecurityPlatform"

// configFilePath stores the path to the config file for runtime saving.
var configFilePath string

// LoadConfig loads the configuration from the specified filepath
func LoadConfig(filepath string) (*Config, error) {
	configFilePath = filepath
	// Get the config file
	configFile, err := ioutil.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	config := &Config{}
	err = json.Unmarshal(configFile, config)
	if err != nil {
		return nil, err
	}
	if config.Logging == nil {
		config.Logging = &log.Config{}
	}
	// Choosing the migrations directory based on the database used.
	config.MigrationsPath = config.MigrationsPath + config.DBName
	// Explicitly set the TestFlag to false to prevent config.json overrides
	config.TestFlag = false
	return config, nil
}

// SaveConfig saves the configuration to the config file.
func SaveConfig(cfg *Config) error {
	if configFilePath == "" {
		return fmt.Errorf("config file path not set")
	}
	data, err := json.MarshalIndent(cfg, "", "\t")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(configFilePath, data, 0644)
}
