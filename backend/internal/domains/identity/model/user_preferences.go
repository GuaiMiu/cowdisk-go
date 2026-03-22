package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

const (
	DefaultPreferenceTimezone    = "Asia/Shanghai"
	DefaultPreferenceListDensity = "comfortable"
	DefaultPreferenceHome        = "dashboard"
)

// UserPreferences 保存用户可自主修改的偏好配置。
type UserPreferences struct {
	UserID      uint64    `gorm:"primaryKey;comment:user id"`
	Timezone    string    `gorm:"column:timezone;size:64;not null;default:Asia/Shanghai;comment:user timezone"`
	ListDensity string    `gorm:"column:list_density;size:32;not null;default:comfortable;comment:list density"`
	DefaultHome string    `gorm:"column:default_home;size:64;not null;default:dashboard;comment:default home route"`
	CreatedAt   time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (UserPreferences) TableName() string {
	return dbname.Table("user_preferences")
}

