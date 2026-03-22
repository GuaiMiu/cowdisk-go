package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

// Session stores login session state for issued tokens.
type Session struct {
	ID         string     `gorm:"type:char(26);primaryKey"`
	UserID     uint64     `gorm:"index;not null"`
	TokenHash  string     `gorm:"type:char(64);uniqueIndex;not null"`
	DeviceID   string     `gorm:"type:varchar(128);index"`
	UserAgent  string     `gorm:"type:varchar(512)"`
	IP         string     `gorm:"type:varchar(64)"`
	ExpiresAt  time.Time  `gorm:"index;not null"`
	RevokedAt  *time.Time `gorm:"index"`
	CreatedAt  time.Time  `gorm:"not null"`
	LastSeenAt time.Time  `gorm:"index;not null"`
}

func (Session) TableName() string {
	return dbname.Table("sessions")
}

