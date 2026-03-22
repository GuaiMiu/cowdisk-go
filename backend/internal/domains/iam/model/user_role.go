package model

import "time"

import "backend/internal/pkg/dbname"

// UserRole 记录用户和角色的绑定关系。
type UserRole struct {
	UserID    uint64    `gorm:"primaryKey;autoIncrement:false"`
	RoleID    uint64    `gorm:"primaryKey;autoIncrement:false"`
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime"`
}

func (UserRole) TableName() string {
	return dbname.Table("user_roles")
}

