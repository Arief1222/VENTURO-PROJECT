package email_sender

import (
	"venturo-go-skeleton/features/email_sender/amqp"
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/services"
)

// EmailSenderFeature encapsulates the email sender feature
type EmailSenderFeature struct {
	Consumer *amqp.EmailConsumer
}

// NewEmailSenderFeature initializes the email sender feature
func NewEmailSenderFeature(cfg *config.Config, emailService *services.EmailService) *EmailSenderFeature {
	return &EmailSenderFeature{
		Consumer: amqp.NewEmailConsumer(cfg, emailService),
	}
}
