package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/konghanghang/openlist-strm/internal/alist"
	"github.com/konghanghang/openlist-strm/internal/api"
	"github.com/konghanghang/openlist-strm/internal/auth"
	"github.com/konghanghang/openlist-strm/internal/config"
	"github.com/konghanghang/openlist-strm/internal/logger"
	"github.com/konghanghang/openlist-strm/internal/scheduler"
	"github.com/konghanghang/openlist-strm/internal/storage"
	"github.com/konghanghang/openlist-strm/internal/strm"
	"github.com/konghanghang/openlist-strm/internal/web"
)

var (
	version = "1.0.0"

	configPath = flag.String("config", "", "Path to configuration file")
	showVer    = flag.Bool("version", false, "Show version information")
)

func main() {
	flag.Parse()

	if *showVer {
		fmt.Printf("OpenList-STRM v%s\n", strings.TrimPrefix(version, "v"))
		os.Exit(0)
	}

	// Load configuration
	cfg, resolvedConfigPath, err := config.LoadWithSource(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := logger.Init(&cfg.Log); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Info.Printf("Starting OpenList-STRM v%s", strings.TrimPrefix(version, "v"))
	logger.Info.Printf("Config loaded from: %s", resolvedConfigPath)

	// Initialize database
	db, err := storage.New(cfg.Database.Path)
	if err != nil {
		logger.Error.Printf("Failed to initialize database: %v", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error.Printf("Failed to close database: %v", err)
		}
	}()
	logger.Info.Printf("Database initialized: %s", cfg.Database.Path)

	// Note: Mappings are now managed via Web UI and stored in database only
	// No YAML sync is performed - use Web UI to create your first mapping

	// Create Alist client
	alistClient := alist.NewClient(
		cfg.Alist.URL,
		cfg.Alist.Token,
		cfg.Alist.SignEnabled,
		cfg.Alist.Timeout,
	)
	alistClient.SetDownloadTimeout(cfg.Alist.DownloadTimeout)
	logger.Info.Printf("Alist client created: %s", cfg.Alist.URL)

	// Test Alist connection
	ctx := context.Background()
	if err := alistClient.Ping(ctx); err != nil {
		logger.Warn.Printf("Failed to ping Alist server: %v", err)
	} else {
		logger.Info.Println("Alist server is accessible")
	}

	// Create STRM generator (concurrency is now per-mapping)
	generator := strm.NewGenerator(alistClient)
	logger.Info.Println("STRM generator created")

	// Create and start scheduler
	sched := scheduler.New(cfg, alistClient, generator, db)
	if err := sched.Start(); err != nil {
		logger.Error.Printf("Failed to start scheduler: %v", err)
		os.Exit(1)
	}

	authMgr, err := newAuthManager(cfg, db)
	if err != nil {
		logger.Error.Printf("Failed to initialize auth: %v", err)
		os.Exit(1)
	}

	// Create API server
	apiServer := api.NewServer(cfg, sched, db, version, authMgr)

	// Register Web UI routes
	if cfg.Web.Enabled {
		if err := web.RegisterRoutes(apiServer.GetRouter()); err != nil {
			logger.Error.Printf("Failed to register web routes: %v", err)
		} else {
			logger.Info.Println("Web UI enabled")
		}
	}

	// Start API server in background
	httpServer := &http.Server{Addr: cfg.GetAddr(), Handler: apiServer.GetRouter()}
	go func() {
		logger.Info.Printf("API server starting on %s", cfg.GetAddr())
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error.Printf("API server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Info.Printf("OpenList-STRM is running on http://%s", cfg.GetAddr())
	logger.Info.Println("Press Ctrl+C to exit")
	sig := <-sigChan

	logger.Info.Printf("Received %s, shutting down gracefully...", sig)
	shutdown(httpServer, sched)
	logger.Info.Println("Shutdown complete")
}

// 关闭时序预算：Docker 默认 10 秒后强制结束进程，两段合计需留出余量
const (
	httpShutdownTimeout = 2 * time.Second
	taskShutdownTimeout = 7 * time.Second
)

// shutdown 先停止接收 HTTP 请求，再停止调度并等待进行中的任务写回失败状态；数据库在 main 返回时关闭
func shutdown(httpServer *http.Server, sched *scheduler.Scheduler) {
	ctx, cancel := context.WithTimeout(context.Background(), httpShutdownTimeout)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Warn.Printf("HTTP server shutdown: %v", err)
	}

	sched.Shutdown(taskShutdownTimeout)
}

// sessionTTL Web UI 登录会话有效期
const sessionTTL = 7 * 24 * time.Hour

// newAuthManager 读取或生成会话签名密钥并创建登录管理器，同时输出鉴权相关的启动提示
func newAuthManager(cfg *config.Config, db *storage.DB) (*auth.Manager, error) {
	secret, err := db.GetOrCreateSetting("session_secret", func() (string, error) {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		return hex.EncodeToString(buf), nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to load session secret: %w", err)
	}

	mgr := auth.NewManager([]byte(secret), cfg.Web.Username, cfg.Web.Password, sessionTTL)
	if !mgr.Enabled() {
		logger.Warn.Println("Web UI login is DISABLED (web.username or web.password is empty)")
		return mgr, nil
	}

	logger.Info.Printf("Web UI login enabled for user: %s", cfg.Web.Username)
	if cfg.Web.Password == "admin123" {
		logger.Warn.Println("Web UI is using the default password admin123, please change web.password")
	}
	if cfg.API.Token == "" {
		logger.Warn.Println("api.token is empty: /api/webhook accepts unauthenticated requests, other APIs require login; set api.token for external callers")
	}
	return mgr, nil
}
