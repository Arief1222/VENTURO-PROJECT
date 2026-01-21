package gomail

import (
	"fmt"
	"time"

	"venturo-go-skeleton/internal/domains/ports"

	"gopkg.in/gomail.v2"
)

// Config holds the configuration for GoMail adapter
type Config struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	FromEmail    string
	FromName     string
}

// Adapter implements the EmailAdapter interface using GoMail
type Adapter struct {
	config Config
	dialer *gomail.Dialer
}

// NewAdapter creates a new GoMail adapter
func NewAdapter(config Config) *Adapter {
	dialer := gomail.NewDialer(
		config.SMTPHost,
		config.SMTPPort,
		config.SMTPUser,
		config.SMTPPassword,
	)

	return &Adapter{
		config: config,
		dialer: dialer,
	}
}

// SendEmail sends an email using GoMail
func (a *Adapter) SendEmail(message ports.EmailMessage) (*ports.EmailResult, error) {
	m := gomail.NewMessage()

	// Set headers
	m.SetHeader("From", m.FormatAddress(message.From.Email, message.From.Name))
	m.SetHeader("To", m.FormatAddress(message.To.Email, message.To.Name))
	m.SetHeader("Subject", message.Subject)

	// Set body
	if message.HTMLBody != "" {
		m.SetBody("text/html", message.HTMLBody)
		if message.TextBody != "" {
			m.AddAlternative("text/plain", message.TextBody)
		}
	} else if message.TextBody != "" {
		m.SetBody("text/plain", message.TextBody)
	} else {
		return &ports.EmailResult{
			Status: "failed",
			SentAt: time.Now(),
			Error:  fmt.Errorf("no email body provided"),
		}, fmt.Errorf("no email body provided")
	}

	// Send email
	if err := a.dialer.DialAndSend(m); err != nil {
		return &ports.EmailResult{
			Status: "failed",
			SentAt: time.Now(),
			Error:  err,
		}, fmt.Errorf("failed to send email: %w", err)
	}

	return &ports.EmailResult{
		Status: "sent",
		SentAt: time.Now(),
	}, nil
}

// ValidateConnection tests the connection to the SMTP server
func (a *Adapter) ValidateConnection() error {
	// Create a test dialer
	d := gomail.NewDialer(
		a.config.SMTPHost,
		a.config.SMTPPort,
		a.config.SMTPUser,
		a.config.SMTPPassword,
	)

	// Try to establish connection
	closer, err := d.Dial()
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer closer.Close()

	return nil
}
