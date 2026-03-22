package service

import (
	"strings"
	"time"

	"backend/internal/errs"
	"backend/internal/domains/identity/dto"
	authmodel "backend/internal/domains/identity/model"
	"backend/internal/pkg/password"
	"backend/internal/pkg/recoverycode"
	"backend/internal/pkg/token"
	"backend/internal/pkg/totp"
	"backend/internal/pkg/uid"
)

func (s *authService) VerifyCurrentUserEmail(userID uint64, req dto.VerifyCurrentUserEmailRequest) (dto.EmailSecurityVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.EmailSecurityVO{}, err
	}
	if user.EmailVerified {
		return s.GetEmailSecurity(userID)
	}
	if err := s.verifyEmailCode(user.Email, "email_verify", req.EmailCode); err != nil {
		return dto.EmailSecurityVO{}, err
	}
	if err := s.userRepo.UpdateEmailVerified(userID, true); err != nil {
		return dto.EmailSecurityVO{}, err
	}
	return s.GetEmailSecurity(userID)
}

func (s *authService) GetEmailSecurity(userID uint64) (dto.EmailSecurityVO, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return dto.EmailSecurityVO{}, err
	}
	if user == nil {
		return dto.EmailSecurityVO{}, errs.New(errs.CodeNotFound)
	}
	emailSecondVerify, err := s.isEmailSecondVerifyEnabled(user.ID)
	if err != nil {
		return dto.EmailSecurityVO{}, err
	}
	return dto.EmailSecurityVO{
		Email:             user.Email,
		EmailVerified:     user.EmailVerified,
		EmailSecondVerify: emailSecondVerify,
	}, nil
}

func (s *authService) UpdateEmailSecondVerify(userID uint64, req dto.UpdateEmailSecondVerifyRequest) (dto.EmailSecurityVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.EmailSecurityVO{}, err
	}
	if req.Enabled && !user.EmailVerified {
		// 邮箱未验证时禁止开启邮箱二次验证，避免把自己锁进不可用状态。
		return dto.EmailSecurityVO{}, errs.New(errs.CodeEmailNotVerified)
	}
	if err := password.Verify(user.PasswordHash, req.CurrentPassword); err != nil {
		return dto.EmailSecurityVO{}, errs.New(errs.CodePasswordMismatch)
	}

	factor, err := s.authFactorRepo.GetByUserIDAndType(user.ID, authmodel.AuthFactorTypeEmail)
	if err != nil {
		return dto.EmailSecurityVO{}, err
	}
	if factor == nil {
		if req.Enabled {
			now := time.Now()
			// 邮箱二验通过通用因子表承载，不再占用独立安全设置表。
			factor = &authmodel.UserAuthFactor{
				ID:          uid.NewSortableID(now),
				UserID:      user.ID,
				Type:        authmodel.AuthFactorTypeEmail,
				Enabled:     true,
				ConfirmedAt: &now,
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			if err := s.authFactorRepo.Create(factor); err != nil {
				return dto.EmailSecurityVO{}, err
			}
		}
	} else {
		now := time.Now()
		factor.Enabled = req.Enabled
		if req.Enabled {
			factor.ConfirmedAt = &now
		} else {
			factor.ConfirmedAt = nil
		}
		factor.UpdatedAt = now
		if err := s.authFactorRepo.Save(factor); err != nil {
			return dto.EmailSecurityVO{}, err
		}
	}
	return s.GetEmailSecurity(userID)
}

func (s *authService) GetTotpSecurity(userID uint64) (dto.TotpSecurityVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.TotpSecurityVO{}, err
	}
	totpAuthFactor, factor, err := s.getTotpFactorBundle(user.ID)
	if err != nil {
		return dto.TotpSecurityVO{}, err
	}
	remaining, err := s.countRecoveryCodes(totpAuthFactor)
	if err != nil {
		return dto.TotpSecurityVO{}, err
	}
	return s.buildTotpSecurityVO(user, totpAuthFactor, factor, remaining), nil
}

func (s *authService) countRecoveryCodes(factor *authmodel.UserAuthFactor) (int64, error) {
	if factor == nil || !factor.Enabled {
		return 0, nil
	}
	// 仅在 TOTP 已启用时统计剩余恢复码，避免未启用状态产生误导。
	return s.recoveryCodeRepo.CountUnusedByFactorID(factor.ID)
}

