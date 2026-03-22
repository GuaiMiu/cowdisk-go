package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

// UserTotpFactor 保存用户当前的 TOTP 因子配置。
type UserTotpFactor struct {
	FactorID  string    `gorm:"type:char(26);primaryKey;comment:auth factor id"`
	Secret    string    `gorm:"column:secret;size:128;not null;default:'';comment:base32 totp secret"`
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (UserTotpFactor) TableName() string {
	return dbname.Table("user_totp_factors")
}

