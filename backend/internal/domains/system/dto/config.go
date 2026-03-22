package dto

// SystemConfigResponse 聚合当前所有系统配置模块的生效值。
type SystemConfigResponse struct {
	Storage     StorageConfigVO     `json:"storage"`
	Security    SecurityConfigVO    `json:"security"`
	Upload      UploadConfigVO      `json:"upload"`
	SiteDisplay SiteDisplayConfigVO `json:"site_display"`
}

type StorageConfigVO struct {
	DefaultDriver        string `json:"default_driver"`
	DefaultQuotaGB       int64  `json:"default_quota_gb"`
	RecycleRetentionDays int32  `json:"recycle_retention_days"`
	EnableAutoCleanup    bool   `json:"enable_auto_cleanup"`
}

type SecurityConfigVO struct {
	AllowRegister                bool     `json:"allow_register"`
	AllowPasswordReset           bool     `json:"allow_password_reset"`
	PasswordMinLength            int32    `json:"password_min_length"`
	RequireUppercase             bool     `json:"require_uppercase"`
	RequireLowercase             bool     `json:"require_lowercase"`
	RequireDigit                 bool     `json:"require_digit"`
	SessionMaxDevices            int32    `json:"session_max_devices"`
	SessionIdleTimeoutMinutes    int32    `json:"session_idle_timeout_minutes"`
	NotifyOnNewDeviceLogin       bool     `json:"notify_on_new_device_login"`
	VerificationCodeTTLMinutes   int32    `json:"verification_code_ttl_minutes"`
	EmailCodeRateLimitSeconds    int32    `json:"email_code_rate_limit_seconds"`
	Force2FAForAdmins            bool     `json:"force_2fa_for_admins"`
	RequireVerifiedEmailForLogin bool     `json:"require_verified_email_for_login"`
	InactiveFreezeDays           int32    `json:"inactive_freeze_days"`
	EnableIPWhitelist            bool     `json:"enable_ip_whitelist"`
	IPWhitelist                  []string `json:"ip_whitelist"`
	IPBlacklist                  []string `json:"ip_blacklist"`
	LoginMaxFailures             int32    `json:"login_max_failures"`
	LoginLockMinutes             int32    `json:"login_lock_minutes"`
}

type UploadConfigVO struct {
	MaxFileSizeMB                int64    `json:"max_file_size_mb"`
	ChunkSizeMB                  int64    `json:"chunk_size_mb"`
	ChunkThresholdMB             int64    `json:"chunk_threshold_mb"`
	EnableResumeUpload           bool     `json:"enable_resume_upload"`
	UserUploadConcurrency        int32    `json:"user_upload_concurrency"`
	AllowedFileTypes             []string `json:"allowed_file_types"`
	BlockedFileTypes             []string `json:"blocked_file_types"`
	NameConflictPolicy           string   `json:"name_conflict_policy"`
	EnableInstantUpload          bool     `json:"enable_instant_upload"`
	UploadSessionTTLMinutes      int32    `json:"upload_session_ttl_minutes"`
	IncompleteUploadCleanupHours int32    `json:"incomplete_upload_cleanup_hours"`
	BatchUploadFileLimit         int32    `json:"batch_upload_file_limit"`
}

type SiteDisplayConfigVO struct {
	SiteName           string `json:"site_name"`
	BrowserTitle       string `json:"browser_title"`
	LogoURL            string `json:"logo_url"`
	FaviconURL         string `json:"favicon_url"`
	CopyrightText      string `json:"copyright_text"`
	FooterExtraText    string `json:"footer_extra_text"`
	LoginTitle         string `json:"login_title"`
	LoginSubtitle      string `json:"login_subtitle"`
	LoginBackgroundURL string `json:"login_background_url"`
	PrimaryColor       string `json:"primary_color"`
}

type UpdateStorageConfigRequest struct {
	DefaultDriver        string `json:"default_driver" binding:"required,oneof=local s3 minio oss"`
	DefaultQuotaGB       int64  `json:"default_quota_gb" binding:"required,min=1,max=1048576"`
	RecycleRetentionDays int32  `json:"recycle_retention_days" binding:"required,min=1,max=3650"`
	EnableAutoCleanup    bool   `json:"enable_auto_cleanup"`
}

