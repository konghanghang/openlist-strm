package auth

import (
	"testing"
	"time"
)

func TestSessionIssueAndVerify(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	m := NewManager([]byte("secret"), "admin", "pw", time.Hour)

	token, _ := m.Issue(now)
	if !m.Verify(token, now.Add(30*time.Minute)) {
		t.Fatal("fresh token should verify")
	}
	if m.Verify(token, now.Add(2*time.Hour)) {
		t.Fatal("expired token must not verify")
	}
	if m.Verify(token+"x", now) {
		t.Fatal("tampered token must not verify")
	}
	if NewManager([]byte("secret"), "admin", "changed", time.Hour).Verify(token, now) {
		t.Fatal("password change must invalidate existing sessions")
	}
	if NewManager([]byte("other"), "admin", "pw", time.Hour).Verify(token, now) {
		t.Fatal("different secret must not verify")
	}
}

func TestEnabledAndCredentials(t *testing.T) {
	if NewManager(nil, "admin", "", time.Hour).Enabled() {
		t.Fatal("empty password disables login")
	}
	var nilManager *Manager
	if nilManager.Enabled() {
		t.Fatal("nil manager is disabled")
	}
	m := NewManager(nil, "admin", "pw", time.Hour)
	if !m.CheckCredentials("admin", "pw") || m.CheckCredentials("admin", "bad") || m.CheckCredentials("root", "pw") {
		t.Fatal("credential check mismatch")
	}
}

func TestGeneratedPasswordHash(t *testing.T) {
	pw, err := GeneratePassword()
	if err != nil || len(pw) != generatedPasswordLength {
		t.Fatalf("password = %q, err = %v", pw, err)
	}
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(pw, hash) || VerifyPassword(pw+"x", hash) || VerifyPassword(pw, "garbage") {
		t.Fatal("hash verification mismatch")
	}

	m := NewManagerWithHash([]byte("secret"), "admin", hash, time.Hour)
	if !m.Enabled() || !m.UsesGeneratedPassword() || !m.CheckCredentials("admin", pw) || m.CheckCredentials("admin", "wrong") {
		t.Fatal("hash-based manager credential check mismatch")
	}
	if Disabled().Enabled() || Disabled().CheckCredentials("", "") {
		t.Fatal("disabled manager must reject everything")
	}
}
