package service

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	adminrepo "backend/internal/domains/iam/repository"
	"backend/internal/domains/identity/dto"
	authmodel "backend/internal/domains/identity/model"
	identitymodel "backend/internal/domains/identity/model"
	"backend/internal/errs"
	"backend/internal/pkg/password"
	"backend/internal/pkg/token"
	"backend/internal/pkg/uid"
)

func (s *authService) SendEmailCode(req dto.SendEmailCodeRequest) (dto.SendEmailCodeVO, error) {
	email, scene, now := s.prepareEmailCodeRequest(req)

	cooldownResult, canSend, err := s.checkEmailCodeCooldown(email, scene, now)
	if err != nil {
		return dto.SendEmailCodeVO{}, err
	}
	if !canSend {
		return cooldownResult, nil
	}

	codeValue, err := s.dispatchEmailCode(email, scene)
	if err != nil {
		return dto.SendEmailCodeVO{}, err
	}
	if err := s.saveEmailCode(email, scene, codeValue, now); err != nil {
		return dto.SendEmailCodeVO{}, err
	}

	return s.buildEmailCodeSentVO(), nil
}

func (s *authService) prepareEmailCodeRequest(req dto.SendEmailCodeRequest) (string, string, time.Time) {
	// 统一清洗邮箱与场景参数，避免主流程反复处理输入细节。
	return strings.TrimSpace(strings.ToLower(req.Email)), strings.TrimSpace(req.Scene), time.Now()
}

func (s *authService) checkEmailCodeCooldown(email string, scene string, now time.Time) (dto.SendEmailCodeVO, bool, error) {
	if err := s.verificationRepo.DeleteExpired(now); err != nil {
		return dto.SendEmailCodeVO{}, false, err
	}

	latest, err := s.verificationRepo.GetLatest(email, scene)
	if err != nil {
		return dto.SendEmailCodeVO{}, false, err
	}
	if latest == nil {
		return dto.SendEmailCodeVO{}, true, nil
	}

	nextSendAt := latest.LastSentAt.Add(s.emailCodeCooldown)
	if nextSendAt.After(now) {
		// 冷却中返回剩余秒数，前端可直接做倒计时提示。
		return dto.SendEmailCodeVO{
			Sent:       false,
			ExpiresIn:  secondsUntil(latest.ExpiresAt, now),
			RetryAfter: secondsUntil(nextSendAt, now),
		}, false, nil
	}

	return dto.SendEmailCodeVO{}, true, nil
}

func (s *authService) dispatchEmailCode(email string, scene string) (string, error) {
	// 发送逻辑单独封装，后续替换发送通道时不会影响持久化流程。
	codeValue := generateEmailCode()
	if err := s.emailSender.SendCode(email, scene, codeValue); err != nil {
		return "", err
	}
	return codeValue, nil
}

func (s *authService) saveEmailCode(email string, scene string, codeValue string, now time.Time) error {
	// 验证码入库与发送解耦，便于后续单独调整存储策略。
	return s.verificationRepo.Create(&authmodel.AuthVerification{
		ID:         uid.NewSortableID(now),
		Target:     email,
		Scene:      scene,
		CodeHash:   token.HashToken(codeValue),
		Status:     "pending",
		ExpiresAt:  now.Add(s.emailCodeTTL),
		SendCount:  1,
		LastSentAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
	})
}

func (s *authService) buildEmailCodeSentVO() dto.SendEmailCodeVO {
	return dto.SendEmailCodeVO{
		Sent:       true,
		ExpiresIn:  int64(s.emailCodeTTL / time.Second),
		RetryAfter: int64(s.emailCodeCooldown / time.Second),
	}
}

