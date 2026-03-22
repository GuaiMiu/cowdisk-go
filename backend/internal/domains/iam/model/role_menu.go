package model

import "time"

import "backend/internal/pkg/dbname"

// RoleMenu 记录角色可访问的权限节点。
type RoleMenu struct {
	RoleID    uint64    `gorm:"primaryKey;autoIncrement:false"`
	MenuID    uint64    `gorm:"primaryKey;autoIncrement:false"`
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime"`
}

func (RoleMenu) TableName() string {
	return dbname.Table("role_menus")
}

