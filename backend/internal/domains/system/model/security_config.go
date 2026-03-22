package model

import (
	"time"

	"backend/internal/pkg/dbname"
)

const (
	DefaultSecurityConfigID                 = uint64(1)
	DefaultPasswordMinLength          int32 = 8
	DefaultSessionMaxDevices          int32 = 5
	DefaultLoginMaxFailures           int32 = 5
	DefaultLoginLockMinutes           int32 = 60
	DefaultSessionIdleTimeoutMinutes  int32 = 120
	DefaultVerificationCodeTTLMinutes int32 = 10
	DefaultEmailCodeRateLimitSeconds  int32 = 60
)

// SecurityConfig 保存注册、密码和登录保护相关系统策略。
type SecurityConfig struct {
	ID                           uint64    `gorm:"primaryKey;comment:singleton id"`
	AllowRegister                bool      `gorm:"column:allow_register;not null;default:true;comment:whether self registration is allowed"`
	AllowPasswordReset           bool      `gorm:"column:allow_password_reset;not null;default:true;comment:whether password reset is allowed"`
	PasswordMinLength            int32     `gorm:"column:password_min_length;not null;default:8;comment:minimum password length"`
	RequireUppercase             bool      `gorm:"column:require_uppercase;not null;default:true;comment:require uppercase letter"`
	RequireLowercase             bool      `gorm:"column:require_lowercase;not null;default:true;comment:require lowercase letter"`
	RequireDigit                 bool      `gorm:"column:require_digit;not null;default:true;comment:require digit"`
	SessionMaxDevices            int32     `gorm:"column:session_max_devices;not null;default:5;comment:max active sessions per user"`
	SessionIdleTimeoutMinutes    int32     `gorm:"column:session_idle_timeout_minutes;not null;default:120;comment:idle session timeout in minutes"`
	NotifyOnNewDeviceLogin       bool      `gorm:"column:notify_on_new_device_login;not null;default:true;comment:notify on new device login"`
	VerificationCodeTTLMinutes   int32     `gorm:"column:verification_code_ttl_minutes;not null;default:10;comment:verification code ttl in minutes"`
	EmailCodeRateLimitSeconds    int32     `gorm:"column:email_code_rate_limit_seconds;not null;default:60;comment:email code rate limit in seconds"`
	Force2FAForAdmins            bool      `gorm:"column:force_2fa_for_admins;not null;default:false;comment:force 2fa for admin users"`
	RequireVerifiedEmailForLogin bool      `gorm:"column:require_verified_email_for_login;not null;default:false;comment:require verified email for login"`
	InactiveFreezeDays           int32     `gorm:"column:inactive_freeze_days;not null;default:0;comment:freeze inactive accounts after days, 0 means disabled"`
	EnableIPWhitelist            bool      `gorm:"column:enable_ip_whitelist;not null;default:false;comment:whether ip whitelist is enabled"`
	IPWhitelist                  string    `gorm:"column:ip_whitelist;type:text;not null;default:'';comment:ip whitelist csv"`
	IPBlacklist                  string    `gorm:"column:ip_blacklist;type:text;not null;default:'';comment:ip blacklist csv"`
	LoginMaxFailures             int32     `gorm:"column:login_max_failures;not null;default:5;comment:max failures within window"`
	LoginLockMinutes             int32     `gorm:"column:login_lock_minutes;not null;default:60;comment:lock duration in minutes"`
	UpdatedBy                    uint64    `gorm:"column:updated_by;not null;default:0;comment:last operator id"`
	CreatedAt                    time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt                    time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

func (SecurityConfig) TableName() string {
	return dbname.Table("system_security_configs")
}
