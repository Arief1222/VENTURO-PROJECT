package repository

import (
	"strconv"

	"venturo-go-skeleton/features/user_management/domain/dto"
	"venturo-go-skeleton/internal/db/models"
	"venturo-go-skeleton/pkg/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{
		db: db,
	}
}

func (r *RoleRepository) CreateRole(role *models.Role) error {
	return r.db.Create(role).Error
}

func (r *RoleRepository) GetRoleByID(roleID uuid.UUID) (*models.Role, error) {
	var role models.Role
	err := r.db.First(&role, roleID).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepository) GetRoleByName(name string) (*models.Role, error) {
	var role models.Role
	err := r.db.Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepository) GetRoleWithRelations(roleID uuid.UUID) (*models.Role, error) {
	var role models.Role
	err := r.db.Preload("Permissions").First(&role, roleID).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepository) GetRolesWithFilters(query dto.ListRolesQuery) (*utils.PaginatedResult[models.Role], error) {
	var roles []models.Role

	db := r.buildRoleQuery(query)

	return utils.ExecutePagination(db, query.GetPage(), query.GetLimit(), &roles)
}

func (r *RoleRepository) buildRoleQuery(query dto.ListRolesQuery) *gorm.DB {
	db := r.db.Model(&models.Role{})

	if query.Search != "" {
		searchTerm := "%" + query.Search + "%"
		db = db.Where("name LIKE ? OR description LIKE ?", searchTerm, searchTerm)
	}

	if query.IsActive != "" {
		if isActive, err := strconv.ParseBool(query.IsActive); err == nil {
			db = db.Where("is_active = ?", isActive)
		}
	}

	if query.WithPermissions {
		db = db.Preload("Permissions")
	}

	return db.Order("created_at DESC")
}

func (r *RoleRepository) UpdateRole(role *models.Role) error {
	return r.db.Save(role).Error
}

func (r *RoleRepository) DeleteRole(roleID uuid.UUID) error {
	return r.db.Select("Permissions").Delete(&models.Role{}, roleID).Error
}

func (r *RoleRepository) CheckRoleAssignedToUsers(roleID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Model(&models.User{}).Where("role_id = ?", roleID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *RoleRepository) CheckRoleNameExists(name string, excludeRoleID *uuid.UUID) (bool, error) {
	var count int64
	db := r.db.Model(&models.Role{}).Where("name = ?", name)

	if excludeRoleID != nil {
		db = db.Where("id != ?", *excludeRoleID)
	}

	err := db.Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *RoleRepository) GetAllPermissions() ([]models.Permission, error) {
	var permissions []models.Permission
	err := r.db.Order("resource, action").Find(&permissions).Error
	return permissions, err
}

func (r *RoleRepository) GetPermissionsByNames(names []string) ([]models.Permission, error) {
	var permissions []models.Permission
	err := r.db.Where("name IN ?", names).Find(&permissions).Error
	return permissions, err
}

func (r *RoleRepository) ValidatePermissions(permissionNames []string) error {
	if len(permissionNames) == 0 {
		return nil
	}

	var count int64
	err := r.db.Model(&models.Permission{}).Where("name IN ?", permissionNames).Count(&count).Error
	if err != nil {
		return err
	}

	if int(count) != len(permissionNames) {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *RoleRepository) ManageRolePermissions(roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}

		if len(permissionIDs) > 0 {
			for _, permissionID := range permissionIDs {
				rolePermission := models.RolePermission{
					RoleID:       roleID,
					PermissionID: permissionID,
				}
				if err := tx.Create(&rolePermission).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
