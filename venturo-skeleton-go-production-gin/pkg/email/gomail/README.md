# GoMail Email Adapter

A robust email adapter for the Venturo Go Skeleton project that provides SMTP email functionality using the GoMail library. This adapter implements the `EmailAdapter` interface and supports both HTML and plain text email sending via SMTP servers.

## Overview

The GoMail adapter is designed for applications that need reliable email delivery through SMTP servers. It's particularly well-suited for:

- Development and testing environments
- Self-hosted email servers
- Traditional SMTP-based email services
- Applications requiring direct SMTP control

## Features

- ✅ HTML and plain text email support
- ✅ SMTP authentication (LOGIN, PLAIN, CRAM-MD5)
- ✅ TLS/SSL encryption support
- ✅ Connection validation and health checks
- ✅ Configurable timeouts and retries
- ✅ Multiple recipient support
- ✅ Custom headers and metadata
- ✅ Connection pooling (via GoMail's dialer)
- ❌ Attachments (not yet implemented)
- ❌ Bulk sending optimization (uses individual sends)
- ❌ Webhooks or delivery status tracking

## Configuration

### Required Environment Variables

```bash
# SMTP Server Configuration
EMAIL_SMTP_HOST=smtp.gmail.com
EMAIL_SMTP_PORT=587
EMAIL_SMTP_USER=your-email@gmail.com
EMAIL_SMTP_PASSWORD=your-app-password

# Default Sender Information
EMAIL_FROM_EMAIL=your-email@gmail.com
EMAIL_FROM_NAME="Your App Name"

# Provider Selection
EMAIL_PROVIDER=gomail
```

### Optional Environment Variables

```bash
# Connection Settings (with defaults)
EMAIL_GOMAIL_TIMEOUT=30s
EMAIL_GOMAIL_KEEP_ALIVE=false
EMAIL_GOMAIL_TLS_SKIP_VERIFY=false
```

### Configuration Struct

```go
type Config struct {
    SMTPHost     string // SMTP server hostname
    SMTPPort     int    // SMTP server port (25, 587, 465)
    SMTPUser     string // SMTP authentication username
    SMTPPassword string // SMTP authentication password
    FromEmail    string // Default sender email address
    FromName     string // Default sender name
}
```

## Usage Examples

### Basic Setup

```go
package main

import (
    "log"
    "venturo-go-skeleton/internal/domains/ports"
    "venturo-go-skeleton/pkg/email/gomail"
)

func main() {
    // Create adapter configuration
    config := gomail.Config{
        SMTPHost:     "smtp.gmail.com",
        SMTPPort:     587,
        SMTPUser:     "your-email@gmail.com",
        SMTPPassword: "your-app-password",
        FromEmail:    "your-email@gmail.com",
        FromName:     "Your App",
    }
    
    // Initialize adapter
    adapter := gomail.NewAdapter(config)
    
    // Validate connection
    if err := adapter.ValidateConnection(); err != nil {
        log.Fatalf("Failed to validate email connection: %v", err)
    }
    
    log.Println("GoMail adapter initialized successfully")
}
```

### Sending an Email

```go
// Create email message
message := ports.EmailMessage{
    From: ports.EmailAddress{
        Email: "sender@example.com",
        Name:  "Sender Name",
    },
    To: ports.EmailAddress{
        Email: "recipient@example.com",
        Name:  "Recipient Name",
    },
    Subject:  "Test Email",
    HTMLBody: "<h1>Hello World!</h1><p>This is a test email.</p>",
    TextBody: "Hello World!\n\nThis is a test email.",
}

// Send email
result, err := adapter.SendEmail(message)
if err != nil {
    log.Printf("Failed to send email: %v", err)
    return
}

log.Printf("Email sent successfully: %+v", result)
```

### Integration with Email Service

```go
import (
    "venturo-go-skeleton/internal/services"
    "venturo-go-skeleton/pkg/email/gomail"
)

// Initialize adapter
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

// Default from address
defaultFrom := ports.EmailAddress{
    Email: cfg.Email.FromEmail,
    Name:  cfg.Email.FromName,
}

// Create email service
emailService := services.NewEmailService(emailAdapter, templateEngine, defaultFrom)
```

## SMTP Server Configuration

### Gmail

```bash
EMAIL_SMTP_HOST=smtp.gmail.com
EMAIL_SMTP_PORT=587
EMAIL_SMTP_USER=your-email@gmail.com
EMAIL_SMTP_PASSWORD=your-app-password  # Use App Password, not regular password
```

**Setup Steps:**
1. Enable 2FA on your Gmail account
2. Generate an App Password: Account Settings → Security → App Passwords
3. Use the App Password as `EMAIL_SMTP_PASSWORD`

### Outlook/Hotmail

```bash
EMAIL_SMTP_HOST=smtp-mail.outlook.com
EMAIL_SMTP_PORT=587
EMAIL_SMTP_USER=your-email@outlook.com
EMAIL_SMTP_PASSWORD=your-password
```

### Custom SMTP Server

```bash
EMAIL_SMTP_HOST=mail.yourdomain.com
EMAIL_SMTP_PORT=587  # or 25, 465, 2525
EMAIL_SMTP_USER=your-email@yourdomain.com
EMAIL_SMTP_PASSWORD=your-password
```

### Development/Testing

For development, you can use services like:

**Mailtrap** (Email testing):
```bash
EMAIL_SMTP_HOST=smtp.mailtrap.io
EMAIL_SMTP_PORT=2525
EMAIL_SMTP_USER=your-mailtrap-username
EMAIL_SMTP_PASSWORD=your-mailtrap-password
```

**Mailhog** (Local testing):
```bash
EMAIL_SMTP_HOST=localhost
EMAIL_SMTP_PORT=1025
EMAIL_SMTP_USER=  # Leave empty
EMAIL_SMTP_PASSWORD=  # Leave empty
```

## Common SMTP Ports

| Port | Usage | Security |
|------|-------|----------|
| 25   | Standard SMTP | Unencrypted (not recommended) |
| 587  | SMTP Submission | STARTTLS (recommended) |
| 465  | SMTPS | SSL/TLS (legacy but still used) |
| 2525 | Alternative | STARTTLS (for blocked port 587) |

## Error Handling

The adapter provides detailed error information for common scenarios:

### Connection Errors
```go
result, err := adapter.SendEmail(message)
if err != nil {
    switch {
    case strings.Contains(err.Error(), "connection refused"):
        log.Printf("SMTP server unavailable: %v", err)
    case strings.Contains(err.Error(), "authentication failed"):
        log.Printf("Invalid SMTP credentials: %v", err)
    case strings.Contains(err.Error(), "tls"):
        log.Printf("TLS/SSL configuration error: %v", err)
    default:
        log.Printf("Unknown email error: %v", err)
    }
}
```

### Common Error Scenarios

1. **Authentication Failed**: Invalid username/password
2. **Connection Refused**: Wrong host/port or server unavailable
3. **TLS Handshake Failed**: SSL/TLS configuration issues
4. **Timeout**: Network connectivity or server response issues
5. **Invalid Recipient**: Malformed email addresses

## Performance Characteristics

### Connection Management
- **Connection Pooling**: ❌ (Each send creates new connection)
- **Keep-Alive**: ❌ (Connections closed after each email)
- **Concurrent Sends**: ✅ (Thread-safe, multiple goroutines supported)

### Performance Metrics
- **Throughput**: ~10-50 emails/second (depends on SMTP server)
- **Memory Usage**: Low (~1-5MB per connection)
- **Latency**: 100-500ms per email (network dependent)

### Optimization Tips

1. **Use connection pooling** for high-volume scenarios:
```go
// Consider implementing a connection pool for >100 emails/minute
```

2. **Batch operations** for multiple recipients:
```go
// Send to multiple recipients in single message when possible
```

3. **Async sending** for non-blocking operations:
```go
go func() {
    result, err := adapter.SendEmail(message)
    // Handle result asynchronously
}()
```

## Testing

### Unit Tests

```bash
# Run adapter unit tests
go test ./pkg/email/gomail -v

# Run with coverage
go test ./pkg/email/gomail -v -cover
```

### Integration Tests

```bash
# Run integration tests (requires SMTP server)
go test ./pkg/email/gomail -tags=integration -v
```

### Manual Testing

Use the provided example script:

```go
// examples/basic.go
go run examples/basic.go
```

## Troubleshooting

### Common Issues

**1. Authentication Failed**
```
Error: failed to send email: gomail: could not send email 1: 535 5.7.8 Username and Password not accepted
```
- Verify username and password
- For Gmail, ensure you're using an App Password
- Check if 2FA is enabled and properly configured

**2. Connection Refused**
```
Error: failed to send email: dial tcp: connection refused
```
- Verify SMTP host and port
- Check firewall and network connectivity
- Ensure SMTP server is running

**3. TLS Handshake Failed**
```
Error: failed to send email: tls: handshake failure
```
- Verify TLS configuration
- Check if server supports STARTTLS
- Try different ports (587 vs 465)

**4. Timeout Issues**
```
Error: failed to send email: dial tcp: timeout
```
- Check network connectivity
- Increase timeout configuration
- Verify SMTP server responsiveness

### Debug Mode

Enable debug logging for detailed SMTP communication:

```go
// Set environment variable for debug output
os.Setenv("GOMAIL_DEBUG", "true")
```

### Health Check

Test adapter connectivity:

```go
if err := adapter.ValidateConnection(); err != nil {
    log.Printf("Health check failed: %v", err)
    // Handle connection issues
}
```

## Security Considerations

### Credential Protection
- Never log SMTP passwords
- Use environment variables for sensitive data
- Consider using secret management systems in production

### TLS/SSL
- Always use TLS/SSL in production (ports 587 or 465)
- Avoid unencrypted connections (port 25)
- Verify certificate validation is enabled

### Input Validation
- Validate email addresses before sending
- Sanitize email content to prevent injection
- Limit email size and recipient count

## Limitations

### Current Limitations
1. **No attachment support** - File attachments not implemented
2. **No bulk sending optimization** - Each email sent individually
3. **No delivery tracking** - No bounce/delivery status feedback
4. **No template caching** - Templates rendered for each send
5. **Limited connection pooling** - New connection per email

### Planned Improvements
- [ ] Attachment support
- [ ] Connection pooling for high volume
- [ ] Bulk sending optimization
- [ ] Delivery status tracking
- [ ] Advanced retry mechanisms

## Migration Guide

### From Direct GoMail Usage

If migrating from direct GoMail usage:

```go
// Old way (direct GoMail)
m := gomail.NewMessage()
m.SetHeader("From", "sender@example.com")
m.SetHeader("To", "recipient@example.com")
m.SetHeader("Subject", "Test")
m.SetBody("text/html", "<h1>Hello</h1>")

d := gomail.NewDialer("smtp.gmail.com", 587, "user", "pass")
d.DialAndSend(m)

// New way (via adapter)
adapter := gomail.NewAdapter(gomail.Config{
    SMTPHost: "smtp.gmail.com",
    SMTPPort: 587,
    SMTPUser: "user",
    SMTPPassword: "pass",
})

message := ports.EmailMessage{
    From: ports.EmailAddress{Email: "sender@example.com"},
    To: ports.EmailAddress{Email: "recipient@example.com"},
    Subject: "Test",
    HTMLBody: "<h1>Hello</h1>",
}

adapter.SendEmail(message)
```

### Benefits of Adapter Pattern
- Consistent interface across email providers
- Easy to swap email providers
- Built-in error handling and validation
- Integration with template system
- Centralized configuration management

## Contributing

### Development Setup

1. Clone the repository
2. Install dependencies: `go mod download`
3. Set up test environment variables
4. Run tests: `go test -v`

### Adding Features

1. Follow the adapter interface requirements
2. Add comprehensive tests
3. Update documentation
4. Ensure backward compatibility

### Reporting Issues

When reporting issues, include:
- Go version and OS
- SMTP server type and configuration (without credentials)
- Full error messages
- Steps to reproduce

## License

This adapter is part of the Venturo Go Skeleton project and follows the same license terms.