// Package apperror defines the application error type that usecases and
// repositories return; shared/response turns it into an HTTP response.
package apperror

import (
	"errors"
	"net/http"
)

// AppError is an error that knows how it should surface to the client.
type AppError struct {
	Code       string // stable machine-readable code, e.g. "EMAIL_TAKEN"
	Message    string // user-facing message (Thai, per PRD)
	HTTPStatus int
	Err        error // wrapped cause; never sent to the client
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

// As extracts an *AppError from err, if any.
func As(err error) (*AppError, bool) {
	var ae *AppError
	ok := errors.As(err, &ae)
	return ae, ok
}

func newErr(status int, code, msg string, cause ...error) *AppError {
	e := &AppError{Code: code, Message: msg, HTTPStatus: status}
	if len(cause) > 0 {
		e.Err = cause[0]
	}
	return e
}

func BadRequest(code, msg string, cause ...error) *AppError {
	return newErr(http.StatusBadRequest, code, msg, cause...)
}

func Unauthorized(code, msg string, cause ...error) *AppError {
	return newErr(http.StatusUnauthorized, code, msg, cause...)
}

func Forbidden(code, msg string, cause ...error) *AppError {
	return newErr(http.StatusForbidden, code, msg, cause...)
}

func NotFound(code, msg string, cause ...error) *AppError {
	return newErr(http.StatusNotFound, code, msg, cause...)
}

func Conflict(code, msg string, cause ...error) *AppError {
	return newErr(http.StatusConflict, code, msg, cause...)
}

func TooManyRequests(code, msg string, cause ...error) *AppError {
	return newErr(http.StatusTooManyRequests, code, msg, cause...)
}

func Unavailable(code, msg string, cause ...error) *AppError {
	return newErr(http.StatusServiceUnavailable, code, msg, cause...)
}

// Internal wraps an unexpected error. The message is generic on purpose.
func Internal(cause error) *AppError {
	return newErr(http.StatusInternalServerError, "INTERNAL", "เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง", cause)
}
