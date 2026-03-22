package service

import (
	"sort"
	"strings"
	"time"

	iammodel "backend/internal/domains/iam/model"
	"backend/internal/domains/identity/dto"
	authmodel "backend/internal/domains/identity/model"
	"backend/internal/errs"
	"backend/internal/pkg/password"
)

func (s *authService) Logout(userID uint64, sessionID string) error {
	ok, err := s.sessionRepo.RevokeByIDForUser(sessionID, userID, time.Now())
	if err != nil {
		return err
	}
	if !ok {
		return errs.New(errs.CodeNotFound)
	}
	return nil
}

func (s *authService) Me(userID uint64) (dto.UserVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.UserVO{}, err
	}
	roleNames, err := s.loadRoleNames(user)
	if err != nil {
		return dto.UserVO{}, err
	}
	emailSecondVerify, err := s.isEmailSecondVerifyEnabled(user.ID)
	if err != nil {
		return dto.UserVO{}, err
	}
	return toUserVO(user, roleNames, emailSecondVerify), nil
}

func (s *authService) UpdateProfile(userID uint64, req dto.UpdateProfileRequest) (dto.UserVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.UserVO{}, err
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" {
		return dto.UserVO{}, errs.New(errs.CodeInvalidParams)
	}
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = user.Username
	}

	// 邮箱唯一性在更新前显式校验，避免把数据库约束错误直接透给前端。
	existingByEmail, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return dto.UserVO{}, err
	}
	if existingByEmail != nil && existingByEmail.ID != user.ID {
		return dto.UserVO{}, errs.New(errs.CodeEmailAlreadyExists)
	}

	emailChanged := !strings.EqualFold(user.Email, email)
	if emailChanged {
		if err := s.verifyEmailCode(email, "change_email", req.EmailCode); err != nil {
			return dto.UserVO{}, err
		}
	}
	user.Nickname = nickname
	user.Email = email
	if emailChanged {
		user.EmailVerified = true
	}
	if err := s.userRepo.UpdateProfile(user); err != nil {
		return dto.UserVO{}, err
	}

	roleNames, err := s.loadRoleNames(user)
	if err != nil {
		return dto.UserVO{}, err
	}
	emailSecondVerify, err := s.isEmailSecondVerifyEnabled(user.ID)
	if err != nil {
		return dto.UserVO{}, err
	}
	return toUserVO(user, roleNames, emailSecondVerify), nil
}

func (s *authService) Bootstrap(userID uint64) (dto.BootstrapVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.BootstrapVO{}, err
	}
	roleNames, err := s.loadRoleNames(user)
	if err != nil {
		return dto.BootstrapVO{}, err
	}

	emailSecondVerify, err := s.isEmailSecondVerifyEnabled(user.ID)
	if err != nil {
		return dto.BootstrapVO{}, err
	}
	preferences, err := s.getUserPreferences(user.ID)
	if err != nil {
		return dto.BootstrapVO{}, err
	}

	permissions, err := s.loadPermissions(user)
	if err != nil {
		return dto.BootstrapVO{}, err
	}
	menus, err := s.loadMenus(user)
	if err != nil {
		return dto.BootstrapVO{}, err
	}

	return dto.BootstrapVO{
		User:        toUserVO(user, roleNames, emailSecondVerify),
		Permissions: permissions,
		Menus:       buildMenuTree(menus),
		Preferences: toUserPreferencesVO(preferences),
	}, nil
}

func (s *authService) GetUserPreferences(userID uint64) (dto.UserPreferencesVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.UserPreferencesVO{}, err
	}

	preferences, err := s.getUserPreferences(user.ID)
	if err != nil {
		return dto.UserPreferencesVO{}, err
	}
	return toUserPreferencesVO(preferences), nil
}

func (s *authService) UpdateUserPreferences(userID uint64, req dto.UpdateUserPreferencesRequest) (dto.UserPreferencesVO, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.UserPreferencesVO{}, err
	}

	preferences, err := s.getUserPreferences(user.ID)
	if err != nil {
		return dto.UserPreferencesVO{}, err
	}
	preferences.Timezone = req.Timezone
	preferences.ListDensity = req.ListDensity
	preferences.DefaultHome = req.DefaultHome
	// 偏好设置按整页提交覆盖保存，避免仓储层继续演化成字段补丁集合。
	if err := s.preferencesRepo.Save(preferences); err != nil {
		return dto.UserPreferencesVO{}, err
	}
	return toUserPreferencesVO(preferences), nil
}

