package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

const (
	sessionSecretKey     = "session_secret"
	generatedPasswordKey = "admin_password_hash"
	defaultAdminUsername = "admin"
)

// SettingStore 持久化键值存储，由 storage.DB 实现
type SettingStore interface {
	GetOrCreateSetting(key string, gen func() (string, error)) (string, error)
}

// Options 来自配置文件的登录选项
type Options struct {
	Enabled  bool
	Username string
	Password string
	TTL      time.Duration
}

// SetupResult 登录初始化结果
type SetupResult struct {
	Manager *Manager
	// Username 实际生效的用户名（未配置时为 admin）
	Username string
	// GeneratedPassword 仅在本次启动新生成初始密码时非空，用于打印到启动日志
	GeneratedPassword string
	// UsingGenerated 是否使用自动生成的密码（含历史已生成的）
	UsingGenerated bool
}

// Setup 根据配置创建登录管理器：
//   - 未启用登录时返回 Disabled
//   - 配置了密码时使用配置密码
//   - 未配置密码时使用首次启动自动生成并持久化的初始密码
func Setup(store SettingStore, opts Options) (SetupResult, error) {
	if !opts.Enabled {
		return SetupResult{Manager: Disabled()}, nil
	}

	secret, err := store.GetOrCreateSetting(sessionSecretKey, randomHex)
	if err != nil {
		return SetupResult{}, fmt.Errorf("failed to load session secret: %w", err)
	}

	username := opts.Username
	if username == "" {
		username = defaultAdminUsername
	}

	if opts.Password != "" {
		return SetupResult{
			Manager:  NewManager([]byte(secret), username, opts.Password, opts.TTL),
			Username: username,
		}, nil
	}

	var generated string
	hash, err := store.GetOrCreateSetting(generatedPasswordKey, func() (string, error) {
		pw, err := GeneratePassword()
		if err != nil {
			return "", err
		}
		generated = pw
		return HashPassword(pw)
	})
	if err != nil {
		return SetupResult{}, fmt.Errorf("failed to load generated password: %w", err)
	}

	return SetupResult{
		Manager:           NewManagerWithHash([]byte(secret), username, hash, opts.TTL),
		Username:          username,
		GeneratedPassword: generated,
		UsingGenerated:    true,
	}, nil
}

func randomHex() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
