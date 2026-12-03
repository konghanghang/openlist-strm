package api

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// tokenAuthMiddleware validates API token
// 支持 X-API-Token、Authorization 原值以及 Authorization: Bearer <token>
func (s *Server) tokenAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("X-API-Token")
		if token == "" {
			token = c.GetHeader("Authorization")
		}

		if !s.tokenMatches(token) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or missing API token",
			})
			c.Abort()
			return
		}

		c.Next()
	}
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
