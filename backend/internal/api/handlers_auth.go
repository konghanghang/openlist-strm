package api

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/konghanghang/openlist-strm/internal/auth"
)

// loginFailureDelay 登录失败后的固定延迟，降低暴力破解速度
var loginFailureDelay = time.Second

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthStatusResponse 登录状态响应
type AuthStatusResponse struct {
	AuthEnabled   bool   `json:"auth_enabled"`
	Authenticated bool   `json:"authenticated"`
	Username      string `json:"username,omitempty"`
	// GeneratedPassword 是否使用自动生成的初始密码（密码只在服务启动日志中打印）
	GeneratedPassword bool `json:"generated_password,omitempty"`
}

// handleLogin 校验管理员账号密码并下发会话 Cookie
func (s *Server) handleLogin(c *gin.Context) {
	if !s.auth.Enabled() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "login is not enabled"})
		return
	}

	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password are required"})
		return
	}

	if !s.auth.CheckCredentials(req.Username, req.Password) {
		log.Printf("[Auth] Login FAILED: username=%s, client=%s", req.Username, c.ClientIP())
		time.Sleep(loginFailureDelay)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	token, expires := s.auth.Issue(s.now())
	s.setSessionCookie(c, token, int(time.Until(expires).Seconds()))
	log.Printf("[Auth] Login succeeded: username=%s, client=%s", req.Username, c.ClientIP())

	c.JSON(http.StatusOK, AuthStatusResponse{AuthEnabled: true, Authenticated: true, Username: s.auth.Username()})
}

// handleLogout 清除会话 Cookie
func (s *Server) handleLogout(c *gin.Context) {
	s.setSessionCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

// handleAuthStatus 返回是否启用登录以及当前请求是否已登录
func (s *Server) handleAuthStatus(c *gin.Context) {
	resp := AuthStatusResponse{AuthEnabled: s.auth.Enabled(), GeneratedPassword: s.auth.UsesGeneratedPassword()}
	if s.hasValidSession(c) {
		resp.Authenticated = true
		resp.Username = s.auth.Username()
	}
	c.JSON(http.StatusOK, resp)
}

// setSessionCookie 写入 HttpOnly、SameSite=Lax 的会话 Cookie；HTTPS（含反向代理）下附加 Secure
func (s *Server) setSessionCookie(c *gin.Context, value string, maxAge int) {
	secure := c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https"
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(auth.CookieName, value, maxAge, "/", "", secure, true)
}
