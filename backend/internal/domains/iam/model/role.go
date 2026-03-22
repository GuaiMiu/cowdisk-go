package model

import "time"

import "backend/internal/pkg/dbname"

// Role 表示一个可分配给用户的角色。
type Role struct {
	ID             uint64    `gorm:"primaryKey"`
	Name           string    `gorm:"size:64;not null;uniqueIndex"`
	PermissionChar string    `gorm:"column:permission_char;size:128;not null;default:''"`
	Status         int8      `gorm:"not null;default:1;index"`
	Description    string    `gorm:"size:255;not null;default:''"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt      time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (Role) TableName() string {
	return dbname.Table("roles")
}

