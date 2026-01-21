package service

import (
	"time"

	"venturo-go-skeleton/features/user_management/domain/dto"
	"venturo-go-skeleton/features/user_management/domain/entity"
	"venturo-go-skeleton/features/user_management/email"
	"venturo-go-skeleton/features/user_management/errs"
	"venturo-go-skeleton/features/user_management/repository"
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/db/models"
	"venturo-go-skeleton/internal/domains/dtos"
	"venturo-go-skeleton/internal/services"
	"venturo-go-skeleton/pkg/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthService struct {
	repo         *repository.AuthRepository
	cfg          *config.Config
	emailHandler *email.AuthEmailHandler
}

func NewAuthService(repo *repository.AuthRepository, cfg *config.Config, emailService *services.EmailService) *AuthService {
	emailHandler := email.NewAuthEmailHandler(emailService, cfg)
	return &AuthService{
		repo:         repo,
		cfg:          cfg,
		emailHandler: emailHandler,
	}
}

func (s *AuthService) Register(req dto.RegisterRequest) (*models.User, error) {
	_, err := s.repo.GetUserByEmail(req.Email)
	if err == nil {
		return nil, errs.ErrEmailAlreadyExists
	}
	if err != gorm.ErrRecordNotFound {
		return nil, utils.DatabaseError(err)
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, utils.HashingError(err)
	}

	var user models.User
	var verificationToken string

	err = s.repo.ExecInTransaction(func(tx *gorm.DB) error {
		user = models.User{
			Email:         req.Email,
			Password:      hashedPassword,
			Name:          req.Name,
			IsActive:      true,
			EmailVerified: !s.cfg.Email.VerificationRequired,
		}

		if err := s.repo.CreateUser(&user); err != nil {
			return err
		}

		if s.cfg.Email.VerificationRequired {
			verificationToken = uuid.New().String()
			emailToken := models.EmailVerificationToken{
				UserID:    user.ID,
				Token:     verificationToken,
				ExpiresAt: time.Now().Add(24 * time.Hour),
			}

			if err := s.repo.CreateEmailVerificationToken(&emailToken); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if s.cfg.Email.VerificationRequired {
		if err := s.emailHandler.SendVerificationEmail(user.Email, user.Name, verificationToken); err != nil {
			return nil, utils.EmailSendError(err)
		}
	}

	return &user, nil
}

func (s *AuthService) Login(req dto.LoginRequest) (*dto.AuthResponse, error) {
	userModel, err := s.repo.GetUserByEmail(req.Email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errs.ErrInvalidCredentials
		}
		return nil, utils.DatabaseError(err)
	}

	// Use domain entity with business logic
	user := entity.NewUserFromModel(userModel)

	// Check if user can login (business rules)
	if err := user.CanLogin(); err != nil {
		return nil, err
	}

	// Validate password using domain entity
	if err := user.ValidatePassword(req.Password); err != nil {
		return nil, err
	}

	token, err := utils.GenerateJWT(user.ID, user.Email, s.cfg.JWT.Secret, s.cfg.JWT.ExpireHours)
	if err != nil {
		return nil, utils.TokenGenerationError(err)
	}

	userWithRelations, err := s.repo.GetUserWithRelations(user.ID)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	// Calculate token expiry
	expiresAt := time.Now().Add(time.Duration(s.cfg.JWT.ExpireHours) * time.Hour)

	response := &dto.AuthResponse{
		Token:     token,
		User:      dtos.UserResponse{}.FromModel(userWithRelations),
		ExpiresAt: expiresAt,
	}

	// Session tracking is now handled at handler level via StoreLoginSession

	return response, nil
}

func (s *AuthService) GetProfile(userID uuid.UUID) (*models.User, error) {
	user, err := s.repo.GetUserWithRelations(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errs.ErrUserNotFound
		}
		return nil, utils.DatabaseError(err)
	}

	return user, nil
}

func (s *AuthService) VerifyEmail(token string) (*models.User, error) {
	emailToken, err := s.repo.GetEmailVerificationToken(token)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errs.ErrTokenNotFound
		}
		return nil, utils.DatabaseError(err)
	}

	userModel, err := s.repo.GetUserByID(emailToken.UserID)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	// Use domain entity for business logic
	user := entity.NewUserFromModel(userModel)

	// Verify email using business logic
	if err := user.VerifyEmail(); err != nil {
		return userModel, err // Return model for already verified case
	}

	if err := s.repo.UpdateUserVerification(user.ID); err != nil {
		return nil, utils.DatabaseError(err)
	}

	_ = s.repo.DeleteEmailToken(emailToken.ID)

	updatedUser, err := s.repo.GetUserByID(user.ID)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return updatedUser, nil
}

