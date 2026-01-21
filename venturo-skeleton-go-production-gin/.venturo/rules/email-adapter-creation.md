# Email Adapter Creation Rules

This document outlines the standard process for creating new email adapters in the Venturo Go Skeleton project.

## Architecture Overview

The email system uses an adapter pattern with clear separation of concerns:
- **Domain Interfaces**: `internal/domains/ports/email.go`
- **Adapters**: `pkg/email/{adapter_name}/`
- **Core Service**: `internal/services/email.go`
- **Feature Integration**: `features/{feature_name}/email/`

## Creating a New Email Adapter

### 1. Directory Structure

Create the adapter directory following this pattern:
```
pkg/email/{adapter_name}/
├── adapter.go          # Main adapter implementation
├── config.go          # Configuration struct (if complex)
└── README.md          # Adapter-specific documentation
```

**Examples:**
- `pkg/email/gomail/` (existing)
- `pkg/email/sendgrid/`
- `pkg/email/ses/`
- `pkg/email/mailgun/`

### 2. Adapter Implementation

#### Required Interface Implementation

Every adapter MUST implement the `EmailAdapter` interface:

```go
type EmailAdapter interface {
    SendEmail(message EmailMessage) (*EmailResult, error)
    ValidateConnection() error
}
```

#### Template Structure

```go
package {adapter_name}

import (
    "fmt"
    "time"
    
    "venturo-go-skeleton/internal/domains/ports"
    // Add adapter-specific imports here
)

// Config holds configuration for {AdapterName} adapter
type Config struct {
    // Add adapter-specific config fields
    APIKey    string
    BaseURL   string
    FromEmail string
    FromName  string
    // ... other fields
}

// Adapter implements EmailAdapter interface using {AdapterName}
type Adapter struct {
    config Config
    client interface{} // Replace with actual client type
}

// NewAdapter creates a new {AdapterName} adapter
func NewAdapter(config Config) *Adapter {
    // Initialize client/connection here
    return &Adapter{
        config: config,
        client: initializeClient(config),
    }
}

// SendEmail sends email using {AdapterName}
func (a *Adapter) SendEmail(message ports.EmailMessage) (*ports.EmailResult, error) {
    // Implement email sending logic
    // Convert ports.EmailMessage to adapter-specific format
    // Send email via adapter's API/SMTP
    // Return ports.EmailResult with proper status
    
    return &ports.EmailResult{
        MessageID: "message-id-from-provider",
        Status:    "sent",
        SentAt:    time.Now(),
    }, nil
}

// ValidateConnection tests connection to email service
func (a *Adapter) ValidateConnection() error {
    // Implement connection validation
    // This should test API connectivity or SMTP connection
    return nil
}
```

### 3. Configuration Integration

#### Add Config Fields to Main Config

In `internal/config/config.go`, add adapter-specific configuration:

```go
type EmailConfig struct {
    // Existing fields...
    
    // {AdapterName} specific (when adapter is active)
    {AdapterName}APIKey    string `mapstructure:"EMAIL_{ADAPTER_NAME}_API_KEY"`
    {AdapterName}BaseURL   string `mapstructure:"EMAIL_{ADAPTER_NAME}_BASE_URL"`
    // ... other adapter fields
}
```

#### Environment Variables

Add to `.env.example`:
```bash
# {AdapterName} Email Configuration
EMAIL_{ADAPTER_NAME}_API_KEY=your-api-key-here
EMAIL_{ADAPTER_NAME}_BASE_URL=https://api.{provider}.com
```

### 4. Integration in Main Application

Update `cmd/api/main.go` to support multiple adapters:

