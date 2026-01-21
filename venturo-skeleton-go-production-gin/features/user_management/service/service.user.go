package service

import (
	"venturo-go-skeleton/features/user_management/domain/dto"
	"venturo-go-skeleton/features/user_management/errs"
	"venturo-go-skeleton/features/user_management/repository"
	"venturo-go-skeleton/internal/db/models"
	"venturo-go-skeleton/internal/domains/dtos"
	"venturo-go-skeleton/pkg/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) CreateUser(req dto.CreateUserRequest) (*models.User, error) {
	exists, err := s.repo.CheckEmailExists(req.Email, nil)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}
	if exists {
		return nil, errs.ErrEmailAlreadyExists
	}

	if req.RoleID != "" {
		roleUUID, err := uuid.Parse(req.RoleID)
		if err != nil {
			return nil, errs.ErrInvalidRole
		}
		if err := s.repo.CheckRoleExists(roleUUID); err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, errs.ErrInvalidRole
			}
			return nil, utils.DatabaseError(err)
		}
	}

	user := req.ToModel()
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, utils.HashingError(err)
	}
	user.Password = hashedPassword

	if err := s.repo.CreateUser(user); err != nil {
		return nil, utils.DatabaseError(err)
	}

	return user, nil
}

func (s *UserService) GetUsers(query dto.ListUsersQuery) (*utils.PaginatedResult[dtos.UserResponse], error) {
	result, err := s.repo.GetUsersWithFilters(query)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return utils.TransformPaginated(result, func(user models.User) dtos.UserResponse {
		return dtos.UserResponse{}.FromModel(&user)
	}), nil
}

func (s *UserService) GetUser(userID uuid.UUID) (*models.User, error) {
	user, err := s.repo.GetUserWithRelations(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errs.ErrUserNotFound
		}
		return nil, utils.DatabaseError(err)
	}

	return user, nil
}

func (s *UserService) UpdateUser(userID uuid.UUID, req dto.UpdateUserRequest) (*models.User, error) {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errs.ErrUserNotFound
		}
		return nil, utils.DatabaseError(err)
	}

	if req.Email != "" && req.Email != user.Email {
		exists, err := s.repo.CheckEmailExists(req.Email, &userID)
		if err != nil {
			return nil, utils.DatabaseError(err)
		}
		if exists {
			return nil, errs.ErrEmailAlreadyExists
		}
	}

	if req.RoleID != nil {
		if err := s.repo.CheckRoleExists(*req.RoleID); err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, errs.ErrInvalidRole
			}
			return nil, utils.DatabaseError(err)
		}
	}

	req.UpdateModel(user)
	if err := s.repo.UpdateUser(user); err != nil {
		return nil, utils.DatabaseError(err)
	}

	updatedUser, err := s.repo.GetUserWithRelations(userID)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return updatedUser, nil
}

func (s *UserService) DeleteUser(userID uuid.UUID) error {
	_, err := s.repo.GetUserByID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errs.ErrUserNotFound
		}
		return utils.DatabaseError(err)
	}

	if err := s.repo.DeleteUser(userID); err != nil {
		return utils.DatabaseError(err)
	}

	return nil
}

func (s *UserService) RestoreUser(userID uuid.UUID) (*models.User, error) {
	if err := s.repo.RestoreUser(userID); err != nil {
		return nil, utils.DatabaseError(err)
	}

	user, err := s.repo.GetUserWithRelations(userID)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return user, nil
}
