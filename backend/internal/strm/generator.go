package strm

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/konghanghang/openlist-strm/internal/alist"
	"github.com/konghanghang/openlist-strm/internal/contextkeys"
)

// AlistClient is an interface for Alist operations
type AlistClient interface {
	Ping(ctx context.Context) error
	ListFilesRecursive(ctx context.Context, dirPath string, extensions []string, refresh bool) ([]alist.FileItem, error)
	GetFileURL(ctx context.Context, filePath string) (string, error)
	DownloadFile(ctx context.Context, filePath string, w io.Writer) error
}

// Generator generates STRM files
type Generator struct {
	alistClient AlistClient
}

// NewGenerator creates a new STRM generator
func NewGenerator(alistClient AlistClient) *Generator {
	return &Generator{
		alistClient: alistClient,
	}
}

// GenerateOptions represents options for generating STRM files
type GenerateOptions struct {
	SourcePath         string
	TargetPath         string
	Extensions         []string
	DownloadExtensions []string // 直接下载到本地的扩展名，不生成 STRM
	Concurrent         int      // concurrent for this task
	Mode               string   // incremental or full
	STRMMode           string   // alist_path or http_url
	ForceRefresh       bool     // force refresh Alist cache
	CleanStale         bool     // 增量模式也清理源端已不存在的文件
}

// GenerateResult represents the result of generation
type GenerateResult struct {
	FilesCreated    int
	FilesDeleted    int
	FilesSkipped    int
	FilesDownloaded int
	Errors          []error
}

// Generate generates STRM files for a directory
func (g *Generator) Generate(ctx context.Context, opts GenerateOptions) (*GenerateResult, error) {
	// Extract trace ID from context if available
	traceID := getTraceID(ctx)

	result := &GenerateResult{
		Errors: []error{},
	}

	// Create target directory if not exists
	if err := os.MkdirAll(opts.TargetPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create target directory: %w", err)
	}

	// 先完成 Alist 扫描，扫描失败时不改动目标目录
	refreshMsg := ""
	if opts.ForceRefresh {
		refreshMsg = " (force refresh)"
	}
	log.Printf("[TraceID: %s] Scanning source directory: %s%s, download_extensions=%v",
		traceID, opts.SourcePath, refreshMsg, opts.DownloadExtensions)
	scanExts := append(append([]string{}, opts.Extensions...), opts.DownloadExtensions...)
	files, err := g.alistClient.ListFilesRecursive(ctx, opts.SourcePath, scanExts, opts.ForceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	// 下载类文件不参与同名去重，否则 movie.nfo 会与 movie.mkv 互相挤掉
	mediaFiles, downloadFiles := splitByExtensions(files, opts.DownloadExtensions)
	log.Printf("[TraceID: %s] Found %d media files and %d download files", traceID, len(mediaFiles), len(downloadFiles))

	mediaFiles = deduplicateFilesByPriority(mediaFiles, traceID)
	log.Printf("[TraceID: %s] After deduplication: %d media files to process", traceID, len(mediaFiles))

	jobs := make([]job, 0, len(mediaFiles)+len(downloadFiles))
	for _, f := range mediaFiles {
		jobs = append(jobs, job{file: f, localPath: strmPathFor(f, opts)})
	}
	for _, f := range downloadFiles {
		jobs = append(jobs, job{file: f, localPath: localPathFor(f, opts), download: true})
	}

	g.runJobs(ctx, jobs, opts, result, traceID)

	if err := ctx.Err(); err != nil {
		return result, err
	}

	// 删除源端已不存在的 .strm 与下载类文件，其他本地文件保留
	if g.shouldClean(opts, len(files), traceID) {
		expected := make(map[string]struct{}, len(jobs))
		for _, j := range jobs {
			expected[j.localPath] = struct{}{}
		}
		cleanExts := extensionSet(append([]string{"strm"}, opts.DownloadExtensions...))
		deleted, err := removeStale(opts.TargetPath, expected, cleanExts)
		result.FilesDeleted = deleted
		if err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("failed to remove stale files: %w", err))
		}
		log.Printf("[TraceID: %s] Cleanup (mode=%s): removed %d stale files under %s", traceID, opts.Mode, deleted, opts.TargetPath)
	}

	return result, nil
}

// shouldClean full 模式总是清理；增量模式需开启 CleanStale，且扫描结果为空时跳过，防止列表异常时误删整个目录
func (g *Generator) shouldClean(opts GenerateOptions, scanned int, traceID string) bool {
	if opts.Mode == "full" {
		return true
	}
	if !opts.CleanStale {
		return false
	}
	if scanned == 0 {
		log.Printf("[TraceID: %s] Incremental cleanup skipped: scan returned 0 files", traceID)
		return false
	}
	return true
}

