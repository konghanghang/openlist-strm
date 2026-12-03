package scheduler

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"

	"github.com/konghanghang/openlist-strm/internal/alist"
	"github.com/konghanghang/openlist-strm/internal/config"
	"github.com/konghanghang/openlist-strm/internal/contextkeys"
	"github.com/konghanghang/openlist-strm/internal/notification"
	"github.com/konghanghang/openlist-strm/internal/storage"
	"github.com/konghanghang/openlist-strm/internal/strm"
)

// Scheduler manages task scheduling and execution
type Scheduler struct {
	cfg         *config.Config
	alistClient *alist.Client
	generator   *strm.Generator
	db          *storage.DB
	cron        *cron.Cron
	cronJobs    map[uint]cron.EntryID // mapping ID -> cron entry ID
	mu          sync.RWMutex          // protect cronJobs map
	notifier    *notification.MediaServerNotifier
	running     map[string]struct{} // 正在执行的映射名
	runningMu   sync.Mutex
}

// New creates a new scheduler
func New(cfg *config.Config, alistClient *alist.Client, generator *strm.Generator, db *storage.DB) *Scheduler {
	return &Scheduler{
		cfg:         cfg,
		alistClient: alistClient,
		generator:   generator,
		db:          db,
		cron:        cron.New(cron.WithSeconds()), // Support second-level cron expressions
		cronJobs:    make(map[uint]cron.EntryID),
		notifier:    notification.NewMediaServerNotifier(&cfg.MediaServer),
		running:     make(map[string]struct{}),
	}
}

// Start starts the scheduler
func (s *Scheduler) Start() error {
	// 上次进程退出时仍在运行的任务不会再完成，启动时统一标记为失败
	if n, err := s.db.FailRunningTasks("interrupted: service restarted"); err != nil {
		log.Printf("[Scheduler] WARNING: Failed to mark interrupted tasks: %v", err)
	} else if n > 0 {
		log.Printf("[Scheduler] Marked %d interrupted running tasks as failed", n)
	}

	// Load all mappings with cron expressions and register them
	mappings, err := s.db.ListMappings()
	if err != nil {
		return fmt.Errorf("failed to list mappings: %w", err)
	}

	log.Printf("[Scheduler] Loading mappings from database, found %d total mappings", len(mappings))

	registeredCount := 0
	for _, mapping := range mappings {
		log.Printf("[Scheduler] Processing mapping: name=%s, enabled=%v, cron_expr=%s",
			mapping.Name, mapping.Enabled, mapping.CronExpr)

		if mapping.Enabled && mapping.CronExpr != "" {
			if err := s.AddCronJob(mapping.ID, mapping.Name, mapping.CronExpr); err != nil {
				log.Printf("[Scheduler] ERROR: Failed to add cron job for mapping %s: %v", mapping.Name, err)
			} else {
				registeredCount++
			}
		} else {
			if !mapping.Enabled {
				log.Printf("[Scheduler] Skipping mapping %s: disabled", mapping.Name)
			} else if mapping.CronExpr == "" {
				log.Printf("[Scheduler] Skipping mapping %s: no cron expression", mapping.Name)
			}
		}
	}

	s.cron.Start()
	log.Printf("[Scheduler] Scheduler started successfully with %d cron jobs registered", registeredCount)

	// Log all registered cron jobs with their next execution times
	// Note: We need to get the times after cron.Start() for accurate Next values
	if registeredCount > 0 {
		log.Printf("[Scheduler] Active cron jobs:")
		s.mu.RLock()
		for id, entryID := range s.cronJobs {
			entry := s.cron.Entry(entryID)
			if !entry.Next.IsZero() {
				log.Printf("[Scheduler]   - Mapping ID %d: Next run at %s", id, entry.Next.Format("2006-01-02 15:04:05"))
			} else {
				log.Printf("[Scheduler]   - Mapping ID %d: Next run time not yet calculated", id)
			}
		}
		s.mu.RUnlock()
	}

	return nil
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	if s.cron != nil {
		s.cron.Stop()
		log.Println("Scheduler stopped")
	}
}

