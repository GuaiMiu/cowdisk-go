package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

const (
	DefaultUploadConfigID                     = uint64(1)
	DefaultMaxFileSizeMB                int64 = 1024
	DefaultChunkSizeMB                  int64 = 8
	DefaultChunkThresholdMB             int64 = 32
	DefaultUploadConcurrency            int32 = 3
	DefaultUploadSessionTTLMinutes      int32 = 1440
	DefaultIncompleteUploadCleanupHours int32 = 72
	DefaultBatchUploadFileLimit         int32 = 100
)

// UploadConfig 保存网盘上传链路的体积、分片和续传控制策略。
type UploadConfig struct {
	ID                           uint64    `gorm:"primaryKey;comment:singleton id"`
	MaxFileSizeMB                int64     `gorm:"column:max_file_size_mb;not null;default:1024;comment:max file size in MB"`
	ChunkSizeMB                  int64     `gorm:"column:chunk_size_mb;not null;default:8;comment:upload chunk size in MB"`
	ChunkThresholdMB             int64     `gorm:"column:chunk_threshold_mb;not null;default:32;comment:chunk upload threshold in MB"`
	EnableResumeUpload           bool      `gorm:"column:enable_resume_upload;not null;default:true;comment:allow resume upload"`
	UserUploadConcurrency        int32     `gorm:"column:user_upload_concurrency;not null;default:3;comment:max upload concurrency per user"`
	AllowedFileTypes             string    `gorm:"column:allowed_file_types;type:text;not null;default:'';comment:comma separated allowed file types"`
	BlockedFileTypes             string    `gorm:"column:blocked_file_types;type:text;not null;default:'';comment:comma separated blocked file types"`
	NameConflictPolicy           string    `gorm:"column:name_conflict_policy;size:32;not null;default:rename;comment:name conflict policy"`
	EnableInstantUpload          bool      `gorm:"column:enable_instant_upload;not null;default:true;comment:allow instant upload by hash"`
	UploadSessionTTLMinutes      int32     `gorm:"column:upload_session_ttl_minutes;not null;default:1440;comment:upload session ttl in minutes"`
	IncompleteUploadCleanupHours int32     `gorm:"column:incomplete_upload_cleanup_hours;not null;default:72;comment:cleanup incomplete upload after hours"`
	BatchUploadFileLimit         int32     `gorm:"column:batch_upload_file_limit;not null;default:100;comment:max files per batch upload"`
	UpdatedBy                    uint64    `gorm:"column:updated_by;not null;default:0;comment:last operator id"`
	CreatedAt                    time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt                    time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (UploadConfig) TableName() string {
	return dbname.Table("system_upload_configs")
}
