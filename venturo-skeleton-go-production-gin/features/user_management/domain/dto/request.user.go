package dto

import (
	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Name     string `json:"name" validate:"required"`
	RoleID   string `json:"role_id" validate:"omitempty,uuid"`
}

func (r CreateUserRequest) ToModel() *models.User {
	var roleID *uuid.UUID
	if r.RoleID != "" {
		if parsed, err := uuid.Parse(r.RoleID); err == nil {
			roleID = &parsed
		}
	}

	return &models.User{
		ID:            uuid.New(),
		Email:         r.Email,
		Name:          r.Name,
		RoleID:        roleID,
		IsActive:      true,
		EmailVerified: true,
	}
}

type UpdateUserRequest struct {
	ID       string     `uri:"id" validate:"required,uuid"`
	Email    string     `json:"email" validate:"omitempty,email"`
	Name     string     `json:"name" validate:"omitempty"`
	RoleID   *uuid.UUID `json:"role_id"`
	IsActive *bool      `json:"is_active"`
}

func (r UpdateUserRequest) GetID() uuid.UUID {
	userID, err := uuid.Parse(r.ID)
	if err != nil {
		return uuid.Nil
	}
	return userID
}

func (r UpdateUserRequest) UpdateModel(user *models.User) {
	if r.Email != "" {
		user.Email = r.Email
	}
	if r.Name != "" {
		user.Name = r.Name
	}
	if r.RoleID != nil {
		user.RoleID = r.RoleID
	}
	if r.IsActive != nil {
		user.IsActive = *r.IsActive
	}
}

type ListUsersQuery struct {
	Page     int    `query:"page"`
	Limit    int    `query:"limit"`
	Search   string `query:"search"`
	RoleID   string `query:"role_id"`
	IsActive string `query:"is_active"`
	WithRole bool   `query:"with_role"`
}

func (q ListUsersQuery) GetPage() int {
	if q.Page <= 0 {
		return 1
	}
	return q.Page
}

func (q ListUsersQuery) GetLimit() int {
	if q.Limit <= 0 {
		return 10
	}
	if q.Limit > 100 {
		return 100
	}
	return q.Limit
}

func (q ListUsersQuery) GetOffset() int {
	return (q.GetPage() - 1) * q.GetLimit()
}
