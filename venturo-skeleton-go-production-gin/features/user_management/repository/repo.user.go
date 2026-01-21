package repository

import (
	"strconv"

	"venturo-go-skeleton/features/user_management/domain/dto"
	"venturo-go-skeleton/internal/db/models"
	"venturo-go-skeleton/pkg/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) GetUserByID(userID uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUserWithRelations(userID uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Role.Permissions").First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUsersWithFilters(query dto.ListUsersQuery) (*utils.PaginatedResult[models.User], error) {
	var users []models.User

	db := r.buildUserQuery(query)

	return utils.ExecutePagination(db, query.GetPage(), query.GetLimit(), &users)
}

func (r *UserRepository) buildUserQuery(query dto.ListUsersQuery) *gorm.DB {
	db := r.db.Model(&models.User{})

	if query.Search != "" {
		searchTerm := "%" + query.Search + "%"
		db = db.Where("name LIKE ? OR email LIKE ?", searchTerm, searchTerm)
	}

	if query.RoleID != "" {
		if roleUUID, err := uuid.Parse(query.RoleID); err == nil {
			db = db.Where("role_id = ?", roleUUID)
		}
	}

	if query.IsActive != "" {
		if isActive, err := strconv.ParseBool(query.IsActive); err == nil {
			db = db.Where("is_active = ?", isActive)
		}
	}

	if query.WithRole {
		db = db.Preload("Role")
	}

	return db.Order("created_at DESC")
}

func (r *UserRepository) UpdateUser(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) DeleteUser(userID uuid.UUID) error {
	return r.db.Delete(&models.User{}, userID).Error
}

func (r *UserRepository) RestoreUser(userID uuid.UUID) error {
	return r.db.Unscoped().Model(&models.User{}).Where("id = ?", userID).Update("deleted_at", nil).Error
}

func (r *UserRepository) CheckRoleExists(roleID uuid.UUID) error {
	var role models.Role
	return r.db.First(&role, roleID).Error
}

func (r *UserRepository) CheckEmailExists(email string, excludeUserID *uuid.UUID) (bool, error) {
	var count int64
	db := r.db.Model(&models.User{}).Where("email = ?", email)

	if excludeUserID != nil {
		db = db.Where("id != ?", *excludeUserID)
	}

	err := db.Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
