package utils

import (
	"fmt"
	"net/http"

	"venturo-go-skeleton/pkg/logger"
)

// Error represents a business logic error with code and message
type Error struct {
	Code    int    // Business logic error code
	Message string // User-friendly error message
}

// Error implements the error interface
func (e *Error) Error() string {
	return e.Message
}

func (e *Error) GetCode() int {
	return e.Code
}

// NewError creates a new business error
func NewError(message string, err error) *Error {
	logger.LogError(fmt.Sprintf("Error %s: %v", message, err))
	return &Error{
		Code:    http.StatusInternalServerError,
		Message: message,
	}
}

// SetCode sets the error code and returns the Error for method chaining
func (e *Error) SetCode(code int) *Error {
	e.Code = code
	return e
}

// Global infrastructure error constructors (preserve underlying errors)
func DatabaseError(err error) *Error {
	return NewError("Database error occurred", err).SetCode(http.StatusInternalServerError)
}

func ValidationError(field string, err error) *Error {
	message := fmt.Sprintf("Validation failed for field: %s", field)
	return NewError(message, err).SetCode(http.StatusBadRequest)
}

func HashingError(err error) *Error {
	return NewError("Password hashing failed", err).SetCode(http.StatusInternalServerError)
}

func TokenGenerationError(err error) *Error {
	return NewError("Token generation failed", err).SetCode(http.StatusInternalServerError)
}

func EmailSendError(err error) *Error {
	return NewError("Email sending failed", err).SetCode(http.StatusInternalServerError)
}

func ExternalServiceError(service string, err error) *Error {
	message := fmt.Sprintf("External service error: %s", service)
	return NewError(message, err).SetCode(http.StatusServiceUnavailable)
}

func NetworkError(err error) *Error {
	return NewError("Network error occurred", err).SetCode(http.StatusServiceUnavailable)
}

func FileSystemError(err error) *Error {
	return NewError("File system error occurred", err).SetCode(http.StatusInternalServerError)
}

func AuthenticationError(err error) *Error {
	return NewError("Authentication failed", err).SetCode(http.StatusUnauthorized)
}

func AuthorizationError(err error) *Error {
	return NewError("Authorization failed", err).SetCode(http.StatusForbidden)
}
