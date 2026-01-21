package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID              uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	Email           string         `json:"email" gorm:"uniqueIndex;not null" validate:"required,email"`
	Password        string         `json:"-" gorm:"not null" validate:"required,min=6"`
	Name            string         `json:"name" gorm:"not null" validate:"required"`
	RoleID          *uuid.UUID     `json:"role_id" gorm:"type:char(36);index"`
	IsActive        bool           `json:"is_active" gorm:"default:true"`
	EmailVerified   bool           `json:"email_verified" gorm:"default:false"`
	EmailVerifiedAt *time.Time     `json:"email_verified_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	Role                    *Role                    `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	EmailVerificationTokens []EmailVerificationToken `json:"email_verification_tokens,omitempty" gorm:"foreignKey:UserID"`
}

func (u *User) HasPermission(permission string) bool {
	if u.Role == nil {
		return false
	}

	for _, perm := range u.Role.Permissions {
		if perm.Name == permission {
			return true
		}
	}

	return false
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID = uuid.New()
	return
}
