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

type UserHandler struct {
	service   *service.UserService
	validator validator.Validator
}

func NewUserHandler(service *service.UserService, validator validator.Validator) *UserHandler {
	return &UserHandler{
		service:   service,
		validator: validator,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	user, err := h.service.CreateUser(req)
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to create user")
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User created successfully", dtos.UserResponse{}.FromModel(user))
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	var query dto.ListUsersQuery
	if err := utils.BindAndValidate(c, h.validator, &query); err != nil {
		return
	}

	users, err := h.service.GetUsers(query)
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to fetch users")
		return
	}

	utils.PaginationResponse(c, users)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	var params utils.ParamsID
	if err := utils.BindAndValidate(c, h.validator, &params); err != nil {
		return
	}

	user, err := h.service.GetUser(params.GetID())
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to get user")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User retrieved successfully", dtos.UserResponse{}.FromModel(user))
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	var req dto.UpdateUserRequest
	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	user, err := h.service.UpdateUser(req.GetID(), req)
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to update user")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User updated successfully", dtos.UserResponse{}.FromModel(user))
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	var params utils.ParamsID
	if err := utils.BindAndValidate(c, h.validator, &params); err != nil {
		return
	}

	if err := h.service.DeleteUser(params.GetID()); err != nil {
		utils.ResponseServiceError(c, err, "Failed to delete user")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User deleted successfully", nil)
}

func (h *UserHandler) RestoreUser(c *gin.Context) {
	var params utils.ParamsID
	if err := utils.BindAndValidate(c, h.validator, &params); err != nil {
		return
	}

	user, err := h.service.RestoreUser(params.GetID())
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to restore user")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User restored successfully", dtos.UserResponse{}.FromModel(user))
}
