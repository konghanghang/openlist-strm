package auth

import (
	"testing"
	"time"
)

type memStore map[string]string

func (m memStore) GetOrCreateSetting(key string, gen func() (string, error)) (string, error) {
	if v, ok := m[key]; ok {
		return v, nil
	}
	v, err := gen()
	if err != nil {
		return "", err
	}
	m[key] = v
	return v, nil
}

func TestSetupGeneratesPasswordOnceWhenNotConfigured(t *testing.T) {
	store := memStore{}
	first, err := Setup(store, Options{Enabled: true, TTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if first.Username != "admin" || first.GeneratedPassword == "" || !first.UsingGenerated {
		t.Fatalf("first = %+v", first)
	}
	if !first.Manager.CheckCredentials("admin", first.GeneratedPassword) {
		t.Fatal("generated password must log in")
	}

	second, err := Setup(store, Options{Enabled: true, TTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if second.GeneratedPassword != "" || !second.UsingGenerated {
		t.Fatalf("second start must reuse stored password: %+v", second)
	}
	if !second.Manager.CheckCredentials("admin", first.GeneratedPassword) {
		t.Fatal("stored password must keep working after restart")
	}
}

func TestSetupConfiguredPasswordAndDisabled(t *testing.T) {
	store := memStore{}
	res, err := Setup(store, Options{Enabled: true, Username: "root", Password: "pw", TTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if res.UsingGenerated || !res.Manager.CheckCredentials("root", "pw") {
		t.Fatalf("configured password result = %+v", res)
	}
	if _, ok := store[generatedPasswordKey]; ok {
		t.Fatal("configured password must not generate one")
	}

	res, err = Setup(store, Options{Enabled: false, Password: "pw"})
	if err != nil || res.Manager.Enabled() {
		t.Fatalf("disabled result = %+v, err = %v", res, err)
	}
}
