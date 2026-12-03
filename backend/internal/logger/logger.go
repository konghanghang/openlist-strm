package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/konghanghang/openlist-strm/internal/config"
)

var (
	// Default loggers
	Info  *log.Logger
	Warn  *log.Logger
	Error *log.Logger
	Debug *log.Logger

	fileWriter *lumberjack.Logger
)

// Init initializes the logger
// 配置了 log.file 时按 max_size(MB)/max_backups 轮转；标准库 log 同步输出到相同目标
func Init(cfg *config.LogConfig) error {
	var writers []io.Writer

	// Always log to stdout
	writers = append(writers, os.Stdout)

	// Log to file if configured
	if cfg.File != "" {
		dir := filepath.Dir(cfg.File)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create log directory: %w", err)
		}

		fileWriter = &lumberjack.Logger{
			Filename:   cfg.File,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
		}
		writers = append(writers, fileWriter)
	}

	multiWriter := io.MultiWriter(writers...)

	// 业务包直接使用标准库 log，统一到同一输出
	log.SetOutput(multiWriter)

	// Initialize loggers
	Info = log.New(multiWriter, "[INFO] ", log.Ldate|log.Ltime|log.Lshortfile)
	Warn = log.New(multiWriter, "[WARN] ", log.Ldate|log.Ltime|log.Lshortfile)
	Error = log.New(multiWriter, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile)
	Debug = log.New(multiWriter, "[DEBUG] ", log.Ldate|log.Ltime|log.Lshortfile)

	// Set log level
	if cfg.Level != "debug" {
		Debug.SetOutput(io.Discard)
	}

	return nil
}

// Close closes any open log files
func Close() {
	if fileWriter != nil {
		_ = fileWriter.Close()
	}
}
