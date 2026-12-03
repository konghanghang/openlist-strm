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

func TestCreateMappingKeepsDisabled(t *testing.T) {
	db, err := New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	off := &Mapping{Name: "off", Source: "/s", Target: "/t", Extensions: "mkv", Enabled: false}
	on := &Mapping{Name: "on", Source: "/s", Target: "/t", Extensions: "mkv", Enabled: true}
	for _, m := range []*Mapping{off, on} {
		if err := db.CreateMapping(m); err != nil {
			t.Fatal(err)
		}
	}

	got, err := db.GetMappingByName("off")
	if err != nil || got.Enabled {
		t.Fatalf("disabled mapping stored as enabled=%v, err=%v", got.Enabled, err)
	}
	got, err = db.GetMappingByName("on")
	if err != nil || !got.Enabled {
		t.Fatalf("enabled mapping stored as enabled=%v, err=%v", got.Enabled, err)
	}
}
