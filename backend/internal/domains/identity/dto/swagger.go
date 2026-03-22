package dto

// BoolResult 表示简单的布尔状态返回。
type BoolResult struct {
	Flag bool `json:"flag"`
}

// LogoutResult 表示退出登录结果。
type LogoutResult struct {
	LoggedOut bool `json:"logged_out"`
}

// ChangePasswordResult 表示修改密码结果。
type ChangePasswordResult struct {
	Changed bool `json:"changed"`
}

// KickSessionResult 表示踢出会话结果。
type KickSessionResult struct {
	Revoked bool `json:"revoked"`
}

// UserResponse 表示用户详情统一响应。
type UserResponse struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      UserVO `json:"data"`
	Timestamp string `json:"timestamp"`
}

// SendEmailCodeResponseBody 表示邮箱验证码发送统一响应。
type SendEmailCodeResponseBody struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	Data      SendEmailCodeVO `json:"data"`
	Timestamp string          `json:"timestamp"`
}

// EmailSecurityResponseBody 表示邮箱安全设置统一响应。
type EmailSecurityResponseBody struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	Data      EmailSecurityVO `json:"data"`
	Timestamp string          `json:"timestamp"`
}

// TotpSecurityResponseBody 表示 TOTP 安全状态统一响应。
type TotpSecurityResponseBody struct {
	Code      int            `json:"code"`
	Message   string         `json:"message"`
	Data      TotpSecurityVO `json:"data"`
	Timestamp string         `json:"timestamp"`
}

// TotpSetupResponseBody 表示 TOTP 密钥生成统一响应。
type TotpSetupResponseBody struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      TotpSetupVO `json:"data"`
	Timestamp string      `json:"timestamp"`
}

// ConfirmTotpResponseBody 表示确认启用 TOTP 统一响应。
type ConfirmTotpResponseBody struct {
	Code      int           `json:"code"`
	Message   string        `json:"message"`
	Data      ConfirmTotpVO `json:"data"`
	Timestamp string        `json:"timestamp"`
}

// RecoveryCodesResponseBody 表示恢复码统一响应。
type RecoveryCodesResponseBody struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	Data      RecoveryCodesVO `json:"data"`
	Timestamp string          `json:"timestamp"`
}

// UserPreferencesResponseBody 表示用户偏好设置统一响应。
type UserPreferencesResponseBody struct {
	Code      int               `json:"code"`
	Message   string            `json:"message"`
	Data      UserPreferencesVO `json:"data"`
	Timestamp string            `json:"timestamp"`
}

// BootstrapResponseBody 表示认证初始化上下文统一响应。
type BootstrapResponseBody struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      BootstrapVO `json:"data"`
	Timestamp string      `json:"timestamp"`
}

// LoginResponseBody 表示登录接口统一响应。
type LoginResponseBody struct {
	Code      int           `json:"code"`
	Message   string        `json:"message"`
	Data      LoginResponse `json:"data"`
	Timestamp string        `json:"timestamp"`
}

// PermissionsResponseBody 表示权限列表统一响应。
type PermissionsResponseBody struct {
	Code      int                 `json:"code"`
	Message   string              `json:"message"`
	Data      PermissionsResponse `json:"data"`
	Timestamp string              `json:"timestamp"`
}

// MenusResponseBody 表示菜单树统一响应。
type MenusResponseBody struct {
	Code      int            `json:"code"`
	Message   string         `json:"message"`
	Data      []MenuTreeItem `json:"data"`
	Timestamp string         `json:"timestamp"`
}

// SessionsResponseBody 表示会话列表统一响应。
type SessionsResponseBody struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      []SessionVO `json:"data"`
	Timestamp string      `json:"timestamp"`
}

// LogoutResponseBody 表示退出登录统一响应。
type LogoutResponseBody struct {
	Code      int          `json:"code"`
	Message   string       `json:"message"`
	Data      LogoutResult `json:"data"`
	Timestamp string       `json:"timestamp"`
}

// ChangePasswordResponseBody 表示修改密码统一响应。
type ChangePasswordResponseBody struct {
	Code      int                  `json:"code"`
	Message   string               `json:"message"`
	Data      ChangePasswordResult `json:"data"`
	Timestamp string               `json:"timestamp"`
}

// KickSessionResponseBody 表示踢出会话统一响应。
type KickSessionResponseBody struct {
	Code      int               `json:"code"`
	Message   string            `json:"message"`
	Data      KickSessionResult `json:"data"`
	Timestamp string            `json:"timestamp"`
}

