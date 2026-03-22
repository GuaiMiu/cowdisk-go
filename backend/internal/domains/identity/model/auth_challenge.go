package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

// AuthChallenge 保存登录第一阶段通过后的待验证挑战。
type AuthChallenge struct {
	ID         string     `gorm:"type:char(26);primaryKey"`
	UserID     uint64     `gorm:"index;not null"`
	Purpose    string     `gorm:"type:varchar(32);index;not null"`
	Provider   string     `gorm:"type:varchar(32);index;not null"`
	TokenHash  string     `gorm:"type:char(64);uniqueIndex;not null"`
	Status     string     `gorm:"type:varchar(16);index;not null;default:'pending'"`
	ExpiresAt  time.Time  `gorm:"index;not null"`
	VerifiedAt *time.Time `gorm:"index"`
	MetaJSON   string     `gorm:"column:meta_json;type:text;not null;default:''"`
	CreatedAt  time.Time  `gorm:"not null;autoCreateTime"`
	UpdatedAt  time.Time  `gorm:"not null;autoUpdateTime"`
}

func (AuthChallenge) TableName() string {
	return dbname.Table("auth_challenges")
}

