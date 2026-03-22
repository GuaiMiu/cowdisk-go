package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

const (
	AuthFactorTypeEmail = "email"
	AuthFactorTypeTOTP  = "totp"
)

// UserAuthFactor 保存用户启用的认证因子共性信息。
type UserAuthFactor struct {
	ID          string     `gorm:"type:char(26);primaryKey"`
	UserID      uint64     `gorm:"uniqueIndex:udx_user_factor_type;not null;comment:user id"`
	Type        string     `gorm:"column:type;size:32;uniqueIndex:udx_user_factor_type;not null;comment:factor type"`
	Enabled     bool       `gorm:"column:enabled;not null;default:false;comment:factor enabled"`
	ConfirmedAt *time.Time `gorm:"column:confirmed_at;comment:factor confirmed time"`
	CreatedAt   time.Time  `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (UserAuthFactor) TableName() string {
	return dbname.Table("user_auth_factors")
}

