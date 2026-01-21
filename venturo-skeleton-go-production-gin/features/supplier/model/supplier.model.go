package model

import (
    "time"

    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Supplier struct {
    ID                 uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
    Name               string         `json:"name" gorm:"not null"`
    ContactPerson      string         `json:"contact_person"`
    ContactEmail       string         `json:"contact_email"`
    ContactPhone       string         `json:"contact_phone"`
    Address            string         `json:"address"`
    CreatedAt          time.Time      `json:"created_at"`
    UpdatedAt          time.Time      `json:"updated_at"`
    DeletedAt          gorm.DeletedAt `json:"-" gorm:"index"`
}

func (s *Supplier) BeforeCreate(tx *gorm.DB) (err error) {
    s.ID = uuid.New()
    return
}
