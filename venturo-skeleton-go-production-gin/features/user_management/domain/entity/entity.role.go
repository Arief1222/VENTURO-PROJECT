package entity

import (
	"time"

	"venturo-go-skeleton/features/user_management/errs"
	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
)

type Role struct {
	*models.Role
}

func NewRole(name, description string) *Role {
	return &Role{
		Role: &models.Role{
			ID:          uuid.New(),
			Name:        name,
			Description: description,
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}
}

func NewRoleFromModel(role *models.Role) *Role {
	return &Role{Role: role}
}

func (r *Role) CanBeUpdated() error {
	if r.DeletedAt.Valid {
		return errs.ErrRoleDeleted
	}
	return nil
}

func (r *Role) CanBeDeleted() error {
	if r.DeletedAt.Valid {
		return errs.ErrRoleAlreadyDeleted
	}
	if r.IsProtected() {
		return errs.ErrRoleProtected
	}
	return nil
}

func (r *Role) IsProtected() bool {
	protectedRoles := []string{"super_admin", "admin", "user"}
	for _, protected := range protectedRoles {
		if r.Name == protected {
			return true
		}
	}
	return false
}

func (r *Role) UpdateDetails(name, description *string, isActive *bool) error {
	if err := r.CanBeUpdated(); err != nil {
		return err
	}

	if r.IsProtected() && name != nil && *name != r.Name {
		return errs.ErrRoleProtected
	}

	updated := false

	if name != nil && *name != r.Name {
		r.Name = *name
		updated = true
	}

	if description != nil && *description != r.Description {
		r.Description = *description
		updated = true
	}

	if isActive != nil && *isActive != r.IsActive {
		r.IsActive = *isActive
		updated = true
	}

	if updated {
		r.UpdatedAt = time.Now()
	}

	return nil
}

func (r *Role) Deactivate() error {
	if err := r.CanBeUpdated(); err != nil {
		return err
	}

	if r.IsProtected() {
		return errs.ErrRoleProtected
	}

	if !r.IsActive {
		return errs.ErrRoleAlreadyInactive
	}

	r.IsActive = false
	r.UpdatedAt = time.Now()
	return nil
}

func (r *Role) Activate() error {
	if err := r.CanBeUpdated(); err != nil {
		return err
	}

	if r.IsActive {
		return errs.ErrRoleAlreadyActive
	}

	r.IsActive = true
	r.UpdatedAt = time.Now()
	return nil
}

func (r *Role) HasPermission(permissionName string) bool {
	for _, permission := range r.Permissions {
		if permission.Name == permissionName {
			return true
		}
	}
	return false
}

func (r *Role) GetPermissionNames() []string {
	names := make([]string, len(r.Permissions))
	for i, permission := range r.Permissions {
		names[i] = permission.Name
	}
	return names
}

func (r *Role) IsSystemAdminRole() bool {
	return r.Name == "super_admin" || r.Name == "admin"
}

func (r *Role) CanManageUsers() bool {
	return r.HasPermission("users.create") || r.HasPermission("users.update") || r.HasPermission("users.delete")
}

func (r *Role) CanManageRoles() bool {
	return r.HasPermission("roles.create") || r.HasPermission("roles.update") || r.HasPermission("roles.delete")
}
