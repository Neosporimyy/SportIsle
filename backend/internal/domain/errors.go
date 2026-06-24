package domain

import "errors"

type ErrorCode string

const (
	ErrCodeNotFound     ErrorCode = "NOT FOUND"
	ErrCodeConflict     ErrorCode = "CONFLICT"
	ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrCodeBadRequest   ErrorCode = "BAD REQUEST"
	ErrCodeForbidden    ErrorCode = "FORBIDDEN"
	ErrCodeValidation   ErrorCode = "VALIDATION ERROR"
	ErrCodeExpired      ErrorCode = "EXPIRED"
	ErrCodeTooMany      ErrorCode = "TOO MANY REQUESTS"
	ErrCodeInternal     ErrorCode = "INTERNAL ERROR"
	ErrCodeUnavailable  ErrorCode = "SERVICE UNAVAILABLE"
)

type AppError struct {
	Code    ErrorCode
	Message string
	Err     error
}

func (e *AppError) Error() string { return e.Message }
func (e *AppError) Unwrap() error { return e.Err }

func NewNotFound(entity string) *AppError {
	return &AppError{
		Code:    ErrCodeNotFound,
		Message: entity + " not found",
	}
}

func NewConflict(msg string) *AppError {
	return &AppError{Code: ErrCodeConflict, Message: msg}
}

func NewValidation(msg string) *AppError {
	return &AppError{Code: ErrCodeValidation, Message: msg}
}

func NewUnauthorized(msg string) *AppError {
	return &AppError{Code: ErrCodeUnauthorized, Message: msg}
}
func NewBadRequest(msg string) *AppError {
	return &AppError{Code: ErrCodeBadRequest, Message: msg}
}
func NewForbidden(msg string) *AppError {
	return &AppError{Code: ErrCodeForbidden, Message: msg}
}

func NewInternal(err error) *AppError {
	return &AppError{
		Code:    ErrCodeInternal,
		Message: "An internal error occurred, please contact support",
		Err:     err,
	}
}

func NewTooMany(msg string) *AppError {
	return &AppError{Code: ErrCodeTooMany, Message: msg}
}

func NewExpired(msg string) *AppError {
	return &AppError{Code: ErrCodeExpired, Message: msg}
}
func NewUnavailable(msg string) *AppError {
	return &AppError{Code: ErrCodeUnavailable, Message: msg}
}

func PassThrough(err error) error {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return err
	}
	return NewInternal(err)

}
