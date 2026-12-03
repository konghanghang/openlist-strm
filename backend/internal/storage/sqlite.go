package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// DB wraps gorm.DB
type DB struct {
	*gorm.DB
}

// New creates a new database connection
func New(dbPath string) (*DB, error) {
	// Create database directory if not exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Open database
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&File{}, &Task{}, &Mapping{}, &User{}, &Setting{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &DB{DB: db}, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// CreateFile creates a new file record
func (db *DB) CreateFile(file *File) error {
	return db.DB.Create(file).Error
}

// UpdateFile updates a file record
func (db *DB) UpdateFile(file *File) error {
	return db.DB.Save(file).Error
}

// GetFileByPath gets a file by path
func (db *DB) GetFileByPath(path string) (*File, error) {
	var file File
	err := db.DB.Where("path = ?", path).First(&file).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// DeleteFileByPath deletes a file by path
func (db *DB) DeleteFileByPath(path string) error {
	return db.DB.Where("path = ?", path).Delete(&File{}).Error
}

// ListFiles lists all files
func (db *DB) ListFiles(limit, offset int) ([]*File, error) {
	var files []*File
	err := db.DB.Limit(limit).Offset(offset).Find(&files).Error
	return files, err
}

// CreateTask creates a new task record
func (db *DB) CreateTask(task *Task) error {
	return db.DB.Create(task).Error
}

// UpdateTask updates a task record
func (db *DB) UpdateTask(task *Task) error {
	return db.DB.Save(task).Error
}

// GetTaskByID gets a task by task ID
func (db *DB) GetTaskByID(taskID string) (*Task, error) {
	var task Task
	err := db.DB.Where("task_id = ?", taskID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// ListTasks lists tasks with pagination
func (db *DB) ListTasks(limit, offset int) ([]*Task, error) {
	var tasks []*Task
	err := db.DB.Order("created_at DESC").Limit(limit).Offset(offset).Find(&tasks).Error
	return tasks, err
}

// CountTasks counts total number of tasks
func (db *DB) CountTasks() (int64, error) {
	var count int64
	err := db.DB.Model(&Task{}).Count(&count).Error
	return count, err
}

// RecentTasksByConfig 返回指定映射最近 limit 条任务，按开始时间倒序
func (db *DB) RecentTasksByConfig(configName string, limit int) ([]*Task, error) {
	var tasks []*Task
	err := db.DB.Where("config_name = ?", configName).Order("created_at DESC").Limit(limit).Find(&tasks).Error
	return tasks, err
}

// GetTasksByStatus gets tasks by status
func (db *DB) GetTasksByStatus(status string, limit int) ([]*Task, error) {
	var tasks []*Task
	err := db.DB.Where("status = ?", status).Order("created_at DESC").Limit(limit).Find(&tasks).Error
	return tasks, err
}

// FailRunningTasks 把仍处于 running 的任务标记为 failed，返回受影响行数
func (db *DB) FailRunningTasks(reason string) (int64, error) {
	res := db.DB.Model(&Task{}).Where("status = ?", "running").Updates(map[string]interface{}{
		"status":       "failed",
		"errors":       reason,
		"completed_at": time.Now(),
	})
	return res.RowsAffected, res.Error
}

// GetOrCreateSetting 读取键值；不存在时用 gen 生成并写入，并发首次写入以先写入者为准
func (db *DB) GetOrCreateSetting(key string, gen func() (string, error)) (string, error) {
	var setting Setting
	err := db.DB.Where("key = ?", key).First(&setting).Error
	if err == nil {
		return setting.Value, nil
	}
	if err != gorm.ErrRecordNotFound {
		return "", err
	}

	value, err := gen()
	if err != nil {
		return "", err
	}
	if err := db.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&Setting{Key: key, Value: value}).Error; err != nil {
		return "", err
	}
	if err := db.DB.Where("key = ?", key).First(&setting).Error; err != nil {
		return "", err
	}
	return setting.Value, nil
}

// CreateUser creates a new user
func (db *DB) CreateUser(user *User) error {
	return db.DB.Create(user).Error
}

// GetUserByUsername gets a user by username
func (db *DB) GetUserByUsername(username string) (*User, error) {
	var user User
	err := db.DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates a user
func (db *DB) UpdateUser(user *User) error {
	return db.DB.Save(user).Error
}

// CreateMapping creates a new mapping configuration
// GORM 插入时会跳过带 default 标签的零值字段，Enabled=false 会被写成默认的 true，并把 true 回填到结构体；
// 因此先记下原值，插入后显式回写
func (db *DB) CreateMapping(mapping *Mapping) error {
	enabled := mapping.Enabled
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(mapping).Error; err != nil {
			return err
		}
		if !enabled {
			mapping.Enabled = false
			return tx.Model(mapping).Update("enabled", false).Error
		}
		return nil
	})
}

// UpdateMapping updates a mapping configuration
func (db *DB) UpdateMapping(mapping *Mapping) error {
	return db.DB.Save(mapping).Error
}

// GetMappingByID gets a mapping by ID
func (db *DB) GetMappingByID(id uint) (*Mapping, error) {
	var mapping Mapping
	err := db.DB.First(&mapping, id).Error
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}

// GetMappingByName gets a mapping by name
func (db *DB) GetMappingByName(name string) (*Mapping, error) {
	var mapping Mapping
	err := db.DB.Where("name = ?", name).First(&mapping).Error
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}

// ListMappings lists all mapping configurations
func (db *DB) ListMappings() ([]*Mapping, error) {
	var mappings []*Mapping
	err := db.DB.Order("created_at ASC").Find(&mappings).Error
	return mappings, err
}

// ListEnabledMappings lists all enabled mapping configurations
func (db *DB) ListEnabledMappings() ([]*Mapping, error) {
	var mappings []*Mapping
	err := db.DB.Where("enabled = ?", true).Order("created_at ASC").Find(&mappings).Error
	return mappings, err
}

// DeleteMapping deletes a mapping by ID
func (db *DB) DeleteMapping(id uint) error {
	return db.DB.Delete(&Mapping{}, id).Error
}

// UpsertMapping creates or updates a mapping by name
func (db *DB) UpsertMapping(mapping *Mapping) error {
	var existing Mapping
	err := db.DB.Where("name = ?", mapping.Name).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return db.CreateMapping(mapping)
	}
	if err != nil {
		return err
	}
	// Update existing
	mapping.ID = existing.ID
	return db.DB.Save(mapping).Error
}