type UpdateSecurityConfigRequest struct {
	AllowRegister                bool     `json:"allow_register"`
	AllowPasswordReset           bool     `json:"allow_password_reset"`
	PasswordMinLength            int32    `json:"password_min_length" binding:"required,min=6,max=128"`
	RequireUppercase             bool     `json:"require_uppercase"`
	RequireLowercase             bool     `json:"require_lowercase"`
	RequireDigit                 bool     `json:"require_digit"`
	SessionMaxDevices            int32    `json:"session_max_devices" binding:"required,min=1,max=32"`
	SessionIdleTimeoutMinutes    int32    `json:"session_idle_timeout_minutes" binding:"required,min=5,max=10080"`
	NotifyOnNewDeviceLogin       bool     `json:"notify_on_new_device_login"`
	VerificationCodeTTLMinutes   int32    `json:"verification_code_ttl_minutes" binding:"required,min=1,max=120"`
	EmailCodeRateLimitSeconds    int32    `json:"email_code_rate_limit_seconds" binding:"required,min=10,max=3600"`
	Force2FAForAdmins            bool     `json:"force_2fa_for_admins"`
	RequireVerifiedEmailForLogin bool     `json:"require_verified_email_for_login"`
	InactiveFreezeDays           int32    `json:"inactive_freeze_days" binding:"min=0,max=3650"`
	EnableIPWhitelist            bool     `json:"enable_ip_whitelist"`
	IPWhitelist                  []string `json:"ip_whitelist" binding:"max=512,dive,min=1,max=64"`
	IPBlacklist                  []string `json:"ip_blacklist" binding:"max=512,dive,min=1,max=64"`
	LoginMaxFailures             int32    `json:"login_max_failures" binding:"required,min=1,max=20"`
	LoginLockMinutes             int32    `json:"login_lock_minutes" binding:"required,min=1,max=1440"`
}

type UpdateUploadConfigRequest struct {
	MaxFileSizeMB                int64    `json:"max_file_size_mb" binding:"required,min=1,max=1048576"`
	ChunkSizeMB                  int64    `json:"chunk_size_mb" binding:"required,min=1,max=1024"`
	ChunkThresholdMB             int64    `json:"chunk_threshold_mb" binding:"required,min=1,max=1048576"`
	EnableResumeUpload           bool     `json:"enable_resume_upload"`
	UserUploadConcurrency        int32    `json:"user_upload_concurrency" binding:"required,min=1,max=16"`
	AllowedFileTypes             []string `json:"allowed_file_types" binding:"max=128,dive,min=1,max=32"`
	BlockedFileTypes             []string `json:"blocked_file_types" binding:"max=128,dive,min=1,max=32"`
	NameConflictPolicy           string   `json:"name_conflict_policy" binding:"required,oneof=rename overwrite reject"`
	EnableInstantUpload          bool     `json:"enable_instant_upload"`
	UploadSessionTTLMinutes      int32    `json:"upload_session_ttl_minutes" binding:"required,min=5,max=10080"`
	IncompleteUploadCleanupHours int32    `json:"incomplete_upload_cleanup_hours" binding:"required,min=1,max=720"`
	BatchUploadFileLimit         int32    `json:"batch_upload_file_limit" binding:"required,min=1,max=10000"`
}

type UpdateSiteDisplayConfigRequest struct {
	SiteName           string `json:"site_name" binding:"required,min=1,max=128"`
	BrowserTitle       string `json:"browser_title" binding:"required,min=1,max=128"`
	LogoURL            string `json:"logo_url" binding:"max=255"`
	FaviconURL         string `json:"favicon_url" binding:"max=255"`
	CopyrightText      string `json:"copyright_text" binding:"max=255"`
	FooterExtraText    string `json:"footer_extra_text" binding:"max=255"`
	LoginTitle         string `json:"login_title" binding:"required,min=1,max=128"`
	LoginSubtitle      string `json:"login_subtitle" binding:"required,min=1,max=255"`
	LoginBackgroundURL string `json:"login_background_url" binding:"max=255"`
	PrimaryColor       string `json:"primary_color" binding:"required,min=1,max=32"`
}
