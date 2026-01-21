package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RolePermission struct {
	ID           uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	RoleID       uuid.UUID      `json:"role_id" gorm:"type:char(36);not null;index"`
	PermissionID uuid.UUID      `json:"permission_id" gorm:"type:char(36);not null;index"`
	CreatedAt    time.Time      `json:"created_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	Role       Role       `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Permission Permission `json:"permission,omitempty" gorm:"foreignKey:PermissionID"`
}

func (rp *RolePermission) BeforeCreate(tx *gorm.DB) (err error) {
	rp.ID = uuid.New()
	return
}

func (RolePermission) TableName() string {
	return "role_permissions"
}
