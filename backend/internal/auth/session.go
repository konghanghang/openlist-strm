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
	password string
	key      []byte
	ttl      time.Duration
}

// NewManager 创建会话管理器；签名密钥由持久化 secret 与账号密码共同派生，修改密码后旧会话自动失效
func NewManager(secret []byte, username, password string, ttl time.Duration) *Manager {
	h := sha256.New()
	h.Write(secret)
	h.Write([]byte{0})
	h.Write([]byte(username))
	h.Write([]byte{0})
	h.Write([]byte(password))
	return &Manager{username: username, password: password, key: h.Sum(nil), ttl: ttl}
}

// Enabled 账号与密码均非空时启用登录
func (m *Manager) Enabled() bool {
	return m != nil && m.username != "" && m.password != ""
}

// Username 返回管理员用户名
func (m *Manager) Username() string {
	return m.username
}

// TTL 返回会话有效期
func (m *Manager) TTL() time.Duration {
	return m.ttl
}

// CheckCredentials 以常量时间比较用户名与密码
func (m *Manager) CheckCredentials(username, password string) bool {
	userOK := subtle.ConstantTimeCompare([]byte(username), []byte(m.username)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(password), []byte(m.password)) == 1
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
