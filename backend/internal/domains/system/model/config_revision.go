package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

// ConfigRevision 记录系统配置模块级变更，便于审计与追踪。
type ConfigRevision struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement;comment:revision id"`
	Module     string    `gorm:"column:module;size:32;not null;index;comment:config module"`
	BeforeData string    `gorm:"column:before_data;type:text;not null;comment:json before snapshot"`
	AfterData  string    `gorm:"column:after_data;type:text;not null;comment:json after snapshot"`
	OperatorID uint64    `gorm:"column:operator_id;not null;index;comment:operator user id"`
	CreatedAt  time.Time `gorm:"column:created_at;not null;autoCreateTime"`
}

func (ConfigRevision) TableName() string {
	return dbname.Table("system_config_revisions")
}
