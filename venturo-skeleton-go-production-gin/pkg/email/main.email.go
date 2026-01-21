package email

import (
	"log"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/domains/ports"
	"venturo-go-skeleton/internal/services"
	"venturo-go-skeleton/pkg/email/async"
	"venturo-go-skeleton/pkg/email/gomail"
)

// InitPublisherEmailService initializes the email service for publishing (used by API)
// If RabbitMQ is enabled, uses async adapter (publishes to queue)
// Otherwise, uses gomail adapter (sends directly)
func InitPublisherEmailService(cfg *config.Config) *services.EmailService {
	// Create template engine
	templateEngine := services.NewSimpleTemplateEngine()

	// Create default from address
	defaultFrom := ports.EmailAddress{
		Email: cfg.Email.FromEmail,
		Name:  cfg.Email.FromName,
	}

	var emailAdapter ports.EmailAdapter

	if cfg.RabbitMQ.Enabled {
		// Use async adapter (async via RabbitMQ)
		log.Println("Using async email adapter (RabbitMQ)")
		emailAdapter = async.NewAdapter(cfg)
	} else {
		// Use gomail adapter (synchronous)
		log.Println("Using gomail email adapter (direct SMTP)")
		emailAdapter = gomail.NewAdapter(gomail.Config{
			SMTPHost:     cfg.Email.SMTPHost,
			SMTPPort:     cfg.Email.SMTPPort,
			SMTPUser:     cfg.Email.SMTPUser,
			SMTPPassword: cfg.Email.SMTPPassword,
			FromEmail:    cfg.Email.FromEmail,
			FromName:     cfg.Email.FromName,
		})
	}

	// Create email service
	emailService := services.NewEmailService(emailAdapter, templateEngine, defaultFrom)

	// Validate connection
	if err := emailService.ValidateConnection(); err != nil {
		log.Printf("Warning: Email service connection validation failed: %v", err)
		log.Println("Email functionality may not work properly")
	}

	return emailService
}

// InitConsumerEmailService initializes the email service for consuming (used by worker)
// Always uses gomail adapter for actual email sending
func InitConsumerEmailService(cfg *config.Config) *services.EmailService {
	// Create gomail adapter
	emailAdapter := gomail.NewAdapter(gomail.Config{
		SMTPHost:     cfg.Email.SMTPHost,
		SMTPPort:     cfg.Email.SMTPPort,
		SMTPUser:     cfg.Email.SMTPUser,
		SMTPPassword: cfg.Email.SMTPPassword,
		FromEmail:    cfg.Email.FromEmail,
		FromName:     cfg.Email.FromName,
	})

	// Create template engine
	templateEngine := services.NewSimpleTemplateEngine()

	// Create default from address
	defaultFrom := ports.EmailAddress{
		Email: cfg.Email.FromEmail,
		Name:  cfg.Email.FromName,
	}

	// Create email service
	emailService := services.NewEmailService(emailAdapter, templateEngine, defaultFrom)

	// Validate SMTP connection
	if err := emailService.ValidateConnection(); err != nil {
		log.Printf("Warning: SMTP connection validation failed: %v", err)
		log.Println("Email consumer may not work properly")
	}

	return emailService
}
