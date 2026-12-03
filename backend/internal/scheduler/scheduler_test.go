package scheduler

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

// blockingAlist 扫描时阻塞直到 context 取消，模拟长时间运行的任务
type blockingAlist struct{ started chan struct{} }

func (blockingAlist) Ping(context.Context) error { return nil }
func (b blockingAlist) ListFilesRecursive(ctx context.Context, _ string, _ []string, _ bool) ([]alist.FileItem, error) {
	close(b.started)
	<-ctx.Done()
	return nil, ctx.Err()
}
func (blockingAlist) GetFileURL(context.Context, string) (string, error)    { return "", nil }
func (blockingAlist) DownloadFile(context.Context, string, io.Writer) error { return nil }

func TestShutdownCancelsRunningTasksAndRecordsThem(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.New(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.CreateMapping(&storage.Mapping{
		Name: "slow", Source: "/slow", Target: filepath.Join(dir, "slow"),
		Extensions: "mkv", Mode: "incremental", STRMMode: "alist_path", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}

	fake := blockingAlist{started: make(chan struct{})}
	s := New(&config.Config{}, nil, strm.NewGenerator(fake), db)

	ctx := context.WithValue(s.Context(), contextkeys.TraceIDKey, "shutdown-task-0001")
	done := make(chan error, 1)
	go func() { done <- s.RunMappingByName(ctx, "slow", "") }()
	<-fake.started

	s.Shutdown(5 * time.Second)
	if err := <-done; err == nil {
		t.Fatal("running task should fail when shutting down")
	}

	task, err := db.GetTaskByID("shutdown-task-0001")
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != "failed" || task.Errors != "interrupted: service shutting down" || task.CompletedAt == nil {
		t.Fatalf("task = %+v", task)
	}

	if err := s.RunMappingByName(context.Background(), "slow", ""); err == nil || !strings.Contains(err.Error(), "shutting down") {
		t.Fatalf("new task after shutdown err = %v", err)
	}
}
