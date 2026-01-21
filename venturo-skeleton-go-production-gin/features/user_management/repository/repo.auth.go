package repository

import (
	"time"

	"venturo-go-skeleton/internal/db/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

func (r *AuthRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) GetUserByID(userID uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) GetUserWithRelations(userID uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Role.Permissions").First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *AuthRepository) CreateEmailVerificationToken(token *models.EmailVerificationToken) error {
	return r.db.Create(token).Error
}

func (r *AuthRepository) GetEmailVerificationToken(token string) (*models.EmailVerificationToken, error) {
	var emailToken models.EmailVerificationToken
	err := r.db.Where("token = ? AND expires_at > ?", token, time.Now()).
		Order("created_at desc").
		First(&emailToken).Error
	if err != nil {
		return nil, err
	}
	return &emailToken, nil
}

func (r *AuthRepository) UpdateUserVerification(userID uuid.UUID) error {
	now := time.Now()
	return r.db.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"email_verified":    true,
			"email_verified_at": &now,
		}).Error
}

func (r *AuthRepository) DeleteEmailToken(tokenID uuid.UUID) error {
	return r.db.Delete(&models.EmailVerificationToken{}, tokenID).Error
}

// Password Reset Token methods
func (r *AuthRepository) CreatePasswordResetToken(token *models.PasswordResetToken) error {
	return r.db.Create(token).Error
}

func (r *AuthRepository) GetPasswordResetToken(token string) (*models.PasswordResetToken, error) {
	var resetToken models.PasswordResetToken
	err := r.db.Where("token = ? AND expires_at > ?", token, time.Now()).
		Order("created_at desc").
		First(&resetToken).Error
	if err != nil {
		return nil, err
	}
	return &resetToken, nil
}

func (r *AuthRepository) DeletePasswordResetToken(tokenID uuid.UUID) error {
	return r.db.Delete(&models.PasswordResetToken{}, tokenID).Error
}

func (r *AuthRepository) UpdateUserPassword(userID uuid.UUID, hashedPassword string) error {
	return r.db.Model(&models.User{}).
		Where("id = ?", userID).
		Update("password", hashedPassword).Error
}

func (r *AuthRepository) ExecInTransaction(fn func(*gorm.DB) error) error {
	return r.db.Transaction(fn)
}
