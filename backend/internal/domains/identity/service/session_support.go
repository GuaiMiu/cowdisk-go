package service

import (
	"strings"
	"time"

	"backend/internal/domains/identity/dto"
	authmodel "backend/internal/domains/identity/model"
	"backend/internal/pkg/token"
	"backend/internal/pkg/uid"
)

// issueSessionToken 生成返回给客户端的 opaque token。
func (s *authService) issueSessionToken() (string, error) {
	return token.NewOpaqueToken()
}

func (s *authService) createSession(userID uint64, signedToken string, now time.Time, meta LoginMeta) error {
	expiresAt := now.Add(time.Duration(s.tokenTTLHour) * time.Hour)

	// 只保存 token 哈希，避免数据库泄露后可直接冒用会话。
	session := &authmodel.Session{
		ID:         uid.NewSortableID(now),
		UserID:     userID,
		TokenHash:  token.HashToken(signedToken),
		DeviceID:   strings.TrimSpace(meta.DeviceID),
		UserAgent:  strings.TrimSpace(meta.UserAgent),
		IP:         strings.TrimSpace(meta.IP),
		ExpiresAt:  expiresAt,
		CreatedAt:  now,
		LastSeenAt: now,
	}

	return s.sessionRepo.Create(session)
}

func (s *authService) finalizeLogin(userID uint64, user dto.UserVO, now time.Time, meta LoginMeta) (dto.LoginResponse, error) {
	// 登录成功后的会话创建统一收口，避免多种二验方式复制同一段收尾逻辑。
	sessionToken, err := s.issueSessionToken()
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if err := s.pruneActiveSessions(userID, now); err != nil {
		return dto.LoginResponse{}, err
	}
	if err := s.createSession(userID, sessionToken, now, meta); err != nil {
		return dto.LoginResponse{}, err
	}
	return dto.LoginResponse{
		Token: sessionToken,
		User:  user,
	}, nil
}

func (s *authService) pruneActiveSessions(userID uint64, now time.Time) error {
	sessions, err := s.sessionRepo.ListActiveByUserID(userID, now)
	if err != nil {
		return err
	}
	if len(sessions) < maxActiveSessionsPerUser {
		return nil
	}

	for i := maxActiveSessionsPerUser - 1; i < len(sessions); i++ {
		if _, err := s.sessionRepo.RevokeByIDForUser(sessions[i].ID, userID, now); err != nil {
			return err
		}
	}
	return nil
}