func (s *authService) Permissions(userID uint64) (dto.PermissionsResponse, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return dto.PermissionsResponse{}, err
	}

	permissions, err := s.loadPermissions(user)
	if err != nil {
		return dto.PermissionsResponse{}, err
	}
	return dto.PermissionsResponse{Permissions: permissions}, nil
}

func (s *authService) Menus(userID uint64) ([]dto.MenuTreeItem, error) {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return nil, err
	}

	menus, err := s.loadMenus(user)
	if err != nil {
		return nil, err
	}
	return buildMenuTree(menus), nil
}

func (s *authService) ChangePassword(userID uint64, req dto.ChangePasswordRequest) error {
	user, err := s.loadActiveUser(userID)
	if err != nil {
		return err
	}
	if err := password.Verify(user.PasswordHash, req.OldPassword); err != nil {
		return errs.New(errs.CodePasswordMismatch)
	}

	hash, err := password.Hash(req.NewPassword)
	if err != nil {
		return err
	}
	return s.userRepo.UpdatePassword(userID, hash)
}

func (s *authService) ListSessions(userID uint64, currentSessionID string) ([]dto.SessionVO, error) {
	now := time.Now()
	sessions, err := s.sessionRepo.ListActiveByUserID(userID, now)
	if err != nil {
		return nil, err
	}

	result := make([]dto.SessionVO, 0, len(sessions))
	for _, session := range sessions {
		result = append(result, dto.SessionVO{
			ID:         session.ID,
			DeviceID:   session.DeviceID,
			UserAgent:  session.UserAgent,
			IP:         session.IP,
			ExpiresAt:  session.ExpiresAt.Format(time.RFC3339),
			CreatedAt:  session.CreatedAt.Format(time.RFC3339),
			LastSeenAt: session.LastSeenAt.Format(time.RFC3339),
			RevokedAt:  formatTimePtr(session.RevokedAt),
			Current:    session.ID == currentSessionID,
		})
	}
	return result, nil
}

func (s *authService) KickSession(userID uint64, currentSessionID string, targetSessionID string) error {
	targetSessionID = strings.TrimSpace(targetSessionID)
	if targetSessionID == "" {
		return errs.New(errs.CodeInvalidParams)
	}
	if targetSessionID == currentSessionID {
		return errs.NewMsg(errs.CodeInvalidParams, "cannot kick current session")
	}

	ok, err := s.sessionRepo.RevokeByIDForUser(targetSessionID, userID, time.Now())
	if err != nil {
		return err
	}
	if !ok {
		return errs.New(errs.CodeNotFound)
	}
	return nil
}

func (s *authService) loadPermissions(user *authmodel.User) ([]string, error) {
	// 超级管理员只返回全局通配权限，避免和显式授权混在一起。
	if user.IsSuperuser {
		return []string{"*:*:*"}, nil
	}

	grants, err := s.rbacRepo.ListGrantPatternsByUserID(user.ID)
	if err != nil {
		return nil, err
	}
	sort.Strings(grants)
	return uniqueStrings(grants), nil
}

func (s *authService) loadRoleNames(user *authmodel.User) ([]string, error) {
	roleNames, err := s.rbacRepo.ListRoleNamesByUserID(user.ID)
	if err != nil {
		return nil, err
	}
	if len(roleNames) == 0 && user.IsSuperuser {
		// 没有显式角色绑定时，超级管理员仍返回一个可展示的真实身份名称。
		return []string{"Super Admin"}, nil
	}
	return roleNames, nil
}

func (s *authService) loadMenus(user *authmodel.User) ([]iammodel.Menu, error) {
	// 超级管理员直接拿全部目录和页面节点。
	if user.IsSuperuser {
		return s.rbacRepo.ListAllMenuNodes()
	}
	return s.rbacRepo.ListMenuNodesByUserID(user.ID)
}

func (s *authService) getUserPreferences(userID uint64) (*authmodel.UserPreferences, error) {
	preferences, err := s.preferencesRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if preferences != nil {
		return preferences, nil
	}
	// 旧账号没有偏好记录时只返回默认值，避免读接口承担补数据职责。
	return &authmodel.UserPreferences{
		UserID:      userID,
		Timezone:    authmodel.DefaultPreferenceTimezone,
		ListDensity: authmodel.DefaultPreferenceListDensity,
		DefaultHome: authmodel.DefaultPreferenceHome,
	}, nil
}