func (s *authService) SetupTotp(userID uint64, req dto.SetupTotpRequest) (dto.TotpSetupVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.TotpSetupVO{}, err
	}
	if !user.EmailVerified {
		// 当前没有恢复码能力，至少要求邮箱已验证，避免用户丢失登录途径。
		return dto.TotpSetupVO{}, errs.New(errs.CodeEmailNotVerified)
	}
	if err := password.Verify(user.PasswordHash, req.CurrentPassword); err != nil {
		return dto.TotpSetupVO{}, errs.New(errs.CodePasswordMismatch)
	}

	totpAuthFactor, factor, err := s.getTotpFactorBundle(user.ID)
	if err != nil {
		return dto.TotpSetupVO{}, err
	}
	if totpAuthFactor != nil && totpAuthFactor.Enabled {
		return dto.TotpSetupVO{}, errs.New(errs.CodeTotpAlreadyEnabled)
	}

	secret, err := totp.GenerateSecret()
	if err != nil {
		return dto.TotpSetupVO{}, err
	}
	otpauthURL := totp.BuildOTPAuthURL(s.totpIssuer(), user.Email, secret)
	now := time.Now()

	if totpAuthFactor == nil {
		// 因子主表承载共性状态，TOTP 明细只保留 secret。
		totpAuthFactor = &authmodel.UserAuthFactor{
			ID:        uid.NewSortableID(now),
			UserID:    user.ID,
			Type:      authmodel.AuthFactorTypeTOTP,
			Enabled:   false,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.authFactorRepo.Create(totpAuthFactor); err != nil {
			return dto.TotpSetupVO{}, err
		}
	}
	if factor == nil {
		// 未确认阶段也先落库，后续确认启用时不需要把 secret 再放回前端提交。
		factor = &authmodel.UserTotpFactor{
			FactorID:  totpAuthFactor.ID,
			CreatedAt: now,
		}
	}
	factor.Secret = secret
	factor.UpdatedAt = now

	if factor.CreatedAt.Equal(now) {
		if err := s.totpFactorRepo.Create(factor); err != nil {
			return dto.TotpSetupVO{}, err
		}
	} else {
		if err := s.totpFactorRepo.Save(factor); err != nil {
			return dto.TotpSetupVO{}, err
		}
	}

	return dto.TotpSetupVO{
		Secret:      secret,
		OTPAuthURL:  otpauthURL,
		AccountName: user.Email,
		Issuer:      s.totpIssuer(),
	}, nil
}

func (s *authService) ConfirmTotp(userID uint64, req dto.ConfirmTotpRequest) (dto.ConfirmTotpVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.ConfirmTotpVO{}, err
	}
	totpAuthFactor, factor, err := s.getTotpFactorBundle(user.ID)
	if err != nil {
		return dto.ConfirmTotpVO{}, err
	}
	if totpAuthFactor == nil || factor == nil || strings.TrimSpace(factor.Secret) == "" {
		return dto.ConfirmTotpVO{}, errs.New(errs.CodeTotpNotSetup)
	}
	if !totp.ValidateCode(factor.Secret, req.TotpCode, time.Now()) {
		return dto.ConfirmTotpVO{}, errs.New(errs.CodeTotpCodeInvalid)
	}

	now := time.Now()
	totpAuthFactor.Enabled = true
	totpAuthFactor.ConfirmedAt = &now
	totpAuthFactor.UpdatedAt = now
	if err := s.authFactorRepo.Save(totpAuthFactor); err != nil {
		return dto.ConfirmTotpVO{}, err
	}

	recoveryCodes, err := s.regenerateRecoveryCodes(totpAuthFactor.ID, now)
	if err != nil {
		return dto.ConfirmTotpVO{}, err
	}
	return dto.ConfirmTotpVO{
		Security:      s.buildTotpSecurityVO(user, totpAuthFactor, factor, int64(len(recoveryCodes))),
		RecoveryCodes: recoveryCodes,
	}, nil
}

