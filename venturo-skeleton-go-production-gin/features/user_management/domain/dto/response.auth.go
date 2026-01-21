package dto

import (
	"time"
	"venturo-go-skeleton/internal/domains/dtos"
)

type AuthResponse struct {
	Token        string            `json:"token"`
	RefreshToken string            `json:"refresh_token,omitempty"`
	User         dtos.UserResponse `json:"user"`
	ExpiresAt    time.Time         `json:"expires_at"`
}

type EmailVerificationPageData struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	UserName  string `json:"user_name,omitempty"`
	ErrorType string `json:"error_type,omitempty"`
}
