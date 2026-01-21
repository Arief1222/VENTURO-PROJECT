package services

import (
	"fmt"
	"html/template"
	"strings"
	"sync"

	"venturo-go-skeleton/internal/domains/ports"
)

// EmailService provides core email functionality
type EmailService struct {
	adapter        ports.EmailAdapter
	templateEngine ports.EmailTemplateEngine
	defaultFrom    ports.EmailAddress
}

// NewEmailService creates a new email service
func NewEmailService(adapter ports.EmailAdapter, templateEngine ports.EmailTemplateEngine, defaultFrom ports.EmailAddress) *EmailService {
	return &EmailService{
		adapter:        adapter,
		templateEngine: templateEngine,
		defaultFrom:    defaultFrom,
	}
}

// SendEmail sends an email using the configured adapter
func (s *EmailService) SendEmail(message ports.EmailMessage) (*ports.EmailResult, error) {
	// Use default From if not provided
	if message.From.Email == "" {
		message.From = s.defaultFrom
	}

	return s.adapter.SendEmail(message)
}

// SendTemplatedEmail sends an email using a registered template
func (s *EmailService) SendTemplatedEmail(to ports.EmailAddress, templateName string, data ports.TemplateData) (*ports.EmailResult, error) {
	// Render template
	renderedTemplate, err := s.templateEngine.RenderTemplate(templateName, data)
	if err != nil {
		return nil, fmt.Errorf("failed to render template %s: %w", templateName, err)
	}

	// Create message
	message := ports.EmailMessage{
		From:     s.defaultFrom,
		To:       to,
		Subject:  renderedTemplate.Subject,
		HTMLBody: renderedTemplate.HTMLBody,
		TextBody: renderedTemplate.TextBody,
	}

	return s.SendEmail(message)
}

// RegisterTemplate registers a new email template
func (s *EmailService) RegisterTemplate(template ports.EmailTemplate) error {
	return s.templateEngine.RegisterTemplate(template)
}

// ValidateConnection validates the email adapter connection
func (s *EmailService) ValidateConnection() error {
	return s.adapter.ValidateConnection()
}

// SimpleTemplateEngine provides basic template functionality
type SimpleTemplateEngine struct {
	templates map[string]ports.EmailTemplate
	mutex     sync.RWMutex
}

// NewSimpleTemplateEngine creates a new simple template engine
func NewSimpleTemplateEngine() *SimpleTemplateEngine {
	return &SimpleTemplateEngine{
		templates: make(map[string]ports.EmailTemplate),
	}
}

// RegisterTemplate registers a new template
func (e *SimpleTemplateEngine) RegisterTemplate(template ports.EmailTemplate) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	e.templates[template.Name] = template
	return nil
}

// RenderTemplate renders a template with the given data
func (e *SimpleTemplateEngine) RenderTemplate(templateName string, data ports.TemplateData) (*ports.EmailTemplate, error) {
	e.mutex.RLock()
	tmpl, exists := e.templates[templateName]
	e.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("template %s not found", templateName)
	}

	// Render subject
	subject, err := e.renderString(tmpl.Subject, data)
	if err != nil {
		return nil, fmt.Errorf("failed to render subject: %w", err)
	}

	// Render HTML body
	htmlBody, err := e.renderString(tmpl.HTMLBody, data)
	if err != nil {
		return nil, fmt.Errorf("failed to render HTML body: %w", err)
	}

	// Render text body (optional)
	var textBody string
	if tmpl.TextBody != "" {
		textBody, err = e.renderString(tmpl.TextBody, data)
		if err != nil {
			return nil, fmt.Errorf("failed to render text body: %w", err)
		}
	}

	return &ports.EmailTemplate{
		Name:     tmpl.Name,
		Subject:  subject,
		HTMLBody: htmlBody,
		TextBody: textBody,
	}, nil
}

// GetTemplate returns a template by name
func (e *SimpleTemplateEngine) GetTemplate(templateName string) (*ports.EmailTemplate, error) {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	tmpl, exists := e.templates[templateName]
	if !exists {
		return nil, fmt.Errorf("template %s not found", templateName)
	}

	return &tmpl, nil
}

// renderString renders a template string with data
func (e *SimpleTemplateEngine) renderString(templateStr string, data ports.TemplateData) (string, error) {
	tmpl, err := template.New("email").Parse(templateStr)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
