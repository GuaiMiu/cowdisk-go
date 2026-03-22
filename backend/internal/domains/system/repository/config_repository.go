package repository

import (
	"strings"
	"time"

	"backend/internal/domains/system/dto"
	systemmodel "backend/internal/domains/system/model"

	"gorm.io/gorm"
)

// ConfigRepository 负责 system config 分表配置与审计记录的持久化。
type ConfigRepository interface {
	GetConfig() (dto.SystemConfigResponse, error)
	UpdateStorage(config *systemmodel.StorageConfig, operatorID uint64, before string, after string) error
	UpdateSecurity(config *systemmodel.SecurityConfig, operatorID uint64, before string, after string) error
	UpdateUpload(config *systemmodel.UploadConfig, operatorID uint64, before string, after string) error
	UpdateSiteDisplay(config *systemmodel.SiteDisplayConfig, operatorID uint64, before string, after string) error
}

type configRepository struct {
	dbClient *gorm.DB
}

func NewConfigRepository(dbClient *gorm.DB) ConfigRepository {
	return &configRepository{dbClient: dbClient}
}

func (r *configRepository) GetConfig() (dto.SystemConfigResponse, error) {
	storage, security, upload, siteDisplay, err := r.ensureDefaults()
	if err != nil {
		return dto.SystemConfigResponse{}, err
	}
	return dto.SystemConfigResponse{
		Storage: dto.StorageConfigVO{
			DefaultDriver:        storage.DefaultDriver,
			DefaultQuotaGB:       storage.DefaultQuotaGB,
			RecycleRetentionDays: storage.RecycleRetentionDays,
			EnableAutoCleanup:    storage.EnableAutoCleanup,
		},
		Security: dto.SecurityConfigVO{
			AllowRegister:                security.AllowRegister,
			AllowPasswordReset:           security.AllowPasswordReset,
			PasswordMinLength:            security.PasswordMinLength,
			RequireUppercase:             security.RequireUppercase,
			RequireLowercase:             security.RequireLowercase,
			RequireDigit:                 security.RequireDigit,
			SessionMaxDevices:            security.SessionMaxDevices,
			SessionIdleTimeoutMinutes:    security.SessionIdleTimeoutMinutes,
			NotifyOnNewDeviceLogin:       security.NotifyOnNewDeviceLogin,
			VerificationCodeTTLMinutes:   security.VerificationCodeTTLMinutes,
			EmailCodeRateLimitSeconds:    security.EmailCodeRateLimitSeconds,
			Force2FAForAdmins:            security.Force2FAForAdmins,
			RequireVerifiedEmailForLogin: security.RequireVerifiedEmailForLogin,
			InactiveFreezeDays:           security.InactiveFreezeDays,
			EnableIPWhitelist:            security.EnableIPWhitelist,
			IPWhitelist:                  splitCSV(security.IPWhitelist),
			IPBlacklist:                  splitCSV(security.IPBlacklist),
			LoginMaxFailures:             security.LoginMaxFailures,
			LoginLockMinutes:             security.LoginLockMinutes,
		},
		Upload: dto.UploadConfigVO{
			MaxFileSizeMB:                upload.MaxFileSizeMB,
			ChunkSizeMB:                  upload.ChunkSizeMB,
			ChunkThresholdMB:             upload.ChunkThresholdMB,
			EnableResumeUpload:           upload.EnableResumeUpload,
			UserUploadConcurrency:        upload.UserUploadConcurrency,
			AllowedFileTypes:             splitCSV(upload.AllowedFileTypes),
			BlockedFileTypes:             splitCSV(upload.BlockedFileTypes),
			NameConflictPolicy:           upload.NameConflictPolicy,
			EnableInstantUpload:          upload.EnableInstantUpload,
			UploadSessionTTLMinutes:      upload.UploadSessionTTLMinutes,
			IncompleteUploadCleanupHours: upload.IncompleteUploadCleanupHours,
			BatchUploadFileLimit:         upload.BatchUploadFileLimit,
		},
		SiteDisplay: dto.SiteDisplayConfigVO{
			SiteName:           siteDisplay.SiteName,
			BrowserTitle:       siteDisplay.BrowserTitle,
			LogoURL:            siteDisplay.LogoURL,
			FaviconURL:         siteDisplay.FaviconURL,
			CopyrightText:      siteDisplay.CopyrightText,
			FooterExtraText:    siteDisplay.FooterExtraText,
			LoginTitle:         siteDisplay.LoginTitle,
			LoginSubtitle:      siteDisplay.LoginSubtitle,
			LoginBackgroundURL: siteDisplay.LoginBackgroundURL,
			PrimaryColor:       siteDisplay.PrimaryColor,
		},
	}, nil
}

