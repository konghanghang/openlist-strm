package storage

import (
	"path/filepath"
	"testing"
)

func TestGetOrCreateSettingPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := New(path)
	if err != nil {
		t.Fatal(err)
	}

	calls := 0
	gen := func() (string, error) { calls++; return "generated", nil }
	first, err := db.GetOrCreateSetting("k", gen)
	if err != nil || first != "generated" {
		t.Fatalf("first = %q, err = %v", first, err)
	}
	_ = db.Close()

	db, err = New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	second, err := db.GetOrCreateSetting("k", func() (string, error) { return "other", nil })
	if err != nil || second != "generated" || calls != 1 {
		t.Fatalf("second = %q, calls = %d, err = %v", second, calls, err)
	}
}
