package storage

import (
	"time"
)

// File represents a file record in database
type File struct {
	ID         uint      `gorm:"primarykey"`
	Path       string    `gorm:"uniqueIndex;not null"`
	Size       int64     `gorm:"not null"`
	ModifiedAt time.Time `gorm:"not null"`
	Hash       string    `gorm:"index"`
	STRMPath   string    `gorm:"index"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Task represents a task execution record
type Task struct {
	ID              uint   `gorm:"primarykey"`
	TaskID          string `gorm:"uniqueIndex;not null"`
	ConfigName      string `gorm:"index"`
	Mode            string // incremental or full
	Status          string `gorm:"index"` // running, completed, failed
	FilesCreated    int
	FilesDeleted    int
	FilesSkipped    int
	FilesDownloaded int    // 直接下载到本地的文件数
	Errors          string `gorm:"type:text"`
	StartedAt       time.Time
	CompletedAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Mapping represents a path mapping configuration (all-in-one)
type Mapping struct {
	ID                 uint   `gorm:"primarykey"`
	Name               string `gorm:"uniqueIndex;not null"`                // 配置名称
	Source             string `gorm:"not null"`                            // Alist 源路径
	Target             string `gorm:"not null"`                            // STRM 目标路径
	Extensions         string `gorm:"default:mp4,mkv,avi"`                 // 媒体扩展名，逗号分隔
	DownloadExtensions string `gorm:"default:"`                            // 直接下载到本地的扩展名，逗号分隔，为空则不下载
	Concurrent         int    `gorm:"default:10"`                          // 并发数
	Mode               string `gorm:"default:incremental"`                 // incremental or full
	STRMMode           string `gorm:"column:strm_mode;default:alist_path"` // alist_path or http_url
	ForceRefresh       bool   `gorm:"default:false"`                       // 是否强制刷新 Alist 缓存
	CleanStale         bool   `gorm:"default:false"`                       // 增量模式是否清理源端已不存在的文件
	Enabled            bool   `gorm:"default:true"`                        // 是否启用
	CronExpr           string `gorm:"default:"`                            // Cron 表达式，为空则不启用定时
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// User represents a user account
type User struct {
	ID           uint   `gorm:"primarykey"`
	Username     string `gorm:"uniqueIndex;not null"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"default:user"` // admin or user
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Setting 存储需要跨重启保持的系统级键值，如会话签名密钥
type Setting struct {
	Key       string `gorm:"primarykey"`
	Value     string `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName specifies custom table names
func (File) TableName() string {
	return "files"
}

func (Task) TableName() string {
	return "tasks"
}

func (Mapping) TableName() string {
	return "mappings"
}

func (User) TableName() string {
	return "users"
}

func (Setting) TableName() string {
	return "settings"
}
