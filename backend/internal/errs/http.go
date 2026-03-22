package errs

import "net/http"

func HTTPStatus(code Code) int {
	switch code {
	case CodeInvalidParams:
		return http.StatusBadRequest
	case CodeForbidden:
		return http.StatusForbidden
	case CodeNotFound:
		return http.StatusNotFound
	case CodeUserAlreadyExists:
		return http.StatusConflict
	case CodeEmailAlreadyExists:
		return http.StatusConflict
	case CodeInvalidCredentials:
		return http.StatusUnauthorized
	case CodeUserLocked:
		return http.StatusLocked
	case CodePasswordMismatch:
		return http.StatusUnauthorized
	case CodeUserDisabled:
		return http.StatusForbidden
	case CodeEmailCodeInvalid, CodeEmailCodeExpired, CodeLoginChallengeInvalid:
		return http.StatusUnauthorized
	case CodeEmailCodeTooFrequent:
		return http.StatusTooManyRequests
	case CodeEmailNotVerified:
		return http.StatusForbidden
	case CodeTotpAlreadyEnabled:
		return http.StatusConflict
	case CodeTotpNotSetup:
		return http.StatusBadRequest
	case CodeTotpCodeInvalid:
		return http.StatusUnauthorized
	case CodeRecoveryCodeInvalid:
		return http.StatusUnauthorized
	case CodeInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

