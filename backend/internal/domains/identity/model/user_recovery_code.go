package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

// UserRecoveryCode 保存 TOTP 备用恢复码的哈希值。
type UserRecoveryCode struct {
	ID        string     `gorm:"type:char(26);primaryKey"`
	FactorID  string     `gorm:"column:factor_id;type:char(26);index;not null"`
	CodeHash  string     `gorm:"column:code_hash;size:64;uniqueIndex;not null"`
	UsedAt    *time.Time `gorm:"column:used_at;index"`
	CreatedAt time.Time  `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt time.Time  `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (UserRecoveryCode) TableName() string {
	return dbname.Table("user_recovery_codes")
}

