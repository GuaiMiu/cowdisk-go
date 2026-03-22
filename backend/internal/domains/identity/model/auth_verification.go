package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

// AuthVerification 统一保存注册、找回密码和登录二验的短期验证码。
type AuthVerification struct {
	ID         string     `gorm:"type:char(26);primaryKey"`
	UserID     *uint64    `gorm:"index"`
	Target     string     `gorm:"column:target;type:varchar(128);index:idx_auth_verification_target_scene_status,priority:1;not null"`
	Scene      string     `gorm:"type:varchar(32);index:idx_auth_verification_target_scene_status,priority:2;not null"`
	CodeHash   string     `gorm:"type:char(64);not null"`
	Status     string     `gorm:"type:varchar(16);index:idx_auth_verification_target_scene_status,priority:3;not null;default:'pending'"`
	ExpiresAt  time.Time  `gorm:"index;not null"`
	UsedAt     *time.Time `gorm:"index"`
	SendCount  int32      `gorm:"not null;default:1"`
	LastSentAt time.Time  `gorm:"not null"`
	CreatedAt  time.Time  `gorm:"not null;autoCreateTime"`
	UpdatedAt  time.Time  `gorm:"not null;autoUpdateTime"`
}

func (AuthVerification) TableName() string {
	return dbname.Table("auth_verifications")
}

