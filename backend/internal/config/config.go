package config

import (
	"fmt"
	"strings"
	"time"
)

// Config represents the application configuration
type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	Alist       AlistConfig       `mapstructure:"alist"`
	API         APIConfig         `mapstructure:"api"`
	Web         WebConfig         `mapstructure:"web"`
	Log         LogConfig         `mapstructure:"log"`
	Database    DatabaseConfig    `mapstructure:"database"`
	MediaServer MediaServerConfig `mapstructure:"media_server"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// AlistConfig represents Alist server configuration
type AlistConfig struct {
	URL         string        `mapstructure:"url"`
	Token       string        `mapstructure:"token"`
	SignEnabled bool          `mapstructure:"sign_enabled"`
	Timeout     time.Duration `mapstructure:"timeout"`
	// DownloadTimeout 直接下载单个文件的超时，为 0 时使用默认值
	DownloadTimeout time.Duration `mapstructure:"download_timeout"`
}

// MappingConfig represents path mapping configuration (internal use, not from YAML)
type MappingConfig struct {
	Name               string
	Source             string
	Target             string
	Extensions         []string
	DownloadExtensions []string
	Concurrent         int
	Mode               string
	STRMMode           string
	ForceRefresh       bool
	CleanStale         bool
	Enabled            bool
	CronExpr           string
}

// APIConfig represents API configuration
type APIConfig struct {
	Enabled bool          `mapstructure:"enabled"`
	Token   string        `mapstructure:"token"`
	Timeout time.Duration `mapstructure:"timeout"`
}

// WebConfig represents Web UI configuration
type WebConfig struct {
	Enabled bool `mapstructure:"enabled"`
	// AuthEnabled 是否要求登录，未配置时默认 true；Password 为空时使用自动生成的初始密码
	AuthEnabled bool   `mapstructure:"auth_enabled"`
	Username    string `mapstructure:"username"`
	Password    string `mapstructure:"password"`
}

// LogConfig represents logging configuration
type LogConfig struct {
	Level      string `mapstructure:"level"`
	File       string `mapstructure:"file"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Path string `mapstructure:"path"`
}

// MediaServerConfig represents media server notification configuration
type MediaServerConfig struct {
	Enabled  bool                `mapstructure:"enabled"`
	Type     string              `mapstructure:"type"`
	Emby     MediaServerInstance `mapstructure:"emby"`
	Jellyfin MediaServerInstance `mapstructure:"jellyfin"`
}

// MediaServerInstance represents a single media server instance configuration
type MediaServerInstance struct {
	URL         string            `mapstructure:"url"`
	APIKey      string            `mapstructure:"api_key"`
	ScanMode    string            `mapstructure:"scan_mode"`
	PathMapping map[string]string `mapstructure:"path_mapping"`
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	if c.Alist.URL == "" {
		return fmt.Errorf("alist url is required")
	}

	if c.Alist.Token == "" {
		return fmt.Errorf("alist token is required")
	}

	if c.Database.Path == "" {
		c.Database.Path = "./data/openlist-strm.db"
	}

	return nil
}

// GetAddr returns the server address
func (c *Config) GetAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// NormalizeExtensions 统一扩展名格式：去空格、去前导点、转小写、去空值并按首次出现去重
func NormalizeExtensions(exts []string) []string {
	result := make([]string, 0, len(exts))
	seen := make(map[string]struct{}, len(exts))
	for _, ext := range exts {
		ext = strings.ToLower(strings.TrimLeft(strings.TrimSpace(ext), "."))
		if ext == "" {
			continue
		}
		if _, ok := seen[ext]; ok {
			continue
		}
		seen[ext] = struct{}{}
		result = append(result, ext)
	}
	return result
}