func (s *authService) regenerateRecoveryCodes(factorID string, now time.Time) ([]string, error) {
	// 每次重置都整批轮换恢复码，避免旧码继续有效。
	codes, err := recoverycode.GenerateBatch(8)
	if err != nil {
		return nil, err
	}

	records := make([]*authmodel.UserRecoveryCode, 0, len(codes))
	for _, item := range codes {
		records = append(records, &authmodel.UserRecoveryCode{
			ID:        uid.NewSortableID(now),
			FactorID:  factorID,
			CodeHash:  token.HashToken(recoverycode.Normalize(item)),
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	if err := s.recoveryCodeRepo.ReplaceForFactor(factorID, records); err != nil {
		return nil, err
	}
	return codes, nil
}

func (s *authService) DisableTotp(userID uint64, req dto.DisableTotpRequest) (dto.TotpSecurityVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.TotpSecurityVO{}, err
	}
	if err := password.Verify(user.PasswordHash, req.CurrentPassword); err != nil {
		return dto.TotpSecurityVO{}, errs.New(errs.CodePasswordMismatch)
	}

	totpAuthFactor, factor, err := s.getTotpFactorBundle(user.ID)
	if err != nil {
		return dto.TotpSecurityVO{}, err
	}
	if totpAuthFactor == nil || !totpAuthFactor.Enabled || factor == nil {
		return dto.TotpSecurityVO{}, errs.New(errs.CodeTotpNotSetup)
	}
	if !totp.ValidateCode(factor.Secret, req.TotpCode, time.Now()) {
		return dto.TotpSecurityVO{}, errs.New(errs.CodeTotpCodeInvalid)
	}
	if err := s.totpFactorRepo.DeleteByFactorID(totpAuthFactor.ID); err != nil {
		return dto.TotpSecurityVO{}, err
	}
	if err := s.recoveryCodeRepo.ReplaceForFactor(totpAuthFactor.ID, nil); err != nil {
		return dto.TotpSecurityVO{}, err
	}
	if err := s.authFactorRepo.DeleteByUserIDAndType(user.ID, authmodel.AuthFactorTypeTOTP); err != nil {
		return dto.TotpSecurityVO{}, err
	}
	return s.buildTotpSecurityVO(user, nil, nil, 0), nil
}

func (s *authService) RegenerateRecoveryCodes(userID uint64, req dto.RegenerateRecoveryCodesRequest) (dto.RecoveryCodesVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.RecoveryCodesVO{}, err
	}
	if err := password.Verify(user.PasswordHash, req.CurrentPassword); err != nil {
		return dto.RecoveryCodesVO{}, errs.New(errs.CodePasswordMismatch)
	}

	totpAuthFactor, factor, err := s.getTotpFactorBundle(user.ID)
	if err != nil {
		return dto.RecoveryCodesVO{}, err
	}
	if totpAuthFactor == nil || !totpAuthFactor.Enabled || factor == nil {
		return dto.RecoveryCodesVO{}, errs.New(errs.CodeTotpNotSetup)
	}
	if !totp.ValidateCode(factor.Secret, req.TotpCode, time.Now()) {
		return dto.RecoveryCodesVO{}, errs.New(errs.CodeTotpCodeInvalid)
	}

	codes, err := s.regenerateRecoveryCodes(totpAuthFactor.ID, time.Now())
	if err != nil {
		return dto.RecoveryCodesVO{}, err
	}
	return dto.RecoveryCodesVO{Codes: codes}, nil
}

func (s *authService) buildTotpSecurityVO(user *authmodel.User, authFactor *authmodel.UserAuthFactor, factor *authmodel.UserTotpFactor, recoveryCodesRemaining int64) dto.TotpSecurityVO {
	return dto.TotpSecurityVO{
		Enabled:                authFactor != nil && authFactor.Enabled,
		PendingSetup:           authFactor != nil && !authFactor.Enabled && factor != nil && strings.TrimSpace(factor.Secret) != "",
		AccountName:            user.Email,
		Issuer:                 s.totpIssuer(),
		RecoveryCodesRemaining: recoveryCodesRemaining,
	}
}

func (s *authService) totpIssuer() string {
	issuer := strings.TrimSpace(s.appName)
	if issuer == "" {
		return "cowdisk-go"
	}
	return issuer
}

