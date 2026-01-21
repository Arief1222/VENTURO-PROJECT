package errs

import (
	"errors"
	"net/http"

	"venturo-go-skeleton/pkg/utils"
)

// Auth-specific errors
var (
	ErrInvalidCredentials        = utils.NewError("Invalid email or password", nil).SetCode(http.StatusUnauthorized)
	ErrAccountInactive           = utils.NewError("Account is inactive", nil).SetCode(http.StatusForbidden)
	ErrEmailNotVerified          = utils.NewError("Email is not verified", nil).SetCode(http.StatusForbidden)
	ErrEmailAlreadyVerified      = utils.NewError("Email is already verified", nil).SetCode(http.StatusBadRequest)
	ErrInvalidToken              = utils.NewError("Invalid or expired token", nil).SetCode(http.StatusBadRequest)
	ErrTokenExpired              = utils.NewError("Token has expired", nil).SetCode(http.StatusBadRequest)
	ErrTokenNotFound             = utils.NewError("Token not found", nil).SetCode(http.StatusNotFound)
	ErrSessionExpired            = utils.NewError("Session has expired", nil).SetCode(http.StatusUnauthorized)
	ErrSessionInvalid            = utils.NewError("Invalid session", nil).SetCode(http.StatusUnauthorized)
	ErrPasswordResetTokenNotFound = utils.NewError("Password reset token not found or expired", nil).SetCode(http.StatusNotFound)
	ErrPasswordResetFailed       = utils.NewError("Failed to reset password", nil).SetCode(http.StatusBadRequest)
)

// User-specific errors
var (
	ErrUserNotFound         = utils.NewError("User not found", nil).SetCode(http.StatusNotFound)
	ErrUserAlreadyExists    = utils.NewError("User already exists", nil).SetCode(http.StatusConflict)
	ErrEmailAlreadyExists   = utils.NewError("Email is already registered", nil).SetCode(http.StatusConflict)
	ErrUserDeleted          = utils.NewError("User has been deleted", nil).SetCode(http.StatusBadRequest)
	ErrUserAlreadyDeleted   = utils.NewError("User is already deleted", nil).SetCode(http.StatusBadRequest)
	ErrUserAlreadyActive    = utils.NewError("User is already active", nil).SetCode(http.StatusBadRequest)
	ErrUserAlreadyInactive  = utils.NewError("User is already inactive", nil).SetCode(http.StatusBadRequest)
	ErrCannotDeleteSelf     = utils.NewError("Cannot delete your own account", nil).SetCode(http.StatusForbidden)
	ErrCannotDeactivateSelf = utils.NewError("Cannot deactivate your own account", nil).SetCode(http.StatusForbidden)
)

// Role-specific errors
var (
	ErrRoleNotFound          = utils.NewError("Role not found", nil).SetCode(http.StatusNotFound)
	ErrRoleAlreadyExists     = utils.NewError("Role already exists", nil).SetCode(http.StatusConflict)
	ErrRoleNameAlreadyExists = utils.NewError("Role name is already taken", nil).SetCode(http.StatusConflict)
	ErrRoleDeleted           = utils.NewError("Role has been deleted", nil).SetCode(http.StatusBadRequest)
	ErrRoleAlreadyDeleted    = utils.NewError("Role is already deleted", nil).SetCode(http.StatusBadRequest)
	ErrRoleAlreadyActive     = utils.NewError("Role is already active", nil).SetCode(http.StatusBadRequest)
	ErrRoleAlreadyInactive   = utils.NewError("Role is already inactive", nil).SetCode(http.StatusBadRequest)
	ErrRoleProtected         = utils.NewError("Cannot modify protected role", nil).SetCode(http.StatusForbidden)
	ErrRoleAssignedToUsers   = utils.NewError("Cannot delete role, it is currently assigned to one or more users", nil).SetCode(http.StatusBadRequest)
)

// Shared errors
var (
	ErrInvalidRole             = utils.NewError("Invalid role specified", nil).SetCode(http.StatusBadRequest)
	ErrInvalidPermissions      = utils.NewError("One or more permissions are invalid", nil).SetCode(http.StatusBadRequest)
	ErrInsufficientPermissions = utils.NewError("Insufficient permissions", nil).SetCode(http.StatusForbidden)
	ErrInvalidPagination       = utils.NewError("Invalid pagination parameters", nil).SetCode(http.StatusBadRequest)
)

// Helper functions
func NewDomainError(message string, err error, code int) *utils.Error {
	return utils.NewError(message, err).SetCode(code)
}

func IsDomainError(err error) bool {
	var utilsErr *utils.Error
	return errors.As(err, &utilsErr)
}

func GetErrorCode(err error) int {
	var utilsErr *utils.Error
	if errors.As(err, &utilsErr) {
		return utilsErr.Code
	}
	return http.StatusInternalServerError
}
