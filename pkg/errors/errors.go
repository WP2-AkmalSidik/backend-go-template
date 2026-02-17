package errors

import (
	"fmt"
	"net/http"
)

// AppError is the standard error struct for the application
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
	Cause   error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

// New creates a new AppError
func New(code string, message string, status int, cause error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
		Cause:   cause,
	}
}

// Common Errors
func BadRequest(message string) *AppError {
	return New("BAD_REQUEST", message, http.StatusBadRequest, nil)
}

func NotFound(message string) *AppError {
	return New("NOT_FOUND", message, http.StatusNotFound, nil)
}

func InternalServerError(err error) *AppError {
	return New("INTERNAL_SERVER_ERROR", "Internal Server Error", http.StatusInternalServerError, err)
}

func Unauthorized(message string) *AppError {
	return New("UNAUTHORIZED", message, http.StatusUnauthorized, nil)
}

func Forbidden(message string) *AppError {
	return New("FORBIDDEN", message, http.StatusForbidden, nil)
}

func Conflict(message string) *AppError {
	return New("CONFLICT", message, http.StatusConflict, nil)
}

func UnprocessableEntity(message string) *AppError {
	return New("UNPROCESSABLE_ENTITY", message, http.StatusUnprocessableEntity, nil)
}
