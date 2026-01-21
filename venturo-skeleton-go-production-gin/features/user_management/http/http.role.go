package http

import (
	"net/http"

	"venturo-go-skeleton/features/user_management/domain/dto"
	"venturo-go-skeleton/features/user_management/service"
	"venturo-go-skeleton/internal/domains/dtos"
	"venturo-go-skeleton/pkg/utils"
	"venturo-go-skeleton/pkg/validator"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	service   *service.RoleService
	validator validator.Validator
}

func NewRoleHandler(service *service.RoleService, validator validator.Validator) *RoleHandler {
	return &RoleHandler{
		service:   service,
		validator: validator,
	}
}

func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	role, err := h.service.CreateRole(req)
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to create role")
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Role created successfully", dtos.RoleResponse{}.FromModel(role))
}

func (h *RoleHandler) GetRoles(c *gin.Context) {
	var query dto.ListRolesQuery
	if err := utils.BindAndValidate(c, h.validator, &query); err != nil {
		return
	}

	roles, err := h.service.GetRoles(query)
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to fetch roles")
		return
	}

	utils.PaginationResponse(c, roles)
}

func (h *RoleHandler) GetRole(c *gin.Context) {
	var params utils.ParamsID
	if err := utils.BindAndValidate(c, h.validator, &params); err != nil {
		return
	}

	role, err := h.service.GetRole(params.GetID())
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to get role")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Role retrieved successfully", dtos.RoleResponse{}.FromModel(role))
}

func (h *RoleHandler) UpdateRole(c *gin.Context) {
	var req dto.UpdateRoleRequest
	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	role, err := h.service.UpdateRole(req.GetID(), req)
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to update role")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Role updated successfully", dtos.RoleResponse{}.FromModel(role))
}

func (h *RoleHandler) DeleteRole(c *gin.Context) {
	var params utils.ParamsID
	if err := utils.BindAndValidate(c, h.validator, &params); err != nil {
		return
	}

	if err := h.service.DeleteRole(params.GetID()); err != nil {
		utils.ResponseServiceError(c, err, "Failed to delete role")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Role deleted successfully", nil)
}

func (h *RoleHandler) GetPermissions(c *gin.Context) {
	permissions, err := h.service.GetPermissions()
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to fetch permissions")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Permissions retrieved successfully", permissions)
}
