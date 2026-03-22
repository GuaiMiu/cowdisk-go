package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"backend/internal/errs"
	"backend/internal/middleware"
	"backend/internal/response"
)

func (h *Handler) failServiceError(c *gin.Context, err error, fallbackMessage string) {
	if bizErr, ok := errors.AsType[*errs.Error](err); ok {
		response.Fail(c, errs.HTTPStatus(bizErr.Code), bizErr.Code, bizErr.Message)
		return
	}
	response.Fail(c, http.StatusInternalServerError, errs.CodeInternal, fallbackMessage)
}

func mustAuthContext(c *gin.Context) (uint64, string, bool) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid user")
		return 0, "", false
	}
	sessionID, ok := middleware.CurrentSessionID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, errs.CodeInvalidCredentials, "invalid session")
		return 0, "", false
	}
	return userID, sessionID, true
}

func resolveAuthBindError(err error) string {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		// 认证接口只返回首个字段错误，避免把内部校验细节直接暴露给用户。
		return mapAuthValidationMessage(validationErrs[0])
	}

	if strings.Contains(err.Error(), "invalid character") {
		return "invalid request body"
	}

	return "invalid params"
}

func mapAuthValidationMessage(fieldErr validator.FieldError) string {
	switch fieldErr.Field() {
	case "Username":
		switch fieldErr.Tag() {
		case "required":
			return "username is required"
		case "min":
			return "username must be at least 3 characters"
		case "max":
			return "username must be 64 characters or fewer"
		}
	case "Password":
		switch fieldErr.Tag() {
		case "required":
			return "password is required"
		case "min":
			return "password must be at least 6 characters"
		case "max":
			return "password must be 72 characters or fewer"
		}
	case "Email":
		switch fieldErr.Tag() {
		case "required":
			return "email is required"
		case "email":
			return "email format is invalid"
		case "max":
			return "email must be 128 characters or fewer"
		}
	case "EmailCode":
		switch fieldErr.Tag() {
		case "required":
			return "email code is required"
		case "len":
			return "email code must be 6 digits"
		}
	case "Scene":
		if fieldErr.Tag() == "oneof" {
			return "scene is invalid"
		}
	case "Nickname":
		if fieldErr.Tag() == "max" {
			return "nickname must be 64 characters or fewer"
		}
	case "OldPassword":
		switch fieldErr.Tag() {
		case "required":
			return "current password is required"
		case "min":
			return "current password must be at least 6 characters"
		case "max":
			return "current password must be 72 characters or fewer"
		}
	case "NewPassword":
		switch fieldErr.Tag() {
		case "required":
			return "new password is required"
		case "min":
			return "new password must be at least 6 characters"
		case "max":
			return "new password must be 72 characters or fewer"
		}
	case "ChallengeToken":
		if fieldErr.Tag() == "required" {
			return "challenge token is required"
		}
	case "TotpCode":
		switch fieldErr.Tag() {
		case "required":
			return "totp code is required"
		case "len":
			return "totp code must be 6 digits"
		}
	case "RecoveryCode":
		switch fieldErr.Tag() {
		case "required":
			return "recovery code is required"
		case "min", "max":
			return "recovery code format is invalid"
		}
	case "CurrentPassword":
		switch fieldErr.Tag() {
		case "required":
			return "current password is required"
		case "min":
			return "current password must be at least 6 characters"
		case "max":
			return "current password must be 72 characters or fewer"
		}
	case "Timezone":
		if fieldErr.Tag() == "oneof" {
			return "timezone is invalid"
		}
	case "ListDensity":
		if fieldErr.Tag() == "oneof" {
			return "list density is invalid"
		}
	case "DefaultHome":
		if fieldErr.Tag() == "oneof" {
			return "default home is invalid"
		}
	}

	return "invalid params"
}
