package service

import (
	"strings"

	"backend/internal/errs"
	authmodel "backend/internal/domains/identity/model"
)

func (s *authService) loadActiveUser(userID uint64) (*authmodel.User, error) {
	// 统一加载已启用用户，避免各流程散落相同的鉴权分支。
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil || user.Status != 1 {
		return nil, errs.New(errs.CodeInvalidCredentials)
	}
	return user, nil
}

func (s *authService) isEmailSecondVerifyEnabled(userID uint64) (bool, error) {
	factor, err := s.authFactorRepo.GetByUserIDAndType(userID, authmodel.AuthFactorTypeEmail)
	if err != nil {
		return false, err
	}
	return factor != nil && factor.Enabled, nil
}

func (s *authService) getTotpFactorBundle(userID uint64) (*authmodel.UserAuthFactor, *authmodel.UserTotpFactor, error) {
	authFactor, err := s.authFactorRepo.GetByUserIDAndType(userID, authmodel.AuthFactorTypeTOTP)
	if err != nil {
		return nil, nil, err
	}
	if authFactor == nil {
		return nil, nil, nil
	}
	factor, err := s.totpFactorRepo.GetByFactorID(authFactor.ID)
	if err != nil {
		return nil, nil, err
	}
	return authFactor, factor, nil
}

func maskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	local := parts[0]
	if len(local) <= 1 {
		return "*@" + parts[1]
	}
	return local[:1] + strings.Repeat("*", max(1, len(local)-1)) + "@" + parts[1]
}

func max(left int, right int) int {
	if left > right {
		return left
	}
	return right
}

