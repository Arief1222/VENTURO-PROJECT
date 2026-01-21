package dtos

import (
	"time"
	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
)

type RoleResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Permissions []string  `json:"permissions,omitempty"`
}

func (RoleResponse) FromModel(role *models.Role) RoleResponse {
	permissions := make([]string, len(role.Permissions))
	for i, permission := range role.Permissions {
		permissions[i] = permission.Name
	}

	return RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		IsActive:    role.IsActive,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
		Permissions: permissions,
	}
}
