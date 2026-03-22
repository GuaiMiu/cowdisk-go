package middleware

import (
	"net/http"
	"strings"

	"backend/internal/errs"
	adminrepo "backend/internal/domains/iam/repository"
	authrepo "backend/internal/domains/identity/repository"
	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

// Authorize 校验当前用户是否拥有目标权限。
func Authorize(userRepo authrepo.UserRepository, permissionRepo adminrepo.Repository, required string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := CurrentUserID(c)
		if !ok {
			response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
			c.Abort()
			return
		}

		user, err := userRepo.GetByID(userID)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, "authorize failed")
			c.Abort()
			return
		}
		if user == nil || user.Status != 1 {
			response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
			c.Abort()
			return
		}
		// 超级管理员直接放行，便于后台初始化阶段操作。
		if user.IsSuperuser {
			c.Next()
			return
		}

		grants, err := permissionRepo.ListGrantPatternsByUserID(userID)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, "authorize failed")
			c.Abort()
			return
		}
		if !hasPermission(grants, required) {
			response.Fail(c, http.StatusForbidden, errs.CodeForbidden, "permission denied")
			c.Abort()
			return
		}

		c.Next()
	}
}

func hasPermission(grants []string, required string) bool {
	required = strings.TrimSpace(required)
	if required == "" {
		return true
	}
	for _, grant := range grants {
		if permissionMatch(strings.TrimSpace(grant), required) {
			return true
		}
	}
	return false
}

func permissionMatch(grant string, required string) bool {
	if grant == "" {
		return false
	}
	grantParts := strings.Split(grant, ":")
	requiredParts := strings.Split(required, ":")
	if len(grantParts) != len(requiredParts) {
		return false
	}
	// 支持按段通配，便于角色使用 *:*:* 这类兜底授权。
	for i := range grantParts {
		if grantParts[i] == "*" {
			continue
		}
		if grantParts[i] != requiredParts[i] {
			return false
		}
	}
	return true
}

