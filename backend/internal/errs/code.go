package errs

type Code int

const (
	CodeOK Code = 0
)

// Common 1xxxx
const (
	CodeInvalidParams Code = 10001
	CodeForbidden     Code = 10003
	CodeNotFound      Code = 10004
	CodeInternal      Code = 10005
)

// Auth 2xxxx
const (
	CodeUserAlreadyExists     Code = 20001
	CodeInvalidCredentials    Code = 20002
	CodeEmailAlreadyExists    Code = 20003
	CodeUserLocked            Code = 20004
	CodePasswordMismatch      Code = 20005
	CodeUserDisabled          Code = 20006
	CodeEmailCodeInvalid      Code = 20007
	CodeEmailCodeExpired      Code = 20008
	CodeLoginChallengeInvalid Code = 20009
	CodeEmailCodeTooFrequent  Code = 20010
	CodeEmailNotVerified      Code = 20011
	CodeTotpAlreadyEnabled    Code = 20012
	CodeTotpNotSetup          Code = 20013
	CodeTotpCodeInvalid       Code = 20014
	CodeRecoveryCodeInvalid   Code = 20015
)

func Message(code Code) string {
	switch code {
	case CodeOK:
		return "ok"
	case CodeInvalidParams:
		return "invalid params"
	case CodeForbidden:
		return "forbidden"
	case CodeNotFound:
		return "resource not found"
	case CodeUserAlreadyExists:
		return "user already exists"
	case CodeInvalidCredentials:
		return "invalid credentials"
	case CodeEmailAlreadyExists:
		return "email already exists"
	case CodeUserLocked:
		return "account is temporarily locked"
	case CodePasswordMismatch:
		return "password mismatch"
	case CodeUserDisabled:
		return "account is disabled"
	case CodeEmailCodeInvalid:
		return "email code is invalid"
	case CodeEmailCodeExpired:
		return "email code has expired"
	case CodeLoginChallengeInvalid:
		return "login challenge is invalid"
	case CodeEmailCodeTooFrequent:
		return "email code request is too frequent"
	case CodeEmailNotVerified:
		return "email is not verified"
	case CodeTotpAlreadyEnabled:
		return "totp is already enabled"
	case CodeTotpNotSetup:
		return "totp is not set up"
	case CodeTotpCodeInvalid:
		return "totp code is invalid"
	case CodeRecoveryCodeInvalid:
		return "recovery code is invalid"
	case CodeInternal:
		return "internal error"
	default:
		return "internal error"
	}
}

