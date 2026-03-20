package zcash

import (
	"fmt"

	internalffi "github.com/ananya/zodl-binding-go/zcash/internal/ffi"
)

type ErrorCode string

const (
	ErrInvalidInput ErrorCode = "invalid_input"
	ErrParse        ErrorCode = "parse_error"
	ErrUnsupported  ErrorCode = "unsupported"
	ErrInternal     ErrorCode = "internal"
)

type Error struct {
	Code    ErrorCode
	Message string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return string(e.Code)
}

func wrapFFIError(err error) error {
	if err == nil {
		return nil
	}

	ffiErr, ok := err.(*internalffi.StatusError)
	if !ok {
		return &Error{
			Code:    ErrInternal,
			Message: err.Error(),
		}
	}

	return &Error{
		Code:    mapStatusCode(ffiErr.Status),
		Message: ffiErr.Message,
	}
}

func mapStatusCode(code int32) ErrorCode {
	switch code {
	case 1:
		return ErrInvalidInput
	case 2:
		return ErrParse
	case 3:
		return ErrUnsupported
	case 4:
		return ErrInternal
	default:
		return ErrorCode(fmt.Sprintf("status_%d", code))
	}
}
