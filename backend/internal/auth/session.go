// Package auth 提供 Web UI 单管理员登录所需的凭证校验与会话签名。
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// CookieName 会话 Cookie 名称
const CookieName = "openlist-strm_session"

// Manager 管理单个管理员账号的登录校验与无状态会话签名
type Manager struct {
	username string
	verify   func(password string) bool
	key      []byte
	ttl      time.Duration
	// generated 是否使用自动生成的初始密码
	generated bool
}

// NewManager 使用配置文件中的明文密码创建会话管理器；密码为空时视为未启用
func NewManager(secret []byte, username, password string, ttl time.Duration) *Manager {
	if username == "" || password == "" {
		return Disabled()
	}
	verify := func(input string) bool {
		return subtle.ConstantTimeCompare([]byte(input), []byte(password)) == 1
	}
	return newManager(secret, username, password, verify, ttl)
}

// NewManagerWithHash 使用 HashPassword 生成的哈希创建会话管理器，用于自动生成的初始密码
func NewManagerWithHash(secret []byte, username, passwordHash string, ttl time.Duration) *Manager {
	if username == "" || passwordHash == "" {
		return Disabled()
	}
	verify := func(input string) bool { return VerifyPassword(input, passwordHash) }
	m := newManager(secret, username, passwordHash, verify, ttl)
	m.generated = true
	return m
}

// UsesGeneratedPassword 是否使用自动生成的初始密码，登录页据此提示查看启动日志
func (m *Manager) UsesGeneratedPassword() bool {
	return m.Enabled() && m.generated
}

// Disabled 返回未启用登录的管理器
func Disabled() *Manager {
	return &Manager{}
}

// newManager 签名密钥由持久化 secret、用户名与当前凭证共同派生，修改密码后旧会话自动失效
func newManager(secret []byte, username, credential string, verify func(string) bool, ttl time.Duration) *Manager {
	h := sha256.New()
	h.Write(secret)
	h.Write([]byte{0})
	h.Write([]byte(username))
	h.Write([]byte{0})
	h.Write([]byte(credential))
	return &Manager{username: username, verify: verify, key: h.Sum(nil), ttl: ttl}
}

// Enabled 是否启用登录
func (m *Manager) Enabled() bool {
	return m != nil && m.verify != nil
}

// Username 返回管理员用户名
func (m *Manager) Username() string {
	return m.username
}

// TTL 返回会话有效期
func (m *Manager) TTL() time.Duration {
	return m.ttl
}

// CheckCredentials 以常量时间比较用户名，并校验密码
func (m *Manager) CheckCredentials(username, password string) bool {
	if !m.Enabled() {
		return false
	}
	userOK := subtle.ConstantTimeCompare([]byte(username), []byte(m.username)) == 1
	passOK := m.verify(password)
	return userOK && passOK
}

// Issue 签发会话凭证，格式为 base64(payload).base64(hmac)，payload 为 "v1|用户名|过期时间戳"
func (m *Manager) Issue(now time.Time) (string, time.Time) {
	expires := now.Add(m.ttl)
	payload := fmt.Sprintf("v1|%s|%d", m.username, expires.Unix())
	enc := base64.RawURLEncoding
	return enc.EncodeToString([]byte(payload)) + "." + enc.EncodeToString(m.sign(payload)), expires
}

// Verify 校验会话凭证的签名、用户名与有效期
func (m *Manager) Verify(token string, now time.Time) bool {
	if !m.Enabled() || token == "" {
		return false
	}
	payloadPart, sigPart, ok := strings.Cut(token, ".")
	if !ok {
		return false
	}

	enc := base64.RawURLEncoding
	payload, err := enc.DecodeString(payloadPart)
	if err != nil {
		return false
	}
	sig, err := enc.DecodeString(sigPart)
	if err != nil || !hmac.Equal(sig, m.sign(string(payload))) {
		return false
	}

	fields := strings.Split(string(payload), "|")
	if len(fields) != 3 || fields[0] != "v1" || fields[1] != m.username {
		return false
	}
	exp, err := strconv.ParseInt(fields[2], 10, 64)
	return err == nil && now.Unix() < exp
}

func (m *Manager) sign(payload string) []byte {
	mac := hmac.New(sha256.New, m.key)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}
