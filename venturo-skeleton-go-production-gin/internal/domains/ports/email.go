package ports

import "time"

// EmailMessage represents an email message to be sent
type EmailMessage struct {
	From     EmailAddress
	To       EmailAddress
	Subject  string
	HTMLBody string
	TextBody string
}

// EmailAddress represents an email address with optional name
type EmailAddress struct {
	Email string
	Name  string
}

// EmailResult represents the result of sending an email
type EmailResult struct {
	MessageID string
	Status    string
	SentAt    time.Time
	Error     error
}

// EmailAdapter defines the interface for email sending adapters
type EmailAdapter interface {
	SendEmail(message EmailMessage) (*EmailResult, error)
	ValidateConnection() error
}

// EmailTemplate represents an email template
type EmailTemplate struct {
	Name     string
	Subject  string
	HTMLBody string
	TextBody string
}

// TemplateData represents data to be used in email templates
type TemplateData map[string]interface{}

// EmailTemplateEngine defines the interface for template processing
type EmailTemplateEngine interface {
	RegisterTemplate(template EmailTemplate) error
	RenderTemplate(templateName string, data TemplateData) (*EmailTemplate, error)
	GetTemplate(templateName string) (*EmailTemplate, error)
}
