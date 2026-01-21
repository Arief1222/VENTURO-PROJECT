package dto

import (
	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
)

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Name     string `json:"name" validate:"required"`
}

func (r RegisterRequest) ToModel() *models.User {
	return &models.User{
		ID:    uuid.New(),
		Email: r.Email,
		Name:  r.Name,
	}
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdateAccountRequest struct {
	Name  string `json:"name" validate:"omitempty"`
	Email string `json:"email" validate:"omitempty,email"`
}

func (r UpdateAccountRequest) UpdateModel(user *models.User) {
	if r.Name != "" {
		user.Name = r.Name
	}
	if r.Email != "" {
		user.Email = r.Email
	}
}

type ResendVerificationRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}
