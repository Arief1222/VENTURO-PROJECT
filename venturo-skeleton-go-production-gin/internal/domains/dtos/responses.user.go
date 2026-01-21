package dtos

import (
	"time"
	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
)

type UserResponse struct {
	ID              uuid.UUID     `json:"id"`
	Email           string        `json:"email"`
	Name            string        `json:"name"`
	Role            *RoleResponse `json:"role,omitempty"`
	IsActive        bool          `json:"is_active"`
	EmailVerified   bool          `json:"email_verified"`
	EmailVerifiedAt *time.Time    `json:"email_verified_at"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

func (UserResponse) FromModel(user *models.User) UserResponse {
	response := UserResponse{
		ID:              user.ID,
		Email:           user.Email,
		Name:            user.Name,
		IsActive:        user.IsActive,
		EmailVerified:   user.EmailVerified,
		EmailVerifiedAt: user.EmailVerifiedAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	}

	if user.Role != nil {
		roleResponse := RoleResponse{}.FromModel(user.Role)
		response.Role = &roleResponse
	}

	return response
}
