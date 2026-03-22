package service

import (
	"strings"
	"time"

	"backend/internal/domains/identity/dto"
	authmodel "backend/internal/domains/identity/model"
	"backend/internal/errs"
	"backend/internal/pkg/password"
	"backend/internal/pkg/recoverycode"
	"backend/internal/pkg/token"
	"backend/internal/pkg/totp"
	"backend/internal/pkg/uid"
)

func (s *authService) Login(req dto.LoginRequest, meta LoginMeta) (dto.LoginResponse, error) {
	username := strings.TrimSpace(req.Username)
	now := time.Now()
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if user == nil {
		return dto.LoginResponse{}, errs.New(errs.CodeInvalidCredentials)
	}
	if user.Status != 1 {
		// 停用账号与口令错误分开返回，便于前端给出明确登录反馈。
		return dto.LoginResponse{}, errs.New(errs.CodeUserDisabled)
	}
	if err := s.lockManager.Check(user, now); err != nil {
		return dto.LoginResponse{}, err
	}

	if err := password.Verify(user.PasswordHash, req.Password); err != nil {
		if lockErr := s.lockManager.RecordFailure(user, now); lockErr != nil {
			return dto.LoginResponse{}, lockErr
		}
		return dto.LoginResponse{}, errs.New(errs.CodeInvalidCredentials)
	}
	if err := s.lockManager.RecordSuccess(user, now, meta.IP); err != nil {
		return dto.LoginResponse{}, err
	}

	emailSecondVerify, err := s.isEmailSecondVerifyEnabled(user.ID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	roleNames, err := s.loadRoleNames(user)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	totpAuthFactor, totpFactor, err := s.getTotpFactorBundle(user.ID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if totpAuthFactor != nil && totpAuthFactor.Enabled && totpFactor != nil && strings.TrimSpace(totpFactor.Secret) != "" {
		challengeToken, err := s.createLoginChallenge(user.ID, "totp", now)
		if err != nil {
			return dto.LoginResponse{}, err
		}
		return dto.LoginResponse{
			RequiresSecondVerify: true,
			SecondVerifyMethod:   "totp",
			ChallengeToken:       challengeToken,
		}, nil
	}
	if emailSecondVerify {
		challengeToken, err := s.createLoginChallenge(user.ID, "email", now)
		if err != nil {
			return dto.LoginResponse{}, err
		}
		codeResult, err := s.SendEmailCode(dto.SendEmailCodeRequest{
			Email: user.Email,
			Scene: "login_verify",
		})
		if err != nil {
			return dto.LoginResponse{}, err
		}
		return dto.LoginResponse{
			RequiresSecondVerify: true,
			SecondVerifyMethod:   "email",
			ChallengeToken:       challengeToken,
			MaskedEmail:          maskEmail(user.Email),
			EmailCodeExpiresIn:   codeResult.ExpiresIn,
			EmailCodeRetryAfter:  codeResult.RetryAfter,
		}, nil
	}

	return s.finalizeLogin(user.ID, toUserVO(user, roleNames, emailSecondVerify), now, meta)
}

func (s *authService) VerifyLoginTotp(req dto.VerifyLoginTotpRequest, meta LoginMeta) (dto.LoginResponse, error) {
	now := time.Now()
	challenge, err := s.loadPendingLoginChallenge(req.ChallengeToken, now, "totp")
	if err != nil {
		return dto.LoginResponse{}, err
	}

	user, err := s.loadActiveUser(challenge.UserID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	totpAuthFactor, factor, err := s.getTotpFactorBundle(user.ID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if totpAuthFactor == nil || !totpAuthFactor.Enabled || factor == nil || !totp.ValidateCode(factor.Secret, req.TotpCode, now) {
		return dto.LoginResponse{}, errs.New(errs.CodeTotpCodeInvalid)
	}

	emailSecondVerify, err := s.isEmailSecondVerifyEnabled(user.ID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	roleNames, err := s.loadRoleNames(user)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if err := s.challengeRepo.MarkVerified(challenge.ID, challenge.TokenHash, now); err != nil {
		return dto.LoginResponse{}, err
	}

	return s.finalizeLogin(user.ID, toUserVO(user, roleNames, emailSecondVerify), now, meta)
}

func (s *authService) VerifyLoginRecoveryCode(req dto.VerifyLoginRecoveryCodeRequest, meta LoginMeta) (dto.LoginResponse, error) {
	now := time.Now()
	challenge, err := s.loadPendingLoginChallenge(req.ChallengeToken, now, "totp")
	if err != nil {
		return dto.LoginResponse{}, err
	}

	user, err := s.loadActiveUser(challenge.UserID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	totpAuthFactor, _, err := s.getTotpFactorBundle(user.ID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if totpAuthFactor == nil || !totpAuthFactor.Enabled {
		return dto.LoginResponse{}, errs.New(errs.CodeRecoveryCodeInvalid)
	}

	used, err := s.recoveryCodeRepo.ConsumeByHash(totpAuthFactor.ID, token.HashToken(recoverycode.Normalize(req.RecoveryCode)), now)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if !used {
		return dto.LoginResponse{}, errs.New(errs.CodeRecoveryCodeInvalid)
	}

	emailSecondVerify, err := s.isEmailSecondVerifyEnabled(user.ID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	roleNames, err := s.loadRoleNames(user)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if err := s.challengeRepo.MarkVerified(challenge.ID, challenge.TokenHash, now); err != nil {
		return dto.LoginResponse{}, err
	}

	return s.finalizeLogin(user.ID, toUserVO(user, roleNames, emailSecondVerify), now, meta)
}

func (s *authService) VerifyLoginEmail(req dto.VerifyLoginEmailRequest, meta LoginMeta) (dto.LoginResponse, error) {
	now := time.Now()
	// 显式限制为 email challenge，避免 TOTP challenge 被邮箱验证码流程降级绕过。
	challenge, err := s.loadPendingLoginChallenge(req.ChallengeToken, now, "email")
	if err != nil {
		return dto.LoginResponse{}, err
	}

	user, err := s.loadActiveUser(challenge.UserID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if err := s.verifyEmailCode(user.Email, "login_verify", req.EmailCode); err != nil {
		return dto.LoginResponse{}, err
	}

	emailSecondVerify, err := s.isEmailSecondVerifyEnabled(user.ID)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	roleNames, err := s.loadRoleNames(user)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if err := s.challengeRepo.MarkVerified(challenge.ID, challenge.TokenHash, now); err != nil {
		return dto.LoginResponse{}, err
	}

	return s.finalizeLogin(user.ID, toUserVO(user, roleNames, emailSecondVerify), now, meta)
}

func (s *authService) createLoginChallenge(userID uint64, provider string, now time.Time) (string, error) {
	challengeToken, err := token.NewOpaqueToken()
	if err != nil {
		return "", err
	}
	if err := s.challengeRepo.DeleteExpired(now); err != nil {
		return "", err
	}
	if err := s.challengeRepo.Create(&authmodel.AuthChallenge{
		ID:        uid.NewSortableID(now),
		UserID:    userID,
		Purpose:   "login",
		Provider:  provider,
		TokenHash: token.HashToken(challengeToken),
		Status:    "pending",
		ExpiresAt: now.Add(s.challengeTTL),
		CreatedAt: now,
		UpdatedAt: now,
	}); err != nil {
		return "", err
	}
	return challengeToken, nil
}

func (s *authService) loadPendingLoginChallenge(rawToken string, now time.Time, provider string) (*authmodel.AuthChallenge, error) {
	challenge, err := s.challengeRepo.GetByTokenHash(token.HashToken(strings.TrimSpace(rawToken)))
	if err != nil {
		return nil, err
	}
	if challenge == nil || challenge.Status != "pending" || challenge.VerifiedAt != nil || !challenge.ExpiresAt.After(now) || challenge.Provider != provider {
		return nil, errs.New(errs.CodeLoginChallengeInvalid)
	}
	return challenge, nil
}
