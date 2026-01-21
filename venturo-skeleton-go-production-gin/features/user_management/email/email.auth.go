package email

import (
	"embed"
	"fmt"
	"time"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/domains/ports"
	"venturo-go-skeleton/internal/services"
)

//go:embed templates/*.html
var templateFS embed.FS

// AuthEmailHandler handles email operations for the auth feature
type AuthEmailHandler struct {
	emailService *services.EmailService
	config       *config.Config
}

// NewAuthEmailHandler creates a new auth email handler
func NewAuthEmailHandler(emailService *services.EmailService, config *config.Config) *AuthEmailHandler {
	handler := &AuthEmailHandler{
		emailService: emailService,
		config:       config,
	}

	// Register templates on initialization
	handler.registerTemplates()

	return handler
}

// registerTemplates registers all auth email templates
func (h *AuthEmailHandler) registerTemplates() {
	templates := []struct {
		name     string
		filename string
		subject  string
	}{
		{
			name:     "auth.verification",
			filename: "templates/verification.html",
			subject:  "Verify Your Email Address - {{.AppName}}",
		},
		{
			name:     "auth.welcome",
			filename: "templates/welcome.html",
			subject:  "Welcome to {{.AppName}}! 🚀",
		},
		{
			name:     "auth.password_reset",
			filename: "templates/password_reset.html",
			subject:  "Reset Your Password - {{.AppName}}",
		},
	}

	for _, tmpl := range templates {
		content, err := templateFS.ReadFile(tmpl.filename)
		if err != nil {
			// Log error but don't fail initialization
			continue
		}

		template := ports.EmailTemplate{
			Name:     tmpl.name,
			Subject:  tmpl.subject,
			HTMLBody: string(content),
		}

		_ = h.emailService.RegisterTemplate(template)
	}
}

// SendVerificationEmail sends an email verification email
func (h *AuthEmailHandler) SendVerificationEmail(toEmail, toName, token string) error {
	verificationURL := fmt.Sprintf("%s/auth/verify-email?token=%s", h.config.Email.FrontendURL, token)

	data := ports.TemplateData{
		"AppName":         "Erlionet",
		"UserName":        toName,
		"VerificationURL": verificationURL,
		"ExpiresIn":       "24 hours",
		"CurrentYear":     time.Now().Year(),
	}

	to := ports.EmailAddress{
		Email: toEmail,
		Name:  toName,
	}

	_, err := h.emailService.SendTemplatedEmail(to, "auth.verification", data)
	return err
}

// SendWelcomeEmail sends a welcome email after successful verification
func (h *AuthEmailHandler) SendWelcomeEmail(toEmail, toName string) error {
	data := ports.TemplateData{
		"AppName":     "Erlionet",
		"UserName":    toName,
		"LoginURL":    fmt.Sprintf("%s/auth/login", h.config.Email.FrontendURL),
		"CurrentYear": time.Now().Year(),
	}

	to := ports.EmailAddress{
		Email: toEmail,
		Name:  toName,
	}

	_, err := h.emailService.SendTemplatedEmail(to, "auth.welcome", data)
	return err
}

// SendPasswordResetEmail sends a password reset email
func (h *AuthEmailHandler) SendPasswordResetEmail(toEmail, toName, token string) error {
	resetURL := fmt.Sprintf("%s/auth/reset-password?token=%s", h.config.Email.FrontendURL, token)

	data := ports.TemplateData{
		"AppName":     "Erlionet",
		"UserName":    toName,
		"ResetURL":    resetURL,
		"ExpiresIn":   "1 hour",
		"CurrentYear": time.Now().Year(),
	}

	to := ports.EmailAddress{
		Email: toEmail,
		Name:  toName,
	}

	_, err := h.emailService.SendTemplatedEmail(to, "auth.password_reset", data)
	return err
}
