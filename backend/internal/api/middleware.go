package api

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/konghanghang/openlist-strm/internal/auth"
)

// tokenAuthMiddleware 统一校验 /api 访问权限：
//   - 有效登录会话直接放行
//   - 配置了 api.token 时，Token 正确放行，否则拒绝
//   - 未配置 api.token：未启用登录时全部放行；启用登录时仅 /api/webhook 免鉴权，保证外部 Webhook 集成不中断
func (s *Server) tokenAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s.authorized(c) {
			c.Next()
			return
		}

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid or missing API token",
		})
		c.Abort()
	}
}

func (s *Server) authorized(c *gin.Context) bool {
	if s.hasValidSession(c) {
		return true
	}

	if s.cfg.API.Token != "" {
		token := c.GetHeader("X-API-Token")
		if token == "" {
			token = c.GetHeader("Authorization")
		}
		return s.tokenMatches(token)
	}

	if !s.auth.Enabled() {
		return true
	}
	return c.FullPath() == "/api/webhook"
}

// hasValidSession 检查请求是否携带有效的登录会话 Cookie
func (s *Server) hasValidSession(c *gin.Context) bool {
	if !s.auth.Enabled() {
		return false
	}
	cookie, err := c.Cookie(auth.CookieName)
	return err == nil && s.auth.Verify(cookie, s.now())
}

// tokenMatches 以常量时间比较请求 Token，Bearer 前缀可选
func (s *Server) tokenMatches(token string) bool {
	if token == "" {
		return false
	}
	want := []byte(s.cfg.API.Token)
	if subtle.ConstantTimeCompare([]byte(token), want) == 1 {
		return true
	}
	bare, ok := strings.CutPrefix(token, "Bearer ")
	return ok && subtle.ConstantTimeCompare([]byte(bare), want) == 1
}