// job 表示一个待处理的源文件：生成 STRM 或直接下载
type job struct {
	file      alist.FileItem
	localPath string
	download  bool
}

// runJobs 按并发上限执行任务并汇总结果；ctx 取消后不再派发新任务
func (g *Generator) runJobs(ctx context.Context, jobs []job, opts GenerateOptions, result *GenerateResult, traceID string) {
	concurrent := opts.Concurrent
	if concurrent <= 0 {
		concurrent = 10
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrent)
	mu := &sync.Mutex{}

	for _, j := range jobs {
		if ctx.Err() != nil {
			break
		}

		wg.Add(1)
		sem <- struct{}{}

		go func(j job) {
			defer wg.Done()
			defer func() { <-sem }()

			var done bool
			var err error
			if j.download {
				done, err = g.downloadFile(ctx, j, opts)
			} else {
				done, err = g.generateSTRMFile(ctx, j.file, opts)
			}

			mu.Lock()
			defer mu.Unlock()
			switch {
			case err != nil:
				result.Errors = append(result.Errors, err)
				log.Printf("[TraceID: %s] ❌ ERROR: %s -> %v", traceID, j.file.Path, err)
			case done && j.download:
				result.FilesDownloaded++
				log.Printf("[TraceID: %s] ⬇️  DOWNLOADED: %s", traceID, j.file.Path)
			case done:
				result.FilesCreated++
				log.Printf("[TraceID: %s] ✅ CREATED: %s", traceID, j.file.Path)
			default:
				result.FilesSkipped++
				log.Printf("[TraceID: %s] ⏭️  SKIPPED: %s (already exists)", traceID, j.file.Path)
			}
		}(j)
	}

	wg.Wait()
}

// strmPathFor 计算源文件对应的本地 STRM 路径
func strmPathFor(file alist.FileItem, opts GenerateOptions) string {
	return changeExtension(localPathFor(file, opts), ".strm")
}

// localPathFor 计算源文件在目标目录下的同名路径
func localPathFor(file alist.FileItem, opts GenerateOptions) string {
	relPath := strings.TrimPrefix(file.Path, opts.SourcePath)
	relPath = strings.TrimPrefix(relPath, "/")
	return filepath.Join(opts.TargetPath, relPath)
}

// splitByExtensions 按扩展名把文件分为媒体文件与下载文件
func splitByExtensions(files []alist.FileItem, downloadExts []string) (media, download []alist.FileItem) {
	set := extensionSet(downloadExts)
	for _, f := range files {
		if _, ok := set[extOf(f.Path)]; ok {
			download = append(download, f)
		} else {
			media = append(media, f)
		}
	}
	return media, download
}

// extensionSet 构造不带点、小写的扩展名集合
func extensionSet(exts []string) map[string]struct{} {
	set := make(map[string]struct{}, len(exts))
	for _, e := range exts {
		set[strings.ToLower(strings.TrimLeft(e, "."))] = struct{}{}
	}
	return set
}

// extOf 返回不带点、小写的扩展名
func extOf(path string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

// downloadFile 下载单个文件，先写临时文件再改名，避免中断后留下不完整文件被增量模式跳过
func (g *Generator) downloadFile(ctx context.Context, j job, opts GenerateOptions) (bool, error) {
	if opts.Mode == "incremental" {
		if _, err := os.Stat(j.localPath); err == nil {
			return false, nil
		}
	}

	dir := filepath.Dir(j.localPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return false, fmt.Errorf("failed to create temp file in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if err := g.alistClient.DownloadFile(ctx, j.file.Path, tmp); err != nil {
		_ = tmp.Close()
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, fmt.Errorf("failed to write %s: %w", j.localPath, err)
	}
	if err := os.Chmod(tmpPath, 0644); err != nil {
		return false, fmt.Errorf("failed to chmod %s: %w", j.localPath, err)
	}
	if err := os.Rename(tmpPath, j.localPath); err != nil {
		return false, fmt.Errorf("failed to move download to %s: %w", j.localPath, err)
	}
	return true, nil
}

// generateSTRMFile generates a single STRM file
// Returns (created, error) where created is true if a new file was created
func (g *Generator) generateSTRMFile(ctx context.Context, file alist.FileItem, opts GenerateOptions) (bool, error) {
	strmPath := strmPathFor(file, opts)

	// Create parent directory
	parentDir := filepath.Dir(strmPath)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return false, fmt.Errorf("failed to create directory %s: %w", parentDir, err)
	}

	// Check if STRM file already exists (for incremental mode)
	if opts.Mode == "incremental" {
		if _, err := os.Stat(strmPath); err == nil {
			// File exists, skip
			return false, nil
		}
	}

	// Determine STRM file content based on mode
	var strmContent string
	if opts.STRMMode == "alist_path" {
		// MediaWarp mode: write Alist path
		strmContent = file.Path
	} else {
		// Direct URL mode: get actual file URL
		fileURL, err := g.alistClient.GetFileURL(ctx, file.Path)
		if err != nil {
			return false, fmt.Errorf("failed to get URL for %s: %w", file.Path, err)
		}
		strmContent = fileURL
	}

	// Write STRM file
	if err := os.WriteFile(strmPath, []byte(strmContent), 0644); err != nil {
		return false, fmt.Errorf("failed to write STRM file %s: %w", strmPath, err)
	}

	return true, nil
}

// removeStale 删除 dir 下扩展名属于 exts、且不在 expected 中的文件，并清理因此变空的子目录
func removeStale(dir string, expected map[string]struct{}, exts map[string]struct{}) (int, error) {
	deleted := 0
	var dirs []string

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != dir {
				dirs = append(dirs, path)
			}
			return nil
		}
		if _, ok := exts[extOf(path)]; !ok {
			return nil
		}
		if _, ok := expected[path]; ok {
			return nil
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		deleted++
		return nil
	})

	// 逆序删除，子目录先于父目录；非空目录删除失败直接忽略
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Remove(dirs[i])
	}

	return deleted, err
}

