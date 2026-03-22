package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

const DefaultSiteDisplayConfigID = uint64(1)

// SiteDisplayConfig 保存站点展示相关的系统配置。
type SiteDisplayConfig struct {
	ID                 uint64    `gorm:"primaryKey;comment:singleton id"`
	SiteName           string    `gorm:"column:site_name;size:128;not null;default:CowDisk;comment:site name"`
	BrowserTitle       string    `gorm:"column:browser_title;size:128;not null;default:CowDisk;comment:browser title"`
	LogoURL            string    `gorm:"column:logo_url;size:255;not null;default:'';comment:brand logo url"`
	FaviconURL         string    `gorm:"column:favicon_url;size:255;not null;default:'';comment:favicon url"`
	CopyrightText      string    `gorm:"column:copyright_text;size:255;not null;default:'';comment:copyright text"`
	FooterExtraText    string    `gorm:"column:footer_extra_text;size:255;not null;default:'';comment:footer extra text"`
	LoginTitle         string    `gorm:"column:login_title;size:128;not null;default:CowDisk Admin;comment:login page title"`
	LoginSubtitle      string    `gorm:"column:login_subtitle;size:255;not null;default:Secure file collaboration workspace;comment:login page subtitle"`
	LoginBackgroundURL string    `gorm:"column:login_background_url;size:255;not null;default:'';comment:login background url"`
	PrimaryColor       string    `gorm:"column:primary_color;size:32;not null;default:#2563eb;comment:brand primary color"`
	UpdatedBy          uint64    `gorm:"column:updated_by;not null;default:0;comment:last operator id"`
	CreatedAt          time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt          time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (SiteDisplayConfig) TableName() string {
	return dbname.Table("system_site_display_configs")
}
