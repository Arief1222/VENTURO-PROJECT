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

type RoleService struct {
	repo *repository.RoleRepository
}

func NewRoleService(repo *repository.RoleRepository) *RoleService {
	return &RoleService{
		repo: repo,
	}
}

func (s *RoleService) CreateRole(req dto.CreateRoleRequest) (*models.Role, error) {
	exists, err := s.repo.CheckRoleNameExists(req.Name, nil)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}
	if exists {
		return nil, errs.ErrRoleNameAlreadyExists
	}

	var permissionIDs []uuid.UUID
	if len(req.Permissions) > 0 {
		err = s.repo.ValidatePermissions(req.Permissions)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, errs.ErrInvalidPermissions
			}
			return nil, utils.DatabaseError(err)
		}

		permissions, err := s.repo.GetPermissionsByNames(req.Permissions)
		if err != nil {
			return nil, utils.DatabaseError(err)
		}

		for _, perm := range permissions {
			permissionIDs = append(permissionIDs, perm.ID)
		}
	}

	role := req.ToModel()
	if err := s.repo.CreateRole(role); err != nil {
		return nil, utils.DatabaseError(err)
	}

	if len(permissionIDs) > 0 {
		err = s.repo.ManageRolePermissions(role.ID, permissionIDs)
		if err != nil {
			return nil, utils.DatabaseError(err)
		}
	}

	createdRole, err := s.repo.GetRoleWithRelations(role.ID)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return createdRole, nil
}

func (s *RoleService) GetRoles(query dto.ListRolesQuery) (*utils.PaginatedResult[dtos.RoleResponse], error) {
	result, err := s.repo.GetRolesWithFilters(query)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return utils.TransformPaginated(result, func(role models.Role) dtos.RoleResponse {
		return dtos.RoleResponse{}.FromModel(&role)
	}), nil
}

func (s *RoleService) GetRole(roleID uuid.UUID) (*models.Role, error) {
	role, err := s.repo.GetRoleWithRelations(roleID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errs.ErrRoleNotFound
		}
		return nil, utils.DatabaseError(err)
	}

	return role, nil
}

func (s *RoleService) UpdateRole(roleID uuid.UUID, req dto.UpdateRoleRequest) (*models.Role, error) {
	role, err := s.repo.GetRoleByID(roleID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errs.ErrRoleNotFound
		}
		return nil, utils.DatabaseError(err)
	}

	protectedRoles := []string{"super_admin", "admin", "user"}
	isProtected := false
	for _, protected := range protectedRoles {
		if role.Name == protected {
			isProtected = true
			break
		}
	}

	if req.Name != nil && isProtected {
		return nil, errs.ErrRoleProtected
	}

	if req.Name != nil && *req.Name != role.Name {
		exists, err := s.repo.CheckRoleNameExists(*req.Name, &roleID)
		if err != nil {
			return nil, utils.DatabaseError(err)
		}
		if exists {
			return nil, errs.ErrRoleNameAlreadyExists
		}
	}

	var permissionIDs []uuid.UUID
	if req.Permissions != nil {
		if len(req.Permissions) > 0 {
			err = s.repo.ValidatePermissions(req.Permissions)
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					return nil, errs.ErrInvalidPermissions
				}
				return nil, utils.DatabaseError(err)
			}

			permissions, err := s.repo.GetPermissionsByNames(req.Permissions)
			if err != nil {
				return nil, utils.DatabaseError(err)
			}

			for _, perm := range permissions {
				permissionIDs = append(permissionIDs, perm.ID)
			}
		}
	}

	req.UpdateModel(role)
	if err := s.repo.UpdateRole(role); err != nil {
		return nil, utils.DatabaseError(err)
	}

	if req.Permissions != nil {
		err = s.repo.ManageRolePermissions(role.ID, permissionIDs)
		if err != nil {
			return nil, utils.DatabaseError(err)
		}
	}

	updatedRole, err := s.repo.GetRoleWithRelations(roleID)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return updatedRole, nil
}

func (s *RoleService) DeleteRole(roleID uuid.UUID) error {
	role, err := s.repo.GetRoleByID(roleID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errs.ErrRoleNotFound
		}
		return utils.DatabaseError(err)
	}

	protectedRoles := []string{"super_admin", "admin", "user"}
	for _, protected := range protectedRoles {
		if role.Name == protected {
			return errs.ErrRoleProtected
		}
	}

	assigned, err := s.repo.CheckRoleAssignedToUsers(roleID)
	if err != nil {
		return utils.DatabaseError(err)
	}
	if assigned {
		return errs.ErrRoleAssignedToUsers
	}

	if err := s.repo.DeleteRole(roleID); err != nil {
		return utils.DatabaseError(err)
	}

	return nil
}

func (s *RoleService) GetPermissions() ([]models.Permission, error) {
	permissions, err := s.repo.GetAllPermissions()
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return permissions, nil
}