// changeExtension changes the file extension
func changeExtension(filePath, newExt string) string {
	ext := filepath.Ext(filePath)
	return filePath[:len(filePath)-len(ext)] + newExt
}

// getTraceID extracts trace ID from context, returns "unknown" if not found
func getTraceID(ctx context.Context) string {
	// Get trace ID from context using proper key
	if traceID := ctx.Value(contextkeys.TraceIDKey); traceID != nil {
		if taskID, ok := traceID.(string); ok && len(taskID) >= 8 {
			return taskID[:8]
		}
	}
	return "unknown"
}

// getExtensionPriority returns the priority of a file extension (lower is better)
func getExtensionPriority(ext string) int {
	// Priority map: lower number = higher priority
	priorities := map[string]int{
		".mkv":  1,  // Best quality, supports multiple audio/subtitle tracks
		".mp4":  2,  // Good compatibility
		".avi":  3,  // Older format
		".mov":  4,  // Apple format
		".wmv":  5,  // Windows format
		".flv":  6,  // Flash video
		".m4v":  7,  // iTunes video
		".mpg":  8,  // MPEG
		".mpeg": 9,  // MPEG
		".3gp":  10, // Mobile format
		".webm": 11, // Web format
	}

	if priority, ok := priorities[strings.ToLower(ext)]; ok {
		return priority
	}
	return 999 // Unknown formats get lowest priority
}

// deduplicateFilesByPriority removes duplicate files (same name, different extension)
// keeping only the one with highest priority
func deduplicateFilesByPriority(files []alist.FileItem, traceID string) []alist.FileItem {
	if len(files) == 0 {
		return files
	}

	// Group files by base name (without extension)
	fileMap := make(map[string][]alist.FileItem)

	for _, file := range files {
		// Get base name without extension
		ext := filepath.Ext(file.Path)
		baseName := strings.TrimSuffix(file.Path, ext)

		fileMap[baseName] = append(fileMap[baseName], file)
	}

	// Select the best file for each base name
	result := make([]alist.FileItem, 0, len(fileMap))
	duplicateCount := 0

	for baseName, group := range fileMap {
		if len(group) == 1 {
			// No duplicates, just add it
			result = append(result, group[0])
		} else {
			// Multiple files with same base name, select by priority
			duplicateCount += len(group) - 1

			bestFile := group[0]
			bestPriority := getExtensionPriority(filepath.Ext(bestFile.Path))

			// Log duplicate files
			var extensions []string
			for _, f := range group {
				extensions = append(extensions, filepath.Ext(f.Path))
			}
			log.Printf("[TraceID: %s] 🔍 DUPLICATE: %s has multiple formats: %v",
				traceID, filepath.Base(baseName), extensions)

			for i := 1; i < len(group); i++ {
				currentPriority := getExtensionPriority(filepath.Ext(group[i].Path))
				if currentPriority < bestPriority {
					bestFile = group[i]
					bestPriority = currentPriority
				}
			}

			log.Printf("[TraceID: %s] ✅ SELECTED: %s (priority: %d)",
				traceID, filepath.Base(bestFile.Path), bestPriority)

			result = append(result, bestFile)
		}
	}

	if duplicateCount > 0 {
		log.Printf("[TraceID: %s] Removed %d duplicate files based on priority", traceID, duplicateCount)
	}

	return result
}