// RunAll runs all enabled mappings (from database)
// 每个映射使用独立 task_id，ctx 中的 ID 仅作为批次标识写日志；mode 非空时覆盖映射自身模式
func (s *Scheduler) RunAll(ctx context.Context, mode string) error {
	mappings, err := s.db.ListEnabledMappings()
	if err != nil {
		return fmt.Errorf("failed to list mappings: %w", err)
	}

	batchID := getTraceID(ctx)
	log.Printf("[Batch: %s] Running %d enabled mappings, mode_override=%q", batchID, len(mappings), mode)

	for _, mapping := range mappings {
		taskID := uuid.New().String()
		mappingCtx := context.WithValue(ctx, contextkeys.TraceIDKey, taskID)
		log.Printf("[Batch: %s] Dispatch mapping=%s task_id=%s", batchID, mapping.Name, taskID)

		if err := s.RunMapping(mappingCtx, toMappingConfig(mapping, mode)); err != nil {
			log.Printf("[Batch: %s] Failed to run mapping %s: %v", batchID, mapping.Name, err)
		}
	}
	return nil
}

// RunMapping runs a single mapping
func (s *Scheduler) RunMapping(ctx context.Context, mapping config.MappingConfig) error {
	// Get trace ID from context or generate new one
	// Get or generate task ID from context
	var taskID string
	if ctxTaskID, ok := ctx.Value(contextkeys.TraceIDKey).(string); ok && len(ctxTaskID) >= 8 {
		taskID = ctxTaskID
	} else {
		taskID = uuid.New().String()
		// Put the generated task ID back into context
		ctx = context.WithValue(ctx, contextkeys.TraceIDKey, taskID)
	}
	traceID := taskID[:8] // Use first 8 chars as short trace ID

	// 同一映射不允许并发执行，避免 full 模式互相删除文件
	if !s.tryAcquire(mapping.Name) {
		log.Printf("[TraceID: %s] Mapping %s is already running, skip", traceID, mapping.Name)
		return fmt.Errorf("[TraceID: %s] mapping %s is already running", traceID, mapping.Name)
	}
	defer s.release(mapping.Name)

	// Create task record
	task := &storage.Task{
		TaskID:     taskID,
		ConfigName: mapping.Name,
		Mode:       mapping.Mode,
		Status:     "running",
		StartedAt:  time.Now(),
	}
	if err := s.db.CreateTask(task); err != nil {
		return fmt.Errorf("[TraceID: %s] failed to create task: %w", traceID, err)
	}

	log.Printf("[TraceID: %s] Task started: mapping=%s, mode=%s, source=%s, target=%s",
		traceID, mapping.Name, mapping.Mode, mapping.Source, mapping.Target)

	// Generate STRM files (context now contains trace_id)
	result, err := s.generator.Generate(ctx, strm.GenerateOptions{
		SourcePath:         mapping.Source,
		TargetPath:         mapping.Target,
		Extensions:         mapping.Extensions,
		DownloadExtensions: mapping.DownloadExtensions,
		Concurrent:         mapping.Concurrent,
		Mode:               mapping.Mode,
		STRMMode:           mapping.STRMMode,
		ForceRefresh:       mapping.ForceRefresh,
		CleanStale:         mapping.CleanStale,
	})

	// Update task record
	now := time.Now()
	task.CompletedAt = &now
	duration := now.Sub(task.StartedAt)

	if err != nil {
		task.Status = "failed"
		task.Errors = err.Error()
		if updateErr := s.db.UpdateTask(task); updateErr != nil {
			log.Printf("[TraceID: %s] WARNING: Failed to update task record: %v", traceID, updateErr)
		}
		log.Printf("[TraceID: %s] Task FAILED: error=%v, duration=%v", traceID, err, duration)
		return fmt.Errorf("[TraceID: %s] generation failed: %w", traceID, err)
	}

	task.Status = "completed"
	task.FilesCreated = result.FilesCreated
	task.FilesDeleted = result.FilesDeleted
	task.FilesSkipped = result.FilesSkipped
	task.FilesDownloaded = result.FilesDownloaded

	if len(result.Errors) > 0 {
		errMsg := ""
		for _, e := range result.Errors {
			errMsg += e.Error() + "; "
		}
		task.Errors = errMsg
		log.Printf("[TraceID: %s] Task completed with %d errors", traceID, len(result.Errors))
	}

	if err := s.db.UpdateTask(task); err != nil {
		log.Printf("[TraceID: %s] WARNING: Failed to update task record: %v", traceID, err)
	}

	log.Printf("[TraceID: %s] Task COMPLETED: created=%d, downloaded=%d, deleted=%d, skipped=%d, errors=%d, duration=%v",
		traceID, result.FilesCreated, result.FilesDownloaded, result.FilesDeleted, result.FilesSkipped, len(result.Errors), duration)

	// 通知媒体服务器扫描库
	if result.FilesCreated > 0 || result.FilesDeleted > 0 || result.FilesDownloaded > 0 {
		log.Printf("[TraceID: %s] Notifying media server to scan library (target: %s)", traceID, mapping.Target)
		if err := s.notifier.NotifyLibraryScan(ctx, mapping.Target); err != nil {
			log.Printf("[TraceID: %s] WARNING: Failed to notify media server: %v", traceID, err)
			// 不影响任务完成状态，仅记录日志
		}
	} else {
		log.Printf("[TraceID: %s] No files created, downloaded or deleted, skipping media server notification", traceID)
	}

	return nil
}

