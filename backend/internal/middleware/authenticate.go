package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"backend/internal/errs"
	"backend/internal/domains/identity/repository"
	"backend/internal/pkg/token"
	"backend/internal/response"
)

const authUserIDKey = "user_id"
const authSessionIDKey = "session_id"
const lastSeenRefreshInterval = 10 * time.Minute

// Authenticate 基于持久化的 session 表校验 Bearer Token。
func Authenticate(userRepo repository.UserRepository, sessionRepo repository.SessionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken, err := extractBearerToken(c.GetHeader("Authorization"))
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, err.Error())
			c.Abort()
			return
		}

		now := time.Now()
		session, err := sessionRepo.GetByTokenHash(token.HashToken(rawToken))
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, "authenticate failed")
			c.Abort()
			return
		}
		if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
			response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid token")
			c.Abort()
			return
		}

		user, err := userRepo.GetByID(session.UserID)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, "authenticate failed")
			c.Abort()
			return
		}
		if user == nil || user.Status != 1 {
			response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
			c.Abort()
			return
		}

		// 只在活跃时间超过阈值后回写，降低高频写库和缓存失效。
		if now.Sub(session.LastSeenAt) >= lastSeenRefreshInterval {
			if err := sessionRepo.UpdateLastSeen(token.HashToken(rawToken), now); err != nil {
				response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, "authenticate failed")
				c.Abort()
				return
			}
		}

		c.Set(authUserIDKey, user.ID)
		c.Set(authSessionIDKey, session.ID)
		c.Next()
	}
}

func CurrentUserID(c *gin.Context) (uint64, bool) {
	value, ok := c.Get(authUserIDKey)
	if !ok {
		return 0, false
	}
	id, ok := value.(uint64)
	return id, ok
}

func CurrentSessionID(c *gin.Context) (string, bool) {
	value, ok := c.Get(authSessionIDKey)
	if !ok {
		return "", false
	}
	id, ok := value.(string)
	return id, ok
}

// extractBearerToken 只接受标准的 Authorization: Bearer <token> 格式。
func extractBearerToken(header string) (string, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return "", errors.New("missing bearer token")
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", errors.New("invalid authorization header")
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", errors.New("missing bearer token")
	}

	return token, nil
}

