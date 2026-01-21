package dto

import (
	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
)

type CreateRoleRequest struct {
	Name        string   `json:"name" validate:"required,min=3,max=100"`
	Description string   `json:"description" validate:"max=500"`
	Permissions []string `json:"permissions"`
}

func (r CreateRoleRequest) ToModel() *models.Role {
	return &models.Role{
		ID:          uuid.New(),
		Name:        r.Name,
		Description: r.Description,
		IsActive:    true,
	}
}

type UpdateRoleRequest struct {
	ID          string   `uri:"id" validate:"required,uuid"`
	Name        *string  `json:"name" validate:"omitempty,min=3,max=100"`
	Description *string  `json:"description" validate:"omitempty,max=500"`
	IsActive    *bool    `json:"is_active"`
	Permissions []string `json:"permissions"`
}

func (r UpdateRoleRequest) GetID() uuid.UUID {
	roleID, err := uuid.Parse(r.ID)
	if err != nil {
		return uuid.Nil
	}
	return roleID
}

func (r UpdateRoleRequest) UpdateModel(role *models.Role) {
	if r.Name != nil {
		role.Name = *r.Name
	}
	if r.Description != nil {
		role.Description = *r.Description
	}
	if r.IsActive != nil {
		role.IsActive = *r.IsActive
	}
}

type ListRolesQuery struct {
	Page            int    `query:"page"`
	Limit           int    `query:"limit"`
	Search          string `query:"search"`
	IsActive        string `query:"is_active"`
	WithPermissions bool   `query:"with_permissions"`
}

func (q ListRolesQuery) GetPage() int {
	if q.Page <= 0 {
		return 1
	}
	return q.Page
}

func (q ListRolesQuery) GetLimit() int {
	if q.Limit <= 0 {
		return 10
	}
	if q.Limit > 100 {
		return 100
	}
	return q.Limit
}

func (q ListRolesQuery) GetOffset() int {
	return (q.GetPage() - 1) * q.GetLimit()
}