func (r *configRepository) UpdateStorage(config *systemmodel.StorageConfig, operatorID uint64, before string, after string) error {
	return r.updateWithRevision("storage", operatorID, before, after, func(tx *gorm.DB) error {
		return tx.Model(&systemmodel.StorageConfig{}).
			Where("id = ?", config.ID).
			Updates(map[string]any{
				"default_driver":         config.DefaultDriver,
				"default_quota_gb":       config.DefaultQuotaGB,
				"recycle_retention_days": config.RecycleRetentionDays,
				"enable_auto_cleanup":    config.EnableAutoCleanup,
				"updated_by":             config.UpdatedBy,
			}).Error
	})
}

func (r *configRepository) UpdateSecurity(config *systemmodel.SecurityConfig, operatorID uint64, before string, after string) error {
	return r.updateWithRevision("security", operatorID, before, after, func(tx *gorm.DB) error {
		return tx.Model(&systemmodel.SecurityConfig{}).
			Where("id = ?", config.ID).
			Updates(map[string]any{
				"allow_register":                   config.AllowRegister,
				"allow_password_reset":             config.AllowPasswordReset,
				"password_min_length":              config.PasswordMinLength,
				"require_uppercase":                config.RequireUppercase,
				"require_lowercase":                config.RequireLowercase,
				"require_digit":                    config.RequireDigit,
				"session_max_devices":              config.SessionMaxDevices,
				"session_idle_timeout_minutes":     config.SessionIdleTimeoutMinutes,
				"notify_on_new_device_login":       config.NotifyOnNewDeviceLogin,
				"verification_code_ttl_minutes":    config.VerificationCodeTTLMinutes,
				"email_code_rate_limit_seconds":    config.EmailCodeRateLimitSeconds,
				"force_2fa_for_admins":             config.Force2FAForAdmins,
				"require_verified_email_for_login": config.RequireVerifiedEmailForLogin,
				"inactive_freeze_days":             config.InactiveFreezeDays,
				"enable_ip_whitelist":              config.EnableIPWhitelist,
				"ip_whitelist":                     config.IPWhitelist,
				"ip_blacklist":                     config.IPBlacklist,
				"login_max_failures":               config.LoginMaxFailures,
				"login_lock_minutes":               config.LoginLockMinutes,
				"updated_by":                       config.UpdatedBy,
			}).Error
	})
}

func (r *configRepository) UpdateUpload(config *systemmodel.UploadConfig, operatorID uint64, before string, after string) error {
	return r.updateWithRevision("upload", operatorID, before, after, func(tx *gorm.DB) error {
		return tx.Model(&systemmodel.UploadConfig{}).
			Where("id = ?", config.ID).
			Updates(map[string]any{
				"max_file_size_mb":                config.MaxFileSizeMB,
				"chunk_size_mb":                   config.ChunkSizeMB,
				"chunk_threshold_mb":              config.ChunkThresholdMB,
				"enable_resume_upload":            config.EnableResumeUpload,
				"user_upload_concurrency":         config.UserUploadConcurrency,
				"allowed_file_types":              config.AllowedFileTypes,
				"blocked_file_types":              config.BlockedFileTypes,
				"name_conflict_policy":            config.NameConflictPolicy,
				"enable_instant_upload":           config.EnableInstantUpload,
				"upload_session_ttl_minutes":      config.UploadSessionTTLMinutes,
				"incomplete_upload_cleanup_hours": config.IncompleteUploadCleanupHours,
				"batch_upload_file_limit":         config.BatchUploadFileLimit,
				"updated_by":                      config.UpdatedBy,
			}).Error
	})
}

func (r *configRepository) UpdateSiteDisplay(config *systemmodel.SiteDisplayConfig, operatorID uint64, before string, after string) error {
	return r.updateWithRevision("site_display", operatorID, before, after, func(tx *gorm.DB) error {
		return tx.Model(&systemmodel.SiteDisplayConfig{}).
			Where("id = ?", config.ID).
			Updates(map[string]any{
				"site_name":            config.SiteName,
				"browser_title":        config.BrowserTitle,
				"logo_url":             config.LogoURL,
				"favicon_url":          config.FaviconURL,
				"copyright_text":       config.CopyrightText,
				"footer_extra_text":    config.FooterExtraText,
				"login_title":          config.LoginTitle,
				"login_subtitle":       config.LoginSubtitle,
				"login_background_url": config.LoginBackgroundURL,
				"primary_color":        config.PrimaryColor,
				"updated_by":           config.UpdatedBy,
			}).Error
	})
}