func (s *authService) verifyEmailCode(email string, scene string, rawCode string) error {
	now := time.Now()
	code, err := s.verificationRepo.GetLatestActive(email, scene, now)
	if err != nil {
		return err
	}
	if code == nil {
		return errs.New(errs.CodeEmailCodeExpired)
	}
	if code.CodeHash != token.HashToken(strings.TrimSpace(rawCode)) {
		return errs.New(errs.CodeEmailCodeInvalid)
	}
	if err := s.verificationRepo.MarkUsed(code.ID, code.Target, code.Scene, now); err != nil {
		return err
	}
	return nil
}

func generateEmailCode() string {
	// 六位数字验证码足够覆盖当前邮箱验证场景。
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func secondsUntil(deadline time.Time, now time.Time) int64 {
	if value := int64(deadline.Sub(now).Seconds()); value > 0 {
		return value
	}
	return 0
}

func (s *authService) Register(req dto.RegisterRequest) (dto.UserVO, error) {
	account := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = account
	}

	existsByUsername, err := s.userRepo.GetByUsername(account)
	if err != nil {
		return dto.UserVO{}, err
	}
	if existsByUsername != nil {
		return dto.UserVO{}, errs.New(errs.CodeUserAlreadyExists)
	}

	existsByEmail, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return dto.UserVO{}, err
	}
	if existsByEmail != nil {
		return dto.UserVO{}, errs.New(errs.CodeEmailAlreadyExists)
	}
	if err := s.verifyEmailCode(email, "register", req.EmailCode); err != nil {
		return dto.UserVO{}, err
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return dto.UserVO{}, err
	}

	user := &identitymodel.User{
		Username:      account,
		Email:         email,
		PasswordHash:  hash,
		Nickname:      nickname,
		EmailVerified: true,
		Status:        1,
	}
	if err := s.userRepo.Create(user); err != nil {
		return dto.UserVO{}, err
	}
	// 注册时同步创建默认偏好配置，后续偏好页读取时无需再做惰性初始化。
	if err := s.preferencesRepo.Create(&authmodel.UserPreferences{
		UserID:      user.ID,
		Timezone:    authmodel.DefaultPreferenceTimezone,
		ListDensity: authmodel.DefaultPreferenceListDensity,
		DefaultHome: authmodel.DefaultPreferenceHome,
	}); err != nil {
		return dto.UserVO{}, err
	}
	// 新注册用户默认绑定普通用户角色，保证后续有基础网盘权限。
	if err := s.rbacRepo.AssignRole(user.ID, adminrepo.DefaultUserRoleID); err != nil {
		return dto.UserVO{}, err
	}

	roleNames, err := s.loadRoleNames(user)
	if err != nil {
		return dto.UserVO{}, err
	}
	return toUserVO(user, roleNames, false), nil
}

func (s *authService) SendCurrentUserEmailVerifyCode(userID uint64) (dto.SendEmailCodeVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.SendEmailCodeVO{}, err
	}
	if user.EmailVerified {
		// 已验证邮箱仍返回成功态，避免前端处理分叉过多。
		return s.buildEmailCodeSentVO(), nil
	}
	return s.SendEmailCode(dto.SendEmailCodeRequest{
		Email: user.Email,
		Scene: "email_verify",
	})
}

func (s *authService) ForgotPassword(req dto.ForgotPasswordRequest) (dto.SendEmailCodeVO, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return dto.SendEmailCodeVO{}, err
	}
	if user == nil || user.Status != 1 {
		// 找回密码不暴露邮箱是否存在，统一返回一个通用结果。
		return s.buildEmailCodeSentVO(), nil
	}
	return s.SendEmailCode(dto.SendEmailCodeRequest{
		Email: email,
		Scene: "reset_password",
	})
}

func (s *authService) ResetPassword(req dto.ResetPasswordRequest) error {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return err
	}
	if user == nil || user.Status != 1 {
		return errs.New(errs.CodeInvalidCredentials)
	}
	if err := s.verifyEmailCode(email, "reset_password", req.EmailCode); err != nil {
		return err
	}
	hash, err := password.Hash(req.Password)
	if err != nil {
		return err
	}
	return s.userRepo.UpdatePassword(user.ID, hash)
}