// RunMappingByName runs a mapping by name (from database); mode 非空时覆盖映射自身模式
func (s *Scheduler) RunMappingByName(ctx context.Context, name, mode string) error {
	mapping, err := s.db.GetMappingByName(name)
	if err != nil {
		return fmt.Errorf("mapping not found: %s", name)
	}

	return s.RunMapping(ctx, toMappingConfig(mapping, mode))
}

// toMappingConfig 把数据库映射转换为执行配置
func toMappingConfig(mapping *storage.Mapping, mode string) config.MappingConfig {
	extensions := config.NormalizeExtensions(strings.Split(mapping.Extensions, ","))
	downloadExtensions := config.NormalizeExtensions(strings.Split(mapping.DownloadExtensions, ","))

	if mode == "" {
		mode = mapping.Mode
	}

	return config.MappingConfig{
		Name:               mapping.Name,
		Source:             mapping.Source,
		Target:             mapping.Target,
		Extensions:         extensions,
		DownloadExtensions: downloadExtensions,
		Concurrent:         mapping.Concurrent,
		Mode:               mode,
		STRMMode:           mapping.STRMMode,
		ForceRefresh:       mapping.ForceRefresh,
		CleanStale:         mapping.CleanStale,
		Enabled:            mapping.Enabled,
	}
}

// getTraceID 取 ctx 中 task_id 的前 8 位作为短 trace id
func getTraceID(ctx context.Context) string {
	if id, ok := ctx.Value(contextkeys.TraceIDKey).(string); ok && len(id) >= 8 {
		return id[:8]
	}
	return "unknown"
}

// tryAcquire 标记映射为运行中；同一映射已在运行时返回 false
func (s *Scheduler) tryAcquire(name string) bool {
	s.runningMu.Lock()
	defer s.runningMu.Unlock()
	if _, ok := s.running[name]; ok {
		return false
	}
	s.running[name] = struct{}{}
	return true
}

func (s *Scheduler) release(name string) {
	s.runningMu.Lock()
	defer s.runningMu.Unlock()
	delete(s.running, name)
}

// GetTaskStatus gets task status by task ID
func (s *Scheduler) GetTaskStatus(taskID string) (*storage.Task, error) {
	return s.db.GetTaskByID(taskID)
}

