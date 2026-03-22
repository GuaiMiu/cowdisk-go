package dto

// RegisterRequest is used by POST /auth/register.
type RegisterRequest struct {
	Username  string `json:"username" binding:"required,min=3,max=64"`
	Email     string `json:"email" binding:"required,email,max=128"`
	EmailCode string `json:"email_code" binding:"required,len=6"`
	Password  string `json:"password" binding:"required,min=6,max=72"`
	Nickname  string `json:"nickname" binding:"max=64"`
}

// LoginRequest is used by POST /auth/login.
type LoginRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=72"`
}

// SendEmailCodeRequest 用于发送邮箱验证码。
type SendEmailCodeRequest struct {
	Email string `json:"email" binding:"required,email,max=128"`
	Scene string `json:"scene" binding:"required,oneof=register reset_password login_verify email_verify change_email"`
}

// SendEmailCodeVO 返回验证码发送状态与冷却信息。
type SendEmailCodeVO struct {
	Sent       bool  `json:"sent"`
	ExpiresIn  int64 `json:"expires_in"`
	RetryAfter int64 `json:"retry_after"`
}

// ForgotPasswordRequest 用于找回密码发送验证码。
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email,max=128"`
}

// ResetPasswordRequest 用于验证码重置密码。
type ResetPasswordRequest struct {
	Email     string `json:"email" binding:"required,email,max=128"`
	EmailCode string `json:"email_code" binding:"required,len=6"`
	Password  string `json:"password" binding:"required,min=6,max=72"`
}

// VerifyLoginEmailRequest 用于二次邮箱验证完成登录。
type VerifyLoginEmailRequest struct {
	ChallengeToken string `json:"challenge_token" binding:"required"`
	EmailCode      string `json:"email_code" binding:"required,len=6"`
}

// VerifyLoginTotpRequest 用于 TOTP 二次验证完成登录。
type VerifyLoginTotpRequest struct {
	ChallengeToken string `json:"challenge_token" binding:"required"`
	TotpCode       string `json:"totp_code" binding:"required,len=6"`
}

// VerifyLoginRecoveryCodeRequest 用于恢复码完成登录。
type VerifyLoginRecoveryCodeRequest struct {
	ChallengeToken string `json:"challenge_token" binding:"required"`
	RecoveryCode   string `json:"recovery_code" binding:"required,min=8,max=16"`
}

// VerifyCurrentUserEmailRequest 用于已登录用户完成邮箱验证。
type VerifyCurrentUserEmailRequest struct {
	EmailCode string `json:"email_code" binding:"required,len=6"`
}

// SetupTotpRequest 用于生成新的 TOTP 密钥。
type SetupTotpRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,min=6,max=72"`
}

// ConfirmTotpRequest 用于校验验证码并正式启用 TOTP。
type ConfirmTotpRequest struct {
	TotpCode string `json:"totp_code" binding:"required,len=6"`
}

// DisableTotpRequest 用于关闭当前 TOTP 因子。
type DisableTotpRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,min=6,max=72"`
	TotpCode        string `json:"totp_code" binding:"required,len=6"`
}

// RegenerateRecoveryCodesRequest 用于重新生成恢复码。
type RegenerateRecoveryCodesRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,min=6,max=72"`
	TotpCode        string `json:"totp_code" binding:"required,len=6"`
}

// UpdateEmailSecondVerifyRequest 用于开启或关闭邮箱二次验证。
type UpdateEmailSecondVerifyRequest struct {
	Enabled         bool   `json:"enabled"`
	CurrentPassword string `json:"current_password" binding:"required,min=6,max=72"`
}

// UpdateUserPreferencesRequest 用于更新个人偏好设置。
type UpdateUserPreferencesRequest struct {
	Timezone    string `json:"timezone" binding:"required,oneof=Asia/Shanghai UTC"`
	ListDensity string `json:"list_density" binding:"required,oneof=comfortable compact"`
	DefaultHome string `json:"default_home" binding:"required,oneof=dashboard files shared-links recycle-bin"`
}

// UpdateProfileRequest 用于更新当前用户的昵称和邮箱。
type UpdateProfileRequest struct {
	Nickname  string `json:"nickname" binding:"max=64"`
	Email     string `json:"email" binding:"required,email,max=128"`
	EmailCode string `json:"email_code" binding:"omitempty,len=6"`
}

