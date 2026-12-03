package scheduler

import (
	"context"
	"io"
	"path/filepath"
	"testing"

	"github.com/konghanghang/openlist-strm/internal/alist"
	"github.com/konghanghang/openlist-strm/internal/config"
	"github.com/konghanghang/openlist-strm/internal/contextkeys"
	"github.com/konghanghang/openlist-strm/internal/storage"
	"github.com/konghanghang/openlist-strm/internal/strm"
)

type emptyAlist struct{}

func (emptyAlist) Ping(context.Context) error { return nil }
func (emptyAlist) ListFilesRecursive(context.Context, string, []string, bool) ([]alist.FileItem, error) {
	return nil, nil
}
func (emptyAlist) GetFileURL(context.Context, string) (string, error)    { return "", nil }
func (emptyAlist) DownloadFile(context.Context, string, io.Writer) error { return nil }

func TestRunAllCreatesTaskPerMappingWithModeOverride(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.New(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	for _, name := range []string{"m1", "m2"} {
		if err := db.CreateMapping(&storage.Mapping{
			Name: name, Source: "/" + name, Target: filepath.Join(dir, name),
			Extensions: "mkv", Mode: "incremental", STRMMode: "alist_path", Enabled: true,
		}); err != nil {
			t.Fatal(err)
		}
	}

	s := New(&config.Config{}, nil, strm.NewGenerator(emptyAlist{}), db)
	ctx := context.WithValue(context.Background(), contextkeys.TraceIDKey, "batch-0000-id")
	if err := s.RunAll(ctx, "full"); err != nil {
		t.Fatal(err)
	}

	tasks, err := db.ListTasks(10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 {
		t.Fatalf("tasks = %d, want 2", len(tasks))
	}
	for _, task := range tasks {
		if task.Status != "completed" || task.Mode != "full" {
			t.Errorf("task %s: status=%s mode=%s, want completed/full", task.ConfigName, task.Status, task.Mode)
		}
	}
}

func TestRunAllWithoutModeKeepsMappingMode(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.New(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	for name, mode := range map[string]string{"inc": "incremental", "full": "full"} {
		if err := db.CreateMapping(&storage.Mapping{
			Name: name, Source: "/" + name, Target: filepath.Join(dir, name),
			Extensions: "mkv", Mode: mode, STRMMode: "alist_path", Enabled: true,
		}); err != nil {
			t.Fatal(err)
		}
	}

	s := New(&config.Config{}, nil, strm.NewGenerator(emptyAlist{}), db)
	if err := s.RunAll(context.Background(), ""); err != nil {
		t.Fatal(err)
	}

	tasks, err := db.ListTasks(10, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range tasks {
		want := map[string]string{"inc": "incremental", "full": "full"}[task.ConfigName]
		if task.Mode != want {
			t.Errorf("task %s mode = %s, want %s", task.ConfigName, task.Mode, want)
		}
	}
}
