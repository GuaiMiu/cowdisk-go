package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	adminmodel "backend/internal/domains/iam/model"
	adminseed "backend/internal/domains/iam/seed"
	identitymodel "backend/internal/domains/identity/model"
	systemmodel "backend/internal/domains/system/model"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Open(driver string, dsn string) (*gorm.DB, error) {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "mysql":
		return gorm.Open(mysql.Open(dsn), &gorm.Config{})
	case "sqlite", "":
		if err := ensureSQLiteDir(dsn); err != nil {
			return nil, err
		}
		return gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	default:
		return nil, fmt.Errorf("unsupported db driver: %s", driver)
	}
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&identitymodel.User{},
		&adminmodel.Menu{},
		&adminmodel.Role{},
		&adminmodel.UserRole{},
		&adminmodel.RoleMenu{},
		&identitymodel.UserAuthFactor{},
		&identitymodel.UserPreferences{},
		&identitymodel.UserTotpFactor{},
		&identitymodel.UserRecoveryCode{},
		&identitymodel.AuthVerification{},
		&identitymodel.AuthChallenge{},
		&identitymodel.Session{},
		&systemmodel.StorageConfig{},
		&systemmodel.SecurityConfig{},
		&systemmodel.UploadConfig{},
		&systemmodel.SiteDisplayConfig{},
		&systemmodel.ConfigRevision{},
	)
}

func Seed(db *gorm.DB) error {
	// 初始化内置 RBAC 数据，保证新库启动后就有基础角色和权限。
	return adminseed.Seed(db)
}

func ensureSQLiteDir(dsn string) error {
	if dsn == "" || dsn == ":memory:" {
		return nil
	}
	if strings.Contains(dsn, "mode=memory") {
		return nil
	}

	path := dsn
	if idx := strings.Index(path, "?"); idx > 0 {
		path = path[:idx]
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}

	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}

func ConfigurePool(db *gorm.DB, driver string) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "mysql":
		sqlDB.SetMaxOpenConns(20)
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
	case "sqlite", "":
		sqlDB.SetMaxOpenConns(1)
		sqlDB.SetMaxIdleConns(1)
		sqlDB.SetConnMaxLifetime(0)
	}
	return nil
}
