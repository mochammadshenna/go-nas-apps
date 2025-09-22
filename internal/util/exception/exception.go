package exception

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"go-nas-apps/internal/util/exceptioncode"
)

// Custom error types
var (
	ErrUserNotFound     = NewCustomError(exceptioncode.CodeDataNotFound, "user not found")
	ErrFileNotFound     = NewCustomError(exceptioncode.CodeDataNotFound, "file not found")
	ErrInvalidInput     = NewCustomError(exceptioncode.CodeValidationError, "invalid input")
	ErrUnauthorized     = NewCustomError(exceptioncode.CodeUnauthorized, "unauthorized")
	ErrTokenInvalid     = NewCustomError(exceptioncode.CodeTokenInvalid, "invalid or expired token")
	ErrDatabaseError    = NewCustomError(exceptioncode.CodeInternalError, "database error")
	ErrValidationFailed = NewCustomError(exceptioncode.CodeValidationError, "validation failed")
)

// CustomError represents a custom error
type CustomError struct {
	Code    string
	Message string
	Cause   error
}

func (e *CustomError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

// NewCustomError creates a new custom error
func NewCustomError(code, message string) *CustomError {
	return &CustomError{
		Code:    code,
		Message: message,
	}
}

// NewCustomErrorWithCause creates a new custom error with cause
func NewCustomErrorWithCause(code, message string, cause error) *CustomError {
	return &CustomError{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// GetErrorCode returns the error code
func GetErrorCode(err error) string {
	if customErr, ok := err.(*CustomError); ok {
		return customErr.Code
	}
	return exceptioncode.CodeInternalError
}

// IsErrorType checks if error is of specific type
func IsErrorType(err error, errorType string) bool {
	if customErr, ok := err.(*CustomError); ok {
		return customErr.Code == errorType
	}
	return false
}

// TranslatePostgresError translates PostgreSQL errors to custom errors
func TranslatePostgresError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}

	errStr := err.Error()
	if strings.Contains(errStr, "duplicate key") {
		return NewCustomErrorWithCause(exceptioncode.CodeValidationError, "duplicate entry", err)
	}

	if strings.Contains(errStr, "violates not-null constraint") {
		return NewCustomErrorWithCause(exceptioncode.CodeValidationError, "required field missing", err)
	}

	if strings.Contains(errStr, "violates check constraint") {
		return NewCustomErrorWithCause(exceptioncode.CodeValidationError, "invalid value", err)
	}

	if err == sql.ErrNoRows {
		return ErrUserNotFound
	}

	return NewCustomErrorWithCause(exceptioncode.CodeInternalError, "database operation failed", err)
}
