package service

import (
	"time"

	adminrepo "backend/internal/domains/iam/repository"
	"backend/internal/domains/identity/dto"
	"backend/internal/domains/identity/repository"
)

const maxActiveSessionsPerUser = 5

// CodeService 提供邮箱验证码、注册和密码找回相关能力。
type CodeService interface {
	SendEmailCode(req dto.SendEmailCodeRequest) (dto.SendEmailCodeVO, error)
	SendCurrentUserEmailVerifyCode(userID uint64) (dto.SendEmailCodeVO, error)
	Register(req dto.RegisterRequest) (dto.UserVO, error)
	ForgotPassword(req dto.ForgotPasswordRequest) (dto.SendEmailCodeVO, error)
	ResetPassword(req dto.ResetPasswordRequest) error
}

// LoginService 提供登录、二次验证和会话创建能力。
type LoginService interface {
	Login(req dto.LoginRequest, meta LoginMeta) (dto.LoginResponse, error)
	VerifyLoginTotp(req dto.VerifyLoginTotpRequest, meta LoginMeta) (dto.LoginResponse, error)
	VerifyLoginRecoveryCode(req dto.VerifyLoginRecoveryCodeRequest, meta LoginMeta) (dto.LoginResponse, error)
	VerifyLoginEmail(req dto.VerifyLoginEmailRequest, meta LoginMeta) (dto.LoginResponse, error)
}

// SecurityService 提供邮箱验证和双因子安全设置能力。
type SecurityService interface {
	VerifyCurrentUserEmail(userID uint64, req dto.VerifyCurrentUserEmailRequest) (dto.EmailSecurityVO, error)
	GetEmailSecurity(userID uint64) (dto.EmailSecurityVO, error)
	UpdateEmailSecondVerify(userID uint64, req dto.UpdateEmailSecondVerifyRequest) (dto.EmailSecurityVO, error)
	GetTotpSecurity(userID uint64) (dto.TotpSecurityVO, error)
	SetupTotp(userID uint64, req dto.SetupTotpRequest) (dto.TotpSetupVO, error)
	ConfirmTotp(userID uint64, req dto.ConfirmTotpRequest) (dto.ConfirmTotpVO, error)
	DisableTotp(userID uint64, req dto.DisableTotpRequest) (dto.TotpSecurityVO, error)
	RegenerateRecoveryCodes(userID uint64, req dto.RegenerateRecoveryCodesRequest) (dto.RecoveryCodesVO, error)
}

// ProfileService 提供当前用户资料、权限、偏好和会话管理能力。
type ProfileService interface {
	Logout(userID uint64, sessionID string) error
	Me(userID uint64) (dto.UserVO, error)
	UpdateProfile(userID uint64, req dto.UpdateProfileRequest) (dto.UserVO, error)
	Bootstrap(userID uint64) (dto.BootstrapVO, error)
	GetUserPreferences(userID uint64) (dto.UserPreferencesVO, error)
	UpdateUserPreferences(userID uint64, req dto.UpdateUserPreferencesRequest) (dto.UserPreferencesVO, error)
	Permissions(userID uint64) (dto.PermissionsResponse, error)
	Menus(userID uint64) ([]dto.MenuTreeItem, error)
	ChangePassword(userID uint64, req dto.ChangePasswordRequest) error
	ListSessions(userID uint64, currentSessionID string) ([]dto.SessionVO, error)
	KickSession(userID uint64, currentSessionID string, targetSessionID string) error
}

type LoginMeta struct {
	DeviceID  string
	UserAgent string
	IP        string
}

type authService struct {
	lockManager       LoginLockManager
	userRepo          repository.UserRepository
	authFactorRepo    repository.UserAuthFactorRepository
	preferencesRepo   repository.UserPreferencesRepository
	totpFactorRepo    repository.UserTotpFactorRepository
	recoveryCodeRepo  repository.UserRecoveryCodeRepository
	verificationRepo  repository.AuthVerificationRepository
	challengeRepo     repository.AuthChallengeRepository
	sessionRepo       repository.SessionRepository
	rbacRepo          adminrepo.Repository
	emailSender       EmailSender
	appName           string
	tokenTTLHour      int64
	emailCodeTTL      time.Duration
	emailCodeCooldown time.Duration
	challengeTTL      time.Duration
}

func NewAuthService(
	userRepo repository.UserRepository,
	authFactorRepo repository.UserAuthFactorRepository,
	preferencesRepo repository.UserPreferencesRepository,
	totpFactorRepo repository.UserTotpFactorRepository,
	recoveryCodeRepo repository.UserRecoveryCodeRepository,
	verificationRepo repository.AuthVerificationRepository,
	challengeRepo repository.AuthChallengeRepository,
	sessionRepo repository.SessionRepository,
	rbacRepo adminrepo.Repository,
	lockManager LoginLockManager,
	cfg Config,
) *authService {
	cfg = normalizeConfig(cfg)
	return &authService{
		lockManager:       lockManager,
		userRepo:          userRepo,
		authFactorRepo:    authFactorRepo,
		preferencesRepo:   preferencesRepo,
		totpFactorRepo:    totpFactorRepo,
		recoveryCodeRepo:  recoveryCodeRepo,
		verificationRepo:  verificationRepo,
		challengeRepo:     challengeRepo,
		sessionRepo:       sessionRepo,
		rbacRepo:          rbacRepo,
		emailSender:       NewEmailSender(cfg.Email),
		appName:           cfg.AppName,
		tokenTTLHour:      cfg.TokenExpireHour,
		emailCodeTTL:      cfg.EmailCodeTTL,
		emailCodeCooldown: cfg.EmailCodeCooldown,
		challengeTTL:      cfg.LoginChallengeTTL,
	}
}