func (r *configRepository) ensureDefaults() (*systemmodel.StorageConfig, *systemmodel.SecurityConfig, *systemmodel.UploadConfig, *systemmodel.SiteDisplayConfig, error) {
	var storage systemmodel.StorageConfig
	var security systemmodel.SecurityConfig
	var upload systemmodel.UploadConfig
	var siteDisplay systemmodel.SiteDisplayConfig

	err := r.dbClient.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", systemmodel.DefaultStorageConfigID).Attrs(defaultStorageConfig()).FirstOrCreate(&storage).Error; err != nil {
			return err
		}
		if err := tx.Where("id = ?", systemmodel.DefaultSecurityConfigID).Attrs(defaultSecurityConfig()).FirstOrCreate(&security).Error; err != nil {
			return err
		}
		if err := tx.Where("id = ?", systemmodel.DefaultUploadConfigID).Attrs(defaultUploadConfig()).FirstOrCreate(&upload).Error; err != nil {
			return err
		}
		if err := tx.Where("id = ?", systemmodel.DefaultSiteDisplayConfigID).Attrs(defaultSiteDisplayConfig()).FirstOrCreate(&siteDisplay).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return &storage, &security, &upload, &siteDisplay, nil
}

func (r *configRepository) updateWithRevision(module string, operatorID uint64, before string, after string, save func(tx *gorm.DB) error) error {
	return r.dbClient.Transaction(func(tx *gorm.DB) error {
		if err := save(tx); err != nil {
			return err
		}
		revision := systemmodel.ConfigRevision{
			Module:     module,
			BeforeData: before,
			AfterData:  after,
			OperatorID: operatorID,
			CreatedAt:  time.Now(),
		}
		return tx.Create(&revision).Error
	})
}

func defaultStorageConfig() systemmodel.StorageConfig {
	return systemmodel.StorageConfig{
		ID:                   systemmodel.DefaultStorageConfigID,
		DefaultDriver:        systemmodel.DefaultStorageDriver,
		DefaultQuotaGB:       systemmodel.DefaultStorageQuotaGB,
		RecycleRetentionDays: systemmodel.DefaultRecycleRetentionDays,
		EnableAutoCleanup:    true,
	}
}

func defaultSecurityConfig() systemmodel.SecurityConfig {
	return systemmodel.SecurityConfig{
		ID:                           systemmodel.DefaultSecurityConfigID,
		AllowRegister:                true,
		AllowPasswordReset:           true,
		PasswordMinLength:            systemmodel.DefaultPasswordMinLength,
		RequireUppercase:             true,
		RequireLowercase:             true,
		RequireDigit:                 true,
		SessionMaxDevices:            systemmodel.DefaultSessionMaxDevices,
		SessionIdleTimeoutMinutes:    systemmodel.DefaultSessionIdleTimeoutMinutes,
		NotifyOnNewDeviceLogin:       true,
		VerificationCodeTTLMinutes:   systemmodel.DefaultVerificationCodeTTLMinutes,
		EmailCodeRateLimitSeconds:    systemmodel.DefaultEmailCodeRateLimitSeconds,
		Force2FAForAdmins:            false,
		RequireVerifiedEmailForLogin: false,
		InactiveFreezeDays:           0,
		EnableIPWhitelist:            false,
		IPWhitelist:                  "",
		IPBlacklist:                  "",
		LoginMaxFailures:             systemmodel.DefaultLoginMaxFailures,
		LoginLockMinutes:             systemmodel.DefaultLoginLockMinutes,
	}
}

func defaultUploadConfig() systemmodel.UploadConfig {
	return systemmodel.UploadConfig{
		ID:                           systemmodel.DefaultUploadConfigID,
		MaxFileSizeMB:                systemmodel.DefaultMaxFileSizeMB,
		ChunkSizeMB:                  systemmodel.DefaultChunkSizeMB,
		ChunkThresholdMB:             systemmodel.DefaultChunkThresholdMB,
		EnableResumeUpload:           true,
		UserUploadConcurrency:        systemmodel.DefaultUploadConcurrency,
		AllowedFileTypes:             "",
		BlockedFileTypes:             "",
		NameConflictPolicy:           "rename",
		EnableInstantUpload:          true,
		UploadSessionTTLMinutes:      systemmodel.DefaultUploadSessionTTLMinutes,
		IncompleteUploadCleanupHours: systemmodel.DefaultIncompleteUploadCleanupHours,
		BatchUploadFileLimit:         systemmodel.DefaultBatchUploadFileLimit,
	}
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	items := strings.Split(raw, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		value := strings.TrimSpace(item)
		if value == "" {
			continue
		}
		result = append(result, value)
	}
	return result
}

func defaultSiteDisplayConfig() systemmodel.SiteDisplayConfig {
	return systemmodel.SiteDisplayConfig{
		ID:                 systemmodel.DefaultSiteDisplayConfigID,
		SiteName:           "CowDisk",
		BrowserTitle:       "CowDisk",
		LogoURL:            "",
		FaviconURL:         "",
		CopyrightText:      "",
		FooterExtraText:    "",
		LoginTitle:         "CowDisk Admin",
		LoginSubtitle:      "Secure file collaboration workspace",
		LoginBackgroundURL: "",
		PrimaryColor:       "#2563eb",
	}
}
