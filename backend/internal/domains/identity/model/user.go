package model

import (
	"time"

	"backend/internal/pkg/dbname"

	"gorm.io/gorm"
)

// User is the core account table for CowDisk.
type User struct {
	ID                   uint64         `gorm:"primaryKey;autoIncrement;comment:user id"`
	Username             string         `gorm:"size:64;not null;uniqueIndex;comment:login username"`
	Nickname             string         `gorm:"size:64;not null;default:'';comment:display name"`
	Email                string         `gorm:"size:128;not null;uniqueIndex;comment:user email"`
	PasswordHash         string         `gorm:"column:password_hash;size:255;not null;comment:password hash"`
	IsSuperuser          bool           `gorm:"column:is_superuser;not null;default:false;index;comment:is superuser"`
	TotalSpace           int64          `gorm:"column:total_space;not null;default:0;comment:total quota in bytes"`
	UsedSpace            int64          `gorm:"column:used_space;not null;default:0;comment:used quota in bytes"`
	Status               int8           `gorm:"not null;default:1;index;comment:1=active,0=disabled"`
	CreatedBy            uint64         `gorm:"column:created_by;not null;default:0;comment:creator user id"`
	CreatedAt            time.Time      `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedBy            uint64         `gorm:"column:updated_by;not null;default:0;comment:last updater user id"`
	UpdatedAt            time.Time      `gorm:"column:updated_at;not null;autoUpdateTime"`
	LastLoginTime        *time.Time     `gorm:"column:last_login_time;index;comment:last login time"`
	LastLoginIP          string         `gorm:"column:last_login_ip;size:45;not null;default:'';comment:last login ip"`
	EmailVerified        bool           `gorm:"column:email_verified;not null;default:true;comment:is email verified"`
	DeletedAt            gorm.DeletedAt `gorm:"column:deleted_at;index"`
	LoginFailWindowStart *time.Time     `gorm:"column:login_fail_window_start;index;comment:login failure window start"`
	LockedUntil          *time.Time     `gorm:"column:locked_until;index;comment:account lock expiration"`
	LoginErrorCount      int32          `gorm:"column:login_error_count;not null;default:0;comment:consecutive login error count"`
	AvatarPath           string         `gorm:"column:avatar_path;size:255;not null;default:'';comment:user avatar path"`
}

func (User) TableName() string {
	return dbname.Table("users")
}