func (s *AuthService) ResendVerificationEmail(req dto.ResendVerificationRequest) error {
	user, err := s.repo.GetUserByEmail(req.Email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errs.ErrUserNotFound
		}
		return utils.DatabaseError(err)
	}

	if user.EmailVerified {
		return errs.ErrEmailAlreadyVerified
	}

	verificationToken := uuid.New().String()
	emailToken := models.EmailVerificationToken{
		UserID:    user.ID,
		Token:     verificationToken,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	if err := s.repo.CreateEmailVerificationToken(&emailToken); err != nil {
		return utils.DatabaseError(err)
	}

	if err := s.emailHandler.SendVerificationEmail(user.Email, user.Name, verificationToken); err != nil {
		return utils.EmailSendError(err)
	}

	return nil
}

func (s *AuthService) UpdateAccount(userID uuid.UUID, req dto.UpdateAccountRequest) (*models.User, error) {
	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errs.ErrUserNotFound
		}
		return nil, utils.DatabaseError(err)
	}

	if req.Email != "" && req.Email != user.Email {
		_, err := s.repo.GetUserByEmail(req.Email)
		if err == nil {
			return nil, errs.ErrEmailAlreadyExists
		}
		if err != gorm.ErrRecordNotFound {
			return nil, utils.DatabaseError(err)
		}
	}

	err = s.repo.ExecInTransaction(func(tx *gorm.DB) error {
		updates := map[string]any{}

		if req.Name != "" {
			updates["name"] = req.Name
		}

		if req.Email != "" && req.Email != user.Email {
			updates["email"] = req.Email
			updates["email_verified"] = false
			updates["email_verified_at"] = nil
		}

		if len(updates) > 0 {
			if err := tx.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	updatedUser, err := s.repo.GetUserWithRelations(userID)
	if err != nil {
		return nil, utils.DatabaseError(err)
	}

	return updatedUser, nil
}

func (s *AuthService) ForgotPassword(req dto.ForgotPasswordRequest) error {
	user, err := s.repo.GetUserByEmail(req.Email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errs.ErrUserNotFound
		}
		return utils.DatabaseError(err)
	}

	// Generate reset token
	resetToken := uuid.New().String()
	passwordResetToken := models.PasswordResetToken{
		UserID:    user.ID,
		Token:     resetToken,
		ExpiresAt: time.Now().Add(1 * time.Hour), // Token expires in 1 hour
	}

	if err := s.repo.CreatePasswordResetToken(&passwordResetToken); err != nil {
		return utils.DatabaseError(err)
	}

	// Send password reset email
	if err := s.emailHandler.SendPasswordResetEmail(user.Email, user.Name, resetToken); err != nil {
		return utils.EmailSendError(err)
	}

	return nil
}

func (s *AuthService) ResetPassword(req dto.ResetPasswordRequest) error {
	// Get and validate token
	resetToken, err := s.repo.GetPasswordResetToken(req.Token)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errs.ErrPasswordResetTokenNotFound
		}
		return utils.DatabaseError(err)
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return utils.HashingError(err)
	}

	// Update password in transaction
	err = s.repo.ExecInTransaction(func(tx *gorm.DB) error {
		// Update user password
		if err := s.repo.UpdateUserPassword(resetToken.UserID, hashedPassword); err != nil {
			return err
		}

		// Delete used token
		if err := s.repo.DeletePasswordResetToken(resetToken.ID); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return utils.DatabaseError(err)
	}

	return nil
}
