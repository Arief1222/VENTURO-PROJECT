package entity

import (
	"time"

	"venturo-go-skeleton/features/user_management/errs"
	"venturo-go-skeleton/internal/db/models"
	"venturo-go-skeleton/pkg/utils"

	"github.com/google/uuid"
)

type User struct {
	*models.User
}

func NewUser(email, name, hashedPassword string) *User {
	return &User{
		User: &models.User{
			ID:            uuid.New(),
			Email:         email,
			Name:          name,
			Password:      hashedPassword,
			IsActive:      true,
			EmailVerified: false,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		},
	}
}

func NewUserFromModel(user *models.User) *User {
	return &User{User: user}
}

func (u *User) CanLogin() error {
	if !u.IsActive {
		return errs.ErrAccountInactive
	}
	if !u.EmailVerified {
		return errs.ErrEmailNotVerified
	}
	return nil
}

func (u *User) ValidatePassword(plainPassword string) error {
	if !utils.CheckPasswordHash(plainPassword, u.Password) {
		return errs.ErrInvalidCredentials
	}
	return nil
}

func (u *User) ChangePassword(currentPassword, newPassword string) error {
	if e := u.ValidatePassword(currentPassword); e != nil {
		return errs.ErrInvalidCredentials
	}

	hashedPassword, e := utils.HashPassword(newPassword)
	if e != nil {
		return utils.HashingError(e)
	}

	u.Password = hashedPassword
	u.UpdatedAt = time.Now()
	return nil
}

func (u *User) VerifyEmail() error {
	if u.EmailVerified {
		return errs.ErrEmailAlreadyVerified
	}

	now := time.Now()
	u.EmailVerified = true
	u.EmailVerifiedAt = &now
	u.UpdatedAt = now
	return nil
}

func (u *User) UpdateProfile(name, email string) error {
	updated := false

	if name != "" && name != u.Name {
		u.Name = name
		updated = true
	}

	if email != "" && email != u.Email {
		u.Email = email
		u.EmailVerified = false
		u.EmailVerifiedAt = nil
		updated = true
	}

	if updated {
		u.UpdatedAt = time.Now()
	}

	return nil
}

func (u *User) Deactivate() {
	u.IsActive = false
	u.UpdatedAt = time.Now()
}

func (u *User) Activate() {
	u.IsActive = true
	u.UpdatedAt = time.Now()
}

func (u *User) IsEmailVerificationRequired() bool {
	return !u.EmailVerified
}

func (u *User) GenerateVerificationToken() string {
	return uuid.New().String()
}

func (u *User) HasRole(roleName string) bool {
	return u.Role != nil && u.Role.Name == roleName
}

func (u *User) HasPermission(permissionName string) bool {
	if u.Role == nil {
		return false
	}
	for _, permission := range u.Role.Permissions {
		if permission.Name == permissionName {
			return true
		}
	}
	return false
}
