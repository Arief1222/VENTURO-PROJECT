package http

import (
	"errors"
	"html/template"
	"net/http"
	"path/filepath"

	"venturo-go-skeleton/features/user_management/domain/dto"
	"venturo-go-skeleton/features/user_management/service"
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/domains/dtos"
	"venturo-go-skeleton/internal/session"
	"venturo-go-skeleton/pkg/utils"
	"venturo-go-skeleton/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	service   *service.AuthService
	cfg       *config.Config
	validator validator.Validator
}

func NewAuthHttpHandler(service *service.AuthService, cfg *config.Config, validator validator.Validator) *AuthHandler {
	return &AuthHandler{
		service:   service,
		cfg:       cfg,
		validator: validator,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	user, err := h.service.Register(req)
	if err != nil {
		utils.ResponseServiceError(c, err, "Registration failed")
		return
	}

	message := "User registered successfully. You can now login."
	if h.cfg.Email.VerificationRequired {
		message = "User registered successfully. Please check your email to verify your account."
	}

	utils.SuccessResponse(c, http.StatusCreated, message, dtos.UserResponse{}.FromModel(user))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	response, err := h.service.Login(req)
	if err != nil {
		utils.ResponseServiceError(c, err, "Login failed")
		return
	}

	// Extract JTI from JWT token
	claims, err := utils.ValidateJWT(response.Token, h.cfg.JWT.Secret)
	if err != nil {
		utils.ResponseServiceError(c, err, "Token validation failed")
		return
	}

	// Store session using simplified API - SessionData auto-generated
	userID := response.User.ID.String()
	jti := claims.ID

	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		utils.ResponseServiceError(c, err, "Invalid user ID format")
		return
	}

	userData := session.UserData{
		UserID: parsedUserID,
		Email:  response.User.Email,
		Role:   response.User.Role.Name,
		Name:   response.User.Name,
	}

	if err := session.SaveSession(c, jti, userData); err != nil {
		utils.ResponseServiceError(c, err, "Failed to store session")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", response)
}

func (h *AuthHandler) Profile(c *gin.Context) {
	loggedUser, _ := session.GetSession(c)

	user, err := h.service.GetProfile(loggedUser.UserID)
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to get profile")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Profile fetched successfully", dtos.UserResponse{}.FromModel(user))
}

func (h *AuthHandler) UpdateAccount(c *gin.Context) {
	loggedUser, _ := session.GetSession(c)

	var req dto.UpdateAccountRequest
	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	user, err := h.service.UpdateAccount(loggedUser.UserID, req)
	if err != nil {
		utils.ResponseServiceError(c, err, "Failed to update account")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Account updated successfully", dtos.UserResponse{}.FromModel(user))
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		h.renderVerificationPage(c, dto.EmailVerificationPageData{
			Status:    "missing_token",
			Message:   "Verification token is required",
			ErrorType: "invalid",
		})
		return
	}

	user, err := h.service.VerifyEmail(token)
	if err != nil {
		var utilsErr *utils.Error
		if errors.As(err, &utilsErr) {
			switch utilsErr.Code {
			case 404:
				h.renderVerificationPage(c, dto.EmailVerificationPageData{
					Status:    "error",
					Message:   utilsErr.Message,
					ErrorType: "expired",
				})
				return
			case 400:
				h.renderVerificationPage(c, dto.EmailVerificationPageData{
					Status:   "already_verified",
					Message:  utilsErr.Message,
					UserName: user.Name,
				})
				return
			default:
				h.renderVerificationPage(c, dto.EmailVerificationPageData{
					Status:    "error",
					Message:   utilsErr.Message,
					ErrorType: "invalid",
				})
				return
			}
		}
		h.renderVerificationPage(c, dto.EmailVerificationPageData{
			Status:    "error",
			Message:   "Verification failed",
			ErrorType: "server",
		})
		return
	}

	h.renderVerificationPage(c, dto.EmailVerificationPageData{
		Status:   "success",
		Message:  "Email verified successfully",
		UserName: user.Name,
	})
}

func (h *AuthHandler) renderVerificationPage(c *gin.Context, data dto.EmailVerificationPageData) {
	templatePath := filepath.Join("templates", "email_verification.html")
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Template error")
		return
	}

	c.Header("Content-Type", "text/html")
	tmpl.Execute(c.Writer, data)
}

func (h *AuthHandler) ResendVerificationEmail(c *gin.Context) {
	var req dto.ResendVerificationRequest
	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	if err := h.service.ResendVerificationEmail(req); err != nil {
		utils.ResponseServiceError(c, err, "Failed to resend verification email")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Verification email sent successfully", nil)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	if err := h.service.ForgotPassword(req); err != nil {
		utils.ResponseServiceError(c, err, "Failed to send password reset email")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Password reset instructions have been sent to your email", nil)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := utils.BindAndValidate(c, h.validator, &req); err != nil {
		return
	}

	if err := h.service.ResetPassword(req); err != nil {
		utils.ResponseServiceError(c, err, "Failed to reset password")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Password has been reset successfully", nil)
}