// AddCronJob adds a cron job for a mapping
func (s *Scheduler) AddCronJob(mappingID uint, mappingName, cronExpr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("[Scheduler] AddCronJob called: mappingID=%d, name=%s, expr=%s", mappingID, mappingName, cronExpr)

	// Remove existing job if any
	if entryID, exists := s.cronJobs[mappingID]; exists {
		log.Printf("[Scheduler] Removing existing cron job for mapping ID %d", mappingID)
		s.cron.Remove(entryID)
		delete(s.cronJobs, mappingID)
	}

	// Add new cron job
	entryID, err := s.cron.AddFunc(cronExpr, func() {
		startTime := time.Now()
		log.Printf("[Scheduler] ========== Cron job TRIGGERED: mapping=%s (ID: %d) ==========", mappingName, mappingID)

		// RunMappingByName will create its own TraceID and log with it
		if err := s.RunMappingByName(context.Background(), mappingName, ""); err != nil {
			log.Printf("[Scheduler] Scheduled task FAILED for mapping %s: %v", mappingName, err)
		} else {
			duration := time.Since(startTime)
			log.Printf("[Scheduler] Scheduled task COMPLETED for mapping %s, duration: %v", mappingName, duration)
		}
		log.Printf("[Scheduler] ========== Cron job FINISHED: mapping=%s (ID: %d) ==========", mappingName, mappingID)
	})
	if err != nil {
		log.Printf("[Scheduler] ERROR: Failed to create cron job for mapping %s: %v", mappingName, err)
		return fmt.Errorf("failed to add cron job: %w", err)
	}

	s.cronJobs[mappingID] = entryID

	// 计算下次执行时间，仅支持 6 字段（含秒）表达式
	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(cronExpr)
	if err != nil {
		log.Printf("[Scheduler] WARNING: Failed to parse cron expression for next time calculation: %v", err)
		log.Printf("[Scheduler] Cron job REGISTERED successfully: mapping=%s (ID: %d), expr=%s",
			mappingName, mappingID, cronExpr)
	} else {
		nextTime := schedule.Next(time.Now())
		log.Printf("[Scheduler] Cron job REGISTERED successfully: mapping=%s (ID: %d), expr=%s, next_run=%s",
			mappingName, mappingID, cronExpr, nextTime.Format("2006-01-02 15:04:05"))
	}

	return nil
}

// RemoveCronJob removes a cron job for a mapping
func (s *Scheduler) RemoveCronJob(mappingID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("[Scheduler] RemoveCronJob called for mapping ID: %d", mappingID)

	if entryID, exists := s.cronJobs[mappingID]; exists {
		s.cron.Remove(entryID)
		delete(s.cronJobs, mappingID)
		log.Printf("[Scheduler] Cron job REMOVED successfully for mapping ID: %d", mappingID)
	} else {
		log.Printf("[Scheduler] No cron job found for mapping ID: %d, skipping removal", mappingID)
	}
}

// UpdateCronJob updates a cron job for a mapping
func (s *Scheduler) UpdateCronJob(mappingID uint, mappingName, cronExpr string, enabled bool) error {
	log.Printf("[Scheduler] UpdateCronJob called: mappingID=%d, name=%s, expr=%s, enabled=%v",
		mappingID, mappingName, cronExpr, enabled)

	// If disabled or no cron expression, remove the job
	if !enabled || cronExpr == "" {
		if !enabled {
			log.Printf("[Scheduler] Mapping %s is disabled, removing cron job", mappingName)
		} else {
			log.Printf("[Scheduler] Mapping %s has empty cron expression, removing cron job", mappingName)
		}
		s.RemoveCronJob(mappingID)
		return nil
	}

	// Otherwise, add/update the job
	log.Printf("[Scheduler] Updating cron job for mapping %s", mappingName)
	return s.AddCronJob(mappingID, mappingName, cronExpr)
}

// NotifyMediaServer sends a manual notification to media server
func (s *Scheduler) NotifyMediaServer(ctx context.Context, strmPath string) error {
	return s.notifier.NotifyLibraryScan(ctx, strmPath)
}
