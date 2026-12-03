package strm

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/konghanghang/openlist-strm/internal/alist"
)

type fakeAlist struct {
	files []alist.FileItem
	err   error
}

func (f *fakeAlist) Ping(context.Context) error { return nil }

func (f *fakeAlist) ListFilesRecursive(context.Context, string, []string, bool) ([]alist.FileItem, error) {
	return f.files, f.err
}

func (f *fakeAlist) GetFileURL(_ context.Context, p string) (string, error) {
	return "http://x" + p, nil
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestGenerateFullKeepsTargetWhenListFails(t *testing.T) {
	target := t.TempDir()
	old := filepath.Join(target, "a", "movie.strm")
	writeFile(t, old)

	g := NewGenerator(&fakeAlist{err: errors.New("alist down")})
	_, err := g.Generate(context.Background(), GenerateOptions{
		SourcePath: "/media", TargetPath: target, Mode: "full", STRMMode: "alist_path",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !exists(old) {
		t.Fatal("existing STRM must survive a failed listing")
	}
}

func TestGenerateFullRemovesOnlyStaleSTRM(t *testing.T) {
	target := t.TempDir()
	keep := filepath.Join(target, "a", "keep.strm")
	stale := filepath.Join(target, "b", "gone.strm")
	nfo := filepath.Join(target, "a", "keep.nfo")
	for _, p := range []string{keep, stale, nfo} {
		writeFile(t, p)
	}

	g := NewGenerator(&fakeAlist{files: []alist.FileItem{{Name: "keep.mkv", Path: "/media/a/keep.mkv"}}})
	res, err := g.Generate(context.Background(), GenerateOptions{
		SourcePath: "/media", TargetPath: target, Mode: "full", STRMMode: "alist_path",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesCreated != 1 || res.FilesDeleted != 1 {
		t.Fatalf("created=%d deleted=%d, want 1/1", res.FilesCreated, res.FilesDeleted)
	}
	if exists(stale) || exists(filepath.Dir(stale)) {
		t.Fatal("stale STRM and its empty dir should be removed")
	}
	if !exists(keep) || !exists(nfo) {
		t.Fatal("current STRM and non-STRM files must be kept")
	}
}

func TestGenerateIncrementalKeepsStaleSTRM(t *testing.T) {
	target := t.TempDir()
	stale := filepath.Join(target, "gone.strm")
	writeFile(t, stale)

	g := NewGenerator(&fakeAlist{})
	res, err := g.Generate(context.Background(), GenerateOptions{
		SourcePath: "/media", TargetPath: target, Mode: "incremental", STRMMode: "alist_path",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesDeleted != 0 || !exists(stale) {
		t.Fatal("incremental mode must not delete files")
	}
}
