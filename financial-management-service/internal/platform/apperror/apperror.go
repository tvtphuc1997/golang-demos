package apperror

import (
	"errors"
	"net/http"

	"financial-management-service/internal/platform/i18n"
)

const (
	CodeValidation   = "VALIDATION_ERROR"
	CodeUnauthorized = "UNAUTHORIZED"
	CodeNotFound     = "NOT_FOUND"
	CodeConflict     = "CONFLICT"
	CodeInternal     = "INTERNAL_ERROR"
)

type Error struct {
	Status int
	Code   string
	Key    string
	Params i18n.Params
}

func (e *Error) Error() string {
	return e.Message(i18n.EN)
}

func (e *Error) Message(lang i18n.Lang) string {
	return i18n.T(lang, e.Key, e.Params)
}

func (e *Error) With(name string, value any) *Error {
	if e.Params == nil {
		e.Params = i18n.Params{}
	}
	e.Params[name] = value
	return e
}

func Validation(key string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: CodeValidation, Key: key}
}

func TooLarge(key string) *Error {
	return &Error{Status: http.StatusRequestEntityTooLarge, Code: CodeValidation, Key: key}
}

func Unauthorized(key string) *Error {
	return &Error{Status: http.StatusUnauthorized, Code: CodeUnauthorized, Key: key}
}

func NotFound(key string) *Error {
	return &Error{Status: http.StatusNotFound, Code: CodeNotFound, Key: key}
}

func Conflict(key string) *Error {
	return &Error{Status: http.StatusConflict, Code: CodeConflict, Key: key}
}

func Internal() *Error {
	return &Error{Status: http.StatusInternalServerError, Code: CodeInternal, Key: "internal"}
}

func IsNotFound(err error) bool {
	var appErr *Error
	return errors.As(err, &appErr) && appErr.Code == CodeNotFound
}