```go
func initEmailService(cfg *config.Config) *services.EmailService {
    var emailAdapter ports.EmailAdapter
    
    // Choose adapter based on configuration
    switch cfg.Email.Provider { // Add Provider field to config
    case "gomail":
        emailAdapter = gomail.NewAdapter(gomail.Config{
            SMTPHost:     cfg.Email.SMTPHost,
            SMTPPort:     cfg.Email.SMTPPort,
            SMTPUser:     cfg.Email.SMTPUser,
            SMTPPassword: cfg.Email.SMTPPassword,
            FromEmail:    cfg.Email.FromEmail,
            FromName:     cfg.Email.FromName,
        })
    case "{adapter_name}":
        emailAdapter = {adapter_name}.NewAdapter({adapter_name}.Config{
            APIKey:    cfg.Email.{AdapterName}APIKey,
            BaseURL:   cfg.Email.{AdapterName}BaseURL,
            FromEmail: cfg.Email.FromEmail,
            FromName:  cfg.Email.FromName,
        })
    default:
        log.Fatal("Unsupported email provider: " + cfg.Email.Provider)
    }
    
    // Rest of initialization remains the same...
}
```

### 5. Testing Requirements

Create comprehensive tests for the adapter:

```go
// pkg/email/{adapter_name}/adapter_test.go
package {adapter_name}_test

import (
    "testing"
    "venturo-go-skeleton/internal/domains/ports"
    "venturo-go-skeleton/pkg/email/{adapter_name}"
)

func TestAdapter_SendEmail(t *testing.T) {
    // Test email sending functionality
}

func TestAdapter_ValidateConnection(t *testing.T) {
    // Test connection validation
}
```

### 6. Documentation Requirements

#### Adapter README

Create `pkg/email/{adapter_name}/README.md`:

```markdown
# {AdapterName} Email Adapter

Brief description of the adapter and when to use it.

## Configuration

Required environment variables:
- `EMAIL_{ADAPTER_NAME}_API_KEY`: API key for {provider}
- `EMAIL_{ADAPTER_NAME}_BASE_URL`: Base URL for API (optional)

## Features

- [ ] HTML emails
- [ ] Plain text emails
- [ ] Attachments (if supported)
- [ ] Bulk sending (if supported)
- [ ] Webhooks (if supported)

## Limitations

List any limitations or considerations.
```

## Common Adapter Examples

### SMTP-based Adapters
- GoMail (existing)
- Net/SMTP
- Custom SMTP

### API-based Adapters
- SendGrid
- Mailgun
- Amazon SES
- Postmark
- Resend

### Queue-based Adapters
- AMQP (RabbitMQ)
- Redis Queue
- Cloud Pub/Sub

## Best Practices

### 1. Error Handling
- Always wrap adapter-specific errors with context
- Use appropriate HTTP status codes in EmailResult
- Provide meaningful error messages

### 2. Configuration Validation
- Validate required configuration fields in NewAdapter()
- Fail fast if configuration is invalid
- Use default values where appropriate

### 3. Connection Management
- Implement proper connection pooling for HTTP clients
- Handle rate limiting gracefully
- Implement retry logic for transient failures

### 4. Security
- Never log sensitive configuration (API keys, passwords)
- Use secure defaults (TLS, authentication)
- Validate input to prevent injection attacks

### 5. Performance
- Reuse HTTP clients/connections
- Implement timeout configuration
- Consider async sending for high-volume scenarios

## Integration Checklist

When creating a new adapter, ensure:

- [ ] Implements `EmailAdapter` interface completely
- [ ] Includes comprehensive configuration
- [ ] Has proper error handling and logging
- [ ] Includes unit tests with >80% coverage
- [ ] Documents configuration and usage
- [ ] Validates configuration on initialization
- [ ] Handles connection failures gracefully
- [ ] Follows project naming conventions
- [ ] Includes example configuration in .env.example
- [ ] Updates main.go integration logic

## Future Considerations

### Template Engine Integration
Some adapters may provide their own templating. Consider:
- Whether to use adapter's templating vs. internal engine
- How to handle template differences across adapters
- Fallback strategies for template rendering

### Event/Webhook Support
For adapters supporting webhooks:
- Create webhook handlers in feature modules
- Implement event processing for delivery status
- Consider async processing for high-volume events

### Monitoring Integration
Consider adding:
- Metrics for email delivery rates
- Logging for debugging and monitoring
- Health checks for adapter connectivity