package errs

import "fmt"

type Error struct {
	Code    Code
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e.Cause == nil {
		return fmt.Sprintf("biz error: code=%d message=%s", e.Code, e.Message)
	}
	return fmt.Sprintf("biz error: code=%d message=%s cause=%v", e.Code, e.Message, e.Cause)
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func New(code Code) *Error {
	return &Error{
		Code:    code,
		Message: Message(code),
	}
}

func NewMsg(code Code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

func Wrap(code Code, cause error) *Error {
	return &Error{
		Code:    code,
		Message: Message(code),
		Cause:   cause,
	}
}

