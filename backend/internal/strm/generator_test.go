package strm

import (
	"context"
	"errors"
	"io"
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

func (f *fakeAlist) DownloadFile(_ context.Context, p string, w io.Writer) error {
	_, err := io.WriteString(w, "content:"+p)
	return err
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

func TestGenerateDownloadsFilesWithoutDedup(t *testing.T) {
	target := t.TempDir()
	existing := filepath.Join(target, "a", "poster.jpg")
	writeFile(t, existing)

	g := NewGenerator(&fakeAlist{files: []alist.FileItem{
		{Name: "movie.mkv", Path: "/media/a/movie.mkv"},
		{Name: "movie.nfo", Path: "/media/a/movie.nfo"},
		{Name: "poster.jpg", Path: "/media/a/poster.jpg"},
	}})
	res, err := g.Generate(context.Background(), GenerateOptions{
		SourcePath: "/media", TargetPath: target, Mode: "incremental", STRMMode: "alist_path",
		Extensions: []string{"mkv"}, DownloadExtensions: []string{"nfo", "jpg"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesCreated != 1 || res.FilesDownloaded != 1 || res.FilesSkipped != 1 {
		t.Fatalf("created=%d downloaded=%d skipped=%d, want 1/1/1", res.FilesCreated, res.FilesDownloaded, res.FilesSkipped)
	}
	data, err := os.ReadFile(filepath.Join(target, "a", "movie.nfo"))
	if err != nil || string(data) != "content:/media/a/movie.nfo" {
		t.Fatalf("nfo content = %q, err = %v", data, err)
	}
	if !exists(filepath.Join(target, "a", "movie.strm")) {
		t.Fatal("media STRM must still be generated next to same-name nfo")
	}
}

func TestGenerateFullRemovesStaleDownloads(t *testing.T) {
	target := t.TempDir()
	staleNfo := filepath.Join(target, "old.nfo")
	other := filepath.Join(target, "keep.txt")
	for _, p := range []string{staleNfo, other} {
		writeFile(t, p)
	}

	g := NewGenerator(&fakeAlist{files: []alist.FileItem{{Name: "new.nfo", Path: "/media/new.nfo"}}})
	res, err := g.Generate(context.Background(), GenerateOptions{
		SourcePath: "/media", TargetPath: target, Mode: "full", STRMMode: "alist_path",
		Extensions: []string{"mkv"}, DownloadExtensions: []string{"nfo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesDownloaded != 1 || res.FilesDeleted != 1 {
		t.Fatalf("downloaded=%d deleted=%d, want 1/1", res.FilesDownloaded, res.FilesDeleted)
	}
	if exists(staleNfo) || !exists(other) || !exists(filepath.Join(target, "new.nfo")) {
		t.Fatal("only stale download-extension files should be removed")
	}
}

func TestGenerateIncrementalCleanStale(t *testing.T) {
	target := t.TempDir()
	keep := filepath.Join(target, "keep.strm")
	stale := filepath.Join(target, "gone.strm")
	for _, p := range []string{keep, stale} {
		writeFile(t, p)
	}

	g := NewGenerator(&fakeAlist{files: []alist.FileItem{{Name: "keep.mkv", Path: "/media/keep.mkv"}}})
	res, err := g.Generate(context.Background(), GenerateOptions{
		SourcePath: "/media", TargetPath: target, Mode: "incremental", STRMMode: "alist_path", CleanStale: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesDeleted != 1 || res.FilesSkipped != 1 || exists(stale) || !exists(keep) {
		t.Fatalf("deleted=%d skipped=%d, want stale removed and existing kept", res.FilesDeleted, res.FilesSkipped)
	}
}

func TestGenerateIncrementalCleanStaleSkipsEmptyScan(t *testing.T) {
	target := t.TempDir()
	old := filepath.Join(target, "movie.strm")
	writeFile(t, old)

	g := NewGenerator(&fakeAlist{})
	res, err := g.Generate(context.Background(), GenerateOptions{
		SourcePath: "/media", TargetPath: target, Mode: "incremental", STRMMode: "alist_path", CleanStale: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesDeleted != 0 || !exists(old) {
		t.Fatal("empty scan must not trigger incremental cleanup")
	}
}
