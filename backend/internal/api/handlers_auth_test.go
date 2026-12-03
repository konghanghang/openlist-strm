package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/konghanghang/openlist-strm/internal/auth"
	"github.com/konghanghang/openlist-strm/internal/config"
)

func newAuthTestRouter(apiToken, password string) (*gin.Engine, *Server) {
	gin.SetMode(gin.TestMode)
	loginFailureDelay = 0

	s := &Server{
		cfg:  &config.Config{API: config.APIConfig{Token: apiToken}},
		auth: auth.NewManager([]byte("secret"), "admin", password, time.Hour),
		now:  time.Now,
	}
	r := gin.New()
	authGroup := r.Group("/api/auth")
	authGroup.POST("/login", s.handleLogin)
	authGroup.POST("/logout", s.handleLogout)
	authGroup.GET("/status", s.handleAuthStatus)

	api := r.Group("/api")
	api.Use(s.tokenAuthMiddleware())
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{}) }
	api.GET("/configs", ok)
	api.POST("/webhook", ok)
	return r, s
}

func doReq(r *gin.Engine, method, path string, body interface{}, setup func(*http.Request)) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if setup != nil {
		setup(req)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func withSession(s *Server) func(*http.Request) {
	token, _ := s.auth.Issue(time.Now())
	return func(req *http.Request) {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
	}
}

func TestAuthMatrix(t *testing.T) {
	withToken := func(req *http.Request) { req.Header.Set("X-API-Token", "tok") }

	cases := []struct {
		name     string
		apiToken string
		password string
		method   string
		path     string
		setup    func(s *Server) func(*http.Request)
		want     int
	}{
		{"login off, no token: open", "", "", "GET", "/api/configs", nil, 200},
		{"login on, no token: configs need login", "", "pw", "GET", "/api/configs", nil, 401},
		{"login on, no token: webhook stays open", "", "pw", "POST", "/api/webhook", nil, 200},
		{"login on, no token: session passes", "", "pw", "GET", "/api/configs", withSession, 200},
		{"login on, token set: token passes", "tok", "pw", "GET", "/api/configs", func(*Server) func(*http.Request) { return withToken }, 200},
		{"login on, token set: session passes", "tok", "pw", "GET", "/api/configs", withSession, 200},
		{"login on, token set: webhook needs token", "tok", "pw", "POST", "/api/webhook", nil, 401},
		{"login off, token set: token required", "tok", "", "GET", "/api/configs", nil, 401},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, s := newAuthTestRouter(tc.apiToken, tc.password)
			var setup func(*http.Request)
			if tc.setup != nil {
				setup = tc.setup(s)
			}
			if w := doReq(r, tc.method, tc.path, nil, setup); w.Code != tc.want {
				t.Errorf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestLoginFlow(t *testing.T) {
	r, _ := newAuthTestRouter("", "pw")

	if w := doReq(r, "POST", "/api/auth/login", LoginRequest{Username: "admin", Password: "bad"}, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d", w.Code)
	}

	w := doReq(r, "POST", "/api/auth/login", LoginRequest{Username: "admin", Password: "pw"}, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("login status = %d", w.Code)
	}
	var session *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.CookieName {
			session = c
		}
	}
	if session == nil || !session.HttpOnly || session.Value == "" {
		t.Fatalf("session cookie = %+v", session)
	}

	addCookie := func(req *http.Request) { req.AddCookie(session) }
	w = doReq(r, "GET", "/api/auth/status", nil, addCookie)
	var status AuthStatusResponse
	_ = json.Unmarshal(w.Body.Bytes(), &status)
	if !status.AuthEnabled || !status.Authenticated || status.Username != "admin" {
		t.Fatalf("status = %+v", status)
	}
	if w := doReq(r, "GET", "/api/configs", nil, addCookie); w.Code != http.StatusOK {
		t.Fatalf("configs with session status = %d", w.Code)
	}

	w = doReq(r, "POST", "/api/auth/logout", nil, addCookie)
	cleared := false
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.CookieName && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("logout must clear session cookie")
	}
}

func TestLoginDisabled(t *testing.T) {
	r, _ := newAuthTestRouter("", "")
	if w := doReq(r, "POST", "/api/auth/login", LoginRequest{Username: "admin", Password: "x"}, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	w := doReq(r, "GET", "/api/auth/status", nil, nil)
	var status AuthStatusResponse
	_ = json.Unmarshal(w.Body.Bytes(), &status)
	if status.AuthEnabled || status.Authenticated {
		t.Fatalf("status = %+v", status)
	}
}
