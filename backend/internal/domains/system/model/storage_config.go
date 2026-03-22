package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

const (
	DefaultStorageConfigID            = uint64(1)
	DefaultStorageDriver              = "local"
	DefaultStorageQuotaGB             = int64(10)
	DefaultRecycleRetentionDays int32 = 30
)

// StorageConfig 保存系统级存储策略，固定只维护一条生效记录。
type StorageConfig struct {
	ID                   uint64    `gorm:"primaryKey;comment:singleton id"`
	DefaultDriver        string    `gorm:"column:default_driver;size:32;not null;default:local;comment:default storage driver"`
	DefaultQuotaGB       int64     `gorm:"column:default_quota_gb;not null;default:10;comment:default user quota in GB"`
	RecycleRetentionDays int32     `gorm:"column:recycle_retention_days;not null;default:30;comment:recycle retention days"`
	EnableAutoCleanup    bool      `gorm:"column:enable_auto_cleanup;not null;default:true;comment:auto cleanup expired recycle items"`
	UpdatedBy            uint64    `gorm:"column:updated_by;not null;default:0;comment:last operator id"`
	CreatedAt            time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt            time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (StorageConfig) TableName() string {
	return dbname.Table("system_storage_configs")
}