// LoginResponse is returned after successful auth.
type LoginResponse struct {
	RequiresSecondVerify bool   `json:"requires_second_verify"`
	SecondVerifyMethod   string `json:"second_verify_method,omitempty"`
	ChallengeToken       string `json:"challenge_token,omitempty"`
	MaskedEmail          string `json:"masked_email,omitempty"`
	EmailCodeExpiresIn   int64  `json:"email_code_expires_in,omitempty"`
	EmailCodeRetryAfter  int64  `json:"email_code_retry_after,omitempty"`
	Token                string `json:"token,omitempty"`
	User                 UserVO `json:"user,omitempty"`
}

// ChangePasswordRequest is used by POST /auth/password/change.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required,min=6,max=72"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=72"`
}

// PermissionsResponse 返回当前用户拥有的权限列表。
type PermissionsResponse struct {
	Permissions []string `json:"permissions"`
}

// MenuTreeItem 返回给前端的菜单树节点。
type MenuTreeItem struct {
	ID            uint64         `json:"id"`
	ParentID      uint64         `json:"parent_id"`
	Name          string         `json:"name"`
	Type          int8           `json:"type"`
	RouteName     string         `json:"route_name"`
	RouterPath    string         `json:"router_path"`
	ComponentPath string         `json:"component_path"`
	Icon          string         `json:"icon"`
	Redirect      string         `json:"redirect"`
	Permission    string         `json:"permission_char"`
	Sort          int32          `json:"sort"`
	KeepAlive     bool           `json:"keep_alive"`
	Children      []MenuTreeItem `json:"children,omitempty"`
}

// UserVO is a safe user view for API response.
type UserVO struct {
	ID                uint64   `json:"id"`
	Username          string   `json:"username"`
	Email             string   `json:"email"`
	Nickname          string   `json:"nickname"`
	Roles             []string `json:"roles"`
	EmailVerified     bool     `json:"email_verified"`
	EmailSecondVerify bool     `json:"email_second_verify"`
}

// EmailSecurityVO 返回当前用户邮箱安全设置。
type EmailSecurityVO struct {
	Email             string `json:"email"`
	EmailVerified     bool   `json:"email_verified"`
	EmailSecondVerify bool   `json:"email_second_verify"`
}

// TotpSecurityVO 返回当前用户的 TOTP 状态。
type TotpSecurityVO struct {
	Enabled                bool   `json:"enabled"`
	PendingSetup           bool   `json:"pending_setup"`
	AccountName            string `json:"account_name"`
	Issuer                 string `json:"issuer"`
	RecoveryCodesRemaining int64  `json:"recovery_codes_remaining"`
}

// TotpSetupVO 返回待确认的 TOTP 密钥信息。
type TotpSetupVO struct {
	Secret      string `json:"secret"`
	OTPAuthURL  string `json:"otpauth_url"`
	AccountName string `json:"account_name"`
	Issuer      string `json:"issuer"`
}

// RecoveryCodesVO 返回一组一次性恢复码。
type RecoveryCodesVO struct {
	Codes []string `json:"codes"`
}

// ConfirmTotpVO 返回启用 TOTP 后的状态和恢复码。
type ConfirmTotpVO struct {
	Security      TotpSecurityVO `json:"security"`
	RecoveryCodes []string       `json:"recovery_codes"`
}

// UserPreferencesVO 返回当前用户偏好设置。
type UserPreferencesVO struct {
	Timezone    string `json:"timezone"`
	ListDensity string `json:"list_density"`
	DefaultHome string `json:"default_home"`
}

// BootstrapVO 返回后台初始化所需的聚合上下文。
type BootstrapVO struct {
	User        UserVO            `json:"user"`
	Permissions []string          `json:"permissions"`
	Menus       []MenuTreeItem    `json:"menus"`
	Preferences UserPreferencesVO `json:"preferences"`
}

// SessionVO is a safe auth session view for API response.
type SessionVO struct {
	ID         string `json:"id"`
	DeviceID   string `json:"device_id"`
	UserAgent  string `json:"user_agent"`
	IP         string `json:"ip"`
	ExpiresAt  string `json:"expires_at"`
	CreatedAt  string `json:"created_at"`
	LastSeenAt string `json:"last_seen_at"`
	RevokedAt  string `json:"revoked_at,omitempty"`
	Current    bool   `json:"current"`
}
