package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

const (
	// MenuTypeCatalog 表示目录节点。
	MenuTypeCatalog int8 = 1
	// MenuTypePage 表示页面节点。
	MenuTypePage int8 = 2
	// MenuTypeAction 表示按钮或动作权限节点。
	MenuTypeAction int8 = 3
)

// Menu 表示目录、页面、按钮一体化的层级菜单权限节点。
type Menu struct {
	ID             uint64    `gorm:"primaryKey"`
	ParentID       uint64    `gorm:"column:parent_id;not null;default:0;index"`
	Name           string    `gorm:"size:128;not null"`
	Type           int8      `gorm:"not null;default:1;index"`
	RouteName      string    `gorm:"column:route_name;size:128;not null;default:''"`
	RouterPath     string    `gorm:"column:router_path;size:255;not null;default:''"`
	ComponentPath  string    `gorm:"column:component_path;size:255;not null;default:''"`
	Icon           string    `gorm:"size:64;not null;default:''"`
	Redirect       string    `gorm:"size:255;not null;default:''"`
	PermissionChar string    `gorm:"column:permission_char;size:128;index;not null;default:''"`
	Category       string    `gorm:"size:64;not null;default:'';index"`
	Sort           int32     `gorm:"not null;default:0"`
	KeepAlive      bool      `gorm:"column:keep_alive;not null;default:true"`
	Status         int8      `gorm:"not null;default:1;index"`
	Description    string    `gorm:"size:255;not null;default:''"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt      time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (Menu) TableName() string {
	return dbname.Table("menus")
}

