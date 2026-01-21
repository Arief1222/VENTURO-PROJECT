# Internal Email Adapter

This adapter implements asynchronous email sending via RabbitMQ.

## How it works

1. **User Management Feature** → Calls email service
2. **Internal Email Adapter** → Publishes email request to RabbitMQ queue
3. **Email Sender Feature** → Consumes from queue
4. **Gomail Adapter** → Sends actual email via SMTP

## Benefits

- **Asynchronous**: HTTP requests don't wait for email delivery
- **Reliable**: RabbitMQ ensures message delivery
- **Scalable**: Can add multiple consumers for high volume
- **Decoupled**: Email sending logic is separate from business logic

## Configuration

Enable RabbitMQ in `.env`:

```env
RABBITMQ_ENABLED=true
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASSWORD=guest
RABBITMQ_VHOST=/
RABBITMQ_EMAIL_QUEUE=email_queue
```

## Usage

```go
// Initialize adapter
adapter := internal.NewAdapter(cfg)

// Create email service
emailService := services.NewEmailService(adapter, templateEngine, defaultFrom)

// Send email (publishes to queue, returns immediately)
err := emailService.SendEmail(req)
```

## Message Format

Messages published to the queue are JSON-encoded `ports.EmailRequest`:

```json
{
  "to": [{"email": "user@example.com", "name": "User"}],
  "from": {"email": "noreply@app.com", "name": "App"},
  "subject": "Welcome!",
  "html_body": "<h1>Welcome</h1>",
  "text_body": "Welcome",
  "reply_to": {"email": "support@app.com", "name": "Support"}
}
```
